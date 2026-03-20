package groups

import (
	"context"
	"errors"
	"reflect"
	"testing"

	permify_pb "taiga-back/pkg/api/v1"
	"taiga-back/pkg/storage/postgres"
)

// MockGroupStorage is a mock implementation of postgres.GroupStorage for testing.
type MockGroupStorage struct {
	CreateGroupFunc func(ctx context.Context, group postgres.Group) (postgres.Group, error)
	GetGroupFunc    func(ctx context.Context, id string) (postgres.Group, error)
	UpdateGroupFunc func(ctx context.Context, group postgres.Group) (postgres.Group, error)
	DeleteGroupFunc func(ctx context.Context, id string) error
	ListGroupsFunc  func(ctx context.Context) ([]postgres.Group, error)
}

func (m *MockGroupStorage) CreateGroup(ctx context.Context, group postgres.Group) (postgres.Group, error) {
	if m.CreateGroupFunc != nil {
		return m.CreateGroupFunc(ctx, group)
	}
	return postgres.Group{}, errors.New("CreateGroup not implemented")
}
func (m *MockGroupStorage) GetGroup(ctx context.Context, id string) (postgres.Group, error) {
	if m.GetGroupFunc != nil {
		return m.GetGroupFunc(ctx, id)
	}
	return postgres.Group{}, errors.New("GetGroup not implemented")
}
func (m *MockGroupStorage) UpdateGroup(ctx context.Context, group postgres.Group) (postgres.Group, error) {
	if m.UpdateGroupFunc != nil {
		return m.UpdateGroupFunc(ctx, group)
	}
	return postgres.Group{}, errors.New("UpdateGroup not implemented")
}
func (m *MockGroupStorage) DeleteGroup(ctx context.Context, id string) error {
	if m.DeleteGroupFunc != nil {
		return m.DeleteGroupFunc(ctx, id)
	}
	return errors.New("DeleteGroup not implemented")
}
func (m *MockGroupStorage) ListGroups(ctx context.Context) ([]postgres.Group, error) {
	if m.ListGroupsFunc != nil {
		return m.ListGroupsFunc(ctx)
	}
	return nil, errors.New("ListGroups not implemented")
}

func TestService_CreateGroup(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			CreateGroupFunc: func(_ context.Context, group postgres.Group) (postgres.Group, error) {
				group.ID = "new-group-id"
				return group, nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.CreateGroupRequest{
			Group: &permify_pb.Group{
				Name:    "TestGroup",
				Members: []*permify_pb.Subject{{Type: "user", Id: "u1"}},
			},
		}
		resp, err := service.CreateGroup(ctx, req)

		if err != nil {
			t.Fatalf("CreateGroup failed: %v", err)
		}
		if resp.Group.Id != "new-group-id" {
			t.Errorf("Expected group ID 'new-group-id', got '%s'", resp.Group.Id)
		}
		if resp.Group.Name != "TestGroup" {
			t.Errorf("Expected group name 'TestGroup', got '%s'", resp.Group.Name)
		}
		if len(resp.Group.Members) != 1 || resp.Group.Members[0].Id != "u1" {
			t.Errorf("Expected member 'u1', got %v", resp.Group.Members)
		}
	})

	t.Run("Edge Case - Nil Group in Request", func(t *testing.T) {
		service := NewService(&MockGroupStorage{})
		req := &permify_pb.CreateGroupRequest{Group: nil}
		_, err := service.CreateGroup(ctx, req)
		if err == nil || err.Error() != "group cannot be nil" {
			t.Errorf("Expected 'group cannot be nil' error, got %v", err)
		}
	})

	t.Run("Error Handling - Storage Failure", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			CreateGroupFunc: func(_ context.Context, _ postgres.Group) (postgres.Group, error) {
				return postgres.Group{}, errors.New("storage error")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.CreateGroupRequest{
			Group: &permify_pb.Group{Name: "FailGroup"},
		}
		_, err := service.CreateGroup(ctx, req)
		if err == nil || err.Error() != "storage error" {
			t.Errorf("Expected 'storage error', got %v", err)
		}
	})
}

