package sharelinks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// SQLStoreOption configura o comportamento do SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders troca placeholders posicionais de '?' para '$1, $2, ...'.
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implementa Store sobre *sql.DB (zero CGO), suportando SQLite,
// MySQL e PostgreSQL via placeholders configuráveis.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore cria um SQLStore a partir de uma conexão *sql.DB existente.
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error) {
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

func (s *SQLStore) ph(index int) string {
	if s.postgres {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

// Create insere um novo registro em share_links.
func (s *SQLStore) Create(ctx context.Context, link ShareLink) error {
	metaJSON := "{}"
	if len(link.Metadata) > 0 {
		b, err := json.Marshal(link.Metadata)
		if err != nil {
			return err
		}
		metaJSON = string(b)
	}
	var expiresAt, revokedAt any
	if link.ExpiresAt != nil {
		expiresAt = link.ExpiresAt.UTC()
	}
	if link.RevokedAt != nil {
		revokedAt = link.RevokedAt.UTC()
	}
	query := fmt.Sprintf(`INSERT INTO share_links (
		id, tenant_id, token_hash, resource_type, resource_id, scope,
		password_hash, max_views, view_count, expires_at, revoked_at,
		created_by, metadata_json, created_at
	) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)`,
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7),
		s.ph(8), s.ph(9), s.ph(10), s.ph(11), s.ph(12), s.ph(13), s.ph(14),
	)
	_, err := s.db.ExecContext(ctx, query,
		link.ID, link.TenantID, link.TokenHash, link.ResourceType, link.ResourceID,
		string(link.Scope), link.PasswordHash, link.MaxViews, link.ViewCount,
		expiresAt, revokedAt, link.CreatedBy, metaJSON, link.CreatedAt.UTC(),
	)
	return err
}

func scanShareLink(row interface{ Scan(...any) error }) (ShareLink, error) {
	var link ShareLink
	var scopeStr, metaJSON string
	var expiresAt, revokedAt sql.NullTime
	err := row.Scan(
		&link.ID, &link.TenantID, &link.TokenHash, &link.ResourceType, &link.ResourceID,
		&scopeStr, &link.PasswordHash, &link.MaxViews, &link.ViewCount,
		&expiresAt, &revokedAt, &link.CreatedBy, &metaJSON, &link.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ShareLink{}, ErrNotFound
		}
		return ShareLink{}, err
	}
	link.Scope = Scope(scopeStr)
	if expiresAt.Valid {
		t := expiresAt.Time.UTC()
		link.ExpiresAt = &t
	}
	if revokedAt.Valid {
		t := revokedAt.Time.UTC()
		link.RevokedAt = &t
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &link.Metadata)
	}
	link.CreatedAt = link.CreatedAt.UTC()
	return link, nil
}

const selectShareLinkCols = `id, tenant_id, token_hash, resource_type, resource_id, scope, password_hash, max_views, view_count, expires_at, revoked_at, created_by, metadata_json, created_at`

// GetByID busca um link pelo ID dentro do tenant informado.
func (s *SQLStore) GetByID(ctx context.Context, tenantID, id string) (ShareLink, error) {
	query := fmt.Sprintf(`SELECT %s FROM share_links WHERE tenant_id = %s AND id = %s`,
		selectShareLinkCols, s.ph(1), s.ph(2))
	return scanShareLink(s.db.QueryRowContext(ctx, query, tenantID, id))
}

// GetByTokenHash busca um link pelo hash SHA-256 do token.
func (s *SQLStore) GetByTokenHash(ctx context.Context, tokenHash string) (ShareLink, error) {
	query := fmt.Sprintf(`SELECT %s FROM share_links WHERE token_hash = %s`,
		selectShareLinkCols, s.ph(1))
	return scanShareLink(s.db.QueryRowContext(ctx, query, tokenHash))
}

