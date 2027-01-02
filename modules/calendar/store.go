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

// EventTypeStore is an optional Store extension for managing bookable EventTypes.
type EventTypeStore interface {
	CreateEventType(ctx context.Context, et EventType) error
	GetEventType(ctx context.Context, tenantID, eventTypeID string) (EventType, error)
	GetEventTypeBySlug(ctx context.Context, tenantID, slug string) (EventType, error)
	ListEventTypes(ctx context.Context, tenantID, calendarID string) ([]EventType, error)
	UpdateEventType(ctx context.Context, et EventType) error
	DeleteEventType(ctx context.Context, tenantID, eventTypeID string) error
}

// HoldStore is an optional Store extension for managing temporary slot holds.
type HoldStore interface {
	CreateHold(ctx context.Context, hold SlotHold) error
	GetHold(ctx context.Context, tenantID, holdID string) (SlotHold, error)
	UpdateHold(ctx context.Context, hold SlotHold) error
	DeleteHold(ctx context.Context, tenantID, holdID string) error
	ListHoldsByCalendar(ctx context.Context, tenantID, calendarID string) ([]SlotHold, error)
}

// DateOverrideStore is an optional Store extension for managing per-date working-hours overrides.
type DateOverrideStore interface {
	SetDateOverride(ctx context.Context, override DateOverride) error
	ListDateOverrides(ctx context.Context, tenantID, calendarID string) ([]DateOverride, error)
	DeleteDateOverride(ctx context.Context, tenantID, calendarID, date string) error
}

