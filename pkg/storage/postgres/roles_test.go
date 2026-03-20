package postgres

import (
	"context"
	"reflect"
	"testing"
)

func TestInMemoryRoleStorage(t *testing.T) {
	ctx := context.Background()
	storage := NewInMemoryRoleStorage()

	// Happy Path: Create and Get Role
	t.Run("Create and Get Role - Happy Path", func(t *testing.T) {
		role := Role{Name: "admin", ParentRoleIDs: []string{}}
		createdRole, err := storage.CreateRole(ctx, role)
		if err != nil {
			t.Fatalf("CreateRole failed: %v", err)
		}
		if createdRole.ID == "" {
			t.Errorf("Created role should have an ID, got empty")
		}
		if createdRole.Name != "admin" {
			t.Errorf("Expected role name 'admin', got '%s'", createdRole.Name)
		}

		fetchedRole, err := storage.GetRole(ctx, createdRole.ID)
		if err != nil {
			t.Fatalf("GetRole failed: %v", err)
		}
		if !reflect.DeepEqual(createdRole, fetchedRole) {
			t.Errorf("Fetched role does not match created role.
Expected: %+v
Got: %+v", createdRole, fetchedRole)
		}
	})

	// Edge Case: Create role with pre-defined ID and ensure it's used
	t.Run("Create Role with Predefined ID", func(t *testing.T) {
		role := Role{ID: "predefined-id", Name: "editor"}
		createdRole, err := storage.CreateRole(ctx, role)
		if err != nil {
			t.Fatalf("CreateRole failed: %v", err)
		}
		if createdRole.ID != "predefined-id" {
			t.Errorf("Expected role ID 'predefined-id', got '%s'", createdRole.ID)
		}

		// Error Handling: Create role with duplicate ID
		_, err = storage.CreateRole(ctx, role)
		if err == nil {
			t.Error("Expected error when creating role with duplicate ID, got nil")
		}
	})

	// Happy Path: Update Role
	t.Run("Update Role - Happy Path", func(t *testing.T) {
		role := Role{Name: "viewer"}
		createdRole, _ := storage.CreateRole(ctx, role)

		updatedName := "guest"
		updatedParents := []string{"admin"}
		updatedRole := createdRole
		updatedRole.Name = updatedName
		updatedRole.ParentRoleIDs = updatedParents

		returnedRole, err := storage.UpdateRole(ctx, updatedRole)
		if err != nil {
			t.Fatalf("UpdateRole failed: %v", err)
		}
		if returnedRole.Name != updatedName {
			t.Errorf("Expected updated name '%s', got '%s'", updatedName, returnedRole.Name)
		}
		if !reflect.DeepEqual(returnedRole.ParentRoleIDs, updatedParents) {
			t.Errorf("Expected updated parent roles %+v, got %+v", updatedParents, returnedRole.ParentRoleIDs)
		}

		fetchedRole, _ := storage.GetRole(ctx, createdRole.ID)
		if !reflect.DeepEqual(fetchedRole, updatedRole) {
			t.Errorf("Fetched role does not match updated role.
Expected: %+v
Got: %+v", updatedRole, fetchedRole)
		}
	})

	// Error Handling: Update non-existent role
	t.Run("Update Non-Existent Role - Error Handling", func(t *testing.T) {
		nonExistentRole := Role{ID: "non-existent", Name: "ghost"}
		_, err := storage.UpdateRole(ctx, nonExistentRole)
		if err == nil {
			t.Error("Expected error when updating non-existent role, got nil")
		}
	})

	// Happy Path: List Roles
	t.Run("List Roles - Happy Path", func(t *testing.T) {
		// Clean up existing roles for a predictable list
		allRoles, _ := storage.ListRoles(ctx)
		for _, r := range allRoles {
			storage.DeleteRole(ctx, r.ID)
		}

		role1 := Role{Name: "role1"}
		role2 := Role{Name: "role2"}
		createdRole1, _ := storage.CreateRole(ctx, role1)
		createdRole2, _ := storage.CreateRole(ctx, role2)

		listedRoles, err := storage.ListRoles(ctx)
		if err != nil {
			t.Fatalf("ListRoles failed: %v", err)
		}
		if len(listedRoles) != 2 {
			t.Errorf("Expected 2 roles, got %d", len(listedRoles))
		}
		found1, found2 := false, false
		for _, r := range listedRoles {
			if r.ID == createdRole1.ID {
				found1 = true
			}
			if r.ID == createdRole2.ID {
				found2 = true
			}
		}
		if !found1 || !found2 {
			t.Errorf("Listed roles do not contain all created roles")
		}
	})

	// Error Handling: Get non-existent role
	t.Run("Get Non-Existent Role - Error Handling", func(t *testing.T) {
		_, err := storage.GetRole(ctx, "unknown-id")
		if err == nil {
			t.Error("Expected error when getting non-existent role, got nil")
		}
	})

	// Happy Path: Delete Role
	t.Run("Delete Role - Happy Path", func(t *testing.T) {
		role := Role{Name: "deleteme"}
		createdRole, _ := storage.CreateRole(ctx, role)

		err := storage.DeleteRole(ctx, createdRole.ID)
		if err != nil {
			t.Fatalf("DeleteRole failed: %v", err)
		}

		_, err = storage.GetRole(ctx, createdRole.ID)
		if err == nil {
			t.Error("Expected error when getting deleted role, but it was found")
		}
	})

	// Error Handling: Delete non-existent role
	t.Run("Delete Non-Existent Role - Error Handling", func(t *testing.T) {
		err := storage.DeleteRole(ctx, "another-unknown-id")
		if err == nil {
			t.Error("Expected error when deleting non-existent role, got nil")
		}
	})
}
