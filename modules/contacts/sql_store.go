package contacts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// ErrNilDB indicates that a nil *sql.DB was provided to NewSQLStore.
var ErrNilDB = errors.New("contacts: nil sql.DB")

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

// Create inserts a new contact enforcing per-tenant uniqueness of email and phone.
func (s *SQLStore) Create(ctx context.Context, contact Contact) (Contact, error) {
	if strings.TrimSpace(contact.TenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(contact.ID) == "" {
		return Contact{}, ErrInvalidContactID
	}

	stored := contact.Clone()

	if stored.Email != "" {
		var existingID string
		err := s.db.QueryRowContext(ctx, s.q(`
			SELECT id FROM contacts WHERE tenant_id = ? AND email = ?
		`), stored.TenantID, stored.Email).Scan(&existingID)
		if err == nil {
			return Contact{}, ErrDuplicateEmail
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Contact{}, err
		}
	}
	if stored.Phone != "" {
		var existingID string
		err := s.db.QueryRowContext(ctx, s.q(`
			SELECT id FROM contacts WHERE tenant_id = ? AND phone = ?
		`), stored.TenantID, stored.Phone).Scan(&existingID)
		if err == nil {
			return Contact{}, ErrDuplicatePhone
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Contact{}, err
		}
	}

	tagsJSON, err := marshalTags(stored.Tags)
	if err != nil {
		return Contact{}, err
	}
	cfJSON, err := marshalCustomFields(stored.CustomFields)
	if err != nil {
		return Contact{}, err
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO contacts (
			id, tenant_id, name, email, phone, handle, company, role, owner_id,
			tags_json, custom_fields_json, notes, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		stored.ID, stored.TenantID, stored.Name, stored.Email, stored.Phone,
		stored.Handle, stored.Company, stored.Role, stored.OwnerID,
		tagsJSON, cfJSON, stored.Notes, stored.CreatedAt, stored.UpdatedAt,
	)
	if err != nil {
		return Contact{}, err
	}
	return stored.Clone(), nil
}

// Get retrieves a contact by ID within tenantID.
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, email, phone, handle, company, role, owner_id,
		       tags_json, custom_fields_json, notes, created_at, updated_at
		FROM contacts
		WHERE tenant_id = ? AND id = ?
	`), tenantID, id)

	c, err := scanContact(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Contact{}, ErrNotFound
		}
		return Contact{}, err
	}
	return c, nil
}

// FindByEmail retrieves a contact by normalized email within tenantID.
func (s *SQLStore) FindByEmail(ctx context.Context, tenantID, email string) (Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, email, phone, handle, company, role, owner_id,
		       tags_json, custom_fields_json, notes, created_at, updated_at
		FROM contacts
		WHERE tenant_id = ? AND email = ?
	`), tenantID, NormalizeEmail(email))

	c, err := scanContact(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Contact{}, ErrNotFound
		}
		return Contact{}, err
	}
	return c, nil
}

// FindByPhone retrieves a contact by normalized phone within tenantID.
func (s *SQLStore) FindByPhone(ctx context.Context, tenantID, phone string) (Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, email, phone, handle, company, role, owner_id,
		       tags_json, custom_fields_json, notes, created_at, updated_at
		FROM contacts
		WHERE tenant_id = ? AND phone = ?
	`), tenantID, NormalizePhone(phone))

	c, err := scanContact(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Contact{}, ErrNotFound
		}
		return Contact{}, err
	}
	return c, nil
}

// FindByHandle retrieves a contact by normalized handle within tenantID.
func (s *SQLStore) FindByHandle(ctx context.Context, tenantID, handle string) (Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, email, phone, handle, company, role, owner_id,
		       tags_json, custom_fields_json, notes, created_at, updated_at
		FROM contacts
		WHERE tenant_id = ? AND handle = ?
	`), tenantID, NormalizeHandle(handle))

	c, err := scanContact(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Contact{}, ErrNotFound
		}
		return Contact{}, err
	}
	return c, nil
}

