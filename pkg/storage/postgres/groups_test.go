package postgres

import (
	"context"
	"reflect"
	"testing"

	permify_pb "taiga-back/pkg/api/v1"
)

func TestInMemoryGroupStorage(t *testing.T) {
	ctx := context.Background()
	storage := NewInMemoryGroupStorage()

	// Happy Path: Create and Get Group
	t.Run("Create and Get Group - Happy Path", func(t *testing.T) {
		group := Group{Name: "devs", Members: []*permify_pb.Subject{{Type: "user", Id: "u1"}}}
		createdGroup, err := storage.CreateGroup(ctx, group)
		if err != nil {
			t.Fatalf("CreateGroup failed: %v", err)
		}
		if createdGroup.ID == "" {
			t.Errorf("Created group should have an ID, got empty")
		}
		if createdGroup.Name != "devs" {
			t.Errorf("Expected group name 'devs', got '%s'", createdGroup.Name)
		}

		fetchedGroup, err := storage.GetGroup(ctx, createdGroup.ID)
		if err != nil {
			t.Fatalf("GetGroup failed: %v", err)
		}
		if !reflect.DeepEqual(createdGroup, fetchedGroup) {
			t.Errorf("Fetched group does not match created group.
Expected: %+v
Got: %+v", createdGroup, fetchedGroup)
		}
	})

	// Edge Case: Create group with pre-defined ID and ensure it's used
	t.Run("Create Group with Predefined ID", func(t *testing.T) {
		group := Group{ID: "predefined-group-id", Name: "testers"}
		createdGroup, err := storage.CreateGroup(ctx, group)
		if err != nil {
			t.Fatalf("CreateGroup failed: %v", err)
		}
		if createdGroup.ID != "predefined-group-id" {
			t.Errorf("Expected group ID 'predefined-group-id', got '%s'", createdGroup.ID)
		}

		// Error Handling: Create group with duplicate ID
		_, err = storage.CreateGroup(ctx, group)
		if err == nil {
			t.Error("Expected error when creating group with duplicate ID, got nil")
		}
	})

	// Happy Path: Update Group
	t.Run("Update Group - Happy Path", func(t *testing.T) {
		group := Group{Name: "designers", Members: []*permify_pb.Subject{{Type: "user", Id: "u2"}}}
		createdGroup, _ := storage.CreateGroup(ctx, group)

		updatedName := "ux-designers"
		updatedMembers := []*permify_pb.Subject{{Type: "user", Id: "u2"}, {Type: "user", Id: "u3"}}
		updatedGroup := createdGroup
		updatedGroup.Name = updatedName
		updatedGroup.Members = updatedMembers

		returnedGroup, err := storage.UpdateGroup(ctx, updatedGroup)
		if err != nil {
			t.Fatalf("UpdateGroup failed: %v", err)
		}
		if returnedGroup.Name != updatedName {
			t.Errorf("Expected updated name '%s', got '%s'", updatedName, returnedGroup.Name)
		}
		if !reflect.DeepEqual(returnedGroup.Members, updatedMembers) {
			t.Errorf("Expected updated members %+v, got %+v", updatedMembers, returnedGroup.Members)
		}

		fetchedGroup, _ := storage.GetGroup(ctx, createdGroup.ID)
		if !reflect.DeepEqual(fetchedGroup, updatedGroup) {
			t.Errorf("Fetched group does not match updated group.
Expected: %+v
Got: %+v", updatedGroup, fetchedGroup)
		}
	})

	// Error Handling: Update non-existent group
	t.Run("Update Non-Existent Group - Error Handling", func(t *testing.T) {
		nonExistentGroup := Group{ID: "non-existent-group", Name: "ghosts"}
		_, err := storage.UpdateGroup(ctx, nonExistentGroup)
		if err == nil {
			t.Error("Expected error when updating non-existent group, got nil")
		}
	})

	// Happy Path: List Groups
	t.Run("List Groups - Happy Path", func(t *testing.T) {
		// Clean up existing groups for a predictable list
		allGroups, _ := storage.ListGroups(ctx)
		for _, g := range allGroups {
			storage.DeleteGroup(ctx, g.ID)
		}

		group1 := Group{Name: "group1"}
		group2 := Group{Name: "group2"}
		createdGroup1, _ := storage.CreateGroup(ctx, group1)
		createdGroup2, _ := storage.CreateGroup(ctx, group2)

		listedGroups, err := storage.ListGroups(ctx)
		if err != nil {
			t.Fatalf("ListGroups failed: %v", err)
		}
		if len(listedGroups) != 2 {
			t.Errorf("Expected 2 groups, got %d", len(listedGroups))
		}
		found1, found2 := false, false
		for _, g := range listedGroups {
			if g.ID == createdGroup1.ID {
				found1 = true
			}
			if g.ID == createdGroup2.ID {
				found2 = true
			}
		}
		if !found1 || !found2 {
			t.Errorf("Listed groups do not contain all created groups")
		}
	})

	// Error Handling: Get non-existent group
	t.Run("Get Non-Existent Group - Error Handling", func(t *testing.T) {
		_, err := storage.GetGroup(ctx, "unknown-group-id")
		if err == nil {
			t.Error("Expected error when getting non-existent group, got nil")
		}
	})

	// Happy Path: Delete Group
	t.Run("Delete Group - Happy Path", func(t *testing.T) {
		group := Group{Name: "deleteme-group"}
		createdGroup, _ := storage.CreateGroup(ctx, group)

		err := storage.DeleteGroup(ctx, createdGroup.ID)
		if err != nil {
			t.Fatalf("DeleteGroup failed: %v", err)
		}

		_, err = storage.GetGroup(ctx, createdGroup.ID)
		if err == nil {
			t.Error("Expected error when getting deleted group, but it was found")
		}
	})

	// Error Handling: Delete non-existent group
	t.Run("Delete Non-Existent Group - Error Handling", func(t *testing.T) {
		err := storage.DeleteGroup(ctx, "another-unknown-group-id")
		if err == nil {
			t.Error("Expected error when deleting non-existent group, got nil")
		}
	})
}
