package roles

import (
	"context"
	"errors"
	"reflect"
	"testing"

	permify_pb "taiga-back/pkg/api/v1"
	"taiga-back/pkg/storage/postgres"
)

// MockRoleStorage is a mock implementation of postgres.RoleStorage for testing.
type MockRoleStorage struct {
	CreateRoleFunc func(ctx context.Context, role postgres.Role) (postgres.Role, error)
	GetRoleFunc    func(ctx context.Context, id string) (postgres.Role, error)
	UpdateRoleFunc func(ctx context.Context, role postgres.Role) (postgres.Role, error)
	DeleteRoleFunc func(ctx context.Context, id string) error
	ListRolesFunc  func(ctx context.Context) ([]postgres.Role, error)
}

func (m *MockRoleStorage) CreateRole(ctx context.Context, role postgres.Role) (postgres.Role, error) {
	if m.CreateRoleFunc != nil {
		return m.CreateRoleFunc(ctx, role)
	}
	return postgres.Role{}, errors.New("CreateRole not implemented")
}
func (m *MockRoleStorage) GetRole(ctx context.Context, id string) (postgres.Role, error) {
	if m.GetRoleFunc != nil {
		return m.GetRoleFunc(ctx, id)
	}
	return postgres.Role{}, errors.New("GetRole not implemented")
}
func (m *MockRoleStorage) UpdateRole(ctx context.Context, role postgres.Role) (postgres.Role, error) {
	if m.UpdateRoleFunc != nil {
		return m.UpdateRoleFunc(ctx, role)
	}
	return postgres.Role{}, errors.New("UpdateRole not implemented")
}
func (m *MockRoleStorage) DeleteRole(ctx context.Context, id string) error {
	if m.DeleteRoleFunc != nil {
		return m.DeleteRoleFunc(ctx, id)
	}
	return errors.New("DeleteRole not implemented")
}
func (m *MockRoleStorage) ListRoles(ctx context.Context) ([]postgres.Role, error) {
	if m.ListRolesFunc != nil {
		return m.ListRolesFunc(ctx)
	}
	return nil, errors.New("ListRoles not implemented")
}

func TestService_CreateRole(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			CreateRoleFunc: func(_ context.Context, role postgres.Role) (postgres.Role, error) {
				role.ID = "new-role-id"
				return role, nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.CreateRoleRequest{
			Role: &permify_pb.Role{
				Name: "TestRole",
				ParentRoleIds: []string{"parent1"},
			},
		}
		resp, err := service.CreateRole(ctx, req)

		if err != nil {
			t.Fatalf("CreateRole failed: %v", err)
		}
		if resp.Role.Id != "new-role-id" {
			t.Errorf("Expected role ID 'new-role-id', got '%s'", resp.Role.Id)
		}
		if resp.Role.Name != "TestRole" {
			t.Errorf("Expected role name 'TestRole', got '%s'", resp.Role.Name)
		}
		if !reflect.DeepEqual(resp.Role.ParentRoleIds, []string{"parent1"}) {
			t.Errorf("Expected parent role IDs [parent1], got %v", resp.Role.ParentRoleIds)
		}
	})

	t.Run("Edge Case - Nil Role in Request", func(t *testing.T) {
		service := NewService(&MockRoleStorage{})
		req := &permify_pb.CreateRoleRequest{Role: nil}
		_, err := service.CreateRole(ctx, req)
		if err == nil || err.Error() != "role cannot be nil" {
			t.Errorf("Expected 'role cannot be nil' error, got %v", err)
		}
	})

	t.Run("Error Handling - Storage Failure", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			CreateRoleFunc: func(_ context.Context, _ postgres.Role) (postgres.Role, error) {
				return postgres.Role{}, errors.New("storage error")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.CreateRoleRequest{
			Role: &permify_pb.Role{Name: "FailRole"},
		}
		_, err := service.CreateRole(ctx, req)
		if err == nil || err.Error() != "storage error" {
			t.Errorf("Expected 'storage error', got %v", err)
		}
	})
}

