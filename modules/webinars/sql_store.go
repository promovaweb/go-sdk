package webinars

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLOption configura o SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders habilita placeholders numerados ($1, $2, ...) para PostgreSQL.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implementa Store sobre *sql.DB (zero CGO, compatível com SQLite e PostgreSQL).
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore cria um SQLStore a partir de *sql.DB.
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

func (s *SQLStore) rebind(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&b, "$%d", idx)
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func marshalJSON(v any, fallback string) string {
	if v == nil {
		return fallback
	}
	b, err := json.Marshal(v)
	if err != nil || string(b) == "null" {
		return fallback
	}
	return string(b)
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

func timePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
}

func (s *SQLStore) CreateSeries(ctx context.Context, sr Series) error {
	q := s.rebind(`INSERT INTO webinar_series (
		id, tenant_id, slug, title, description, cover_url, metadata_json, created_by, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err := s.db.ExecContext(ctx, q,
		sr.ID, sr.TenantID, sr.Slug, sr.Title, sr.Description, sr.CoverURL,
		marshalJSON(sr.Metadata, "{}"), sr.CreatedBy, sr.CreatedAt.UTC(), sr.UpdatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetSeries(ctx context.Context, tenantID, seriesID string) (Series, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, title, description, cover_url, metadata_json, created_by, created_at, updated_at
		FROM webinar_series WHERE tenant_id = ? AND id = ?`)
	var sr Series
	var metaJSON string
	err := s.db.QueryRowContext(ctx, q, tenantID, seriesID).Scan(
		&sr.ID, &sr.TenantID, &sr.Slug, &sr.Title, &sr.Description, &sr.CoverURL,
		&metaJSON, &sr.CreatedBy, &sr.CreatedAt, &sr.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Series{}, ErrNotFound
	}
	if err != nil {
		return Series{}, err
	}
	_ = json.Unmarshal([]byte(metaJSON), &sr.Metadata)
	return sr, nil
}

