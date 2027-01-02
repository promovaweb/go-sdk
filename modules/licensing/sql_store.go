package licensing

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

// ErrNilDB is returned when NewSQLStore receives a nil *sql.DB.
var ErrNilDB = errors.New("licensing: nil db")

var _ Store = (*SQLStore)(nil)

// SQLOption configures a SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
// PostgreSQL $1, $2, ... numbered parameters.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implements Store over *sql.DB using standard SQL with zero CGO.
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

// CreateLicense stores a new license inside tenantID.
func (s *SQLStore) CreateLicense(ctx context.Context, tenantID string, lic License) error {
	var exists int
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT 1 FROM licenses
		WHERE tenant_id = ? AND (id = ? OR license_key = ?)
		LIMIT 1
	`), tenantID, lic.ID, lic.Key).Scan(&exists)
	if err == nil {
		return ErrLicenseAlreadyExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	entJSON, err := json.Marshal(lic.Entitlements)
	if err != nil {
		return fmt.Errorf("licensing: marshal entitlements: %w", err)
	}
	if string(entJSON) == "null" {
		entJSON = []byte("[]")
	}
	metaJSON := "{}"
	if len(lic.Metadata) > 0 {
		b, err := json.Marshal(lic.Metadata)
		if err != nil {
			return fmt.Errorf("licensing: marshal metadata: %w", err)
		}
		metaJSON = string(b)
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO licenses (
			id, tenant_id, license_key, product, plan, customer_id, status,
			max_activations, entitlements_json, expires_at, metadata_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		lic.ID, tenantID, lic.Key, lic.Product, lic.Plan, lic.CustomerID, string(lic.Status),
		lic.MaxActivations, string(entJSON), lic.ExpiresAt, metaJSON, lic.CreatedAt, lic.UpdatedAt,
	)
	return err
}

// GetLicenseByKey retrieves a license by its normalized key within tenantID.
func (s *SQLStore) GetLicenseByKey(ctx context.Context, tenantID, key string) (License, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, license_key, product, plan, customer_id, status,
		       max_activations, entitlements_json, expires_at, metadata_json, created_at, updated_at
		FROM licenses
		WHERE tenant_id = ? AND license_key = ?
	`), tenantID, key)
	lic, err := scanLicense(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return License{}, ErrLicenseNotFound
		}
		return License{}, err
	}
	return lic, nil
}

// GetLicenseByID retrieves a license by ID within tenantID.
func (s *SQLStore) GetLicenseByID(ctx context.Context, tenantID, id string) (License, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, license_key, product, plan, customer_id, status,
		       max_activations, entitlements_json, expires_at, metadata_json, created_at, updated_at
		FROM licenses
		WHERE tenant_id = ? AND id = ?
	`), tenantID, id)
	lic, err := scanLicense(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return License{}, ErrLicenseNotFound
		}
		return License{}, err
	}
	return lic, nil
}

// UpdateLicense updates an existing license inside tenantID.
func (s *SQLStore) UpdateLicense(ctx context.Context, tenantID string, lic License) error {
	entJSON, err := json.Marshal(lic.Entitlements)
	if err != nil {
		return fmt.Errorf("licensing: marshal entitlements: %w", err)
	}
	if string(entJSON) == "null" {
		entJSON = []byte("[]")
	}
	metaJSON := "{}"
	if len(lic.Metadata) > 0 {
		b, err := json.Marshal(lic.Metadata)
		if err != nil {
			return fmt.Errorf("licensing: marshal metadata: %w", err)
		}
		metaJSON = string(b)
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE licenses
		SET license_key = ?, product = ?, plan = ?, customer_id = ?, status = ?,
		    max_activations = ?, entitlements_json = ?, expires_at = ?, metadata_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		lic.Key, lic.Product, lic.Plan, lic.CustomerID, string(lic.Status),
		lic.MaxActivations, string(entJSON), lic.ExpiresAt, metaJSON, lic.UpdatedAt,
		tenantID, lic.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrLicenseNotFound
	}
	return nil
}

// ActivateSeat atomically activates a machine fingerprint on licenseID.
func (s *SQLStore) ActivateSeat(ctx context.Context, tenantID, licenseID string, maxActivations int, act Activation) (Activation, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Activation{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	if err := tx.QueryRowContext(ctx, s.q(`
		SELECT 1 FROM licenses WHERE tenant_id = ? AND id = ?
	`), tenantID, licenseID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Activation{}, ErrLicenseNotFound
		}
		return Activation{}, err
	}

	var existing Activation
	err = tx.QueryRowContext(ctx, s.q(`
		SELECT license_id, fingerprint, label, activated_at, last_seen_at
		FROM license_activations
		WHERE tenant_id = ? AND license_id = ? AND fingerprint = ?
	`), tenantID, licenseID, act.Fingerprint).Scan(
		&existing.LicenseID, &existing.Fingerprint, &existing.Label, &existing.ActivatedAt, &existing.LastSeenAt,
	)
	if err == nil {
		label := existing.Label
		if act.Label != "" {
			label = act.Label
		}
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE license_activations
			SET label = ?, last_seen_at = ?
			WHERE tenant_id = ? AND license_id = ? AND fingerprint = ?
		`), label, act.LastSeenAt, tenantID, licenseID, act.Fingerprint); err != nil {
			return Activation{}, err
		}
		existing.Label = label
		existing.LastSeenAt = act.LastSeenAt
		if err := tx.Commit(); err != nil {
			return Activation{}, err
		}
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Activation{}, err
	}

	var count int
	if err := tx.QueryRowContext(ctx, s.q(`
		SELECT COUNT(*) FROM license_activations
		WHERE tenant_id = ? AND license_id = ?
	`), tenantID, licenseID).Scan(&count); err != nil {
		return Activation{}, err
	}
	if count >= maxActivations {
		return Activation{}, ErrMaxActivationsReached
	}

	act.LicenseID = licenseID
	if _, err := tx.ExecContext(ctx, s.q(`
		INSERT INTO license_activations (tenant_id, license_id, fingerprint, label, activated_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`), tenantID, licenseID, act.Fingerprint, act.Label, act.ActivatedAt, act.LastSeenAt); err != nil {
		return Activation{}, err
	}
	if err := tx.Commit(); err != nil {
		return Activation{}, err
	}
	return act, nil
}