func TestService_GetGroup(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		expectedGroup := postgres.Group{ID: "group1", Name: "Admins", Members: []*permify_pb.Subject{{Type: "user", Id: "u1"}}}
		mockStorage := &MockGroupStorage{
			GetGroupFunc: func(_ context.Context, id string) (postgres.Group, error) {
				if id == "group1" {
					return expectedGroup, nil
				}
				return postgres.Group{}, errors.New("not found")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.GetGroupRequest{GroupId: "group1"}
		resp, err := service.GetGroup(ctx, req)

		if err != nil {
			t.Fatalf("GetGroup failed: %v", err)
		}
		if resp.Group.Id != "group1" {
			t.Errorf("Expected group ID 'group1', got '%s'", resp.Group.Id)
		}
		if resp.Group.Name != "Admins" {
			t.Errorf("Expected group name 'Admins', got '%s'", resp.Group.Name)
		}
		if len(resp.Group.Members) != 1 || resp.Group.Members[0].Id != "u1" {
			t.Errorf("Expected member 'u1', got %v", resp.Group.Members)
		}
	})

	t.Run("Edge Case - Empty Group ID", func(t *testing.T) {
		service := NewService(&MockGroupStorage{})
		req := &permify_pb.GetGroupRequest{GroupId: ""}
		_, err := service.GetGroup(ctx, req)
		if err == nil || err.Error() != "group ID cannot be empty" {
			t.Errorf("Expected 'group ID cannot be empty' error, got %v", err)
		}
	})

	t.Run("Error Handling - Not Found", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			GetGroupFunc: func(_ context.Context, _ string) (postgres.Group, error) {
				return postgres.Group{}, errors.New("not found")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.GetGroupRequest{GroupId: "nonexistent"}
		_, err := service.GetGroup(ctx, req)
		if err == nil || err.Error() != "not found" {
			t.Errorf("Expected 'not found' error, got %v", err)
		}
	})
}

func TestService_UpdateGroup(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		name := "UpdatedGroup"
		members := []*permify_pb.Subject{{Type: "user", Id: "u2"}}
		mockStorage := &MockGroupStorage{
			GetGroupFunc: func(_ context.Context, id string) (postgres.Group, error) {
				return postgres.Group{ID: id, Name: "OldName", Members: []*permify_pb.Subject{{Type: "user", Id: "u1"}}}, nil
			},
			UpdateGroupFunc: func(_ context.Context, group postgres.Group) (postgres.Group, error) {
				return group, nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.UpdateGroupRequest{
			GroupId: "group1",
			Name:    &name,
			Members: members,
		}
		resp, err := service.UpdateGroup(ctx, req)

		if err != nil {
			t.Fatalf("UpdateGroup failed: %v", err)
		}
		if resp.Group.Id != "group1" {
			t.Errorf("Expected group ID 'group1', got '%s'", resp.Group.Id)
		}
		if resp.Group.Name != name {
			t.Errorf("Expected group name '%s', got '%s'", name, resp.Group.Name)
		}
		if !reflect.DeepEqual(resp.Group.Members, members) {
			t.Errorf("Expected members %v, got %v", members, resp.Group.Members)
		}
	})

	t.Run("Edge Case - Empty Group ID", func(t *testing.T) {
		service := NewService(&MockGroupStorage{})
		req := &permify_pb.UpdateGroupRequest{GroupId: ""}
		_, err := service.UpdateGroup(ctx, req)
		if err == nil || err.Error() != "group ID cannot be empty" {
			t.Errorf("Expected 'group ID cannot be empty' error, got %v", err)
		}
	})

	t.Run("Error Handling - Group Not Found", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			GetGroupFunc: func(_ context.Context, _ string) (postgres.Group, error) {
				return postgres.Group{}, errors.New("not found")
			},
		}
		service := NewService(mockStorage)

		name := "Ignored"
		req := &permify_pb.UpdateGroupRequest{
			GroupId: "nonexistent",
			Name:    &name,
		}
		_, err := service.UpdateGroup(ctx, req)
		if err == nil || err.Error() != "not found" {
			t.Errorf("Expected 'not found' error, got %v", err)
		}
	})

	t.Run("Error Handling - Storage Update Failure", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			GetGroupFunc: func(_ context.Context, id string) (postgres.Group, error) {
				return postgres.Group{ID: id, Name: "OldName"}, nil
			},
			UpdateGroupFunc: func(_ context.Context, _ postgres.Group) (postgres.Group, error) {
				return postgres.Group{}, errors.New("update failed")
			},
		}
		service := NewService(mockStorage)

		name := "FailingUpdate"
		req := &permify_pb.UpdateGroupRequest{
			GroupId: "group1",
			Name:    &name,
		}
		_, err := service.UpdateGroup(ctx, req)
		if err == nil || err.Error() != "update failed" {
			t.Errorf("Expected 'update failed' error, got %v", err)
		}
	})
}

