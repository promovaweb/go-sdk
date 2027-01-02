package calendar

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// MeetingLinkProvider generates a video/meeting URL for a newly booked Event.
type MeetingLinkProvider interface {
	CreateMeetingLink(ctx context.Context, event Event) (string, error)
}

// Option configures a Service instance.
type Option func(*Service)

// WithClock overrides the clock function used by Service.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithIDGenerator overrides the ID generator used when creating resources without an ID.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// WithEventBus attaches a multi-tenant runtime/events Bus to publish booking
// and reminder lifecycle events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.eventBus = bus
	}
}

// WithMeetingLinkProvider attaches a MeetingLinkProvider invoked automatically
// during Book / BookTeam / ConfirmHold when an event has no MeetingURL.
func WithMeetingLinkProvider(provider MeetingLinkProvider) Option {
	return func(s *Service) {
		s.meetingProvider = provider
	}
}

// Service coordinates multi-tenant calendar operations, availability blocks,
// slot calculation, recurrence expansion, conflict detection, event types,
// atomic bookings, slot holds, team scheduling, date overrides, and reminders.
// All operations are fail-closed on tenant context.
type Service struct {
	store           Store
	now             func() time.Time
	idGen           func() string
	eventBus        *events.Bus
	meetingProvider MeetingLinkProvider
	bookMu          sync.Mutex
}

// NewService creates a Service backed by store. If store is nil, a MemoryStore is used.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		now:   time.Now,
		idGen: defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func defaultIDGenerator() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "evt_" + hex.EncodeToString([]byte(time.Now().Format(time.RFC3339Nano)))
	}
	return "evt_" + hex.EncodeToString(b[:])
}

func validateEvent(ev Event) error {
	if strings.TrimSpace(ev.CalendarID) == "" || strings.TrimSpace(ev.Title) == "" {
		return ErrInvalidEvent
	}
	if ev.StartsAt.IsZero() || ev.EndsAt.IsZero() || !ev.EndsAt.After(ev.StartsAt) {
		return ErrInvalidTimeRange
	}
	if err := ev.Recurrence.Validate(); err != nil {
		return err
	}
	if !ev.Status.IsValid() {
		return ErrInvalidEvent
	}
	if ev.PriceCents < 0 {
		return ErrInvalidEvent
	}
	for _, p := range ev.Participants {
		if strings.TrimSpace(p.Email) == "" || !p.Status.IsValid() {
			return ErrInvalidEvent
		}
	}
	return nil
}

func normalizeEvent(ev *Event) {
	if ev.Status == "" {
		ev.Status = EventConfirmed
	}
	for i := range ev.Participants {
		if ev.Participants[i].Status == "" {
			ev.Participants[i].Status = ParticipantPending
		}
	}
}

func validateCalendar(cal Calendar) error {
	if strings.TrimSpace(cal.Name) == "" {
		return ErrInvalidCalendar
	}
	if cal.DefaultSlotMinutes < 0 || cal.BufferBefore < 0 || cal.BufferAfter < 0 {
		return ErrInvalidCalendar
	}
	if cal.Timezone != "" {
		if _, err := time.LoadLocation(cal.Timezone); err != nil {
			return ErrInvalidCalendar
		}
	}
	for day, windows := range cal.WorkingHours {
		if day < time.Sunday || day > time.Saturday {
			return ErrInvalidCalendar
		}
		for _, w := range windows {
			if err := w.Validate(); err != nil {
				return ErrInvalidCalendar
			}
		}
	}
	return nil
}

// CreateCalendar validates and stores a new calendar in the current tenant's scope.
func (s *Service) CreateCalendar(ctx context.Context, cal Calendar) (Calendar, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Calendar{}, tenant.ErrMissingTenant
	}
	cs, ok := s.store.(CalendarStore)
	if !ok {
		return Calendar{}, ErrNotSupported
	}

	c := cal.Clone()
	c.TenantID = tenantID
	if strings.TrimSpace(c.ID) == "" {
		c.ID = s.idGen()
	}
	if strings.TrimSpace(c.Timezone) == "" {
		c.Timezone = "UTC"
	}
	if strings.TrimSpace(c.OwnerID) == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			c.OwnerID = actor.ID
		}
	}
	if err := validateCalendar(c); err != nil {
		return Calendar{}, err
	}
	if err := cs.CreateCalendar(ctx, c); err != nil {
		return Calendar{}, err
	}
	return c.Clone(), nil
}

