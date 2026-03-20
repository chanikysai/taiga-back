package groups

import (
	"context"
	"fmt"

	permify_pb "taiga-back/pkg/api/v1"
	"taiga-back/pkg/storage/postgres"
)

// Service provides group management operations.
type Service struct {
	storage postgres.GroupStorage
}

// NewService creates a new group service.
func NewService(storage postgres.GroupStorage) *Service {
	return &Service{
		storage: storage,
	}
}

// CreateGroup creates a new group.
func (s *Service) CreateGroup(ctx context.Context, req *permify_pb.CreateGroupRequest) (*permify_pb.CreateGroupResponse, error) {
	if req.GetGroup() == nil {
		return nil, fmt.Errorf("group cannot be nil")
	}

	group := postgres.Group{
		ID:      req.GetGroup().GetId(),
		Name:    req.GetGroup().GetName(),
		Members: req.GetGroup().GetMembers(),
	}

	createdGroup, err := s.storage.CreateGroup(ctx, group)
	if err != nil {
		return nil, err
	}

	return &permify_pb.CreateGroupResponse{
		Group: &permify_pb.Group{
			Id:      createdGroup.ID,
			Name:    createdGroup.Name,
			Members: createdGroup.Members,
		},
	}, nil
}

// GetGroup retrieves a group by its ID.
func (s *Service) GetGroup(ctx context.Context, req *permify_pb.GetGroupRequest) (*permify_pb.GetGroupResponse, error) {
	if req.GetGroupId() == "" {
		return nil, fmt.Errorf("group ID cannot be empty")
	}

	group, err := s.storage.GetGroup(ctx, req.GetGroupId())
	if err != nil {
		return nil, err
	}

	return &permify_pb.GetGroupResponse{
		Group: &permify_pb.Group{
			Id:      group.ID,
			Name:    group.Name,
			Members: group.Members,
		},
	}, nil
}

// UpdateGroup updates an existing group.
func (s *Service) UpdateGroup(ctx context.Context, req *permify_pb.UpdateGroupRequest) (*permify_pb.UpdateGroupResponse, error) {
	if req.GetGroupId() == "" {
		return nil, fmt.Errorf("group ID cannot be empty")
	}

	existingGroup, err := s.storage.GetGroup(ctx, req.GetGroupId())
	if err != nil {
		return nil, err
	}

	// Apply updates
	if req.Name != nil {
		existingGroup.Name = *req.Name
	}
	if req.Members != nil {
		existingGroup.Members = req.Members
	}

	updatedGroup, err := s.storage.UpdateGroup(ctx, existingGroup)
	if err != nil {
		return nil, err
	}

	return &permify_pb.UpdateGroupResponse{
		Group: &permify_pb.Group{
			Id:      updatedGroup.ID,
			Name:    updatedGroup.Name,
			Members: updatedGroup.Members,
		},
	}, nil
}

// DeleteGroup deletes a group by its ID.
func (s *Service) DeleteGroup(ctx context.Context, req *permify_pb.DeleteGroupRequest) (*permify_pb.DeleteGroupResponse, error) {
	if req.GetGroupId() == "" {
		return nil, fmt.Errorf("group ID cannot be empty")
	}

	err := s.storage.DeleteGroup(ctx, req.GetGroupId())
	if err != nil {
		return nil, err
	}

	return &permify_pb.DeleteGroupResponse{}, nil
}

// ListGroups lists all groups.
func (s *Service) ListGroups(ctx context.Context, req *permify_pb.ListGroupsRequest) (*permify_pb.ListGroupsResponse, error) {
	groups, err := s.storage.ListGroups(ctx)
	if err != nil {
		return nil, err
	}

	pbGroups := make([]*permify_pb.Group, len(groups))
	for i, group := range groups {
		pbGroups[i] = &permify_pb.Group{
			Id:      group.ID,
			Name:    group.Name,
			Members: group.Members,
		}
	}

	return &permify_pb.ListGroupsResponse{
		Groups: pbGroups,
	}, nil
}