func (s *SQLStore) ListSeries(ctx context.Context, tenantID string) ([]Series, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, title, description, cover_url, metadata_json, created_by, created_at, updated_at
		FROM webinar_series WHERE tenant_id = ? ORDER BY created_at ASC, id ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Series
	for rows.Next() {
		var sr Series
		var metaJSON string
		if err := rows.Scan(
			&sr.ID, &sr.TenantID, &sr.Slug, &sr.Title, &sr.Description, &sr.CoverURL,
			&metaJSON, &sr.CreatedBy, &sr.CreatedAt, &sr.UpdatedAt,
		); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(metaJSON), &sr.Metadata)
		out = append(out, sr)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateWebinar(ctx context.Context, w Webinar) error {
	q := s.rebind(`INSERT INTO webinars (
		id, tenant_id, slug, series_id, title, subtitle, description, cover_url, thumbnail_url,
		timezone, starts_at, ends_at, status, capacity, price_cents, currency,
		hosts_json, materials_json, registration_url, live_url, replay_url, expired_url,
		live_redirect_at, replay_redirect_at, replay_expires_at, reminders_json, metadata_json,
		created_by, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err := s.db.ExecContext(ctx, q,
		w.ID, w.TenantID, w.Slug, w.SeriesID, w.Title, w.Subtitle, w.Description, w.CoverURL, w.ThumbnailURL,
		w.Timezone, w.StartsAt.UTC(), w.EndsAt.UTC(), string(w.Status), w.Capacity, w.PriceCents, w.Currency,
		marshalJSON(w.Hosts, "[]"), marshalJSON(w.Materials, "[]"),
		w.RegistrationURL, w.LiveURL, w.ReplayURL, w.ExpiredURL,
		nullTime(w.LiveRedirectAt), nullTime(w.ReplayRedirectAt), nullTime(w.ReplayExpiresAt),
		marshalJSON(w.Reminders, "[]"), marshalJSON(w.Metadata, "{}"),
		w.CreatedBy, w.CreatedAt.UTC(), w.UpdatedAt.UTC(),
	)
	return err
}

func scanWebinar(scanner interface{ Scan(dest ...any) error }) (Webinar, error) {
	var w Webinar
	var status, hostsJSON, materialsJSON, remindersJSON, metaJSON string
	var liveAt, replayAt, replayExp sql.NullTime
	err := scanner.Scan(
		&w.ID, &w.TenantID, &w.Slug, &w.SeriesID, &w.Title, &w.Subtitle, &w.Description, &w.CoverURL, &w.ThumbnailURL,
		&w.Timezone, &w.StartsAt, &w.EndsAt, &status, &w.Capacity, &w.PriceCents, &w.Currency,
		&hostsJSON, &materialsJSON, &w.RegistrationURL, &w.LiveURL, &w.ReplayURL, &w.ExpiredURL,
		&liveAt, &replayAt, &replayExp, &remindersJSON, &metaJSON,
		&w.CreatedBy, &w.CreatedAt, &w.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Webinar{}, ErrNotFound
	}
	if err != nil {
		return Webinar{}, err
	}
	w.Status = WebinarStatus(status)
	w.LiveRedirectAt = timePtr(liveAt)
	w.ReplayRedirectAt = timePtr(replayAt)
	w.ReplayExpiresAt = timePtr(replayExp)
	_ = json.Unmarshal([]byte(hostsJSON), &w.Hosts)
	_ = json.Unmarshal([]byte(materialsJSON), &w.Materials)
	_ = json.Unmarshal([]byte(remindersJSON), &w.Reminders)
	_ = json.Unmarshal([]byte(metaJSON), &w.Metadata)
	return w, nil
}

const webinarColumns = `id, tenant_id, slug, series_id, title, subtitle, description, cover_url, thumbnail_url,
	timezone, starts_at, ends_at, status, capacity, price_cents, currency,
	hosts_json, materials_json, registration_url, live_url, replay_url, expired_url,
	live_redirect_at, replay_redirect_at, replay_expires_at, reminders_json, metadata_json,
	created_by, created_at, updated_at`

func (s *SQLStore) GetWebinar(ctx context.Context, tenantID, webinarID string) (Webinar, error) {
	q := s.rebind(`SELECT ` + webinarColumns + ` FROM webinars WHERE tenant_id = ? AND id = ?`)
	return scanWebinar(s.db.QueryRowContext(ctx, q, tenantID, webinarID))
}

func (s *SQLStore) GetWebinarBySlug(ctx context.Context, tenantID, slug string) (Webinar, error) {
	q := s.rebind(`SELECT ` + webinarColumns + ` FROM webinars WHERE tenant_id = ? AND slug = ?`)
	return scanWebinar(s.db.QueryRowContext(ctx, q, tenantID, slug))
}

func (s *SQLStore) UpdateWebinar(ctx context.Context, w Webinar) error {
	q := s.rebind(`UPDATE webinars SET
		title = ?, subtitle = ?, description = ?, cover_url = ?, thumbnail_url = ?,
		timezone = ?, starts_at = ?, ends_at = ?, status = ?, capacity = ?, price_cents = ?, currency = ?,
		hosts_json = ?, materials_json = ?, registration_url = ?, live_url = ?, replay_url = ?, expired_url = ?,
		live_redirect_at = ?, replay_redirect_at = ?, replay_expires_at = ?, reminders_json = ?, metadata_json = ?,
		updated_at = ?
		WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q,
		w.Title, w.Subtitle, w.Description, w.CoverURL, w.ThumbnailURL,
		w.Timezone, w.StartsAt.UTC(), w.EndsAt.UTC(), string(w.Status), w.Capacity, w.PriceCents, w.Currency,
		marshalJSON(w.Hosts, "[]"), marshalJSON(w.Materials, "[]"),
		w.RegistrationURL, w.LiveURL, w.ReplayURL, w.ExpiredURL,
		nullTime(w.LiveRedirectAt), nullTime(w.ReplayRedirectAt), nullTime(w.ReplayExpiresAt),
		marshalJSON(w.Reminders, "[]"), marshalJSON(w.Metadata, "{}"),
		w.UpdatedAt.UTC(), w.TenantID, w.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListWebinars(ctx context.Context, tenantID string, filter ListWebinarsFilter) ([]Webinar, error) {
	var b strings.Builder
	b.WriteString("SELECT " + webinarColumns + " FROM webinars WHERE tenant_id = ?")
	args := []any{tenantID}
	if filter.SeriesID != "" {
		b.WriteString(" AND series_id = ?")
		args = append(args, filter.SeriesID)
	}
	if filter.Status != "" {
		b.WriteString(" AND status = ?")
		args = append(args, string(filter.Status))
	}
	b.WriteString(" ORDER BY starts_at ASC, id ASC")

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Webinar
	for rows.Next() {
		w, err := scanWebinar(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

const registrationColumns = `id, tenant_id, webinar_id, series_id, status, email, name, phone, contact_id,
	utm_source, utm_medium, utm_campaign, answers_json, paid_cents,
	checked_in_at, replay_viewed_at, watch_seconds, created_at, updated_at`

func scanRegistration(scanner interface{ Scan(dest ...any) error }) (Registration, error) {
	var r Registration
	var status, answersJSON string
	var checkedIn, replayViewed sql.NullTime
	err := scanner.Scan(
		&r.ID, &r.TenantID, &r.WebinarID, &r.SeriesID, &status, &r.Email, &r.Name, &r.Phone, &r.ContactID,
		&r.UTMSource, &r.UTMMedium, &r.UTMCampaign, &answersJSON, &r.PaidCents,
		&checkedIn, &replayViewed, &r.WatchSeconds, &r.CreatedAt, &r.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Registration{}, ErrNotFound
	}
	if err != nil {
		return Registration{}, err
	}
	r.Status = RegistrationStatus(status)
	r.CheckedInAt = timePtr(checkedIn)
	r.ReplayViewedAt = timePtr(replayViewed)
	_ = json.Unmarshal([]byte(answersJSON), &r.Answers)
	return r, nil
}

func (s *SQLStore) CreateRegistration(ctx context.Context, r Registration) error {
	q := s.rebind(`INSERT INTO webinar_registrations (
		` + registrationColumns + `
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err := s.db.ExecContext(ctx, q,
		r.ID, r.TenantID, r.WebinarID, r.SeriesID, string(r.Status), r.Email, r.Name, r.Phone, r.ContactID,
		r.UTMSource, r.UTMMedium, r.UTMCampaign, marshalJSON(r.Answers, "{}"), r.PaidCents,
		nullTime(r.CheckedInAt), nullTime(r.ReplayViewedAt), r.WatchSeconds,
		r.CreatedAt.UTC(), r.UpdatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetRegistration(ctx context.Context, tenantID, registrationID string) (Registration, error) {
	q := s.rebind(`SELECT ` + registrationColumns + ` FROM webinar_registrations WHERE tenant_id = ? AND id = ?`)
	return scanRegistration(s.db.QueryRowContext(ctx, q, tenantID, registrationID))
}

func (s *SQLStore) GetRegistrationByEmail(ctx context.Context, tenantID, webinarID, email string) (Registration, error) {
	q := s.rebind(`SELECT ` + registrationColumns + ` FROM webinar_registrations WHERE tenant_id = ? AND webinar_id = ? AND email = ?`)
	return scanRegistration(s.db.QueryRowContext(ctx, q, tenantID, webinarID, email))
}

func (s *SQLStore) UpdateRegistration(ctx context.Context, r Registration) error {
	q := s.rebind(`UPDATE webinar_registrations SET
		status = ?, contact_id = ?, paid_cents = ?, checked_in_at = ?, replay_viewed_at = ?, watch_seconds = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q,
		string(r.Status), r.ContactID, r.PaidCents,
		nullTime(r.CheckedInAt), nullTime(r.ReplayViewedAt), r.WatchSeconds,
		r.UpdatedAt.UTC(), r.TenantID, r.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListRegistrations(ctx context.Context, tenantID, webinarID string, status RegistrationStatus) ([]Registration, error) {
	var b strings.Builder
	b.WriteString("SELECT " + registrationColumns + " FROM webinar_registrations WHERE tenant_id = ?")
	args := []any{tenantID}
	if webinarID != "" {
		b.WriteString(" AND webinar_id = ?")
		args = append(args, webinarID)
	}
	if status != "" {
		b.WriteString(" AND status = ?")
		args = append(args, string(status))
	}
	b.WriteString(" ORDER BY created_at ASC, id ASC")

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Registration
	for rows.Next() {
		r, err := scanRegistration(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateFeedback(ctx context.Context, f Feedback) error {
	q := s.rebind(`INSERT INTO webinar_feedbacks (
		id, tenant_id, webinar_id, registration_id, email, rating, comment, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err := s.db.ExecContext(ctx, q,
		f.ID, f.TenantID, f.WebinarID, f.RegistrationID, f.Email, f.Rating, f.Comment, f.CreatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) ListFeedbacks(ctx context.Context, tenantID, webinarID string) ([]Feedback, error) {
	q := s.rebind(`SELECT id, tenant_id, webinar_id, registration_id, email, rating, comment, created_at
		FROM webinar_feedbacks WHERE tenant_id = ? AND webinar_id = ? ORDER BY created_at ASC, id ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID, webinarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Feedback
	for rows.Next() {
		var f Feedback
		if err := rows.Scan(&f.ID, &f.TenantID, &f.WebinarID, &f.RegistrationID, &f.Email, &f.Rating, &f.Comment, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *SQLStore) HasReminderDispatch(ctx context.Context, tenantID, webinarID, reminderKey string) (bool, error) {
	q := s.rebind(`SELECT COUNT(1) FROM webinar_reminder_dispatches WHERE tenant_id = ? AND webinar_id = ? AND reminder_key = ?`)
	var count int
	if err := s.db.QueryRowContext(ctx, q, tenantID, webinarID, reminderKey).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *SQLStore) RecordReminderDispatch(ctx context.Context, d ReminderDispatch) error {
	q := s.rebind(`INSERT INTO webinar_reminder_dispatches (
		tenant_id, webinar_id, reminder_key, channel, template, scheduled_at, dispatched_at
	) VALUES (?, ?, ?, ?, ?, ?, ?)`)
	_, err := s.db.ExecContext(ctx, q,
		d.TenantID, d.WebinarID, d.ReminderKey, d.Channel, d.Template, d.ScheduledAt.UTC(), d.DispatchedAt.UTC(),
	)
	return err
}