// GetCalendar retrieves a calendar by ID within the current tenant's scope.
func (s *Service) GetCalendar(ctx context.Context, calendarID string) (Calendar, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Calendar{}, tenant.ErrMissingTenant
	}
	cs, ok := s.store.(CalendarStore)
	if !ok {
		return Calendar{}, ErrNotSupported
	}
	if strings.TrimSpace(calendarID) == "" {
		return Calendar{}, ErrInvalidCalendar
	}
	return cs.GetCalendar(ctx, tenantID, calendarID)
}

// ListCalendars returns all calendars in the current tenant's scope.
func (s *Service) ListCalendars(ctx context.Context) ([]Calendar, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	cs, ok := s.store.(CalendarStore)
	if !ok {
		return nil, ErrNotSupported
	}
	return cs.ListCalendars(ctx, tenantID)
}

// UpdateCalendar validates and updates an existing calendar in the current tenant's scope.
func (s *Service) UpdateCalendar(ctx context.Context, cal Calendar) (Calendar, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Calendar{}, tenant.ErrMissingTenant
	}
	cs, ok := s.store.(CalendarStore)
	if !ok {
		return Calendar{}, ErrNotSupported
	}
	if strings.TrimSpace(cal.ID) == "" {
		return Calendar{}, ErrInvalidCalendar
	}

	c := cal.Clone()
	c.TenantID = tenantID
	if strings.TrimSpace(c.Timezone) == "" {
		c.Timezone = "UTC"
	}
	if err := validateCalendar(c); err != nil {
		return Calendar{}, err
	}
	if err := cs.UpdateCalendar(ctx, c); err != nil {
		return Calendar{}, err
	}
	return c.Clone(), nil
}

// DeleteCalendar removes a calendar by ID within the current tenant's scope.
func (s *Service) DeleteCalendar(ctx context.Context, calendarID string) error {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	cs, ok := s.store.(CalendarStore)
	if !ok {
		return ErrNotSupported
	}
	if strings.TrimSpace(calendarID) == "" {
		return ErrInvalidCalendar
	}
	return cs.DeleteCalendar(ctx, tenantID, calendarID)
}

// AddBlock validates and stores an availability block (BlockFree or BlockBusy)
// in the current tenant's scope.
func (s *Service) AddBlock(ctx context.Context, block AvailabilityBlock) (AvailabilityBlock, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return AvailabilityBlock{}, tenant.ErrMissingTenant
	}
	bs, ok := s.store.(BlockStore)
	if !ok {
		return AvailabilityBlock{}, ErrNotSupported
	}

	b := block
	b.TenantID = tenantID
	if strings.TrimSpace(b.ID) == "" {
		b.ID = s.idGen()
	}
	if strings.TrimSpace(b.CalendarID) == "" || !b.Kind.IsValid() {
		return AvailabilityBlock{}, ErrInvalidBlock
	}
	if b.Start.IsZero() || b.End.IsZero() || !b.End.After(b.Start) {
		return AvailabilityBlock{}, ErrInvalidTimeRange
	}
	if err := bs.AddBlock(ctx, b); err != nil {
		return AvailabilityBlock{}, err
	}
	return b, nil
}