func TestService_GetRole(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		expectedRole := postgres.Role{ID: "role1", Name: "Admin", ParentRoleIDs: []string{"super"}}
		mockStorage := &MockRoleStorage{
			GetRoleFunc: func(_ context.Context, id string) (postgres.Role, error) {
				if id == "role1" {
					return expectedRole, nil
				}
				return postgres.Role{}, errors.New("not found")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.GetRoleRequest{RoleId: "role1"}
		resp, err := service.GetRole(ctx, req)

		if err != nil {
			t.Fatalf("GetRole failed: %v", err)
		}
		if resp.Role.Id != "role1" {
			t.Errorf("Expected role ID 'role1', got '%s'", resp.Role.Id)
		}
		if resp.Role.Name != "Admin" {
			t.Errorf("Expected role name 'Admin', got '%s'", resp.Role.Name)
		}
		if !reflect.DeepEqual(resp.Role.ParentRoleIds, []string{"super"}) {
			t.Errorf("Expected parent role IDs [super], got %v", resp.Role.ParentRoleIds)
		}
	})

	t.Run("Edge Case - Empty Role ID", func(t *testing.T) {
		service := NewService(&MockRoleStorage{})
		req := &permify_pb.GetRoleRequest{RoleId: ""}
		_, err := service.GetRole(ctx, req)
		if err == nil || err.Error() != "role ID cannot be empty" {
			t.Errorf("Expected 'role ID cannot be empty' error, got %v", err)
		}
	})

	t.Run("Error Handling - Not Found", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			GetRoleFunc: func(_ context.Context, _ string) (postgres.Role, error) {
				return postgres.Role{}, errors.New("not found")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.GetRoleRequest{RoleId: "nonexistent"}
		_, err := service.GetRole(ctx, req)
		if err == nil || err.Error() != "not found" {
			t.Errorf("Expected 'not found' error, got %v", err)
		}
	})
}

func TestService_UpdateRole(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		name := "UpdatedRole"
		parentIDs := []string{"newparent"}
		mockStorage := &MockRoleStorage{
			GetRoleFunc: func(_ context.Context, id string) (postgres.Role, error) {
				return postgres.Role{ID: id, Name: "OldName", ParentRoleIDs: []string{"oldparent"}}, nil
			},
			UpdateRoleFunc: func(_ context.Context, role postgres.Role) (postgres.Role, error) {
				return role, nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.UpdateRoleRequest{
			RoleId:        "role1",
			Name:          &name,
			ParentRoleIds: parentIDs,
		}
		resp, err := service.UpdateRole(ctx, req)

		if err != nil {
			t.Fatalf("UpdateRole failed: %v", err)
		}
		if resp.Role.Id != "role1" {
			t.Errorf("Expected role ID 'role1', got '%s'", resp.Role.Id)
		}
		if resp.Role.Name != name {
			t.Errorf("Expected role name '%s', got '%s'", name, resp.Role.Name)
		}
		if !reflect.DeepEqual(resp.Role.ParentRoleIds, parentIDs) {
			t.Errorf("Expected parent role IDs %v, got %v", parentIDs, resp.Role.ParentRoleIds)
		}
	})

	t.Run("Edge Case - Empty Role ID", func(t *testing.T) {
		service := NewService(&MockRoleStorage{})
		req := &permify_pb.UpdateRoleRequest{RoleId: ""}
		_, err := service.UpdateRole(ctx, req)
		if err == nil || err.Error() != "role ID cannot be empty" {
			t.Errorf("Expected 'role ID cannot be empty' error, got %v", err)
		}
	})

	t.Run("Error Handling - Role Not Found", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			GetRoleFunc: func(_ context.Context, _ string) (postgres.Role, error) {
				return postgres.Role{}, errors.New("not found")
			},
		}
		service := NewService(mockStorage)

		name := "Ignored"
		req := &permify_pb.UpdateRoleRequest{
			RoleId: "nonexistent",
			Name:   &name,
		}
		_, err := service.UpdateRole(ctx, req)
		if err == nil || err.Error() != "not found" {
			t.Errorf("Expected 'not found' error, got %v", err)
		}
	})

	t.Run("Error Handling - Storage Update Failure", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			GetRoleFunc: func(_ context.Context, id string) (postgres.Role, error) {
				return postgres.Role{ID: id, Name: "OldName"}, nil
			},
			UpdateRoleFunc: func(_ context.Context, _ postgres.Role) (postgres.Role, error) {
				return postgres.Role{}, errors.New("update failed")
			},
		}
		service := NewService(mockStorage)

		name := "FailingUpdate"
		req := &permify_pb.UpdateRoleRequest{
			RoleId: "role1",
			Name:   &name,
		}
		_, err := service.UpdateRole(ctx, req)
		if err == nil || err.Error() != "update failed" {
			t.Errorf("Expected 'update failed' error, got %v", err)
		}
	})
}

