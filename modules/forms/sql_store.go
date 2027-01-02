package forms

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLOption configures SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders switches query placeholders from '?' to '$1, $2, ...' for PostgreSQL.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implements Store over *sql.DB without CGO, compatible with SQLite, MySQL, D1, and PostgreSQL.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore constructs a SQLStore from a non-nil *sql.DB.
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

func marshalJSON(v any, fallback string) (string, error) {
	if v == nil {
		return fallback, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	if string(b) == "null" {
		return fallback, nil
	}
	return string(b), nil
}

func nullTimeArg(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC()
}

func timePtrFromNull(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time.UTC()
	return &t
}

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate")
}

const formSelectColumns = `id, tenant_id, slug, title, description, status,
	steps_json, fields_json, max_submissions, opens_at, closes_at,
	require_auth, honeypot_field, redirect_url, thank_you_message,
	metadata_json, created_by, created_at, updated_at`

func scanFormRow(scanner interface{ Scan(dest ...any) error }) (Form, error) {
	var f Form
	var status, stepsJSON, fieldsJSON, metaJSON string
	var opensAt, closesAt sql.NullTime

	err := scanner.Scan(
		&f.ID, &f.TenantID, &f.Slug, &f.Title, &f.Description, &status,
		&stepsJSON, &fieldsJSON, &f.MaxSubmissions, &opensAt, &closesAt,
		&f.RequireAuth, &f.HoneypotField, &f.RedirectURL, &f.ThankYouMessage,
		&metaJSON, &f.CreatedBy, &f.CreatedAt, &f.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Form{}, ErrNotFound
	}
	if err != nil {
		return Form{}, err
	}
	f.Status = FormStatus(status)
	f.OpensAt = timePtrFromNull(opensAt)
	f.ClosesAt = timePtrFromNull(closesAt)
	f.CreatedAt = f.CreatedAt.UTC()
	f.UpdatedAt = f.UpdatedAt.UTC()

	if stepsJSON != "" && stepsJSON != "[]" {
		_ = json.Unmarshal([]byte(stepsJSON), &f.Steps)
	}
	if fieldsJSON != "" {
		_ = json.Unmarshal([]byte(fieldsJSON), &f.Fields)
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &f.Metadata)
	}
	return f, nil
}

