package postgres

import (
	"context"
	"fmt"
	"sync"

	permify_pb "taiga-back/pkg/api/v1"
)

// Role represents a role with hierarchical capabilities.
type Role struct {
	ID            string
	Name          string
	ParentRoleIDs []string // IDs of roles that are direct parents of this role.
}

// RoleStorage defines the interface for role data operations.
type RoleStorage interface {
	CreateRole(ctx context.Context, role Role) (Role, error)
	GetRole(ctx context.Context, id string) (Role, error)
	UpdateRole(ctx context.Context, role Role) (Role, error)
	DeleteRole(ctx context.Context, id string) error
	ListRoles(ctx context.Context) ([]Role, error)
}

// inMemoryRoleStorage is a simple in-memory implementation of RoleStorage for demonstration.
type inMemoryRoleStorage struct {
	mu    sync.RWMutex
	roles map[string]Role
	nextID int
}

// NewInMemoryRoleStorage creates a new in-memory role storage.
func NewInMemoryRoleStorage() RoleStorage {
	return &inMemoryRoleStorage{
		roles:  make(map[string]Role),
		nextID: 1,
	}
}

func (s *inMemoryRoleStorage) CreateRole(ctx context.Context, role Role) (Role, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Assign a new ID if not provided
	if role.ID == "" {
		role.ID = fmt.Sprintf("role-%d", s.nextID)
		s.nextID++
	} else if _, exists := s.roles[role.ID]; exists {
		return Role{}, fmt.Errorf("role with ID %s already exists", role.ID)
	}

	s.roles[role.ID] = role
	return role, nil
}

func (s *inMemoryRoleStorage) GetRole(ctx context.Context, id string) (Role, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	role, exists := s.roles[id]
	if !exists {
		return Role{}, fmt.Errorf("role with ID %s not found", id)
	}
	return role, nil
}

func (s *inMemoryRoleStorage) UpdateRole(ctx context.Context, role Role) (Role, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.roles[role.ID]; !exists {
		return Role{}, fmt.Errorf("role with ID %s not found", role.ID)
	}

	s.roles[role.ID] = role
	return role, nil
}

func (s *inMemoryRoleStorage) DeleteRole(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.roles[id]; !exists {
		return fmt.Errorf("role with ID %s not found", id)
	}

	delete(s.roles, id)
	return nil
}

func (s *inMemoryRoleStorage) ListRoles(ctx context.Context) ([]Role, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	roles := make([]Role, 0, len(s.roles))
	for _, role := range s.roles {
		roles = append(roles, role)
	}
	return roles, nil
}