func TestService_DeleteRole(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			DeleteRoleFunc: func(_ context.Context, _ string) error {
				return nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.DeleteRoleRequest{RoleId: "role1"}
		_, err := service.DeleteRole(ctx, req)

		if err != nil {
			t.Fatalf("DeleteRole failed: %v", err)
		}
	})

	t.Run("Edge Case - Empty Role ID", func(t *testing.T) {
		service := NewService(&MockRoleStorage{})
		req := &permify_pb.DeleteRoleRequest{RoleId: ""}
		_, err := service.DeleteRole(ctx, req)
		if err == nil || err.Error() != "role ID cannot be empty" {
			t.Errorf("Expected 'role ID cannot be empty' error, got %v", err)
		}
	})

	t.Run("Error Handling - Storage Failure", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			DeleteRoleFunc: func(_ context.Context, _ string) error {
				return errors.New("delete failed")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.DeleteRoleRequest{RoleId: "role1"}
		_, err := service.DeleteRole(ctx, req)
		if err == nil || err.Error() != "delete failed" {
			t.Errorf("Expected 'delete failed' error, got %v", err)
		}
	})
}

func TestService_ListRoles(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - With Roles", func(t *testing.T) {
		expectedRoles := []postgres.Role{
			{ID: "r1", Name: "Role A"},
			{ID: "r2", Name: "Role B", ParentRoleIDs: []string{"r1"}},
		}
		mockStorage := &MockRoleStorage{
			ListRolesFunc: func(_ context.Context) ([]postgres.Role, error) {
				return expectedRoles, nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.ListRolesRequest{}
		resp, err := service.ListRoles(ctx, req)

		if err != nil {
			t.Fatalf("ListRoles failed: %v", err)
		}
		if len(resp.Roles) != 2 {
			t.Errorf("Expected 2 roles, got %d", len(resp.Roles))
		}
		if resp.Roles[0].Id != "r1" || resp.Roles[1].Id != "r2" {
			t.Errorf("Roles mismatch")
		}
		if !reflect.DeepEqual(resp.Roles[1].ParentRoleIds, []string{"r1"}) {
			t.Errorf("Expected parent role IDs [r1], got %v", resp.Roles[1].ParentRoleIds)
		}
	})

	t.Run("Happy Path - No Roles", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			ListRolesFunc: func(_ context.Context) ([]postgres.Role, error) {
				return []postgres.Role{}, nil
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.ListRolesRequest{}
		resp, err := service.ListRoles(ctx, req)

		if err != nil {
			t.Fatalf("ListRoles failed: %v", err)
		}
		if len(resp.Roles) != 0 {
			t.Errorf("Expected 0 roles, got %d", len(resp.Roles))
		}
	})

	t.Run("Error Handling - Storage Failure", func(t *testing.T) {
		mockStorage := &MockRoleStorage{
			ListRolesFunc: func(_ context.Context) ([]postgres.Role, error) {
				return nil, errors.New("list error")
			},
		}
		service := NewService(mockStorage)

		req := &permify_pb.ListRolesRequest{}
		_, err := service.ListRoles(ctx, req)
		if err == nil || err.Error() != "list error" {
			t.Errorf("Expected 'list error', got %v", err)
		}
	})
}