// ReminderStore is an optional Store extension for managing scheduled event reminders.
type ReminderStore interface {
	CreateReminder(ctx context.Context, reminder ScheduledReminder) error
	UpdateReminder(ctx context.Context, reminder ScheduledReminder) error
	ListReminders(ctx context.Context, tenantID string) ([]ScheduledReminder, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store, CalendarStore,
// BlockStore, EventTypeStore, HoldStore, DateOverrideStore, and ReminderStore
// isolated by TenantID.
type MemoryStore struct {
	mu            sync.RWMutex
	events        map[string]map[string]Event             // tenantID -> eventID -> Event
	calendars     map[string]map[string]Calendar          // tenantID -> calendarID -> Calendar
	blocks        map[string]map[string]AvailabilityBlock // tenantID -> blockID -> AvailabilityBlock
	eventTypes    map[string]map[string]EventType         // tenantID -> eventTypeID -> EventType
	holds         map[string]map[string]SlotHold          // tenantID -> holdID -> SlotHold
	dateOverrides map[string]map[string]DateOverride      // tenantID -> "calendarID|date" -> DateOverride
	reminders     map[string]map[string]ScheduledReminder // tenantID -> reminderID -> ScheduledReminder
}

// NewMemoryStore creates an empty, thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		events:        make(map[string]map[string]Event),
		calendars:     make(map[string]map[string]Calendar),
		blocks:        make(map[string]map[string]AvailabilityBlock),
		eventTypes:    make(map[string]map[string]EventType),
		holds:         make(map[string]map[string]SlotHold),
		dateOverrides: make(map[string]map[string]DateOverride),
		reminders:     make(map[string]map[string]ScheduledReminder),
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

// CreateEventType stores a new EventType in the tenant's namespace.
func (s *MemoryStore) CreateEventType(_ context.Context, et EventType) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantETs, ok := s.eventTypes[et.TenantID]
	if !ok {
		tenantETs = make(map[string]EventType)
		s.eventTypes[et.TenantID] = tenantETs
	}
	if _, exists := tenantETs[et.ID]; exists {
		return ErrAlreadyExists
	}
	for _, existing := range tenantETs {
		if existing.Slug == et.Slug {
			return ErrAlreadyExists
		}
	}
	tenantETs[et.ID] = et.Clone()
	return nil
}

// GetEventType retrieves an EventType by ID within the tenant's namespace.
func (s *MemoryStore) GetEventType(_ context.Context, tenantID, eventTypeID string) (EventType, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantETs, ok := s.eventTypes[tenantID]
	if !ok {
		return EventType{}, ErrEventTypeNotFound
	}
	et, ok := tenantETs[eventTypeID]
	if !ok {
		return EventType{}, ErrEventTypeNotFound
	}
	return et.Clone(), nil
}

// GetEventTypeBySlug retrieves an EventType by slug within the tenant's namespace.
func (s *MemoryStore) GetEventTypeBySlug(_ context.Context, tenantID, slug string) (EventType, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantETs, ok := s.eventTypes[tenantID]
	if !ok {
		return EventType{}, ErrEventTypeNotFound
	}
	for _, et := range tenantETs {
		if et.Slug == slug {
			return et.Clone(), nil
		}
	}
	return EventType{}, ErrEventTypeNotFound
}

// ListEventTypes returns EventTypes in the tenant's namespace, optionally filtered by calendarID.
func (s *MemoryStore) ListEventTypes(_ context.Context, tenantID, calendarID string) ([]EventType, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantETs, ok := s.eventTypes[tenantID]
	if !ok {
		return nil, nil
	}
	result := make([]EventType, 0, len(tenantETs))
	for _, et := range tenantETs {
		if calendarID == "" || et.CalendarID == calendarID {
			result = append(result, et.Clone())
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, nil
}

// UpdateEventType replaces an existing EventType within the tenant's namespace.
func (s *MemoryStore) UpdateEventType(_ context.Context, et EventType) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantETs, ok := s.eventTypes[et.TenantID]
	if !ok {
		return ErrEventTypeNotFound
	}
	if _, exists := tenantETs[et.ID]; !exists {
		return ErrEventTypeNotFound
	}
	for id, existing := range tenantETs {
		if id != et.ID && existing.Slug == et.Slug {
			return ErrAlreadyExists
		}
	}
	tenantETs[et.ID] = et.Clone()
	return nil
}

// DeleteEventType removes an EventType by ID within the tenant's namespace.
func (s *MemoryStore) DeleteEventType(_ context.Context, tenantID, eventTypeID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantETs, ok := s.eventTypes[tenantID]
	if !ok {
		return ErrEventTypeNotFound
	}
	if _, exists := tenantETs[eventTypeID]; !exists {
		return ErrEventTypeNotFound
	}
	delete(tenantETs, eventTypeID)
	return nil
}

// CreateHold stores a new SlotHold in the tenant's namespace.
func (s *MemoryStore) CreateHold(_ context.Context, hold SlotHold) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantHolds, ok := s.holds[hold.TenantID]
	if !ok {
		tenantHolds = make(map[string]SlotHold)
		s.holds[hold.TenantID] = tenantHolds
	}
	if _, exists := tenantHolds[hold.ID]; exists {
		return ErrAlreadyExists
	}
	tenantHolds[hold.ID] = hold
	return nil
}

// GetHold retrieves a SlotHold by ID within the tenant's namespace.
func (s *MemoryStore) GetHold(_ context.Context, tenantID, holdID string) (SlotHold, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantHolds, ok := s.holds[tenantID]
	if !ok {
		return SlotHold{}, ErrHoldNotFound
	}
	hold, ok := tenantHolds[holdID]
	if !ok {
		return SlotHold{}, ErrHoldNotFound
	}
	return hold, nil
}

// UpdateHold replaces an existing SlotHold within the tenant's namespace.
func (s *MemoryStore) UpdateHold(_ context.Context, hold SlotHold) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantHolds, ok := s.holds[hold.TenantID]
	if !ok {
		return ErrHoldNotFound
	}
	if _, exists := tenantHolds[hold.ID]; !exists {
		return ErrHoldNotFound
	}
	tenantHolds[hold.ID] = hold
	return nil
}

// DeleteHold removes a SlotHold by ID within the tenant's namespace.
func (s *MemoryStore) DeleteHold(_ context.Context, tenantID, holdID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantHolds, ok := s.holds[tenantID]
	if !ok {
		return ErrHoldNotFound
	}
	if _, exists := tenantHolds[holdID]; !exists {
		return ErrHoldNotFound
	}
	delete(tenantHolds, holdID)
	return nil
}

