package calendar

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	// TopicBookingCreated is published on runtime/events.Bus when a booking is created.
	TopicBookingCreated = "calendar.booking.created"
	// TopicBookingRescheduled is published on runtime/events.Bus when a booking is rescheduled.
	TopicBookingRescheduled = "calendar.booking.rescheduled"
	// TopicBookingCanceled is published on runtime/events.Bus when a booking is canceled.
	TopicBookingCanceled = "calendar.booking.canceled"
	// TopicReminderDue is published on runtime/events.Bus when a scheduled reminder fires.
	TopicReminderDue = "calendar.reminder.due"

	defaultHoldTTL = 15 * time.Minute
)

// HoldSlotInput configures a temporary slot reservation via HoldSlot.
type HoldSlotInput struct {
	CalendarID  string
	EventTypeID string
	HeldBy      string
	StartsAt    time.Time
	EndsAt      time.Time
	TTL         time.Duration
}

// BookInput configures an atomic booking via Book or ConfirmHold.
type BookInput struct {
	CalendarID   string
	EventTypeID  string
	Title        string
	Description  string
	Location     string
	StartsAt     time.Time
	EndsAt       time.Time
	Attendees    []string
	Participants []Participant
	Answers      map[string]string
	Metadata     map[string]string
}

// BookTeamInput configures a team booking via BookTeam.
type BookTeamInput struct {
	CalendarIDs  []string
	Mode         TeamMode
	EventTypeID  string
	Title        string
	Description  string
	Location     string
	StartsAt     time.Time
	EndsAt       time.Time
	Attendees    []string
	Participants []Participant
	Answers      map[string]string
	Metadata     map[string]string
}

func validateEventType(et EventType) error {
	if strings.TrimSpace(et.CalendarID) == "" || strings.TrimSpace(et.Slug) == "" || strings.TrimSpace(et.Name) == "" {
		return ErrInvalidEventType
	}
	if et.Duration <= 0 {
		return ErrInvalidEventType
	}
	if et.SlotInterval < 0 || et.BufferBefore < 0 || et.BufferAfter < 0 || et.MinNotice < 0 || et.CancellationMinNotice < 0 {
		return ErrInvalidEventType
	}
	if et.MaxAdvanceDays < 0 || et.MaxBookingsPerDay < 0 || et.MaxBookingsPerWeek < 0 || et.MaxSeats < 0 || et.PriceCents < 0 {
		return ErrInvalidEventType
	}
	return nil
}

// CreateEventType validates and stores a new EventType in the current tenant's scope.
func (s *Service) CreateEventType(ctx context.Context, et EventType) (EventType, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return EventType{}, tenant.ErrMissingTenant
	}
	ets, ok := s.store.(EventTypeStore)
	if !ok {
		return EventType{}, ErrNotSupported
	}

	cp := et.Clone()
	cp.TenantID = tenantID
	if strings.TrimSpace(cp.ID) == "" {
		cp.ID = s.idGen()
	}
	if cp.MaxSeats == 0 {
		cp.MaxSeats = 1
	}
	if err := validateEventType(cp); err != nil {
		return EventType{}, err
	}
	if err := ets.CreateEventType(ctx, cp); err != nil {
		return EventType{}, err
	}
	return cp.Clone(), nil
}

// GetEventType retrieves an EventType by ID within the current tenant's scope.
func (s *Service) GetEventType(ctx context.Context, eventTypeID string) (EventType, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return EventType{}, tenant.ErrMissingTenant
	}
	ets, ok := s.store.(EventTypeStore)
	if !ok {
		return EventType{}, ErrNotSupported
	}
	if strings.TrimSpace(eventTypeID) == "" {
		return EventType{}, ErrInvalidEventType
	}
	return ets.GetEventType(ctx, tenantID, eventTypeID)
}

// GetEventTypeBySlug retrieves an EventType by slug within the current tenant's scope.
func (s *Service) GetEventTypeBySlug(ctx context.Context, slug string) (EventType, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return EventType{}, tenant.ErrMissingTenant
	}
	ets, ok := s.store.(EventTypeStore)
	if !ok {
		return EventType{}, ErrNotSupported
	}
	if strings.TrimSpace(slug) == "" {
		return EventType{}, ErrInvalidEventType
	}
	return ets.GetEventTypeBySlug(ctx, tenantID, slug)
}

