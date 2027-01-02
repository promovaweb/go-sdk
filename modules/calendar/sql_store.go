package calendar

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrNilDB is returned when NewSQLStore is called with a nil *sql.DB.
var ErrNilDB = errors.New("calendar: sql db is nil")

var (
	_ Store             = (*SQLStore)(nil)
	_ CalendarStore     = (*SQLStore)(nil)
	_ BlockStore        = (*SQLStore)(nil)
	_ EventTypeStore    = (*SQLStore)(nil)
	_ HoldStore         = (*SQLStore)(nil)
	_ DateOverrideStore = (*SQLStore)(nil)
	_ ReminderStore     = (*SQLStore)(nil)
)

// SQLOption configures a SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
// PostgreSQL $1, $2, ... numbered parameters.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implements Store and all optional calendar store extensions over
// *sql.DB using standard SQL with zero CGO.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore constructs a SQLStore backed by db.
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	s := &SQLStore{db: db}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

func (s *SQLStore) q(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

// --- Store (Events) ---

// Create inserts a new event in the tenant's namespace.
func (s *SQLStore) Create(ctx context.Context, ev Event) error {
	recJSON, attJSON, partJSON, ansJSON, metaJSON, err := marshalEventJSON(ev)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO events (
			id, tenant_id, calendar_id, title, description, location, meeting_url,
			starts_at, ends_at, all_day, recurrence_json, attendees_json, participants_json,
			price_cents, currency, external_id, external_source, busy, status,
			event_type_id, attendance_status, rescheduled_from, cancel_reason,
			answers_json, created_by, metadata_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		ev.ID, ev.TenantID, ev.CalendarID, ev.Title, ev.Description, ev.Location, ev.MeetingURL,
		ev.StartsAt, ev.EndsAt, ev.AllDay, recJSON, attJSON, partJSON,
		ev.PriceCents, ev.Currency, ev.ExternalID, ev.ExternalSource, ev.Busy, string(ev.Status),
		ev.EventTypeID, string(ev.AttendanceStatus), ev.RescheduledFrom, ev.CancelReason,
		ansJSON, ev.CreatedBy, metaJSON,
	)
	return err
}

// Get retrieves an event by ID within tenantID.
func (s *SQLStore) Get(ctx context.Context, tenantID, eventID string) (Event, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, calendar_id, title, description, location, meeting_url,
		       starts_at, ends_at, all_day, recurrence_json, attendees_json, participants_json,
		       price_cents, currency, external_id, external_source, busy, status,
		       event_type_id, attendance_status, rescheduled_from, cancel_reason,
		       answers_json, created_by, metadata_json
		FROM events
		WHERE tenant_id = ? AND id = ?
	`), tenantID, eventID)
	ev, err := scanEvent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Event{}, ErrNotFound
		}
		return Event{}, err
	}
	return ev, nil
}

// Update replaces an existing event within tenantID.
func (s *SQLStore) Update(ctx context.Context, ev Event) error {
	recJSON, attJSON, partJSON, ansJSON, metaJSON, err := marshalEventJSON(ev)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE events
		SET calendar_id = ?, title = ?, description = ?, location = ?, meeting_url = ?,
		    starts_at = ?, ends_at = ?, all_day = ?, recurrence_json = ?, attendees_json = ?,
		    participants_json = ?, price_cents = ?, currency = ?, external_id = ?, external_source = ?,
		    busy = ?, status = ?, event_type_id = ?, attendance_status = ?, rescheduled_from = ?,
		    cancel_reason = ?, answers_json = ?, created_by = ?, metadata_json = ?
		WHERE tenant_id = ? AND id = ?
	`),
		ev.CalendarID, ev.Title, ev.Description, ev.Location, ev.MeetingURL,
		ev.StartsAt, ev.EndsAt, ev.AllDay, recJSON, attJSON,
		partJSON, ev.PriceCents, ev.Currency, ev.ExternalID, ev.ExternalSource,
		ev.Busy, string(ev.Status), ev.EventTypeID, string(ev.AttendanceStatus), ev.RescheduledFrom,
		ev.CancelReason, ansJSON, ev.CreatedBy, metaJSON,
		ev.TenantID, ev.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes an event by ID within tenantID.
func (s *SQLStore) Delete(ctx context.Context, tenantID, eventID string) error {
	res, err := s.db.ExecContext(ctx, s.q(`DELETE FROM events WHERE tenant_id = ? AND id = ?`), tenantID, eventID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListByCalendar returns all events for calendarID within tenantID.
func (s *SQLStore) ListByCalendar(ctx context.Context, tenantID, calendarID string) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, calendar_id, title, description, location, meeting_url,
		       starts_at, ends_at, all_day, recurrence_json, attendees_json, participants_json,
		       price_cents, currency, external_id, external_source, busy, status,
		       event_type_id, attendance_status, rescheduled_from, cancel_reason,
		       answers_json, created_by, metadata_json
		FROM events
		WHERE tenant_id = ? AND calendar_id = ?
		ORDER BY starts_at ASC, id ASC
	`), tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Event
	for rows.Next() {
		ev, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// --- CalendarStore ---

// CreateCalendar inserts a calendar into the tenant's namespace.
func (s *SQLStore) CreateCalendar(ctx context.Context, cal Calendar) error {
	whJSON, err := json.Marshal(cal.WorkingHours)
	if err != nil {
		return fmt.Errorf("calendar: marshal working_hours: %w", err)
	}
	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO calendars (
			id, tenant_id, name, timezone, owner_id, color,
			default_slot_minutes, buffer_before_ns, buffer_after_ns, working_hours_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		cal.ID, cal.TenantID, cal.Name, cal.Timezone, cal.OwnerID, cal.Color,
		cal.DefaultSlotMinutes, int64(cal.BufferBefore), int64(cal.BufferAfter), string(whJSON),
	)
	return err
}

// GetCalendar retrieves a calendar by ID within tenantID.
func (s *SQLStore) GetCalendar(ctx context.Context, tenantID, calendarID string) (Calendar, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, timezone, owner_id, color,
		       default_slot_minutes, buffer_before_ns, buffer_after_ns, working_hours_json
		FROM calendars
		WHERE tenant_id = ? AND id = ?
	`), tenantID, calendarID)
	cal, err := scanCalendar(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Calendar{}, ErrCalendarNotFound
		}
		return Calendar{}, err
	}
	return cal, nil
}