// GetActivation retrieves an activation for a specific fingerprint within tenantID.
func (s *SQLStore) GetActivation(ctx context.Context, tenantID, licenseID, fingerprint string) (Activation, error) {
	var act Activation
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT license_id, fingerprint, label, activated_at, last_seen_at
		FROM license_activations
		WHERE tenant_id = ? AND license_id = ? AND fingerprint = ?
	`), tenantID, licenseID, fingerprint).Scan(
		&act.LicenseID, &act.Fingerprint, &act.Label, &act.ActivatedAt, &act.LastSeenAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Activation{}, ErrActivationNotFound
		}
		return Activation{}, err
	}
	return act, nil
}

// TouchActivation updates LastSeenAt for an existing activation and returns it.
func (s *SQLStore) TouchActivation(ctx context.Context, tenantID, licenseID, fingerprint string, seenAt time.Time) (Activation, error) {
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE license_activations
		SET last_seen_at = ?
		WHERE tenant_id = ? AND license_id = ? AND fingerprint = ?
	`), seenAt, tenantID, licenseID, fingerprint)
	if err != nil {
		return Activation{}, err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return Activation{}, ErrActivationNotFound
	}
	return s.GetActivation(ctx, tenantID, licenseID, fingerprint)
}

// DeleteActivation removes an activation for fingerprint from licenseID.
func (s *SQLStore) DeleteActivation(ctx context.Context, tenantID, licenseID, fingerprint string) error {
	res, err := s.db.ExecContext(ctx, s.q(`
		DELETE FROM license_activations
		WHERE tenant_id = ? AND license_id = ? AND fingerprint = ?
	`), tenantID, licenseID, fingerprint)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrActivationNotFound
	}
	return nil
}

// ListActivations returns all activations for licenseID sorted by ActivatedAt then Fingerprint.
func (s *SQLStore) ListActivations(ctx context.Context, tenantID, licenseID string) ([]Activation, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, s.q(`
		SELECT 1 FROM licenses WHERE tenant_id = ? AND id = ?
	`), tenantID, licenseID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLicenseNotFound
		}
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT license_id, fingerprint, label, activated_at, last_seen_at
		FROM license_activations
		WHERE tenant_id = ? AND license_id = ?
		ORDER BY activated_at ASC, fingerprint ASC
	`), tenantID, licenseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Activation, 0)
	for rows.Next() {
		var act Activation
		if err := rows.Scan(&act.LicenseID, &act.Fingerprint, &act.Label, &act.ActivatedAt, &act.LastSeenAt); err != nil {
			return nil, err
		}
		out = append(out, act)
	}
	return out, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanLicense(s scanner) (License, error) {
	var lic License
	var status, entJSON, metaJSON string
	var exp sql.NullTime
	err := s.Scan(
		&lic.ID, &lic.TenantID, &lic.Key, &lic.Product, &lic.Plan, &lic.CustomerID, &status,
		&lic.MaxActivations, &entJSON, &exp, &metaJSON, &lic.CreatedAt, &lic.UpdatedAt,
	)
	if err != nil {
		return License{}, err
	}
	lic.Status = Status(status)
	if exp.Valid {
		t := exp.Time.UTC()
		lic.ExpiresAt = &t
	}
	if entJSON != "" && entJSON != "[]" && entJSON != "null" {
		_ = json.Unmarshal([]byte(entJSON), &lic.Entitlements)
	}
	if metaJSON != "" && metaJSON != "{}" && metaJSON != "null" {
		_ = json.Unmarshal([]byte(metaJSON), &lic.Metadata)
	}
	return lic, nil
}
