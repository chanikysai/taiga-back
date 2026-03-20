package postgres

import (
	"context"
	"fmt"
	"sync"

	permify_pb "taiga-back/pkg/api/v1"
)

// Group represents a user group with its members.
type Group struct {
	ID      string
	Name    string
	Members []permify_pb.Subject // Subjects that are members of this group.
}

// GroupStorage defines the interface for group data operations.
type GroupStorage interface {
	CreateGroup(ctx context.Context, group Group) (Group, error)
	GetGroup(ctx context.Context, id string) (Group, error)
	UpdateGroup(ctx context.Context, group Group) (Group, error)
	DeleteGroup(ctx context.Context, id string) error
	ListGroups(ctx context.Context) ([]Group, error)
}

// inMemoryGroupStorage is a simple in-memory implementation of GroupStorage for demonstration.
type inMemoryGroupStorage struct {
	mu    sync.RWMutex
	groups map[string]Group
	nextID int
}

// NewInMemoryGroupStorage creates a new in-memory group storage.
func NewInMemoryGroupStorage() GroupStorage {
	return &inMemoryGroupStorage{
		groups: make(map[string]Group),
		nextID: 1,
	}
}

func (s *inMemoryGroupStorage) CreateGroup(ctx context.Context, group Group) (Group, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Assign a new ID if not provided
	if group.ID == "" {
		group.ID = fmt.Sprintf("group-%d", s.nextID)
		s.nextID++
	} else if _, exists := s.groups[group.ID]; exists {
		return Group{}, fmt.Errorf("group with ID %s already exists", group.ID)
	}

	s.groups[group.ID] = group
	return group, nil
}

func (s *inMemoryGroupStorage) GetGroup(ctx context.Context, id string) (Group, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	group, exists := s.groups[id]
	if !exists {
		return Group{}, fmt.Errorf("group with ID %s not found", id)
	}
	return group, nil
}

func (s *inMemoryGroupStorage) UpdateGroup(ctx context.Context, group Group) (Group, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.groups[group.ID]; !exists {
		return Group{}, fmt.Errorf("group with ID %s not found", group.ID)
	}

	s.groups[group.ID] = group
	return group, nil
}

func (s *inMemoryGroupStorage) DeleteGroup(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.groups[id]; !exists {
		return fmt.Errorf("group with ID %s not found", id)
	}

	delete(s.groups, id)
	return nil
}

func (s *inMemoryGroupStorage) ListGroups(ctx context.Context) ([]Group, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	groups := make([]Group, 0, len(s.groups))
	for _, group := range s.groups {
		groups = append(groups, group)
	}
	return groups, nil
}