// ListEventTypes returns EventTypes in the current tenant's scope, optionally filtered by calendarID.
func (s *Service) ListEventTypes(ctx context.Context, calendarID string) ([]EventType, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	ets, ok := s.store.(EventTypeStore)
	if !ok {
		return nil, ErrNotSupported
	}
	return ets.ListEventTypes(ctx, tenantID, calendarID)
}

// UpdateEventType validates and updates an existing EventType in the current tenant's scope.
func (s *Service) UpdateEventType(ctx context.Context, et EventType) (EventType, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return EventType{}, tenant.ErrMissingTenant
	}
	ets, ok := s.store.(EventTypeStore)
	if !ok {
		return EventType{}, ErrNotSupported
	}
	if strings.TrimSpace(et.ID) == "" {
		return EventType{}, ErrInvalidEventType
	}

	cp := et.Clone()
	cp.TenantID = tenantID
	if cp.MaxSeats == 0 {
		cp.MaxSeats = 1
	}
	if err := validateEventType(cp); err != nil {
		return EventType{}, err
	}
	if err := ets.UpdateEventType(ctx, cp); err != nil {
		return EventType{}, err
	}
	return cp.Clone(), nil
}

// DeleteEventType removes an EventType by ID within the current tenant's scope.
func (s *Service) DeleteEventType(ctx context.Context, eventTypeID string) error {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	ets, ok := s.store.(EventTypeStore)
	if !ok {
		return ErrNotSupported
	}
	if strings.TrimSpace(eventTypeID) == "" {
		return ErrInvalidEventType
	}
	return ets.DeleteEventType(ctx, tenantID, eventTypeID)
}

// SetDateOverride upserts a DateOverride for a specific YYYY-MM-DD date on a calendar.
func (s *Service) SetDateOverride(ctx context.Context, override DateOverride) (DateOverride, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return DateOverride{}, tenant.ErrMissingTenant
	}
	dos, ok := s.store.(DateOverrideStore)
	if !ok {
		return DateOverride{}, ErrNotSupported
	}

	ov := override.Clone()
	ov.TenantID = tenantID
	if strings.TrimSpace(ov.ID) == "" {
		ov.ID = s.idGen()
	}
	if strings.TrimSpace(ov.CalendarID) == "" {
		return DateOverride{}, ErrInvalidDateOverride
	}
	if _, err := time.Parse("2006-01-02", ov.Date); err != nil {
		return DateOverride{}, ErrInvalidDateOverride
	}
	for _, w := range ov.Windows {
		if err := w.Validate(); err != nil {
			return DateOverride{}, ErrInvalidDateOverride
		}
	}
	if err := dos.SetDateOverride(ctx, ov); err != nil {
		return DateOverride{}, err
	}
	return ov.Clone(), nil
}

// ListDateOverrides returns all DateOverrides for calendarID within the current tenant's scope.
func (s *Service) ListDateOverrides(ctx context.Context, calendarID string) ([]DateOverride, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	dos, ok := s.store.(DateOverrideStore)
	if !ok {
		return nil, ErrNotSupported
	}
	if strings.TrimSpace(calendarID) == "" {
		return nil, ErrInvalidDateOverride
	}
	return dos.ListDateOverrides(ctx, tenantID, calendarID)
}

// DeleteDateOverride removes the DateOverride for (calendarID, date) within the current tenant's scope.
func (s *Service) DeleteDateOverride(ctx context.Context, calendarID, date string) error {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	dos, ok := s.store.(DateOverrideStore)
	if !ok {
		return ErrNotSupported
	}
	if strings.TrimSpace(calendarID) == "" {
		return ErrInvalidDateOverride
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return ErrInvalidDateOverride
	}
	return dos.DeleteDateOverride(ctx, tenantID, calendarID, date)
}