// IncrementViewCount incrementa view_count atomicamente respeitando max_views.
func (s *SQLStore) IncrementViewCount(ctx context.Context, id string, maxViews int64) (ShareLink, error) {
	var query string
	var args []any
	if maxViews > 0 {
		query = fmt.Sprintf(`UPDATE share_links SET view_count = view_count + 1 WHERE id = %s AND view_count < %s`,
			s.ph(1), s.ph(2))
		args = []any{id, maxViews}
	} else {
		query = fmt.Sprintf(`UPDATE share_links SET view_count = view_count + 1 WHERE id = %s`, s.ph(1))
		args = []any{id}
	}
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return ShareLink{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return ShareLink{}, err
	}
	if affected == 0 {
		if maxViews > 0 {
			return ShareLink{}, ErrMaxViewsReached
		}
		return ShareLink{}, ErrNotFound
	}
	sel := fmt.Sprintf(`SELECT %s FROM share_links WHERE id = %s`, selectShareLinkCols, s.ph(1))
	return scanShareLink(s.db.QueryRowContext(ctx, sel, id))
}

// Revoke marca o link como revogado dentro do tenant.
func (s *SQLStore) Revoke(ctx context.Context, tenantID, id string, revokedAt time.Time) error {
	query := fmt.Sprintf(`UPDATE share_links SET revoked_at = %s WHERE tenant_id = %s AND id = %s AND revoked_at IS NULL`,
		s.ph(1), s.ph(2), s.ph(3))
	res, err := s.db.ExecContext(ctx, query, revokedAt.UTC(), tenantID, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// ListByResource lista os links de um recurso no tenant.
func (s *SQLStore) ListByResource(ctx context.Context, tenantID, resourceType, resourceID string) ([]ShareLink, error) {
	query := fmt.Sprintf(`SELECT %s FROM share_links WHERE tenant_id = %s AND resource_type = %s AND resource_id = %s ORDER BY created_at ASC`,
		selectShareLinkCols, s.ph(1), s.ph(2), s.ph(3))
	rows, err := s.db.QueryContext(ctx, query, tenantID, resourceType, resourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ShareLink
	for rows.Next() {
		link, err := scanShareLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, link)
	}
	return out, rows.Err()
}

// AppendAccessLog grava um registro em share_link_access_logs.
func (s *SQLStore) AppendAccessLog(ctx context.Context, log AccessLog) error {
	query := fmt.Sprintf(`INSERT INTO share_link_access_logs (
		id, tenant_id, link_id, ip, user_agent, allowed, reason, accessed_at
	) VALUES (%s, %s, %s, %s, %s, %s, %s, %s)`,
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7), s.ph(8))
	_, err := s.db.ExecContext(ctx, query,
		log.ID, log.TenantID, log.LinkID, log.IP, log.UserAgent,
		log.Allowed, log.Reason, log.AccessedAt.UTC(),
	)
	return err
}

// ListAccessLogs retorna os logs de acesso de um link no tenant.
func (s *SQLStore) ListAccessLogs(ctx context.Context, tenantID, linkID string) ([]AccessLog, error) {
	query := fmt.Sprintf(`SELECT id, tenant_id, link_id, ip, user_agent, allowed, reason, accessed_at
		FROM share_link_access_logs
		WHERE tenant_id = %s AND link_id = %s
		ORDER BY accessed_at ASC`, s.ph(1), s.ph(2))
	rows, err := s.db.QueryContext(ctx, query, tenantID, linkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccessLog
	for rows.Next() {
		var l AccessLog
		if err := rows.Scan(&l.ID, &l.TenantID, &l.LinkID, &l.IP, &l.UserAgent, &l.Allowed, &l.Reason, &l.AccessedAt); err != nil {
			return nil, err
		}
		l.AccessedAt = l.AccessedAt.UTC()
		out = append(out, l)
	}
	return out, rows.Err()
}

// PruneExpired remove links expirados antes de `before` no tenant.
func (s *SQLStore) PruneExpired(ctx context.Context, tenantID string, before time.Time) (int64, error) {
	query := fmt.Sprintf(`DELETE FROM share_links WHERE tenant_id = %s AND expires_at IS NOT NULL AND expires_at < %s`,
		s.ph(1), s.ph(2))
	res, err := s.db.ExecContext(ctx, query, tenantID, before.UTC())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
