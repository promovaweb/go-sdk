package users

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// ErrNilDB indicates that a nil *sql.DB was provided to NewSQLStore.
var ErrNilDB = errors.New("users: nil sql.DB")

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

// Create inserts a new user within its tenant, enforcing per-tenant email uniqueness.
func (s *SQLStore) Create(ctx context.Context, user User) (User, error) {
	if err := tenant.Validate(user.TenantID); err != nil {
		return User{}, err
	}
	if strings.TrimSpace(user.ID) == "" {
		return User{}, ErrInvalidUserID
	}
	email := normalizeEmail(user.Email)
	if !isValidEmail(email) {
		return User{}, ErrInvalidEmail
	}
	if !user.Status.IsValid() {
		return User{}, ErrInvalidStatus
	}

	stored := user.Clone()
	stored.Email = email
	stored.Roles = normalizeRoles(stored.Roles)

	rolesJSON, err := marshalRoles(stored.Roles)
	if err != nil {
		return User{}, err
	}
	metaJSON, err := marshalMetadata(stored.Metadata)
	if err != nil {
		return User{}, err
	}

	var existingID string
	err = s.db.QueryRowContext(ctx, s.q(`
		SELECT id FROM users WHERE tenant_id = ? AND email = ?
	`), stored.TenantID, stored.Email).Scan(&existingID)
	if err == nil {
		return User{}, ErrDuplicateEmail
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, err
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO users (
			id, tenant_id, email, name, status, roles_json, metadata_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		stored.ID, stored.TenantID, stored.Email, stored.Name, string(stored.Status),
		rolesJSON, metaJSON, stored.CreatedAt, stored.UpdatedAt,
	)
	if err != nil {
		return User{}, err
	}
	return stored.Clone(), nil
}

// Get retrieves a user by ID within the given tenant.
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (User, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return User{}, err
	}
	if strings.TrimSpace(id) == "" {
		return User{}, ErrInvalidUserID
	}

	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, email, name, status, roles_json, metadata_json, created_at, updated_at
		FROM users
		WHERE tenant_id = ? AND id = ?
	`), tenantID, id)

	u, err := scanUser(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}
	return u, nil
}

// GetByEmail retrieves a user by normalized email within the given tenant.
func (s *SQLStore) GetByEmail(ctx context.Context, tenantID, email string) (User, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return User{}, err
	}
	normalized := normalizeEmail(email)
	if !isValidEmail(normalized) {
		return User{}, ErrInvalidEmail
	}

	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, email, name, status, roles_json, metadata_json, created_at, updated_at
		FROM users
		WHERE tenant_id = ? AND email = ?
	`), tenantID, normalized)

	u, err := scanUser(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}
	return u, nil
}

// Update persists changes to an existing user within its tenant.
func (s *SQLStore) Update(ctx context.Context, user User) (User, error) {
	if err := tenant.Validate(user.TenantID); err != nil {
		return User{}, err
	}
	if strings.TrimSpace(user.ID) == "" {
		return User{}, ErrInvalidUserID
	}
	email := normalizeEmail(user.Email)
	if !isValidEmail(email) {
		return User{}, ErrInvalidEmail
	}
	if !user.Status.IsValid() {
		return User{}, ErrInvalidStatus
	}

	stored := user.Clone()
	stored.Email = email
	stored.Roles = normalizeRoles(stored.Roles)

	rolesJSON, err := marshalRoles(stored.Roles)
	if err != nil {
		return User{}, err
	}
	metaJSON, err := marshalMetadata(stored.Metadata)
	if err != nil {
		return User{}, err
	}

	var ownerID string
	err = s.db.QueryRowContext(ctx, s.q(`
		SELECT id FROM users WHERE tenant_id = ? AND email = ? AND id <> ?
	`), stored.TenantID, stored.Email, stored.ID).Scan(&ownerID)
	if err == nil {
		return User{}, ErrDuplicateEmail
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, err
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE users
		SET email = ?, name = ?, status = ?, roles_json = ?, metadata_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		stored.Email, stored.Name, string(stored.Status), rolesJSON, metaJSON, stored.UpdatedAt,
		stored.TenantID, stored.ID,
	)
	if err != nil {
		return User{}, err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return User{}, ErrNotFound
	}
	return stored.Clone(), nil
}

// Delete removes a user by ID within the given tenant.
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error {
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidUserID
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		DELETE FROM users
		WHERE tenant_id = ? AND id = ?
	`), tenantID, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns users belonging to tenantID matching filter, ordered by CreatedAt then ID.
func (s *SQLStore) List(ctx context.Context, tenantID string, filter ListFilter) ([]User, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	if filter.Status != "" && !filter.Status.IsValid() {
		return nil, ErrInvalidStatus
	}

	var where []string
	var args []any

	where = append(where, "tenant_id = ?")
	args = append(args, tenantID)

	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, string(filter.Status))
	}
	if q := strings.ToLower(strings.TrimSpace(filter.Query)); q != "" {
		pattern := "%" + q + "%"
		where = append(where, "(LOWER(email) LIKE ? OR LOWER(name) LIKE ?)")
		args = append(args, pattern, pattern)
	}

	role := strings.TrimSpace(filter.Role)
	query := `
		SELECT id, tenant_id, email, name, status, roles_json, metadata_json, created_at, updated_at
		FROM users
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY created_at ASC, id ASC`

	if role == "" {
		if filter.Limit > 0 {
			query += " LIMIT ?"
			args = append(args, filter.Limit)
		}
		if filter.Offset > 0 {
			query += " OFFSET ?"
			args = append(args, filter.Offset)
		}
	}

	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		if role != "" && !slices.Contains(u.Roles, role) {
			continue
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if role != "" {
		if filter.Offset > 0 {
			if filter.Offset >= len(out) {
				return []User{}, nil
			}
			out = out[filter.Offset:]
		}
		if filter.Limit > 0 && filter.Limit < len(out) {
			out = out[:filter.Limit]
		}
	}

	return out, nil
}

type sqlScanner interface {
	Scan(dest ...any) error
}

func scanUser(s sqlScanner) (User, error) {
	var u User
	var status, rolesJSON, metaJSON string
	err := s.Scan(
		&u.ID, &u.TenantID, &u.Email, &u.Name, &status,
		&rolesJSON, &metaJSON, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return User{}, err
	}
	u.Status = Status(status)
	if rolesJSON != "" && rolesJSON != "null" && rolesJSON != "[]" {
		if err := json.Unmarshal([]byte(rolesJSON), &u.Roles); err != nil {
			return User{}, fmt.Errorf("users: unmarshal roles: %w", err)
		}
	}
	if metaJSON != "" && metaJSON != "null" && metaJSON != "{}" {
		if err := json.Unmarshal([]byte(metaJSON), &u.Metadata); err != nil {
			return User{}, fmt.Errorf("users: unmarshal metadata: %w", err)
		}
	}
	return u, nil
}

func marshalRoles(roles []string) (string, error) {
	if len(roles) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal(roles)
	if err != nil {
		return "", fmt.Errorf("users: marshal roles: %w", err)
	}
	return string(b), nil
}

func marshalMetadata(meta map[string]string) (string, error) {
	if len(meta) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(meta)
	if err != nil {
		return "", fmt.Errorf("users: marshal metadata: %w", err)
	}
	return string(b), nil
}
