package calendar

import (
	"context"
	"sync"
)

// Store defines the persistence contract for calendar events, isolated by tenantID.
type Store interface {
	Create(ctx context.Context, event Event) error
	Get(ctx context.Context, tenantID, eventID string) (Event, error)
	Update(ctx context.Context, event Event) error
	Delete(ctx context.Context, tenantID, eventID string) error
	ListByCalendar(ctx context.Context, tenantID, calendarID string) ([]Event, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store isolated by TenantID.
type MemoryStore struct {
	mu     sync.RWMutex
	events map[string]map[string]Event // tenantID -> eventID -> Event
}

// NewMemoryStore creates an empty, thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		events: make(map[string]map[string]Event),
	}
}

// Create stores a new event in the tenant's namespace.
func (s *MemoryStore) Create(_ context.Context, event Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantEvents, ok := s.events[event.TenantID]
	if !ok {
		tenantEvents = make(map[string]Event)
		s.events[event.TenantID] = tenantEvents
	}
	if _, exists := tenantEvents[event.ID]; exists {
		return ErrAlreadyExists
	}
	tenantEvents[event.ID] = event.Clone()
	return nil
}

// Get retrieves an event by ID within the tenant's namespace.
func (s *MemoryStore) Get(_ context.Context, tenantID, eventID string) (Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantEvents, ok := s.events[tenantID]
	if !ok {
		return Event{}, ErrNotFound
	}
	ev, ok := tenantEvents[eventID]
	if !ok {
		return Event{}, ErrNotFound
	}
	return ev.Clone(), nil
}

// Update replaces an existing event within the tenant's namespace.
func (s *MemoryStore) Update(_ context.Context, event Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantEvents, ok := s.events[event.TenantID]
	if !ok {
		return ErrNotFound
	}
	if _, exists := tenantEvents[event.ID]; !exists {
		return ErrNotFound
	}
	tenantEvents[event.ID] = event.Clone()
	return nil
}

// Delete removes an event by ID within the tenant's namespace.
func (s *MemoryStore) Delete(_ context.Context, tenantID, eventID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantEvents, ok := s.events[tenantID]
	if !ok {
		return ErrNotFound
	}
	if _, exists := tenantEvents[eventID]; !exists {
		return ErrNotFound
	}
	delete(tenantEvents, eventID)
	return nil
}

// ListByCalendar returns all events belonging to a calendar within the tenant's namespace.
func (s *MemoryStore) ListByCalendar(_ context.Context, tenantID, calendarID string) ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantEvents, ok := s.events[tenantID]
	if !ok {
		return nil, nil
	}
	result := make([]Event, 0, len(tenantEvents))
	for _, ev := range tenantEvents {
		if ev.CalendarID == calendarID {
			result = append(result, ev.Clone())
		}
	}
	return result, nil
}
