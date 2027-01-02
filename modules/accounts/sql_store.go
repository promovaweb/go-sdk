package accounts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrNilDB indicates that a nil *sql.DB was provided to NewSQLStore.
var ErrNilDB = errors.New("accounts: nil sql.DB")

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

// CreateAccount inserts a new account within its tenant, rejecting duplicate IDs or slugs.
func (s *SQLStore) CreateAccount(ctx context.Context, account Account) error {
	var existingID string
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id FROM accounts
		WHERE tenant_id = ? AND (id = ? OR slug = ?)
	`), account.TenantID, account.ID, account.Slug).Scan(&existingID)
	if err == nil {
		return ErrAccountExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	metaJSON, err := marshalAccountMetadata(account.Metadata)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO accounts (id, tenant_id, name, slug, metadata_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`),
		account.ID, account.TenantID, account.Name, account.Slug,
		metaJSON, account.CreatedAt, account.UpdatedAt,
	)
	return err
}

// GetAccount retrieves an account by ID within the specified tenant.
func (s *SQLStore) GetAccount(ctx context.Context, tenantID, accountID string) (Account, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, slug, metadata_json, created_at, updated_at
		FROM accounts
		WHERE tenant_id = ? AND id = ?
	`), tenantID, accountID)

	acc, err := scanAccount(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Account{}, ErrAccountNotFound
		}
		return Account{}, err
	}
	return acc, nil
}

// ListAccounts returns all accounts belonging to tenantID ordered by CreatedAt then ID.
func (s *SQLStore) ListAccounts(ctx context.Context, tenantID string) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, name, slug, metadata_json, created_at, updated_at
		FROM accounts
		WHERE tenant_id = ?
		ORDER BY created_at ASC, id ASC
	`), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Account, 0)
	for rows.Next() {
		acc, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, acc)
	}
	return out, rows.Err()
}

// UpdateAccount updates an existing account within its tenant, enforcing slug uniqueness.
func (s *SQLStore) UpdateAccount(ctx context.Context, account Account) error {
	var conflictID string
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id FROM accounts
		WHERE tenant_id = ? AND slug = ? AND id <> ?
	`), account.TenantID, account.Slug, account.ID).Scan(&conflictID)
	if err == nil {
		return ErrAccountExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	metaJSON, err := marshalAccountMetadata(account.Metadata)
	if err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE accounts
		SET name = ?, slug = ?, metadata_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		account.Name, account.Slug, metaJSON, account.UpdatedAt,
		account.TenantID, account.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrAccountNotFound
	}
	return nil
}

// DeleteAccount removes an account, its members, and its invitations within tenantID.
func (s *SQLStore) DeleteAccount(ctx context.Context, tenantID, accountID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, s.q(`
		DELETE FROM accounts WHERE tenant_id = ? AND id = ?
	`), tenantID, accountID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrAccountNotFound
	}

	if _, err := tx.ExecContext(ctx, s.q(`
		DELETE FROM account_members WHERE tenant_id = ? AND account_id = ?
	`), tenantID, accountID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, s.q(`
		DELETE FROM account_invitations WHERE tenant_id = ? AND account_id = ?
	`), tenantID, accountID); err != nil {
		return err
	}

	return tx.Commit()
}

// AddMember adds a user to an account within tenantID.
func (s *SQLStore) AddMember(ctx context.Context, tenantID string, member Member) error {
	if _, err := s.GetAccount(ctx, tenantID, member.AccountID); err != nil {
		return err
	}

	var existing string
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT user_id FROM account_members
		WHERE tenant_id = ? AND account_id = ? AND user_id = ?
	`), tenantID, member.AccountID, member.UserID).Scan(&existing)
	if err == nil {
		return ErrMemberExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO account_members (tenant_id, account_id, user_id, role, joined_at)
		VALUES (?, ?, ?, ?, ?)
	`), tenantID, member.AccountID, member.UserID, string(member.Role), member.JoinedAt)
	return err
}

// GetMember retrieves an account member within tenantID.
func (s *SQLStore) GetMember(ctx context.Context, tenantID, accountID, userID string) (Member, error) {
	if _, err := s.GetAccount(ctx, tenantID, accountID); err != nil {
		return Member{}, err
	}

	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT account_id, user_id, role, joined_at
		FROM account_members
		WHERE tenant_id = ? AND account_id = ? AND user_id = ?
	`), tenantID, accountID, userID)

	m, err := scanMember(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Member{}, ErrMemberNotFound
		}
		return Member{}, err
	}
	return m, nil
}