// ListCalendars returns all calendars for tenantID ordered by ID.
func (s *SQLStore) ListCalendars(ctx context.Context, tenantID string) ([]Calendar, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, name, timezone, owner_id, color,
		       default_slot_minutes, buffer_before_ns, buffer_after_ns, working_hours_json
		FROM calendars
		WHERE tenant_id = ?
		ORDER BY id ASC
	`), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Calendar
	for rows.Next() {
		cal, err := scanCalendar(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, cal)
	}
	return out, rows.Err()
}

// UpdateCalendar updates an existing calendar within tenantID.
func (s *SQLStore) UpdateCalendar(ctx context.Context, cal Calendar) error {
	whJSON, err := json.Marshal(cal.WorkingHours)
	if err != nil {
		return fmt.Errorf("calendar: marshal working_hours: %w", err)
	}
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE calendars
		SET name = ?, timezone = ?, owner_id = ?, color = ?,
		    default_slot_minutes = ?, buffer_before_ns = ?, buffer_after_ns = ?, working_hours_json = ?
		WHERE tenant_id = ? AND id = ?
	`),
		cal.Name, cal.Timezone, cal.OwnerID, cal.Color,
		cal.DefaultSlotMinutes, int64(cal.BufferBefore), int64(cal.BufferAfter), string(whJSON),
		cal.TenantID, cal.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrCalendarNotFound
	}
	return nil
}

// DeleteCalendar removes a calendar by ID within tenantID.
func (s *SQLStore) DeleteCalendar(ctx context.Context, tenantID, calendarID string) error {
	res, err := s.db.ExecContext(ctx, s.q(`DELETE FROM calendars WHERE tenant_id = ? AND id = ?`), tenantID, calendarID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrCalendarNotFound
	}
	return nil
}