// HoldSlot atomically creates a temporary reservation on a time slot with a TTL,
// preventing double-booking while a client completes checkout or confirmation.
func (s *Service) HoldSlot(ctx context.Context, input HoldSlotInput) (SlotHold, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return SlotHold{}, tenant.ErrMissingTenant
	}
	hs, ok := s.store.(HoldStore)
	if !ok {
		return SlotHold{}, ErrNotSupported
	}

	s.bookMu.Lock()
	defer s.bookMu.Unlock()

	calID := strings.TrimSpace(input.CalendarID)
	startsAt := input.StartsAt
	endsAt := input.EndsAt

	var et *EventType
	if strings.TrimSpace(input.EventTypeID) != "" {
		loaded, err := s.GetEventType(ctx, input.EventTypeID)
		if err != nil {
			return SlotHold{}, err
		}
		if !loaded.Active {
			return SlotHold{}, ErrEventTypeInactive
		}
		et = &loaded
		if calID == "" {
			calID = loaded.CalendarID
		}
		if endsAt.IsZero() && !startsAt.IsZero() {
			endsAt = startsAt.Add(loaded.Duration)
		}
	}

	if calID == "" {
		return SlotHold{}, ErrInvalidCalendar
	}
	if startsAt.IsZero() || endsAt.IsZero() || !endsAt.After(startsAt) {
		return SlotHold{}, ErrInvalidTimeRange
	}

	if err := s.checkSlotCapacityLocked(ctx, tenantID, calID, et, startsAt, endsAt, ""); err != nil {
		return SlotHold{}, err
	}

	ttl := input.TTL
	if ttl <= 0 {
		ttl = defaultHoldTTL
	}
	now := s.now()
	hold := SlotHold{
		ID:          s.idGen(),
		TenantID:    tenantID,
		CalendarID:  calID,
		EventTypeID: input.EventTypeID,
		HeldBy:      input.HeldBy,
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		ExpiresAt:   now.Add(ttl),
		CreatedAt:   now,
	}
	if err := hs.CreateHold(ctx, hold); err != nil {
		return SlotHold{}, err
	}
	return hold, nil
}

// ReleaseHold releases an existing slot hold before its TTL expires.
func (s *Service) ReleaseHold(ctx context.Context, holdID string) error {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	hs, ok := s.store.(HoldStore)
	if !ok {
		return ErrNotSupported
	}
	if strings.TrimSpace(holdID) == "" {
		return ErrHoldNotFound
	}
	s.bookMu.Lock()
	defer s.bookMu.Unlock()
	return hs.DeleteHold(ctx, tenantID, holdID)
}

// ConfirmHold atomically converts an active, non-expired SlotHold into a confirmed Event.
func (s *Service) ConfirmHold(ctx context.Context, holdID string, input BookInput) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}
	hs, ok := s.store.(HoldStore)
	if !ok {
		return Event{}, ErrNotSupported
	}
	if strings.TrimSpace(holdID) == "" {
		return Event{}, ErrHoldNotFound
	}

	s.bookMu.Lock()
	defer s.bookMu.Unlock()

	hold, err := hs.GetHold(ctx, tenantID, holdID)
	if err != nil {
		return Event{}, err
	}
	if hold.ConfirmedEventID != "" {
		return Event{}, ErrHoldAlreadyConfirmed
	}
	if !s.now().Before(hold.ExpiresAt) {
		return Event{}, ErrHoldExpired
	}

	if strings.TrimSpace(input.CalendarID) == "" {
		input.CalendarID = hold.CalendarID
	}
	if strings.TrimSpace(input.EventTypeID) == "" {
		input.EventTypeID = hold.EventTypeID
	}
	if input.StartsAt.IsZero() {
		input.StartsAt = hold.StartsAt
	}
	if input.EndsAt.IsZero() {
		input.EndsAt = hold.EndsAt
	}

	ev, err := s.bookLocked(ctx, tenantID, input, hold.ID)
	if err != nil {
		return Event{}, err
	}

	hold.ConfirmedEventID = ev.ID
	if err := hs.UpdateHold(ctx, hold); err != nil {
		return Event{}, err
	}
	return ev, nil
}

// Book atomically validates scheduling rules (EventType, MaxSeats, MinNotice,
// MaxAdvanceDays, MaxBookingsPerDay/Week, active holds), invokes MeetingLinkProvider
// if configured, schedules default reminders, persists the Event, and publishes
// TopicBookingCreated on the configured event bus.
func (s *Service) Book(ctx context.Context, input BookInput) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}

	s.bookMu.Lock()
	defer s.bookMu.Unlock()

	return s.bookLocked(ctx, tenantID, input, "")
}