// Update persists changes to an existing contact within its tenant.
func (s *SQLStore) Update(ctx context.Context, contact Contact) (Contact, error) {
	if strings.TrimSpace(contact.TenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}

	stored := contact.Clone()

	if stored.Email != "" {
		var ownerID string
		err := s.db.QueryRowContext(ctx, s.q(`
			SELECT id FROM contacts WHERE tenant_id = ? AND email = ? AND id <> ?
		`), stored.TenantID, stored.Email, stored.ID).Scan(&ownerID)
		if err == nil {
			return Contact{}, ErrDuplicateEmail
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Contact{}, err
		}
	}
	if stored.Phone != "" {
		var ownerID string
		err := s.db.QueryRowContext(ctx, s.q(`
			SELECT id FROM contacts WHERE tenant_id = ? AND phone = ? AND id <> ?
		`), stored.TenantID, stored.Phone, stored.ID).Scan(&ownerID)
		if err == nil {
			return Contact{}, ErrDuplicatePhone
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Contact{}, err
		}
	}

	tagsJSON, err := marshalTags(stored.Tags)
	if err != nil {
		return Contact{}, err
	}
	cfJSON, err := marshalCustomFields(stored.CustomFields)
	if err != nil {
		return Contact{}, err
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE contacts
		SET name = ?, email = ?, phone = ?, handle = ?, company = ?, role = ?,
		    owner_id = ?, tags_json = ?, custom_fields_json = ?, notes = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		stored.Name, stored.Email, stored.Phone, stored.Handle, stored.Company, stored.Role,
		stored.OwnerID, tagsJSON, cfJSON, stored.Notes, stored.UpdatedAt,
		stored.TenantID, stored.ID,
	)
	if err != nil {
		return Contact{}, err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return Contact{}, ErrNotFound
	}
	return stored.Clone(), nil
}

// Delete removes a contact by ID within tenantID.
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error {
	if strings.TrimSpace(tenantID) == "" {
		return tenant.ErrMissingTenant
	}
	res, err := s.db.ExecContext(ctx, s.q(`
		DELETE FROM contacts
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

// List returns contacts belonging to tenantID matching filter, ordered by CreatedAt then ID.
func (s *SQLStore) List(ctx context.Context, tenantID string, filter Filter) ([]Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return nil, tenant.ErrMissingTenant
	}

	var where []string
	var args []any

	where = append(where, "tenant_id = ?")
	args = append(args, tenantID)

	if ownerID := strings.TrimSpace(filter.OwnerID); ownerID != "" {
		where = append(where, "owner_id = ?")
		args = append(args, ownerID)
	}
	if q := strings.ToLower(strings.TrimSpace(filter.Query)); q != "" {
		pattern := "%" + q + "%"
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(email) LIKE ? OR LOWER(phone) LIKE ? OR LOWER(handle) LIKE ? OR LOWER(company) LIKE ?)")
		args = append(args, pattern, pattern, pattern, pattern, pattern)
	}

	tag := strings.ToLower(strings.TrimSpace(filter.Tag))
	query := `
		SELECT id, tenant_id, name, email, phone, handle, company, role, owner_id,
		       tags_json, custom_fields_json, notes, created_at, updated_at
		FROM contacts
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY created_at ASC, id ASC`

	if tag == "" {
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

	out := make([]Contact, 0)
	for rows.Next() {
		c, err := scanContact(rows)
		if err != nil {
			return nil, err
		}
		if tag != "" && !hasTagFold(c.Tags, tag) {
			continue
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if tag != "" {
		if filter.Offset > 0 {
			if filter.Offset >= len(out) {
				return []Contact{}, nil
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

func scanContact(s sqlScanner) (Contact, error) {
	var c Contact
	var tagsJSON, cfJSON string
	err := s.Scan(
		&c.ID, &c.TenantID, &c.Name, &c.Email, &c.Phone, &c.Handle,
		&c.Company, &c.Role, &c.OwnerID, &tagsJSON, &cfJSON, &c.Notes,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return Contact{}, err
	}
	if tagsJSON != "" && tagsJSON != "null" && tagsJSON != "[]" {
		if err := json.Unmarshal([]byte(tagsJSON), &c.Tags); err != nil {
			return Contact{}, fmt.Errorf("contacts: unmarshal tags: %w", err)
		}
	}
	if cfJSON != "" && cfJSON != "null" && cfJSON != "{}" {
		if err := json.Unmarshal([]byte(cfJSON), &c.CustomFields); err != nil {
			return Contact{}, fmt.Errorf("contacts: unmarshal custom_fields: %w", err)
		}
	}
	return c, nil
}

func marshalTags(tags []string) (string, error) {
	if len(tags) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal(tags)
	if err != nil {
		return "", fmt.Errorf("contacts: marshal tags: %w", err)
	}
	return string(b), nil
}

func marshalCustomFields(fields map[string]string) (string, error) {
	if len(fields) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(fields)
	if err != nil {
		return "", fmt.Errorf("contacts: marshal custom_fields: %w", err)
	}
	return string(b), nil
}