// --- BlockStore ---

// AddBlock inserts an availability block into the tenant's namespace.
func (s *SQLStore) AddBlock(ctx context.Context, block AvailabilityBlock) error {
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO availability_blocks (id, tenant_id, calendar_id, kind, starts_at, ends_at, reason)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`), block.ID, block.TenantID, block.CalendarID, string(block.Kind), block.Start, block.End, block.Reason)
	return err
}

// ListBlocks returns all availability blocks for calendarID within tenantID.
func (s *SQLStore) ListBlocks(ctx context.Context, tenantID, calendarID string) ([]AvailabilityBlock, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, calendar_id, kind, starts_at, ends_at, reason
		FROM availability_blocks
		WHERE tenant_id = ? AND calendar_id = ?
		ORDER BY starts_at ASC, id ASC
	`), tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []AvailabilityBlock
	for rows.Next() {
		var b AvailabilityBlock
		var kind string
		if err := rows.Scan(&b.ID, &b.TenantID, &b.CalendarID, &kind, &b.Start, &b.End, &b.Reason); err != nil {
			return nil, err
		}
		b.Kind = BlockKind(kind)
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBlock removes an availability block by ID within tenantID.
func (s *SQLStore) DeleteBlock(ctx context.Context, tenantID, blockID string) error {
	res, err := s.db.ExecContext(ctx, s.q(`DELETE FROM availability_blocks WHERE tenant_id = ? AND id = ?`), tenantID, blockID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- EventTypeStore ---

// CreateEventType inserts a new EventType in the tenant's namespace.
func (s *SQLStore) CreateEventType(ctx context.Context, et EventType) error {
	qJSON, rJSON, err := marshalEventTypeJSON(et)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO event_types (
			id, tenant_id, calendar_id, slug, name, description,
			duration_ns, slot_interval_ns, buffer_before_ns, buffer_after_ns, min_notice_ns,
			max_advance_days, max_bookings_per_day, max_bookings_per_week, max_seats,
			requires_confirmation, price_cents, currency, questions_json, default_reminders_json,
			cancellation_min_notice_ns, active
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		et.ID, et.TenantID, et.CalendarID, et.Slug, et.Name, et.Description,
		int64(et.Duration), int64(et.SlotInterval), int64(et.BufferBefore), int64(et.BufferAfter), int64(et.MinNotice),
		et.MaxAdvanceDays, et.MaxBookingsPerDay, et.MaxBookingsPerWeek, et.MaxSeats,
		et.RequiresConfirmation, et.PriceCents, et.Currency, qJSON, rJSON,
		int64(et.CancellationMinNotice), et.Active,
	)
	return err
}

// GetEventType retrieves an EventType by ID within tenantID.
func (s *SQLStore) GetEventType(ctx context.Context, tenantID, eventTypeID string) (EventType, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, calendar_id, slug, name, description,
		       duration_ns, slot_interval_ns, buffer_before_ns, buffer_after_ns, min_notice_ns,
		       max_advance_days, max_bookings_per_day, max_bookings_per_week, max_seats,
		       requires_confirmation, price_cents, currency, questions_json, default_reminders_json,
		       cancellation_min_notice_ns, active
		FROM event_types
		WHERE tenant_id = ? AND id = ?
	`), tenantID, eventTypeID)
	et, err := scanEventType(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EventType{}, ErrEventTypeNotFound
		}
		return EventType{}, err
	}
	return et, nil
}

// GetEventTypeBySlug retrieves an EventType by slug within tenantID.
func (s *SQLStore) GetEventTypeBySlug(ctx context.Context, tenantID, slug string) (EventType, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, calendar_id, slug, name, description,
		       duration_ns, slot_interval_ns, buffer_before_ns, buffer_after_ns, min_notice_ns,
		       max_advance_days, max_bookings_per_day, max_bookings_per_week, max_seats,
		       requires_confirmation, price_cents, currency, questions_json, default_reminders_json,
		       cancellation_min_notice_ns, active
		FROM event_types
		WHERE tenant_id = ? AND slug = ?
	`), tenantID, slug)
	et, err := scanEventType(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EventType{}, ErrEventTypeNotFound
		}
		return EventType{}, err
	}
	return et, nil
}