func (s *Service) bookLocked(ctx context.Context, tenantID string, input BookInput, ignoreHoldID string) (Event, error) {
	calID := strings.TrimSpace(input.CalendarID)
	startsAt := input.StartsAt
	endsAt := input.EndsAt
	title := strings.TrimSpace(input.Title)

	var et *EventType
	if strings.TrimSpace(input.EventTypeID) != "" {
		loaded, err := s.GetEventType(ctx, input.EventTypeID)
		if err != nil {
			return Event{}, err
		}
		if !loaded.Active {
			return Event{}, ErrEventTypeInactive
		}
		et = &loaded
		if calID == "" {
			calID = loaded.CalendarID
		}
		if endsAt.IsZero() && !startsAt.IsZero() {
			endsAt = startsAt.Add(loaded.Duration)
		}
		if title == "" {
			title = loaded.Name
		}
	}

	if calID == "" || title == "" {
		return Event{}, ErrInvalidEvent
	}
	if startsAt.IsZero() || endsAt.IsZero() || !endsAt.After(startsAt) {
		return Event{}, ErrInvalidTimeRange
	}

	now := s.now()
	if et != nil {
		if et.MinNotice > 0 && startsAt.Before(now.Add(et.MinNotice)) {
			return Event{}, ErrMinNoticeNotMet
		}
		if et.MaxAdvanceDays > 0 && startsAt.After(now.Add(time.Duration(et.MaxAdvanceDays)*24*time.Hour)) {
			return Event{}, ErrMaxAdvanceExceeded
		}
		for _, q := range et.Questions {
			if q.Required && strings.TrimSpace(input.Answers[q.Key]) == "" {
				return Event{}, fmt.Errorf("%w: missing required answer %q", ErrInvalidEvent, q.Key)
			}
		}
	}

	if err := s.checkSlotCapacityLocked(ctx, tenantID, calID, et, startsAt, endsAt, ignoreHoldID); err != nil {
		return Event{}, err
	}

	status := EventConfirmed
	if et != nil && et.RequiresConfirmation {
		status = EventTentative
	}

	ev := Event{
		ID:               s.idGen(),
		TenantID:         tenantID,
		CalendarID:       calID,
		Title:            title,
		Description:      input.Description,
		Location:         input.Location,
		StartsAt:         startsAt,
		EndsAt:           endsAt,
		Attendees:        slices.Clone(input.Attendees),
		Participants:     slices.Clone(input.Participants),
		Busy:             true,
		Status:           status,
		EventTypeID:      input.EventTypeID,
		AttendanceStatus: AttendancePending,
		Answers:          maps.Clone(input.Answers),
		Metadata:         maps.Clone(input.Metadata),
	}
	if et != nil {
		ev.PriceCents = et.PriceCents
		ev.Currency = et.Currency
	}
	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		ev.CreatedBy = actor.ID
	}
	normalizeEvent(&ev)
	if err := validateEvent(ev); err != nil {
		return Event{}, err
	}

	if s.meetingProvider != nil && strings.TrimSpace(ev.MeetingURL) == "" {
		link, err := s.meetingProvider.CreateMeetingLink(ctx, ev.Clone())
		if err != nil {
			return Event{}, err
		}
		ev.MeetingURL = link
	}

	if err := s.store.Create(ctx, ev); err != nil {
		return Event{}, err
	}

	if et != nil && len(et.DefaultReminders) > 0 {
		if rs, ok := s.store.(ReminderStore); ok {
			for _, rule := range et.DefaultReminders {
				rem := ScheduledReminder{
					ID:       s.idGen(),
					TenantID: tenantID,
					EventID:  ev.ID,
					Channel:  rule.Channel,
					FireAt:   ev.StartsAt.Add(-rule.Offset),
				}
				_ = rs.CreateReminder(ctx, rem)
			}
		}
	}

	if s.eventBus != nil {
		_, _ = s.eventBus.Publish(ctx, TopicBookingCreated, ev.Clone())
	}

	return ev.Clone(), nil
}