// ListBlocks returns availability blocks for calendarID in the current tenant's scope.
// If from and to are non-zero, only blocks overlapping [from, to) are returned.
func (s *Service) ListBlocks(ctx context.Context, calendarID string, from, to time.Time) ([]AvailabilityBlock, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	bs, ok := s.store.(BlockStore)
	if !ok {
		return nil, ErrNotSupported
	}
	if strings.TrimSpace(calendarID) == "" {
		return nil, ErrInvalidBlock
	}
	hasRange := !from.IsZero() || !to.IsZero()
	if hasRange && (from.IsZero() || to.IsZero() || !to.After(from)) {
		return nil, ErrInvalidTimeRange
	}

	blocks, err := bs.ListBlocks(ctx, tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	if !hasRange {
		return blocks, nil
	}

	filtered := make([]AvailabilityBlock, 0, len(blocks))
	for _, b := range blocks {
		if overlaps(b.Start, b.End, from, to) {
			filtered = append(filtered, b)
		}
	}
	return filtered, nil
}

// DeleteBlock removes an availability block by ID within the current tenant's scope.
func (s *Service) DeleteBlock(ctx context.Context, blockID string) error {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	bs, ok := s.store.(BlockStore)
	if !ok {
		return ErrNotSupported
	}
	if strings.TrimSpace(blockID) == "" {
		return ErrInvalidBlock
	}
	return bs.DeleteBlock(ctx, tenantID, blockID)
}

// Create validates and stores a new event in the current tenant's scope.
func (s *Service) Create(ctx context.Context, event Event) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}

	ev := event.Clone()
	ev.TenantID = tenantID
	if strings.TrimSpace(ev.ID) == "" {
		ev.ID = s.idGen()
	}
	if strings.TrimSpace(ev.CreatedBy) == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			ev.CreatedBy = actor.ID
		}
	}
	normalizeEvent(&ev)

	if err := validateEvent(ev); err != nil {
		return Event{}, err
	}
	if err := s.store.Create(ctx, ev); err != nil {
		return Event{}, err
	}
	return ev.Clone(), nil
}

// Get retrieves an event by ID within the current tenant's scope.
func (s *Service) Get(ctx context.Context, eventID string) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(eventID) == "" {
		return Event{}, ErrInvalidEvent
	}
	return s.store.Get(ctx, tenantID, eventID)
}

// Update validates and updates an existing event in the current tenant's scope.
func (s *Service) Update(ctx context.Context, event Event) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(event.ID) == "" {
		return Event{}, ErrInvalidEvent
	}

	ev := event.Clone()
	ev.TenantID = tenantID
	normalizeEvent(&ev)
	if err := validateEvent(ev); err != nil {
		return Event{}, err
	}
	if err := s.store.Update(ctx, ev); err != nil {
		return Event{}, err
	}
	return ev.Clone(), nil
}

// Delete removes an event by ID within the current tenant's scope.
func (s *Service) Delete(ctx context.Context, eventID string) error {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	if strings.TrimSpace(eventID) == "" {
		return ErrInvalidEvent
	}
	return s.store.Delete(ctx, tenantID, eventID)
}

