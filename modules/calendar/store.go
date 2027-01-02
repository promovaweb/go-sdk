package calendar

import (
	"context"
	"sort"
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

// CalendarStore is an optional Store extension for managing multiple calendars per tenant.
type CalendarStore interface {
	CreateCalendar(ctx context.Context, cal Calendar) error
	GetCalendar(ctx context.Context, tenantID, calendarID string) (Calendar, error)
	ListCalendars(ctx context.Context, tenantID string) ([]Calendar, error)
	UpdateCalendar(ctx context.Context, cal Calendar) error
	DeleteCalendar(ctx context.Context, tenantID, calendarID string) error
}

// BlockStore is an optional Store extension for managing availability blocks per calendar.
type BlockStore interface {
	AddBlock(ctx context.Context, block AvailabilityBlock) error
	ListBlocks(ctx context.Context, tenantID, calendarID string) ([]AvailabilityBlock, error)
	DeleteBlock(ctx context.Context, tenantID, blockID string) error
}

// MemoryStore is a thread-safe in-memory implementation of Store, CalendarStore,
// and BlockStore isolated by TenantID.
type MemoryStore struct {
	mu        sync.RWMutex
	events    map[string]map[string]Event             // tenantID -> eventID -> Event
	calendars map[string]map[string]Calendar          // tenantID -> calendarID -> Calendar
	blocks    map[string]map[string]AvailabilityBlock // tenantID -> blockID -> AvailabilityBlock
}

// NewMemoryStore creates an empty, thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		events:    make(map[string]map[string]Event),
		calendars: make(map[string]map[string]Calendar),
		blocks:    make(map[string]map[string]AvailabilityBlock),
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

// CreateCalendar stores a new calendar in the tenant's namespace.
func (s *MemoryStore) CreateCalendar(_ context.Context, cal Calendar) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantCals, ok := s.calendars[cal.TenantID]
	if !ok {
		tenantCals = make(map[string]Calendar)
		s.calendars[cal.TenantID] = tenantCals
	}
	if _, exists := tenantCals[cal.ID]; exists {
		return ErrAlreadyExists
	}
	tenantCals[cal.ID] = cal.Clone()
	return nil
}

// GetCalendar retrieves a calendar by ID within the tenant's namespace.
func (s *MemoryStore) GetCalendar(_ context.Context, tenantID, calendarID string) (Calendar, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantCals, ok := s.calendars[tenantID]
	if !ok {
		return Calendar{}, ErrCalendarNotFound
	}
	cal, ok := tenantCals[calendarID]
	if !ok {
		return Calendar{}, ErrCalendarNotFound
	}
	return cal.Clone(), nil
}

// ListCalendars returns all calendars belonging to the tenant, ordered by ID.
func (s *MemoryStore) ListCalendars(_ context.Context, tenantID string) ([]Calendar, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantCals, ok := s.calendars[tenantID]
	if !ok {
		return nil, nil
	}
	result := make([]Calendar, 0, len(tenantCals))
	for _, cal := range tenantCals {
		result = append(result, cal.Clone())
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, nil
}

// UpdateCalendar replaces an existing calendar within the tenant's namespace.
func (s *MemoryStore) UpdateCalendar(_ context.Context, cal Calendar) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantCals, ok := s.calendars[cal.TenantID]
	if !ok {
		return ErrCalendarNotFound
	}
	if _, exists := tenantCals[cal.ID]; !exists {
		return ErrCalendarNotFound
	}
	tenantCals[cal.ID] = cal.Clone()
	return nil
}

// DeleteCalendar removes a calendar by ID within the tenant's namespace.
func (s *MemoryStore) DeleteCalendar(_ context.Context, tenantID, calendarID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantCals, ok := s.calendars[tenantID]
	if !ok {
		return ErrCalendarNotFound
	}
	if _, exists := tenantCals[calendarID]; !exists {
		return ErrCalendarNotFound
	}
	delete(tenantCals, calendarID)
	return nil
}

// AddBlock stores a new availability block in the tenant's namespace.
func (s *MemoryStore) AddBlock(_ context.Context, block AvailabilityBlock) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantBlocks, ok := s.blocks[block.TenantID]
	if !ok {
		tenantBlocks = make(map[string]AvailabilityBlock)
		s.blocks[block.TenantID] = tenantBlocks
	}
	if _, exists := tenantBlocks[block.ID]; exists {
		return ErrAlreadyExists
	}
	tenantBlocks[block.ID] = block
	return nil
}

// ListBlocks returns all availability blocks belonging to a calendar within the tenant's namespace.
func (s *MemoryStore) ListBlocks(_ context.Context, tenantID, calendarID string) ([]AvailabilityBlock, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantBlocks, ok := s.blocks[tenantID]
	if !ok {
		return nil, nil
	}
	result := make([]AvailabilityBlock, 0, len(tenantBlocks))
	for _, b := range tenantBlocks {
		if b.CalendarID == calendarID {
			result = append(result, b)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].Start.Equal(result[j].Start) {
			return result[i].Start.Before(result[j].Start)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}

// DeleteBlock removes an availability block by ID within the tenant's namespace.
func (s *MemoryStore) DeleteBlock(_ context.Context, tenantID, blockID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantBlocks, ok := s.blocks[tenantID]
	if !ok {
		return ErrNotFound
	}
	if _, exists := tenantBlocks[blockID]; !exists {
		return ErrNotFound
	}
	delete(tenantBlocks, blockID)
	return nil
}