func (s *Service) checkSlotCapacityLocked(
	ctx context.Context,
	tenantID, calendarID string,
	et *EventType,
	startsAt, endsAt time.Time,
	ignoreHoldID string,
) error {
	maxSeats := 1
	if et != nil && et.MaxSeats > 0 {
		maxSeats = et.MaxSeats
	}

	loc := time.UTC
	if cs, ok := s.store.(CalendarStore); ok {
		if cal, err := cs.GetCalendar(ctx, tenantID, calendarID); err == nil && cal.Timezone != "" {
			if loaded, err := time.LoadLocation(cal.Timezone); err == nil {
				loc = loaded
			}
		}
	}

	events, err := s.store.ListByCalendar(ctx, tenantID, calendarID)
	if err != nil {
		return err
	}

	targetDay := startsAt.In(loc).Format("2006-01-02")
	targetY, targetW := startsAt.In(loc).ISOWeek()
	targetWeek := isoWeekKey(targetY, targetW)

	dayCount := 0
	weekCount := 0
	usedSeats := 0

	for _, ev := range events {
		if !ev.Busy || ev.Status == EventCancelled {
			continue
		}
		if et != nil && ev.EventTypeID == et.ID {
			if ev.StartsAt.In(loc).Format("2006-01-02") == targetDay {
				dayCount++
			}
			y, w := ev.StartsAt.In(loc).ISOWeek()
			if isoWeekKey(y, w) == targetWeek {
				weekCount++
			}
		}
		occs := expandEvent(ev, startsAt, endsAt)
		if len(occs) > 0 {
			if maxSeats > 1 && et != nil && ev.EventTypeID == et.ID {
				usedSeats++
			} else {
				return ErrSlotUnavailable
			}
		}
	}

	if hs, ok := s.store.(HoldStore); ok {
		holds, err := hs.ListHoldsByCalendar(ctx, tenantID, calendarID)
		if err != nil {
			return err
		}
		now := s.now()
		for _, h := range holds {
			if h.ID == ignoreHoldID || !isHoldActive(h, now) {
				continue
			}
			if et != nil && h.EventTypeID == et.ID {
				if h.StartsAt.In(loc).Format("2006-01-02") == targetDay {
					dayCount++
				}
				y, w := h.StartsAt.In(loc).ISOWeek()
				if isoWeekKey(y, w) == targetWeek {
					weekCount++
				}
			}
			if overlaps(h.StartsAt, h.EndsAt, startsAt, endsAt) {
				if maxSeats > 1 && et != nil && h.EventTypeID == et.ID {
					usedSeats++
				} else {
					return ErrSlotUnavailable
				}
			}
		}
	}

	if et != nil {
		if et.MaxBookingsPerDay > 0 && dayCount >= et.MaxBookingsPerDay {
			return ErrBookingLimitReached
		}
		if et.MaxBookingsPerWeek > 0 && weekCount >= et.MaxBookingsPerWeek {
			return ErrBookingLimitReached
		}
	}
	if maxSeats > 1 && usedSeats >= maxSeats {
		return ErrSlotUnavailable
	}
	return nil
}

// Reschedule moves an existing booking to [newStart, newEnd), respecting
// CancellationMinNotice, recording RescheduledFrom, and publishing TopicBookingRescheduled.
func (s *Service) Reschedule(ctx context.Context, eventID string, newStart, newEnd time.Time, reason string) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(eventID) == "" {
		return Event{}, ErrInvalidEvent
	}
	if newStart.IsZero() || newEnd.IsZero() || !newEnd.After(newStart) {
		return Event{}, ErrInvalidTimeRange
	}

	s.bookMu.Lock()
	defer s.bookMu.Unlock()

	ev, err := s.store.Get(ctx, tenantID, eventID)
	if err != nil {
		return Event{}, err
	}
	if ev.Status == EventCancelled {
		return Event{}, ErrInvalidEvent
	}

	if ev.EventTypeID != "" {
		if et, err := s.GetEventType(ctx, ev.EventTypeID); err == nil && et.CancellationMinNotice > 0 {
			if ev.StartsAt.Sub(s.now()) < et.CancellationMinNotice {
				return Event{}, ErrCancellationNotice
			}
		}
	}

	conflicts, err := s.Conflicts(ctx, ev.CalendarID, newStart, newEnd, ev.ID)
	if err != nil {
		return Event{}, err
	}
	for _, c := range conflicts {
		if existing, err := s.store.Get(ctx, tenantID, c.EventID); err == nil && existing.Busy && existing.Status != EventCancelled {
			return Event{}, ErrSlotUnavailable
		}
	}

	prevStart := ev.StartsAt
	ev.RescheduledFrom = &prevStart
	ev.StartsAt = newStart
	ev.EndsAt = newEnd
	if reason != "" {
		if ev.Metadata == nil {
			ev.Metadata = make(map[string]string)
		}
		ev.Metadata["reschedule_reason"] = reason
	}

	if err := s.store.Update(ctx, ev); err != nil {
		return Event{}, err
	}
	if s.eventBus != nil {
		_, _ = s.eventBus.Publish(ctx, TopicBookingRescheduled, ev.Clone())
	}
	return ev.Clone(), nil
}