// UpdateMemberRole updates a member's role, preventing demotion of the last owner.
func (s *SQLStore) UpdateMemberRole(ctx context.Context, tenantID, accountID, userID string, role Role) error {
	member, err := s.GetMember(ctx, tenantID, accountID, userID)
	if err != nil {
		return err
	}

	if member.Role == RoleOwner && role != RoleOwner {
		owners, err := s.countOwnersSQL(ctx, tenantID, accountID)
		if err != nil {
			return err
		}
		if owners <= 1 {
			return ErrLastOwner
		}
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE account_members
		SET role = ?
		WHERE tenant_id = ? AND account_id = ? AND user_id = ?
	`), string(role), tenantID, accountID, userID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// RemoveMember removes a user from an account, preventing removal of the last owner.
func (s *SQLStore) RemoveMember(ctx context.Context, tenantID, accountID, userID string) error {
	member, err := s.GetMember(ctx, tenantID, accountID, userID)
	if err != nil {
		return err
	}

	if member.Role == RoleOwner {
		owners, err := s.countOwnersSQL(ctx, tenantID, accountID)
		if err != nil {
			return err
		}
		if owners <= 1 {
			return ErrLastOwner
		}
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		DELETE FROM account_members
		WHERE tenant_id = ? AND account_id = ? AND user_id = ?
	`), tenantID, accountID, userID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// ListMembers returns all members of an account within tenantID, ordered by JoinedAt then UserID.
func (s *SQLStore) ListMembers(ctx context.Context, tenantID, accountID string) ([]Member, error) {
	if _, err := s.GetAccount(ctx, tenantID, accountID); err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT account_id, user_id, role, joined_at
		FROM account_members
		WHERE tenant_id = ? AND account_id = ?
		ORDER BY joined_at ASC, user_id ASC
	`), tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Member, 0)
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ListUserAccounts returns all accounts in tenantID that userID belongs to.
func (s *SQLStore) ListUserAccounts(ctx context.Context, tenantID, userID string) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT a.id, a.tenant_id, a.name, a.slug, a.metadata_json, a.created_at, a.updated_at
		FROM accounts a
		INNER JOIN account_members m
		        ON m.tenant_id = a.tenant_id AND m.account_id = a.id
		WHERE m.tenant_id = ? AND m.user_id = ?
		ORDER BY a.created_at ASC, a.id ASC
	`), tenantID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Account, 0)
	for rows.Next() {
		acc, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, acc)
	}
	return out, rows.Err()
}

// CreateInvitation stores a new invitation within its tenant.
func (s *SQLStore) CreateInvitation(ctx context.Context, inv Invitation) error {
	if _, err := s.GetAccount(ctx, inv.TenantID, inv.AccountID); err != nil {
		return err
	}

	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO account_invitations (
			id, tenant_id, account_id, email, role, invited_by, expires_at, accepted_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		inv.ID, inv.TenantID, inv.AccountID, inv.Email, string(inv.Role),
		inv.InvitedBy, inv.ExpiresAt, inv.AcceptedAt, inv.CreatedAt,
	)
	return err
}

// GetInvitation retrieves an invitation by ID within tenantID.
func (s *SQLStore) GetInvitation(ctx context.Context, tenantID, invitationID string) (Invitation, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, account_id, email, role, invited_by, expires_at, accepted_at, created_at
		FROM account_invitations
		WHERE tenant_id = ? AND id = ?
	`), tenantID, invitationID)

	inv, err := scanInvitation(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Invitation{}, ErrInvitationNotFound
		}
		return Invitation{}, err
	}
	return inv, nil
}

// UpdateInvitation updates an existing invitation within its tenant.
func (s *SQLStore) UpdateInvitation(ctx context.Context, inv Invitation) error {
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE account_invitations
		SET email = ?, role = ?, invited_by = ?, expires_at = ?, accepted_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		inv.Email, string(inv.Role), inv.InvitedBy, inv.ExpiresAt, inv.AcceptedAt,
		inv.TenantID, inv.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrInvitationNotFound
	}
	return nil
}

// DeleteInvitation removes an invitation by ID within tenantID.
func (s *SQLStore) DeleteInvitation(ctx context.Context, tenantID, invitationID string) error {
	res, err := s.db.ExecContext(ctx, s.q(`
		DELETE FROM account_invitations
		WHERE tenant_id = ? AND id = ?
	`), tenantID, invitationID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrInvitationNotFound
	}
	return nil
}

func (s *SQLStore) countOwnersSQL(ctx context.Context, tenantID, accountID string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT COUNT(*) FROM account_members
		WHERE tenant_id = ? AND account_id = ? AND role = ?
	`), tenantID, accountID, string(RoleOwner)).Scan(&count)
	return count, err
}

type sqlScanner interface {
	Scan(dest ...any) error
}

func scanAccount(s sqlScanner) (Account, error) {
	var a Account
	var metaJSON string
	err := s.Scan(&a.ID, &a.TenantID, &a.Name, &a.Slug, &metaJSON, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return Account{}, err
	}
	if metaJSON != "" && metaJSON != "null" && metaJSON != "{}" {
		if err := json.Unmarshal([]byte(metaJSON), &a.Metadata); err != nil {
			return Account{}, fmt.Errorf("accounts: unmarshal metadata: %w", err)
		}
	}
	return a, nil
}

func scanMember(s sqlScanner) (Member, error) {
	var m Member
	var role string
	err := s.Scan(&m.AccountID, &m.UserID, &role, &m.JoinedAt)
	if err != nil {
		return Member{}, err
	}
	m.Role = Role(role)
	return m, nil
}

func scanInvitation(s sqlScanner) (Invitation, error) {
	var inv Invitation
	var role string
	var acceptedAt sql.NullTime
	err := s.Scan(
		&inv.ID, &inv.TenantID, &inv.AccountID, &inv.Email, &role,
		&inv.InvitedBy, &inv.ExpiresAt, &acceptedAt, &inv.CreatedAt,
	)
	if err != nil {
		return Invitation{}, err
	}
	inv.Role = Role(role)
	if acceptedAt.Valid {
		ts := acceptedAt.Time
		inv.AcceptedAt = &ts
	}
	return inv, nil
}

func marshalAccountMetadata(meta map[string]string) (string, error) {
	if len(meta) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(meta)
	if err != nil {
		return "", fmt.Errorf("accounts: marshal metadata: %w", err)
	}
	return string(b), nil
}