// FindByExternalID finds an event in calendarID matching source and externalID
// within the current tenant's scope, enabling idempotent external synchronization.
func (s *Service) FindByExternalID(ctx context.Context, calendarID, source, externalID string) (*Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(calendarID) == "" || strings.TrimSpace(source) == "" || strings.TrimSpace(externalID) == "" {
		return nil, ErrInvalidEvent
	}

	events, err := s.store.ListByCalendar(ctx, tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	for _, ev := range events {
		if ev.ExternalSource == source && ev.ExternalID == externalID {
			cp := ev.Clone()
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

// Range expands single and recurring events in calendarID that overlap [from, to),
// returning occurrences ordered by StartsAt ascending.
func (s *Service) Range(ctx context.Context, calendarID string, from, to time.Time) ([]Occurrence, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(calendarID) == "" {
		return nil, ErrInvalidEvent
	}
	if from.IsZero() || to.IsZero() || !to.After(from) {
		return nil, ErrInvalidTimeRange
	}

	events, err := s.store.ListByCalendar(ctx, tenantID, calendarID)
	if err != nil {
		return nil, err
	}

	var occurrences []Occurrence
	for _, ev := range events {
		occurrences = append(occurrences, expandEvent(ev, from, to)...)
	}

	sort.Slice(occurrences, func(i, j int) bool {
		if !occurrences[i].StartsAt.Equal(occurrences[j].StartsAt) {
			return occurrences[i].StartsAt.Before(occurrences[j].StartsAt)
		}
		if !occurrences[i].EndsAt.Equal(occurrences[j].EndsAt) {
			return occurrences[i].EndsAt.Before(occurrences[j].EndsAt)
		}
		return occurrences[i].EventID < occurrences[j].EventID
	})

	return occurrences, nil
}

// Conflicts returns all occurrences in calendarID that overlap [startsAt, endsAt),
// optionally excluding excludeEventID (useful when updating an existing event).
func (s *Service) Conflicts(ctx context.Context, calendarID string, startsAt, endsAt time.Time, excludeEventID string) ([]Occurrence, error) {
	occurrences, err := s.Range(ctx, calendarID, startsAt, endsAt)
	if err != nil {
		return nil, err
	}
	if excludeEventID == "" {
		return occurrences, nil
	}

	filtered := make([]Occurrence, 0, len(occurrences))
	for _, occ := range occurrences {
		if occ.EventID == excludeEventID {
			continue
		}
		filtered = append(filtered, occ)
	}
	return filtered, nil
}

func overlaps(startA, endA, startB, endB time.Time) bool {
	return startA.Before(endB) && endA.After(startB)
}

func expandEvent(ev Event, from, to time.Time) []Occurrence {
	if ev.Recurrence == nil || ev.Recurrence.Frequency == "" || ev.Recurrence.Frequency == FreqNone {
		if overlaps(ev.StartsAt, ev.EndsAt, from, to) {
			return []Occurrence{{
				EventID:    ev.ID,
				CalendarID: ev.CalendarID,
				Title:      ev.Title,
				StartsAt:   ev.StartsAt,
				EndsAt:     ev.EndsAt,
			}}
		}
		return nil
	}

	rec := ev.Recurrence
	interval := rec.Interval
	if interval <= 0 {
		interval = 1
	}
	duration := ev.EndsAt.Sub(ev.StartsAt)

	var excluded map[string]struct{}
	if len(rec.ExcludedDates) > 0 {
		excluded = make(map[string]struct{}, len(rec.ExcludedDates))
		for _, d := range rec.ExcludedDates {
			excluded[d] = struct{}{}
		}
	}

	var out []Occurrence
	for step := 0; ; step++ {
		if rec.Count > 0 && step >= rec.Count {
			break
		}

		occStart := advanceStart(ev.StartsAt, rec.Frequency, interval, step)
		if rec.Until != nil && occStart.After(*rec.Until) {
			break
		}
		if !occStart.Before(to) {
			break
		}

		if excluded != nil {
			if _, skip := excluded[occStart.Format("2006-01-02")]; skip {
				continue
			}
		}

		occEnd := occStart.Add(duration)
		if overlaps(occStart, occEnd, from, to) {
			out = append(out, Occurrence{
				EventID:    ev.ID,
				CalendarID: ev.CalendarID,
				Title:      ev.Title,
				StartsAt:   occStart,
				EndsAt:     occEnd,
			})
		}
	}
	return out
}

// ExcludeOccurrence adds a "YYYY-MM-DD" date to a recurring event's ExcludedDates
// so that occurrence is skipped during Range, Conflicts, and AvailableSlots.
func (s *Service) ExcludeOccurrence(ctx context.Context, eventID, date string) error {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	if strings.TrimSpace(eventID) == "" {
		return ErrInvalidEvent
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return ErrInvalidRecurrence
	}

	ev, err := s.store.Get(ctx, tenantID, eventID)
	if err != nil {
		return err
	}
	if ev.Recurrence == nil || ev.Recurrence.Frequency == "" || ev.Recurrence.Frequency == FreqNone {
		return ErrInvalidRecurrence
	}
	for _, existing := range ev.Recurrence.ExcludedDates {
		if existing == date {
			return nil
		}
	}
	ev.Recurrence.ExcludedDates = append(ev.Recurrence.ExcludedDates, date)
	return s.store.Update(ctx, ev)
}

func advanceStart(base time.Time, freq Frequency, interval, step int) time.Time {
	if step == 0 {
		return base
	}
	switch freq {
	case FreqDaily:
		return base.AddDate(0, 0, step*interval)
	case FreqWeekly:
		return base.AddDate(0, 0, step*interval*7)
	case FreqMonthly:
		return base.AddDate(0, step*interval, 0)
	default:
		return base
	}
}