// CreateForm inserts a new Form row into the forms table.
func (s *SQLStore) CreateForm(ctx context.Context, form Form) error {
	stepsJSON, err := marshalJSON(form.Steps, "[]")
	if err != nil {
		return err
	}
	fieldsJSON, err := marshalJSON(form.Fields, "[]")
	if err != nil {
		return err
	}
	metaJSON, err := marshalJSON(form.Metadata, "{}")
	if err != nil {
		return err
	}

	q := s.rebind(`INSERT INTO forms (
		` + formSelectColumns + `
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)

	_, err = s.db.ExecContext(ctx, q,
		form.ID, form.TenantID, form.Slug, form.Title, form.Description, string(form.Status),
		stepsJSON, fieldsJSON, form.MaxSubmissions, nullTimeArg(form.OpensAt), nullTimeArg(form.ClosesAt),
		form.RequireAuth, form.HoneypotField, form.RedirectURL, form.ThankYouMessage,
		metaJSON, form.CreatedBy, form.CreatedAt.UTC(), form.UpdatedAt.UTC(),
	)
	if err != nil {
		if isUniqueConstraintErr(err) {
			return fmt.Errorf("%w: duplicate slug %q", ErrValidation, form.Slug)
		}
		return err
	}
	return nil
}

// GetForm fetches a Form by (tenant_id, id).
func (s *SQLStore) GetForm(ctx context.Context, tenantID, formID string) (Form, error) {
	q := s.rebind(`SELECT ` + formSelectColumns + ` FROM forms WHERE tenant_id = ? AND id = ?`)
	return scanFormRow(s.db.QueryRowContext(ctx, q, tenantID, formID))
}

// GetFormBySlug fetches a Form by (tenant_id, slug).
func (s *SQLStore) GetFormBySlug(ctx context.Context, tenantID, slug string) (Form, error) {
	q := s.rebind(`SELECT ` + formSelectColumns + ` FROM forms WHERE tenant_id = ? AND LOWER(slug) = LOWER(?)`)
	return scanFormRow(s.db.QueryRowContext(ctx, q, tenantID, slug))
}

// UpdateForm updates an existing Form row scoped by (tenant_id, id).
func (s *SQLStore) UpdateForm(ctx context.Context, form Form) error {
	stepsJSON, err := marshalJSON(form.Steps, "[]")
	if err != nil {
		return err
	}
	fieldsJSON, err := marshalJSON(form.Fields, "[]")
	if err != nil {
		return err
	}
	metaJSON, err := marshalJSON(form.Metadata, "{}")
	if err != nil {
		return err
	}

	q := s.rebind(`UPDATE forms SET
		slug = ?, title = ?, description = ?, status = ?,
		steps_json = ?, fields_json = ?, max_submissions = ?, opens_at = ?, closes_at = ?,
		require_auth = ?, honeypot_field = ?, redirect_url = ?, thank_you_message = ?,
		metadata_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?`)

	res, err := s.db.ExecContext(ctx, q,
		form.Slug, form.Title, form.Description, string(form.Status),
		stepsJSON, fieldsJSON, form.MaxSubmissions, nullTimeArg(form.OpensAt), nullTimeArg(form.ClosesAt),
		form.RequireAuth, form.HoneypotField, form.RedirectURL, form.ThankYouMessage,
		metaJSON, form.UpdatedAt.UTC(), form.TenantID, form.ID,
	)
	if err != nil {
		if isUniqueConstraintErr(err) {
			return fmt.Errorf("%w: duplicate slug %q", ErrValidation, form.Slug)
		}
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListForms queries forms belonging to tenantID with optional filtering and pagination.
func (s *SQLStore) ListForms(ctx context.Context, tenantID string, filter ListFormsFilter) ([]Form, error) {
	var b strings.Builder
	b.WriteString("SELECT " + formSelectColumns + " FROM forms WHERE tenant_id = ?")
	args := []any{tenantID}

	if filter.Status != "" {
		b.WriteString(" AND status = ?")
		args = append(args, string(filter.Status))
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		b.WriteString(" AND (LOWER(slug) LIKE ? OR LOWER(title) LIKE ? OR LOWER(description) LIKE ?)")
		args = append(args, like, like, like)
	}
	b.WriteString(" ORDER BY created_at ASC, id ASC")

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Form
	for rows.Next() {
		f, err := scanFormRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []Form{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

const submissionSelectColumns = `id, tenant_id, form_id, submission_key, status,
	answers_json, attachments_json, total_score,
	utm_source, utm_medium, utm_campaign, referrer, ip, submitted_by, created_at`

func scanSubmissionRow(scanner interface{ Scan(dest ...any) error }) (Submission, error) {
	var sub Submission
	var status, answersJSON, attachmentsJSON string

	err := scanner.Scan(
		&sub.ID, &sub.TenantID, &sub.FormID, &sub.SubmissionKey, &status,
		&answersJSON, &attachmentsJSON, &sub.TotalScore,
		&sub.UTMSource, &sub.UTMMedium, &sub.UTMCampaign, &sub.Referrer, &sub.IP,
		&sub.SubmittedBy, &sub.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Submission{}, ErrNotFound
	}
	if err != nil {
		return Submission{}, err
	}
	sub.Status = SubmissionStatus(status)
	sub.CreatedAt = sub.CreatedAt.UTC()
	sub.Answers = make(map[string]any)
	if answersJSON != "" {
		_ = json.Unmarshal([]byte(answersJSON), &sub.Answers)
	}
	if attachmentsJSON != "" && attachmentsJSON != "[]" {
		_ = json.Unmarshal([]byte(attachmentsJSON), &sub.Attachments)
	}
	return sub, nil
}

// CreateSubmission inserts a new row into form_submissions.
func (s *SQLStore) CreateSubmission(ctx context.Context, sub Submission) error {
	answersJSON, err := marshalJSON(sub.Answers, "{}")
	if err != nil {
		return err
	}
	attachmentsJSON, err := marshalJSON(sub.Attachments, "[]")
	if err != nil {
		return err
	}

	q := s.rebind(`INSERT INTO form_submissions (
		` + submissionSelectColumns + `
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)

	_, err = s.db.ExecContext(ctx, q,
		sub.ID, sub.TenantID, sub.FormID, sub.SubmissionKey, string(sub.Status),
		answersJSON, attachmentsJSON, sub.TotalScore,
		sub.UTMSource, sub.UTMMedium, sub.UTMCampaign, sub.Referrer, sub.IP,
		sub.SubmittedBy, sub.CreatedAt.UTC(),
	)
	if err != nil {
		if isUniqueConstraintErr(err) {
			return ErrDuplicateSubmission
		}
		return err
	}
	return nil
}

// GetSubmission fetches a Submission by (tenant_id, id).
func (s *SQLStore) GetSubmission(ctx context.Context, tenantID, submissionID string) (Submission, error) {
	q := s.rebind(`SELECT ` + submissionSelectColumns + ` FROM form_submissions WHERE tenant_id = ? AND id = ?`)
	return scanSubmissionRow(s.db.QueryRowContext(ctx, q, tenantID, submissionID))
}

// GetSubmissionByKey fetches a Submission by (tenant_id, form_id, submission_key).
func (s *SQLStore) GetSubmissionByKey(ctx context.Context, tenantID, formID, submissionKey string) (Submission, error) {
	if submissionKey == "" {
		return Submission{}, ErrNotFound
	}
	q := s.rebind(`SELECT ` + submissionSelectColumns + ` FROM form_submissions WHERE tenant_id = ? AND form_id = ? AND submission_key = ?`)
	return scanSubmissionRow(s.db.QueryRowContext(ctx, q, tenantID, formID, submissionKey))
}

// UpdateSubmissionStatus updates the moderation status of a Submission.
func (s *SQLStore) UpdateSubmissionStatus(ctx context.Context, tenantID, submissionID string, status SubmissionStatus) error {
	q := s.rebind(`UPDATE form_submissions SET status = ? WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q, string(status), tenantID, submissionID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListSubmissions lists submissions for a form within the tenant.
func (s *SQLStore) ListSubmissions(ctx context.Context, tenantID, formID string, filter ListSubmissionsFilter) ([]Submission, error) {
	var b strings.Builder
	b.WriteString("SELECT " + submissionSelectColumns + " FROM form_submissions WHERE tenant_id = ? AND form_id = ?")
	args := []any{tenantID, formID}

	if filter.Status != "" {
		b.WriteString(" AND status = ?")
		args = append(args, string(filter.Status))
	} else if !filter.IncludeSpam {
		b.WriteString(" AND status <> ?")
		args = append(args, string(SubmissionStatusSpam))
	}
	b.WriteString(" ORDER BY created_at ASC, id ASC")

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Submission
	for rows.Next() {
		sub, err := scanSubmissionRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []Submission{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

// CountNonSpamSubmissions returns the total non-spam submissions for (tenant_id, form_id).
func (s *SQLStore) CountNonSpamSubmissions(ctx context.Context, tenantID, formID string) (int64, error) {
	q := s.rebind(`SELECT COUNT(1) FROM form_submissions WHERE tenant_id = ? AND form_id = ? AND status <> ?`)
	var cnt int64
	if err := s.db.QueryRowContext(ctx, q, tenantID, formID, string(SubmissionStatusSpam)).Scan(&cnt); err != nil {
		return 0, err
	}
	return cnt, nil
}