// ListEventTypes returns EventTypes in tenantID, optionally filtered by calendarID.
func (s *SQLStore) ListEventTypes(ctx context.Context, tenantID, calendarID string) ([]EventType, error) {
	var rows *sql.Rows
	var err error
	if calendarID != "" {
		rows, err = s.db.QueryContext(ctx, s.q(`
			SELECT id, tenant_id, calendar_id, slug, name, description,
			       duration_ns, slot_interval_ns, buffer_before_ns, buffer_after_ns, min_notice_ns,
			       max_advance_days, max_bookings_per_day, max_bookings_per_week, max_seats,
			       requires_confirmation, price_cents, currency, questions_json, default_reminders_json,
			       cancellation_min_notice_ns, active
			FROM event_types
			WHERE tenant_id = ? AND calendar_id = ?
			ORDER BY id ASC
		`), tenantID, calendarID)
	} else {
		rows, err = s.db.QueryContext(ctx, s.q(`
			SELECT id, tenant_id, calendar_id, slug, name, description,
			       duration_ns, slot_interval_ns, buffer_before_ns, buffer_after_ns, min_notice_ns,
			       max_advance_days, max_bookings_per_day, max_bookings_per_week, max_seats,
			       requires_confirmation, price_cents, currency, questions_json, default_reminders_json,
			       cancellation_min_notice_ns, active
			FROM event_types
			WHERE tenant_id = ?
			ORDER BY id ASC
		`), tenantID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []EventType
	for rows.Next() {
		et, err := scanEventType(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, et)
	}
	return out, rows.Err()
}

// UpdateEventType updates an existing EventType within tenantID.
func (s *SQLStore) UpdateEventType(ctx context.Context, et EventType) error {
	qJSON, rJSON, err := marshalEventTypeJSON(et)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE event_types
		SET calendar_id = ?, slug = ?, name = ?, description = ?,
		    duration_ns = ?, slot_interval_ns = ?, buffer_before_ns = ?, buffer_after_ns = ?, min_notice_ns = ?,
		    max_advance_days = ?, max_bookings_per_day = ?, max_bookings_per_week = ?, max_seats = ?,
		    requires_confirmation = ?, price_cents = ?, currency = ?, questions_json = ?, default_reminders_json = ?,
		    cancellation_min_notice_ns = ?, active = ?
		WHERE tenant_id = ? AND id = ?
	`),
		et.CalendarID, et.Slug, et.Name, et.Description,
		int64(et.Duration), int64(et.SlotInterval), int64(et.BufferBefore), int64(et.BufferAfter), int64(et.MinNotice),
		et.MaxAdvanceDays, et.MaxBookingsPerDay, et.MaxBookingsPerWeek, et.MaxSeats,
		et.RequiresConfirmation, et.PriceCents, et.Currency, qJSON, rJSON,
		int64(et.CancellationMinNotice), et.Active,
		et.TenantID, et.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrEventTypeNotFound
	}
	return nil
}

// DeleteEventType removes an EventType by ID within tenantID.
func (s *SQLStore) DeleteEventType(ctx context.Context, tenantID, eventTypeID string) error {
	res, err := s.db.ExecContext(ctx, s.q(`DELETE FROM event_types WHERE tenant_id = ? AND id = ?`), tenantID, eventTypeID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrEventTypeNotFound
	}
	return nil
}

// --- HoldStore ---

// CreateHold inserts a SlotHold in the tenant's namespace.
func (s *SQLStore) CreateHold(ctx context.Context, hold SlotHold) error {
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO slot_holds (
			id, tenant_id, calendar_id, event_type_id, held_by,
			starts_at, ends_at, expires_at, confirmed_event_id, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		hold.ID, hold.TenantID, hold.CalendarID, hold.EventTypeID, hold.HeldBy,
		hold.StartsAt, hold.EndsAt, hold.ExpiresAt, hold.ConfirmedEventID, hold.CreatedAt,
	)
	return err
}

// GetHold retrieves a SlotHold by ID within tenantID.
func (s *SQLStore) GetHold(ctx context.Context, tenantID, holdID string) (SlotHold, error) {
	var h SlotHold
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, calendar_id, event_type_id, held_by,
		       starts_at, ends_at, expires_at, confirmed_event_id, created_at
		FROM slot_holds
		WHERE tenant_id = ? AND id = ?
	`), tenantID, holdID).Scan(
		&h.ID, &h.TenantID, &h.CalendarID, &h.EventTypeID, &h.HeldBy,
		&h.StartsAt, &h.EndsAt, &h.ExpiresAt, &h.ConfirmedEventID, &h.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SlotHold{}, ErrHoldNotFound
		}
		return SlotHold{}, err
	}
	return h, nil
}

