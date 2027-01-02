package calendar

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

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

// WithIDGenerator overrides the ID generator used when creating events without an ID.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// Service coordinates multi-tenant calendar operations, recurrence expansion,
// and conflict detection. All operations are fail-closed on tenant context.
type Service struct {
	store Store
	now   func() time.Time
	idGen func() string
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
	return nil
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