// Cancel marks a booking as EventCanceled, respecting CancellationMinNotice,
// recording CancelReason, and publishing TopicBookingCanceled.
func (s *Service) Cancel(ctx context.Context, eventID, reason string) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(eventID) == "" {
		return Event{}, ErrInvalidEvent
	}

	s.bookMu.Lock()
	defer s.bookMu.Unlock()

	ev, err := s.store.Get(ctx, tenantID, eventID)
	if err != nil {
		return Event{}, err
	}
	if ev.EventTypeID != "" {
		if et, err := s.GetEventType(ctx, ev.EventTypeID); err == nil && et.CancellationMinNotice > 0 {
			if ev.StartsAt.Sub(s.now()) < et.CancellationMinNotice {
				return Event{}, ErrCancellationNotice
			}
		}
	}

	ev.Status = EventCanceled
	ev.CancelReason = reason
	if err := s.store.Update(ctx, ev); err != nil {
		return Event{}, err
	}
	if s.eventBus != nil {
		_, _ = s.eventBus.Publish(ctx, TopicBookingCanceled, ev.Clone())
	}
	return ev.Clone(), nil
}

// MarkAttended marks an event's AttendanceStatus as AttendanceAttended.
func (s *Service) MarkAttended(ctx context.Context, eventID string) (Event, error) {
	return s.setAttendance(ctx, eventID, AttendanceAttended)
}

// MarkNoShow marks an event's AttendanceStatus as AttendanceNoShow.
func (s *Service) MarkNoShow(ctx context.Context, eventID string) (Event, error) {
	return s.setAttendance(ctx, eventID, AttendanceNoShow)
}

func (s *Service) setAttendance(ctx context.Context, eventID string, status AttendanceStatus) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(eventID) == "" {
		return Event{}, ErrInvalidEvent
	}
	ev, err := s.store.Get(ctx, tenantID, eventID)
	if err != nil {
		return Event{}, err
	}
	ev.AttendanceStatus = status
	if err := s.store.Update(ctx, ev); err != nil {
		return Event{}, err
	}
	return ev.Clone(), nil
}