// UpdateHold updates an existing SlotHold within tenantID.
func (s *SQLStore) UpdateHold(ctx context.Context, hold SlotHold) error {
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE slot_holds
		SET calendar_id = ?, event_type_id = ?, held_by = ?,
		    starts_at = ?, ends_at = ?, expires_at = ?, confirmed_event_id = ?
		WHERE tenant_id = ? AND id = ?
	`),
		hold.CalendarID, hold.EventTypeID, hold.HeldBy,
		hold.StartsAt, hold.EndsAt, hold.ExpiresAt, hold.ConfirmedEventID,
		hold.TenantID, hold.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrHoldNotFound
	}
	return nil
}

// DeleteHold removes a SlotHold by ID within tenantID.
func (s *SQLStore) DeleteHold(ctx context.Context, tenantID, holdID string) error {
	res, err := s.db.ExecContext(ctx, s.q(`DELETE FROM slot_holds WHERE tenant_id = ? AND id = ?`), tenantID, holdID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrHoldNotFound
	}
	return nil
}

// ListHoldsByCalendar returns all SlotHolds for calendarID within tenantID.
func (s *SQLStore) ListHoldsByCalendar(ctx context.Context, tenantID, calendarID string) ([]SlotHold, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, calendar_id, event_type_id, held_by,
		       starts_at, ends_at, expires_at, confirmed_event_id, created_at
		FROM slot_holds
		WHERE tenant_id = ? AND calendar_id = ?
		ORDER BY starts_at ASC, id ASC
	`), tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SlotHold
	for rows.Next() {
		var h SlotHold
		if err := rows.Scan(
			&h.ID, &h.TenantID, &h.CalendarID, &h.EventTypeID, &h.HeldBy,
			&h.StartsAt, &h.EndsAt, &h.ExpiresAt, &h.ConfirmedEventID, &h.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// --- DateOverrideStore ---

// SetDateOverride upserts a DateOverride for (calendarID, date) within tenantID.
func (s *SQLStore) SetDateOverride(ctx context.Context, override DateOverride) error {
	winJSON, err := json.Marshal(override.Windows)
	if err != nil {
		return fmt.Errorf("calendar: marshal override windows: %w", err)
	}
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE date_overrides
		SET closed = ?, windows_json = ?, reason = ?
		WHERE tenant_id = ? AND calendar_id = ? AND override_date = ?
	`), override.Closed, string(winJSON), override.Reason, override.TenantID, override.CalendarID, override.Date)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n > 0 {
		return nil
	}
	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO date_overrides (id, tenant_id, calendar_id, override_date, closed, windows_json, reason)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`), override.ID, override.TenantID, override.CalendarID, override.Date, override.Closed, string(winJSON), override.Reason)
	return err
}