func TestService_DeleteGroup(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			DeleteGroupFunc: func(_ context.Context, _ string) error {
				return nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.DeleteGroupRequest{GroupId: "group1"}
		_, err := service.DeleteGroup(ctx, req)

		if err != nil {
			t.Fatalf("DeleteGroup failed: %v", err)
		}
	})

	t.Run("Edge Case - Empty Group ID", func(t *testing.T) {
		service := NewService(&MockGroupStorage{})
		req := &permify_pb.DeleteGroupRequest{GroupId: ""}
		_, err := service.DeleteGroup(ctx, req)
		if err == nil || err.Error() != "group ID cannot be empty" {
			t.Errorf("Expected 'group ID cannot be empty' error, got %v", err)
		}
	})

	t.Run("Error Handling - Storage Failure", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			DeleteGroupFunc: func(_ context.Context, _ string) error {
				return errors.New("delete failed")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.DeleteGroupRequest{GroupId: "group1"}
		_, err := service.DeleteGroup(ctx, req)
		if err == nil || err.Error() != "delete failed" {
			t.Errorf("Expected 'delete failed' error, got %v", err)
		}
	})
}

func TestService_ListGroups(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - With Groups", func(t *testing.T) {
		expectedGroups := []postgres.Group{
			{ID: "g1", Name: "Group A"},
			{ID: "g2", Name: "Group B", Members: []*permify_pb.Subject{{Type: "user", Id: "u1"}}},
		}
		mockStorage := &MockGroupStorage{
			ListGroupsFunc: func(_ context.Context) ([]postgres.Group, error) {
				return expectedGroups, nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.ListGroupsRequest{}
		resp, err := service.ListGroups(ctx, req)

		if err != nil {
			t.Fatalf("ListGroups failed: %v", err)
		}
		if len(resp.Groups) != 2 {
			t.Errorf("Expected 2 groups, got %d", len(resp.Groups))
		}
		if resp.Groups[0].Id != "g1" || resp.Groups[1].Id != "g2" {
			t.Errorf("Groups mismatch")
		}
		if !reflect.DeepEqual(resp.Groups[1].Members, []*permify_pb.Subject{{Type: "user", Id: "u1"}}) {
			t.Errorf("Expected members for g2 [u1], got %v", resp.Groups[1].Members)
		}
	})

	t.Run("Happy Path - No Groups", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			ListGroupsFunc: func(_ context.Context) ([]postgres.Group, error) {
				return []postgres.Group{}, nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.ListGroupsRequest{}
		resp, err := service.ListGroups(ctx, req)

		if err != nil {
			t.Fatalf("ListGroups failed: %v", err)
		}
		if len(resp.Groups) != 0 {
			t.Errorf("Expected 0 groups, got %d", len(resp.Groups))
		}
	})

	t.Run("Error Handling - Storage Failure", func(t *testing.T) {
		mockStorage := &MockGroupStorage{
			ListGroupsFunc: func(_ context.Context) ([]postgres.Group, error) {
				return nil, errors.New("list error")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.ListGroupsRequest{}
		_, err := service.ListGroups(ctx, req)
		if err == nil || err.Error() != "list error" {
			t.Errorf("Expected 'list error', got %v", err)
		}
	})
}