// ProcessDueReminders finds all unsent reminders with FireAt <= now in the
// current tenant's scope, marks SentAt idempotently, and publishes TopicReminderDue
// on the configured event bus.
func (s *Service) ProcessDueReminders(ctx context.Context) ([]ScheduledReminder, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	rs, ok := s.store.(ReminderStore)
	if !ok {
		return nil, ErrNotSupported
	}

	s.bookMu.Lock()
	defer s.bookMu.Unlock()

	reminders, err := rs.ListReminders(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	now := s.now()
	var processed []ScheduledReminder
	for _, r := range reminders {
		if r.SentAt != nil || r.FireAt.After(now) {
			continue
		}
		sentAt := now
		r.SentAt = &sentAt
		if err := rs.UpdateReminder(ctx, r); err != nil {
			return processed, err
		}
		if s.eventBus != nil {
			_, _ = s.eventBus.Publish(ctx, TopicReminderDue, r.Clone())
		}
		processed = append(processed, r.Clone())
	}
	return processed, nil
}

// AvailableTeamSlots computes available slots across calendarIDs using either
// TeamModeRoundRobin (union of free slots with AvailableCalendarIDs) or
// TeamModeCollective (intersection where all calendars are free).
func (s *Service) AvailableTeamSlots(
	ctx context.Context,
	calendarIDs []string,
	mode TeamMode,
	from, to time.Time,
	duration time.Duration,
) ([]TeamSlot, error) {
	if _, ok := tenant.FromContext(ctx); !ok {
		return nil, tenant.ErrMissingTenant
	}
	if len(calendarIDs) == 0 {
		return nil, ErrInvalidCalendar
	}
	if !mode.IsValid() {
		return nil, ErrInvalidTeamMode
	}
	if from.IsZero() || to.IsZero() || !to.After(from) || duration <= 0 {
		return nil, ErrInvalidTimeRange
	}

	uniqueCals := dedupeStrings(calendarIDs)
	type slotKey struct {
		start int64
		end   int64
	}
	grouped := make(map[slotKey]*TeamSlot)

	for _, calID := range uniqueCals {
		slots, err := s.AvailableSlots(ctx, calID, from, to, duration)
		if err != nil {
			return nil, err
		}
		for _, sl := range slots {
			k := slotKey{start: sl.Start.UTC().UnixNano(), end: sl.End.UTC().UnixNano()}
			ts, exists := grouped[k]
			if !exists {
				ts = &TeamSlot{
					Start: sl.Start,
					End:   sl.End,
				}
				grouped[k] = ts
			}
			ts.AvailableCalendarIDs = append(ts.AvailableCalendarIDs, calID)
		}
	}

	var result []TeamSlot
	for _, ts := range grouped {
		if mode == TeamModeCollective && len(ts.AvailableCalendarIDs) != len(uniqueCals) {
			continue
		}
		sort.Strings(ts.AvailableCalendarIDs)
		result = append(result, *ts)
	}

	sort.Slice(result, func(i, j int) bool {
		if !result[i].Start.Equal(result[j].Start) {
			return result[i].Start.Before(result[j].Start)
		}
		return result[i].End.Before(result[j].End)
	})
	return result, nil
}

// BookTeam atomically books a team slot:
//   - TeamModeRoundRobin picks the free calendar with the lowest event load
//     (breaking ties deterministically by input order) and books it.
//   - TeamModeCollective verifies all participating calendars are free and
//     creates linked events in every calendar atomically.
func (s *Service) BookTeam(ctx context.Context, input BookTeamInput) (Event, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Event{}, tenant.ErrMissingTenant
	}
	if len(input.CalendarIDs) == 0 {
		return Event{}, ErrInvalidCalendar
	}
	if !input.Mode.IsValid() {
		return Event{}, ErrInvalidTeamMode
	}
	if input.StartsAt.IsZero() || input.EndsAt.IsZero() || !input.EndsAt.After(input.StartsAt) {
		return Event{}, ErrInvalidTimeRange
	}

	s.bookMu.Lock()
	defer s.bookMu.Unlock()

	uniqueCals := dedupeStrings(input.CalendarIDs)

	switch input.Mode {
	case TeamModeRoundRobin:
		bestCal := ""
		bestLoad := -1
		for _, calID := range uniqueCals {
			if err := s.checkSlotCapacityLocked(ctx, tenantID, calID, nil, input.StartsAt, input.EndsAt, ""); err != nil {
				continue
			}
			load, err := s.calendarEventLoadLocked(ctx, tenantID, calID)
			if err != nil {
				return Event{}, err
			}
			if bestLoad == -1 || load < bestLoad {
				bestLoad = load
				bestCal = calID
			}
		}
		if bestCal == "" {
			return Event{}, ErrSlotUnavailable
		}
		return s.bookLocked(ctx, tenantID, BookInput{
			CalendarID:   bestCal,
			EventTypeID:  input.EventTypeID,
			Title:        input.Title,
			Description:  input.Description,
			Location:     input.Location,
			StartsAt:     input.StartsAt,
			EndsAt:       input.EndsAt,
			Attendees:    input.Attendees,
			Participants: input.Participants,
			Answers:      input.Answers,
			Metadata:     input.Metadata,
		}, "")

	case TeamModeCollective:
		for _, calID := range uniqueCals {
			if err := s.checkSlotCapacityLocked(ctx, tenantID, calID, nil, input.StartsAt, input.EndsAt, ""); err != nil {
				return Event{}, ErrSlotUnavailable
			}
		}

		groupID := s.idGen()
		var primary Event
		for i, calID := range uniqueCals {
			meta := maps.Clone(input.Metadata)
			if meta == nil {
				meta = make(map[string]string)
			}
			meta["team_group_id"] = groupID
			ev, err := s.bookLocked(ctx, tenantID, BookInput{
				CalendarID:   calID,
				EventTypeID:  input.EventTypeID,
				Title:        input.Title,
				Description:  input.Description,
				Location:     input.Location,
				StartsAt:     input.StartsAt,
				EndsAt:       input.EndsAt,
				Attendees:    input.Attendees,
				Participants: input.Participants,
				Answers:      input.Answers,
				Metadata:     meta,
			}, "")
			if err != nil {
				return Event{}, err
			}
			if i == 0 {
				primary = ev
			}
		}
		return primary, nil

	default:
		return Event{}, ErrInvalidTeamMode
	}
}

func (s *Service) calendarEventLoadLocked(ctx context.Context, tenantID, calendarID string) (int, error) {
	events, err := s.store.ListByCalendar(ctx, tenantID, calendarID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, ev := range events {
		if ev.Busy && ev.Status != EventCancelled {
			count++
		}
	}
	return count, nil
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			out = append(out, v)
		}
	}
	return out
}