// ListDateOverrides returns all DateOverrides for calendarID within tenantID.
func (s *SQLStore) ListDateOverrides(ctx context.Context, tenantID, calendarID string) ([]DateOverride, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, calendar_id, override_date, closed, windows_json, reason
		FROM date_overrides
		WHERE tenant_id = ? AND calendar_id = ?
		ORDER BY override_date ASC
	`), tenantID, calendarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DateOverride
	for rows.Next() {
		var o DateOverride
		var winJSON string
		if err := rows.Scan(&o.ID, &o.TenantID, &o.CalendarID, &o.Date, &o.Closed, &winJSON, &o.Reason); err != nil {
			return nil, err
		}
		if winJSON != "" && winJSON != "null" && winJSON != "[]" {
			_ = json.Unmarshal([]byte(winJSON), &o.Windows)
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// DeleteDateOverride removes a DateOverride for (calendarID, date) within tenantID.
func (s *SQLStore) DeleteDateOverride(ctx context.Context, tenantID, calendarID, date string) error {
	res, err := s.db.ExecContext(ctx, s.q(`
		DELETE FROM date_overrides
		WHERE tenant_id = ? AND calendar_id = ? AND override_date = ?
	`), tenantID, calendarID, date)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- ReminderStore ---

// CreateReminder inserts a ScheduledReminder in the tenant's namespace.
func (s *SQLStore) CreateReminder(ctx context.Context, reminder ScheduledReminder) error {
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO reminders (id, tenant_id, event_id, channel, fire_at, sent_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`), reminder.ID, reminder.TenantID, reminder.EventID, reminder.Channel, reminder.FireAt, reminder.SentAt)
	return err
}

// UpdateReminder updates an existing ScheduledReminder within tenantID.
func (s *SQLStore) UpdateReminder(ctx context.Context, reminder ScheduledReminder) error {
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE reminders
		SET event_id = ?, channel = ?, fire_at = ?, sent_at = ?
		WHERE tenant_id = ? AND id = ?
	`), reminder.EventID, reminder.Channel, reminder.FireAt, reminder.SentAt, reminder.TenantID, reminder.ID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListReminders returns all ScheduledReminders in tenantID ordered by FireAt then ID.
func (s *SQLStore) ListReminders(ctx context.Context, tenantID string) ([]ScheduledReminder, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, event_id, channel, fire_at, sent_at
		FROM reminders
		WHERE tenant_id = ?
		ORDER BY fire_at ASC, id ASC
	`), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ScheduledReminder
	for rows.Next() {
		var r ScheduledReminder
		var sentAt sql.NullTime
		if err := rows.Scan(&r.ID, &r.TenantID, &r.EventID, &r.Channel, &r.FireAt, &sentAt); err != nil {
			return nil, err
		}
		if sentAt.Valid {
			t := sentAt.Time
			r.SentAt = &t
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- JSON & Scan helpers ---

type sqlScanner interface {
	Scan(dest ...any) error
}

func marshalEventJSON(ev Event) (recJSON, attJSON, partJSON, ansJSON, metaJSON string, err error) {
	r, err := json.Marshal(ev.Recurrence)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("calendar: marshal recurrence: %w", err)
	}
	a, err := json.Marshal(ev.Attendees)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("calendar: marshal attendees: %w", err)
	}
	p, err := json.Marshal(ev.Participants)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("calendar: marshal participants: %w", err)
	}
	ans, err := json.Marshal(ev.Answers)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("calendar: marshal answers: %w", err)
	}
	m, err := json.Marshal(ev.Metadata)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("calendar: marshal metadata: %w", err)
	}
	return string(r), string(a), string(p), string(ans), string(m), nil
}