// ListHoldsByCalendar returns all SlotHolds for a calendar within the tenant's namespace.
func (s *MemoryStore) ListHoldsByCalendar(_ context.Context, tenantID, calendarID string) ([]SlotHold, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantHolds, ok := s.holds[tenantID]
	if !ok {
		return nil, nil
	}
	result := make([]SlotHold, 0, len(tenantHolds))
	for _, h := range tenantHolds {
		if h.CalendarID == calendarID {
			result = append(result, h)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].StartsAt.Equal(result[j].StartsAt) {
			return result[i].StartsAt.Before(result[j].StartsAt)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}

func dateOverrideKey(calendarID, date string) string {
	return calendarID + "|" + date
}

// SetDateOverride upserts a DateOverride for (calendarID, date) within the tenant's namespace.
func (s *MemoryStore) SetDateOverride(_ context.Context, override DateOverride) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantOverrides, ok := s.dateOverrides[override.TenantID]
	if !ok {
		tenantOverrides = make(map[string]DateOverride)
		s.dateOverrides[override.TenantID] = tenantOverrides
	}
	tenantOverrides[dateOverrideKey(override.CalendarID, override.Date)] = override.Clone()
	return nil
}

// ListDateOverrides returns all DateOverrides for a calendar within the tenant's namespace.
func (s *MemoryStore) ListDateOverrides(_ context.Context, tenantID, calendarID string) ([]DateOverride, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantOverrides, ok := s.dateOverrides[tenantID]
	if !ok {
		return nil, nil
	}
	result := make([]DateOverride, 0)
	for _, o := range tenantOverrides {
		if o.CalendarID == calendarID {
			result = append(result, o.Clone())
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Date < result[j].Date
	})
	return result, nil
}

// DeleteDateOverride removes a DateOverride for (calendarID, date) within the tenant's namespace.
func (s *MemoryStore) DeleteDateOverride(_ context.Context, tenantID, calendarID, date string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantOverrides, ok := s.dateOverrides[tenantID]
	if !ok {
		return ErrNotFound
	}
	key := dateOverrideKey(calendarID, date)
	if _, exists := tenantOverrides[key]; !exists {
		return ErrNotFound
	}
	delete(tenantOverrides, key)
	return nil
}

// CreateReminder stores a new ScheduledReminder in the tenant's namespace.
func (s *MemoryStore) CreateReminder(_ context.Context, reminder ScheduledReminder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantReminders, ok := s.reminders[reminder.TenantID]
	if !ok {
		tenantReminders = make(map[string]ScheduledReminder)
		s.reminders[reminder.TenantID] = tenantReminders
	}
	if _, exists := tenantReminders[reminder.ID]; exists {
		return ErrAlreadyExists
	}
	tenantReminders[reminder.ID] = reminder.Clone()
	return nil
}

// UpdateReminder replaces an existing ScheduledReminder within the tenant's namespace.
func (s *MemoryStore) UpdateReminder(_ context.Context, reminder ScheduledReminder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tenantReminders, ok := s.reminders[reminder.TenantID]
	if !ok {
		return ErrNotFound
	}
	if _, exists := tenantReminders[reminder.ID]; !exists {
		return ErrNotFound
	}
	tenantReminders[reminder.ID] = reminder.Clone()
	return nil
}

// ListReminders returns all ScheduledReminders in the tenant's namespace, ordered by FireAt.
func (s *MemoryStore) ListReminders(_ context.Context, tenantID string) ([]ScheduledReminder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tenantReminders, ok := s.reminders[tenantID]
	if !ok {
		return nil, nil
	}
	result := make([]ScheduledReminder, 0, len(tenantReminders))
	for _, r := range tenantReminders {
		result = append(result, r.Clone())
	}
	sort.Slice(result, func(i, j int) bool {
		if !result[i].FireAt.Equal(result[j].FireAt) {
			return result[i].FireAt.Before(result[j].FireAt)
		}
		return result[i].ID < result[j].ID
	})
	return result, nil
}
