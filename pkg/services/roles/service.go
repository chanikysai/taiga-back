package roles

import (
	"context"
	"fmt"

	permify_pb "taiga-back/pkg/api/v1"
	"taiga-back/pkg/storage/postgres"
)

// Service provides role management operations.
type Service struct {
	storage postgres.RoleStorage
}

// NewService creates a new role service.
func NewService(storage postgres.RoleStorage) *Service {
	return &Service{
		storage: storage,
	}
}

// CreateRole creates a new role.
func (s *Service) CreateRole(ctx context.Context, req *permify_pb.CreateRoleRequest) (*permify_pb.CreateRoleResponse, error) {
	if req.GetRole() == nil {
		return nil, fmt.Errorf("role cannot be nil")
	}

	role := postgres.Role{
		ID:            req.GetRole().GetId(),
		Name:          req.GetRole().GetName(),
		ParentRoleIDs: req.GetRole().GetParentRoleIds(),
	}

	createdRole, err := s.storage.CreateRole(ctx, role)
	if err != nil {
		return nil, err
	}

	return &permify_pb.CreateRoleResponse{
		Role: &permify_pb.Role{
			Id:            createdRole.ID,
			Name:          createdRole.Name,
			ParentRoleIds: createdRole.ParentRoleIDs,
		},
	}, nil
}

// GetRole retrieves a role by its ID.
func (s *Service) GetRole(ctx context.Context, req *permify_pb.GetRoleRequest) (*permify_pb.GetRoleResponse, error) {
	if req.GetRoleId() == "" {
		return nil, fmt.Errorf("role ID cannot be empty")
	}

	role, err := s.storage.GetRole(ctx, req.GetRoleId())
	if err != nil {
		return nil, err
	}

	return &permify_pb.GetRoleResponse{
		Role: &permify_pb.Role{
			Id:            role.ID,
			Name:          role.Name,
			ParentRoleIds: role.ParentRoleIDs,
		},
	}, nil
}

// UpdateRole updates an existing role.
func (s *Service) UpdateRole(ctx context.Context, req *permify_pb.UpdateRoleRequest) (*permify_pb.UpdateRoleResponse, error) {
	if req.GetRoleId() == "" {
		return nil, fmt.Errorf("role ID cannot be empty")
	}

	existingRole, err := s.storage.GetRole(ctx, req.GetRoleId())
	if err != nil {
		return nil, err
	}

	// Apply updates
	if req.Name != nil {
		existingRole.Name = *req.Name
	}
	if req.ParentRoleIds != nil {
		existingRole.ParentRoleIDs = req.ParentRoleIds
	}

	updatedRole, err := s.storage.UpdateRole(ctx, existingRole)
	if err != nil {
		return nil, err
	}

	return &permify_pb.UpdateRoleResponse{
		Role: &permify_pb.Role{
			Id:            updatedRole.ID,
			Name:          updatedRole.Name,
			ParentRoleIds: updatedRole.ParentRoleIDs,
		},
	}, nil
}

// DeleteRole deletes a role by its ID.
func (s *Service) DeleteRole(ctx context.Context, req *permify_pb.DeleteRoleRequest) (*permify_pb.DeleteRoleResponse, error) {
	if req.GetRoleId() == "" {
		return nil, fmt.Errorf("role ID cannot be empty")
	}

	err := s.storage.DeleteRole(ctx, req.GetRoleId())
	if err != nil {
		return nil, err
	}

	return &permify_pb.DeleteRoleResponse{}, nil
}

// ListRoles lists all roles.
func (s *Service) ListRoles(ctx context.Context, req *permify_pb.ListRolesRequest) (*permify_pb.ListRolesResponse, error) {
	roles, err := s.storage.ListRoles(ctx)
	if err != nil {
		return nil, err
	}

	pbRoles := make([]*permify_pb.Role, len(roles))
	for i, role := range roles {
		pbRoles[i] = &permify_pb.Role{
			Id:            role.ID,
			Name:          role.Name,
			ParentRoleIds: role.ParentRoleIDs,
		}
	}

	return &permify_pb.ListRolesResponse{
		Roles: pbRoles,
	}, nil
}