func scanEvent(sc sqlScanner) (Event, error) {
	var ev Event
	var recJSON, attJSON, partJSON, ansJSON, metaJSON string
	var status, attendance string
	var rescheduledFrom sql.NullTime
	err := sc.Scan(
		&ev.ID, &ev.TenantID, &ev.CalendarID, &ev.Title, &ev.Description, &ev.Location, &ev.MeetingURL,
		&ev.StartsAt, &ev.EndsAt, &ev.AllDay, &recJSON, &attJSON, &partJSON,
		&ev.PriceCents, &ev.Currency, &ev.ExternalID, &ev.ExternalSource, &ev.Busy, &status,
		&ev.EventTypeID, &attendance, &rescheduledFrom, &ev.CancelReason,
		&ansJSON, &ev.CreatedBy, &metaJSON,
	)
	if err != nil {
		return Event{}, err
	}
	ev.Status = EventStatus(status)
	ev.AttendanceStatus = AttendanceStatus(attendance)
	if rescheduledFrom.Valid {
		t := rescheduledFrom.Time
		ev.RescheduledFrom = &t
	}
	if recJSON != "" && recJSON != "null" {
		var rec Recurrence
		if err := json.Unmarshal([]byte(recJSON), &rec); err == nil {
			ev.Recurrence = &rec
		}
	}
	if attJSON != "" && attJSON != "null" && attJSON != "[]" {
		_ = json.Unmarshal([]byte(attJSON), &ev.Attendees)
	}
	if partJSON != "" && partJSON != "null" && partJSON != "[]" {
		_ = json.Unmarshal([]byte(partJSON), &ev.Participants)
	}
	if ansJSON != "" && ansJSON != "null" && ansJSON != "{}" {
		_ = json.Unmarshal([]byte(ansJSON), &ev.Answers)
	}
	if metaJSON != "" && metaJSON != "null" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &ev.Metadata)
	}
	return ev, nil
}

func scanCalendar(sc sqlScanner) (Calendar, error) {
	var cal Calendar
	var bufBefore, bufAfter int64
	var whJSON string
	err := sc.Scan(
		&cal.ID, &cal.TenantID, &cal.Name, &cal.Timezone, &cal.OwnerID, &cal.Color,
		&cal.DefaultSlotMinutes, &bufBefore, &bufAfter, &whJSON,
	)
	if err != nil {
		return Calendar{}, err
	}
	cal.BufferBefore = time.Duration(bufBefore)
	cal.BufferAfter = time.Duration(bufAfter)
	if whJSON != "" && whJSON != "null" && whJSON != "{}" {
		_ = json.Unmarshal([]byte(whJSON), &cal.WorkingHours)
	}
	return cal, nil
}

func marshalEventTypeJSON(et EventType) (qJSON, rJSON string, err error) {
	q, err := json.Marshal(et.Questions)
	if err != nil {
		return "", "", fmt.Errorf("calendar: marshal questions: %w", err)
	}
	r, err := json.Marshal(et.DefaultReminders)
	if err != nil {
		return "", "", fmt.Errorf("calendar: marshal default_reminders: %w", err)
	}
	return string(q), string(r), nil
}

func scanEventType(sc sqlScanner) (EventType, error) {
	var et EventType
	var dur, slotInt, bufBefore, bufAfter, minNotice, cancelNotice int64
	var qJSON, rJSON string
	err := sc.Scan(
		&et.ID, &et.TenantID, &et.CalendarID, &et.Slug, &et.Name, &et.Description,
		&dur, &slotInt, &bufBefore, &bufAfter, &minNotice,
		&et.MaxAdvanceDays, &et.MaxBookingsPerDay, &et.MaxBookingsPerWeek, &et.MaxSeats,
		&et.RequiresConfirmation, &et.PriceCents, &et.Currency, &qJSON, &rJSON,
		&cancelNotice, &et.Active,
	)
	if err != nil {
		return EventType{}, err
	}
	et.Duration = time.Duration(dur)
	et.SlotInterval = time.Duration(slotInt)
	et.BufferBefore = time.Duration(bufBefore)
	et.BufferAfter = time.Duration(bufAfter)
	et.MinNotice = time.Duration(minNotice)
	et.CancellationMinNotice = time.Duration(cancelNotice)
	if qJSON != "" && qJSON != "null" && qJSON != "[]" {
		_ = json.Unmarshal([]byte(qJSON), &et.Questions)
	}
	if rJSON != "" && rJSON != "null" && rJSON != "[]" {
		_ = json.Unmarshal([]byte(rJSON), &et.DefaultReminders)
	}
	return et, nil
}
