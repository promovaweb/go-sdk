// Package calendar provides multi-tenant calendar management, rich events,
// availability blocks, slot calculation, recurrence expansion, and conflict detection.
package calendar

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Frequency defines how often a recurring event repeats.
type Frequency string

const (
	// FreqNone indicates a non-recurring event.
	FreqNone Frequency = "none"
	// FreqDaily repeats an event every N days.
	FreqDaily Frequency = "daily"
	// FreqWeekly repeats an event every N weeks.
	FreqWeekly Frequency = "weekly"
	// FreqMonthly repeats an event every N months.
	FreqMonthly Frequency = "monthly"
)

// IsValid reports whether f is a supported recurrence frequency.
func (f Frequency) IsValid() bool {
	switch f {
	case "", FreqNone, FreqDaily, FreqWeekly, FreqMonthly:
		return true
	default:
		return false
	}
}

// EventStatus represents the confirmation status of an Event.
type EventStatus string

const (
	// EventConfirmed indicates a confirmed event.
	EventConfirmed EventStatus = "confirmed"
	// EventTentative indicates a tentative event.
	EventTentative EventStatus = "tentative"
	// EventCancelled indicates a cancelled event (does not block slots).
	EventCancelled EventStatus = "cancelled"
	// EventCanceled is an alias for EventCancelled.
	EventCanceled EventStatus = EventCancelled
)

// IsValid reports whether s is a supported event status.
func (s EventStatus) IsValid() bool {
	switch s {
	case "", EventConfirmed, EventTentative, EventCancelled:
		return true
	default:
		return false
	}
}

// ParticipantStatus represents a participant's RSVP status.
type ParticipantStatus string

const (
	// ParticipantPending indicates the participant has not yet responded.
	ParticipantPending ParticipantStatus = "pending"
	// ParticipantAccepted indicates the participant accepted the invitation.
	ParticipantAccepted ParticipantStatus = "accepted"
	// ParticipantDeclined indicates the participant declined the invitation.
	ParticipantDeclined ParticipantStatus = "declined"
)

// IsValid reports whether s is a supported participant status.
func (s ParticipantStatus) IsValid() bool {
	switch s {
	case "", ParticipantPending, ParticipantAccepted, ParticipantDeclined:
		return true
	default:
		return false
	}
}

// Participant represents a structured attendee of an Event.
type Participant struct {
	Name   string            `json:"name,omitempty"`
	Email  string            `json:"email"`
	Role   string            `json:"role,omitempty"`
	Status ParticipantStatus `json:"status,omitempty"`
}

// BlockKind classifies an AvailabilityBlock as extra free time or blocked busy time.
type BlockKind string

const (
	// BlockFree opens extra availability outside regular working hours.
	BlockFree BlockKind = "free"
	// BlockBusy blocks availability (e.g. vacation, lunch, maintenance).
	BlockBusy BlockKind = "busy"
)

// IsValid reports whether k is a supported availability block kind.
func (k BlockKind) IsValid() bool {
	return k == BlockFree || k == BlockBusy
}

var (
	// ErrNotFound is returned when an event or block does not exist in the tenant scope.
	ErrNotFound = errors.New("calendar: event not found")
	// ErrAlreadyExists is returned when creating a resource with an existing ID.
	ErrAlreadyExists = errors.New("calendar: event already exists")
	// ErrInvalidEvent is returned when required event fields are missing or invalid.
	ErrInvalidEvent = errors.New("calendar: invalid event")
	// ErrInvalidTimeRange is returned when a time interval is invalid (e.g., end <= start).
	ErrInvalidTimeRange = errors.New("calendar: invalid time range")
	// ErrInvalidRecurrence is returned when recurrence settings are invalid.
	ErrInvalidRecurrence = errors.New("calendar: invalid recurrence")
	// ErrCalendarNotFound is returned when a calendar does not exist in the tenant scope.
	ErrCalendarNotFound = errors.New("calendar: calendar not found")
	// ErrInvalidCalendar is returned when required calendar fields are missing or invalid.
	ErrInvalidCalendar = errors.New("calendar: invalid calendar")
	// ErrInvalidBlock is returned when an availability block is invalid.
	ErrInvalidBlock = errors.New("calendar: invalid availability block")
	// ErrNotSupported is returned when the configured Store does not support an optional capability.
	ErrNotSupported = errors.New("calendar: operation not supported by store")
	// ErrEventTypeNotFound is returned when an event type does not exist in the tenant scope.
	ErrEventTypeNotFound = errors.New("calendar: event type not found")
	// ErrInvalidEventType is returned when required event type fields are missing or invalid.
	ErrInvalidEventType = errors.New("calendar: invalid event type")
	// ErrEventTypeInactive is returned when attempting to book an inactive event type.
	ErrEventTypeInactive = errors.New("calendar: event type is inactive")
	// ErrSlotUnavailable is returned when a requested slot is no longer available.
	ErrSlotUnavailable = errors.New("calendar: slot unavailable")
	// ErrHoldNotFound is returned when a slot hold does not exist in the tenant scope.
	ErrHoldNotFound = errors.New("calendar: slot hold not found")
	// ErrHoldExpired is returned when attempting to confirm an expired slot hold.
	ErrHoldExpired = errors.New("calendar: slot hold expired")
	// ErrHoldAlreadyConfirmed is returned when attempting to confirm a hold more than once.
	ErrHoldAlreadyConfirmed = errors.New("calendar: slot hold already confirmed")
	// ErrMinNoticeNotMet is returned when a booking violates the minimum advance notice.
	ErrMinNoticeNotMet = errors.New("calendar: minimum notice not met")
	// ErrMaxAdvanceExceeded is returned when a booking exceeds the maximum advance window.
	ErrMaxAdvanceExceeded = errors.New("calendar: maximum advance days exceeded")
	// ErrBookingLimitReached is returned when daily or weekly booking limits are reached.
	ErrBookingLimitReached = errors.New("calendar: booking limit reached")
	// ErrCancellationNotice is returned when canceling or rescheduling violates CancellationMinNotice.
	ErrCancellationNotice = errors.New("calendar: cancellation minimum notice not met")
	// ErrInvalidDateOverride is returned when a date override has an invalid date or windows.
	ErrInvalidDateOverride = errors.New("calendar: invalid date override")
	// ErrInvalidTeamMode is returned when an unsupported team scheduling mode is provided.
	ErrInvalidTeamMode = errors.New("calendar: invalid team scheduling mode")
)

// AttendanceStatus tracks whether an attendee showed up for a booked event.
type AttendanceStatus string

const (
	// AttendancePending indicates attendance has not been recorded yet.
	AttendancePending AttendanceStatus = "pending"
	// AttendanceAttended indicates the attendee showed up.
	AttendanceAttended AttendanceStatus = "attended"
	// AttendanceNoShow indicates the attendee did not show up.
	AttendanceNoShow AttendanceStatus = "no_show"
)

// IsValid reports whether s is a supported attendance status.
func (s AttendanceStatus) IsValid() bool {
	switch s {
	case "", AttendancePending, AttendanceAttended, AttendanceNoShow:
		return true
	default:
		return false
	}
}

// TeamMode defines how availability and bookings are coordinated across multiple calendars.
type TeamMode string

const (
	// TeamModeRoundRobin distributes bookings across available team calendars.
	TeamModeRoundRobin TeamMode = "round_robin"
	// TeamModeCollective requires all participating team calendars to be free simultaneously.
	TeamModeCollective TeamMode = "collective"
)

// IsValid reports whether m is a supported team scheduling mode.
func (m TeamMode) IsValid() bool {
	return m == TeamModeRoundRobin || m == TeamModeCollective
}

// BookingQuestion defines an intake question presented when booking an EventType.
type BookingQuestion struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type,omitempty"`
	Required bool     `json:"required,omitempty"`
	Options  []string `json:"options,omitempty"`
}

// ReminderRule defines a default reminder offset and delivery channel for an EventType.
type ReminderRule struct {
	Offset  time.Duration `json:"offset"`
	Channel string        `json:"channel"`
}

// EventType defines a bookable service or meeting template attached to a Calendar.
type EventType struct {
	ID                    string            `json:"id"`
	TenantID              string            `json:"tenant_id"`
	CalendarID            string            `json:"calendar_id"`
	Slug                  string            `json:"slug"`
	Name                  string            `json:"name"`
	Description           string            `json:"description,omitempty"`
	Duration              time.Duration     `json:"duration"`
	SlotInterval          time.Duration     `json:"slot_interval,omitempty"`
	BufferBefore          time.Duration     `json:"buffer_before,omitempty"`
	BufferAfter           time.Duration     `json:"buffer_after,omitempty"`
	MinNotice             time.Duration     `json:"min_notice,omitempty"`
	MaxAdvanceDays        int               `json:"max_advance_days,omitempty"`
	MaxBookingsPerDay     int               `json:"max_bookings_per_day,omitempty"`
	MaxBookingsPerWeek    int               `json:"max_bookings_per_week,omitempty"`
	MaxSeats              int               `json:"max_seats,omitempty"`
	RequiresConfirmation  bool              `json:"requires_confirmation,omitempty"`
	PriceCents            int64             `json:"price_cents,omitempty"`
	Currency              string            `json:"currency,omitempty"`
	Questions             []BookingQuestion `json:"questions,omitempty"`
	DefaultReminders      []ReminderRule    `json:"default_reminders,omitempty"`
	CancellationMinNotice time.Duration     `json:"cancellation_min_notice,omitempty"`
	Active                bool              `json:"active"`
}

// Clone returns a deep copy of the EventType.
func (et EventType) Clone() EventType {
	if et.Questions != nil {
		qs := make([]BookingQuestion, len(et.Questions))
		for i, q := range et.Questions {
			q.Options = slices.Clone(q.Options)
			qs[i] = q
		}
		et.Questions = qs
	}
	et.DefaultReminders = slices.Clone(et.DefaultReminders)
	return et
}

// SlotHold represents a temporary reservation on a time slot to prevent double-booking.
type SlotHold struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	CalendarID       string    `json:"calendar_id"`
	EventTypeID      string    `json:"event_type_id,omitempty"`
	HeldBy           string    `json:"held_by,omitempty"`
	StartsAt         time.Time `json:"starts_at"`
	EndsAt           time.Time `json:"ends_at"`
	ExpiresAt        time.Time `json:"expires_at"`
	ConfirmedEventID string    `json:"confirmed_event_id,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// DateOverride overrides a calendar's regular WorkingHours for a specific YYYY-MM-DD date.
type DateOverride struct {
	ID         string       `json:"id"`
	TenantID   string       `json:"tenant_id"`
	CalendarID string       `json:"calendar_id"`
	Date       string       `json:"date"` // "YYYY-MM-DD"
	Closed     bool         `json:"closed,omitempty"`
	Windows    []TimeWindow `json:"windows,omitempty"`
	Reason     string       `json:"reason,omitempty"`
}

// Clone returns a deep copy of the DateOverride.
func (d DateOverride) Clone() DateOverride {
	d.Windows = slices.Clone(d.Windows)
	return d
}

// ScheduledReminder represents a scheduled notification for an upcoming Event.
type ScheduledReminder struct {
	ID       string     `json:"id"`
	TenantID string     `json:"tenant_id"`
	EventID  string     `json:"event_id"`
	Channel  string     `json:"channel"`
	FireAt   time.Time  `json:"fire_at"`
	SentAt   *time.Time `json:"sent_at,omitempty"`
}

// Clone returns a deep copy of the ScheduledReminder.
func (r ScheduledReminder) Clone() ScheduledReminder {
	if r.SentAt != nil {
		t := *r.SentAt
		r.SentAt = &t
	}
	return r
}

// TeamSlot represents an available time slot across a team of calendars.
type TeamSlot struct {
	Start                time.Time `json:"start"`
	End                  time.Time `json:"end"`
	AvailableCalendarIDs []string  `json:"available_calendar_ids"`
}

// TimeWindow represents a daily working-hours interval in "HH:MM" 24-hour format.
type TimeWindow struct {
	Start string `json:"start"` // "HH:MM" (00:00..23:59)
	End   string `json:"end"`   // "HH:MM" (00:01..24:00)
}

// Validate checks that Start and End are valid HH:MM timestamps with End > Start.
func (w TimeWindow) Validate() error {
	startMin, err := parseHHMM(w.Start, false)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidCalendar, err)
	}
	endMin, err := parseHHMM(w.End, true)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidCalendar, err)
	}
	if endMin <= startMin {
		return ErrInvalidCalendar
	}
	return nil
}

func parseHHMM(s string, allow24 bool) (int, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid time window %q", s)
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid hour in %q", s)
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("invalid minute in %q", s)
	}
	if allow24 && h == 24 && m == 0 {
		return 24 * 60, nil
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("time out of range %q", s)
	}
	return h*60 + m, nil
}

// Calendar represents a tenant-scoped schedule with timezone, buffers, and working hours.
type Calendar struct {
	ID                 string                        `json:"id"`
	TenantID           string                        `json:"tenant_id"`
	Name               string                        `json:"name"`
	Timezone           string                        `json:"timezone,omitempty"`
	OwnerID            string                        `json:"owner_id,omitempty"`
	Color              string                        `json:"color,omitempty"`
	DefaultSlotMinutes int                           `json:"default_slot_minutes,omitempty"`
	BufferBefore       time.Duration                 `json:"buffer_before,omitempty"`
	BufferAfter        time.Duration                 `json:"buffer_after,omitempty"`
	WorkingHours       map[time.Weekday][]TimeWindow `json:"working_hours,omitempty"`
}

// Clone returns a deep copy of the Calendar.
func (c Calendar) Clone() Calendar {
	if c.WorkingHours != nil {
		wh := make(map[time.Weekday][]TimeWindow, len(c.WorkingHours))
		for day, windows := range c.WorkingHours {
			wh[day] = slices.Clone(windows)
		}
		c.WorkingHours = wh
	}
	return c
}

// AvailabilityBlock defines a one-off free or busy override on a Calendar.
type AvailabilityBlock struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	CalendarID string    `json:"calendar_id"`
	Kind       BlockKind `json:"kind"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Reason     string    `json:"reason,omitempty"`
}

// Slot represents an available bookable time slot returned by AvailableSlots.
type Slot struct {
	Start          time.Time `json:"start"`
	End            time.Time `json:"end"`
	RemainingSeats int       `json:"remaining_seats,omitempty"`
}

// Recurrence describes a simple repetition rule for an Event.
type Recurrence struct {
	Frequency     Frequency  `json:"frequency"`
	Interval      int        `json:"interval,omitempty"`
	Until         *time.Time `json:"until,omitempty"`
	Count         int        `json:"count,omitempty"`
	ExcludedDates []string   `json:"excluded_dates,omitempty"`
}

// Clone returns a deep copy of the Recurrence.
func (r *Recurrence) Clone() *Recurrence {
	if r == nil {
		return nil
	}
	cp := *r
	if r.Until != nil {
		u := *r.Until
		cp.Until = &u
	}
	cp.ExcludedDates = slices.Clone(r.ExcludedDates)
	return &cp
}

// Validate checks that the recurrence configuration is valid.
func (r *Recurrence) Validate() error {
	if r == nil {
		return nil
	}
	if !r.Frequency.IsValid() {
		return ErrInvalidRecurrence
	}
	if r.Interval < 0 || r.Count < 0 {
		return ErrInvalidRecurrence
	}
	for _, d := range r.ExcludedDates {
		if _, err := time.Parse("2006-01-02", d); err != nil {
			return ErrInvalidRecurrence
		}
	}
	return nil
}

// Event represents a scheduled item inside a tenant calendar.
type Event struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	CalendarID     string            `json:"calendar_id"`
	Title          string            `json:"title"`
	Description    string            `json:"description,omitempty"`
	Location       string            `json:"location,omitempty"`
	MeetingURL     string            `json:"meeting_url,omitempty"`
	StartsAt       time.Time         `json:"starts_at"`
	EndsAt         time.Time         `json:"ends_at"`
	AllDay         bool              `json:"all_day,omitempty"`
	Recurrence     *Recurrence       `json:"recurrence,omitempty"`
	Attendees      []string          `json:"attendees,omitempty"`
	Participants   []Participant     `json:"participants,omitempty"`
	PriceCents     int64             `json:"price_cents,omitempty"`
	Currency       string            `json:"currency,omitempty"`
	ExternalID     string            `json:"external_id,omitempty"`
	ExternalSource string            `json:"external_source,omitempty"`
	Busy             bool              `json:"busy"`
	Status           EventStatus       `json:"status,omitempty"`
	EventTypeID      string            `json:"event_type_id,omitempty"`
	AttendanceStatus AttendanceStatus  `json:"attendance_status,omitempty"`
	RescheduledFrom  *time.Time        `json:"rescheduled_from,omitempty"`
	CancelReason     string            `json:"cancel_reason,omitempty"`
	Answers          map[string]string `json:"answers,omitempty"`
	CreatedBy        string            `json:"created_by,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
}

// NewEvent constructs an Event with sensible scheduling defaults (Busy=true, Status=EventConfirmed).
func NewEvent(calendarID, title string, startsAt, endsAt time.Time) Event {
	return Event{
		CalendarID: calendarID,
		Title:      title,
		StartsAt:   startsAt,
		EndsAt:     endsAt,
		Busy:       true,
		Status:     EventConfirmed,
	}
}

// Clone returns a deep copy of the Event.
func (e Event) Clone() Event {
	e.Recurrence = e.Recurrence.Clone()
	e.Attendees = slices.Clone(e.Attendees)
	e.Participants = slices.Clone(e.Participants)
	e.Metadata = maps.Clone(e.Metadata)
	e.Answers = maps.Clone(e.Answers)
	if e.RescheduledFrom != nil {
		t := *e.RescheduledFrom
		e.RescheduledFrom = &t
	}
	return e
}

// Occurrence represents a concrete instance of an Event within a time range.
type Occurrence struct {
	EventID    string    `json:"event_id"`
	CalendarID string    `json:"calendar_id"`
	Title      string    `json:"title"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
}
