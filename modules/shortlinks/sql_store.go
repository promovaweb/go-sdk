package shortlinks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLStoreOption configura o comportamento do SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders habilita placeholders posicionais '$1, $2, ...' para PostgreSQL.
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implementa Store sobre *sql.DB (zero CGO), compatível com SQLite,
// MySQL e PostgreSQL.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore cria um SQLStore a partir de uma conexão *sql.DB válida.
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

func (s *SQLStore) ph(idx int) string {
	if s.postgres {
		return fmt.Sprintf("$%d", idx)
	}
	return "?"
}

const selectShortLinkCols = `id, tenant_id, domain, slug, destination_url, status_code, title, tags_json, active, utms_json, preserve_query_params, starts_at, expires_at, expired_url, max_clicks, click_count, password_hash, variants_json, device_targets_json, metadata_json, created_by, created_at, updated_at`

func marshalOrDefault(v any, def string) (string, error) {
	if v == nil {
		return def, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	if string(b) == "null" {
		return def, nil
	}
	return string(b), nil
}

// CreateLink insere um novo ShortLink na tabela shortlinks.
func (s *SQLStore) CreateLink(ctx context.Context, link ShortLink) error {
	tagsJSON, err := marshalOrDefault(link.Tags, "[]")
	if err != nil {
		return err
	}
	utmsJSON, err := marshalOrDefault(link.UTMs, "{}")
	if err != nil {
		return err
	}
	variantsJSON, err := marshalOrDefault(link.Variants, "[]")
	if err != nil {
		return err
	}
	deviceJSON, err := marshalOrDefault(link.DeviceTargets, "{}")
	if err != nil {
		return err
	}
	metaJSON := "{}"
	if len(link.Metadata) > 0 {
		metaJSON, err = marshalOrDefault(link.Metadata, "{}")
		if err != nil {
			return err
		}
	}

	var startsAt, expiresAt any
	if link.StartsAt != nil {
		startsAt = link.StartsAt.UTC()
	}
	if link.ExpiresAt != nil {
		expiresAt = link.ExpiresAt.UTC()
	}

	placeholders := make([]string, 23)
	for i := range placeholders {
		placeholders[i] = s.ph(i + 1)
	}

	query := fmt.Sprintf(`INSERT INTO shortlinks (%s) VALUES (%s)`,
		selectShortLinkCols, strings.Join(placeholders, ", "))

	_, err = s.db.ExecContext(ctx, query,
		link.ID, link.TenantID, link.Domain, link.Slug, link.DestinationURL,
		link.StatusCode, link.Title, tagsJSON, link.Active, utmsJSON,
		link.PreserveQueryParams, startsAt, expiresAt, link.ExpiredURL,
		link.MaxClicks, link.ClickCount, link.PasswordHash, variantsJSON,
		deviceJSON, metaJSON, link.CreatedBy, link.CreatedAt.UTC(), link.UpdatedAt.UTC(),
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrSlugExists
		}
		return err
	}
	return nil
}

func scanShortLink(row interface{ Scan(...any) error }) (ShortLink, error) {
	var link ShortLink
	var tagsJSON, utmsJSON, variantsJSON, deviceJSON, metaJSON string
	var startsAt, expiresAt sql.NullTime

	err := row.Scan(
		&link.ID, &link.TenantID, &link.Domain, &link.Slug, &link.DestinationURL,
		&link.StatusCode, &link.Title, &tagsJSON, &link.Active, &utmsJSON,
		&link.PreserveQueryParams, &startsAt, &expiresAt, &link.ExpiredURL,
		&link.MaxClicks, &link.ClickCount, &link.PasswordHash, &variantsJSON,
		&deviceJSON, &metaJSON, &link.CreatedBy, &link.CreatedAt, &link.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ShortLink{}, ErrNotFound
		}
		return ShortLink{}, err
	}
	if startsAt.Valid {
		t := startsAt.Time.UTC()
		link.StartsAt = &t
	}
	if expiresAt.Valid {
		t := expiresAt.Time.UTC()
		link.ExpiresAt = &t
	}
	if tagsJSON != "" && tagsJSON != "[]" {
		_ = json.Unmarshal([]byte(tagsJSON), &link.Tags)
	}
	if utmsJSON != "" && utmsJSON != "{}" {
		_ = json.Unmarshal([]byte(utmsJSON), &link.UTMs)
	}
	if variantsJSON != "" && variantsJSON != "[]" {
		_ = json.Unmarshal([]byte(variantsJSON), &link.Variants)
	}
	if deviceJSON != "" && deviceJSON != "{}" {
		_ = json.Unmarshal([]byte(deviceJSON), &link.DeviceTargets)
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &link.Metadata)
	}
	link.CreatedAt = link.CreatedAt.UTC()
	link.UpdatedAt = link.UpdatedAt.UTC()
	return link, nil
}

// GetLink busca um ShortLink pelo ID dentro do tenant informado.
func (s *SQLStore) GetLink(ctx context.Context, tenantID, id string) (ShortLink, error) {
	query := fmt.Sprintf(`SELECT %s FROM shortlinks WHERE tenant_id = %s AND id = %s`,
		selectShortLinkCols, s.ph(1), s.ph(2))
	return scanShortLink(s.db.QueryRowContext(ctx, query, tenantID, id))
}

// GetLinkBySlug busca um ShortLink por (tenant_id, domain, slug).
func (s *SQLStore) GetLinkBySlug(ctx context.Context, tenantID, domain, slug string) (ShortLink, error) {
	query := fmt.Sprintf(`SELECT %s FROM shortlinks WHERE tenant_id = %s AND domain = %s AND slug = %s`,
		selectShortLinkCols, s.ph(1), s.ph(2), s.ph(3))
	return scanShortLink(s.db.QueryRowContext(ctx, query, tenantID, domain, slug))
}

// SlugExists verifica se (tenant_id, domain, slug) já existe na tabela shortlinks.
func (s *SQLStore) SlugExists(ctx context.Context, tenantID, domain, slug, excludeID string) (bool, error) {
	var query string
	var args []any
	if excludeID != "" {
		query = fmt.Sprintf(`SELECT COUNT(1) FROM shortlinks WHERE tenant_id = %s AND domain = %s AND slug = %s AND id <> %s`,
			s.ph(1), s.ph(2), s.ph(3), s.ph(4))
		args = []any{tenantID, domain, slug, excludeID}
	} else {
		query = fmt.Sprintf(`SELECT COUNT(1) FROM shortlinks WHERE tenant_id = %s AND domain = %s AND slug = %s`,
			s.ph(1), s.ph(2), s.ph(3))
		args = []any{tenantID, domain, slug}
	}
	var cnt int64
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&cnt); err != nil {
		return false, err
	}
	return cnt > 0, nil
}

// UpdateLink atualiza os campos mutáveis de um ShortLink existente no tenant.
func (s *SQLStore) UpdateLink(ctx context.Context, link ShortLink) error {
	tagsJSON, err := marshalOrDefault(link.Tags, "[]")
	if err != nil {
		return err
	}
	utmsJSON, err := marshalOrDefault(link.UTMs, "{}")
	if err != nil {
		return err
	}
	variantsJSON, err := marshalOrDefault(link.Variants, "[]")
	if err != nil {
		return err
	}
	deviceJSON, err := marshalOrDefault(link.DeviceTargets, "{}")
	if err != nil {
		return err
	}
	metaJSON := "{}"
	if len(link.Metadata) > 0 {
		metaJSON, err = marshalOrDefault(link.Metadata, "{}")
		if err != nil {
			return err
		}
	}

	var startsAt, expiresAt any
	if link.StartsAt != nil {
		startsAt = link.StartsAt.UTC()
	}
	if link.ExpiresAt != nil {
		expiresAt = link.ExpiresAt.UTC()
	}

	query := fmt.Sprintf(`UPDATE shortlinks SET
		domain = %s, slug = %s, destination_url = %s, status_code = %s,
		title = %s, tags_json = %s, active = %s, utms_json = %s,
		preserve_query_params = %s, starts_at = %s, expires_at = %s,
		expired_url = %s, max_clicks = %s, password_hash = %s,
		variants_json = %s, device_targets_json = %s, metadata_json = %s,
		updated_at = %s
		WHERE tenant_id = %s AND id = %s`,
		s.ph(1), s.ph(2), s.ph(3), s.ph(4),
		s.ph(5), s.ph(6), s.ph(7), s.ph(8),
		s.ph(9), s.ph(10), s.ph(11),
		s.ph(12), s.ph(13), s.ph(14),
		s.ph(15), s.ph(16), s.ph(17),
		s.ph(18), s.ph(19), s.ph(20),
	)
	res, err := s.db.ExecContext(ctx, query,
		link.Domain, link.Slug, link.DestinationURL, link.StatusCode,
		link.Title, tagsJSON, link.Active, utmsJSON,
		link.PreserveQueryParams, startsAt, expiresAt,
		link.ExpiredURL, link.MaxClicks, link.PasswordHash,
		variantsJSON, deviceJSON, metaJSON,
		link.UpdatedAt.UTC(), link.TenantID, link.ID,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrSlugExists
		}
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

// DeleteLink exclui um ShortLink pertencente ao tenant informado.
func (s *SQLStore) DeleteLink(ctx context.Context, tenantID, id string) error {
	query := fmt.Sprintf(`DELETE FROM shortlinks WHERE tenant_id = %s AND id = %s`, s.ph(1), s.ph(2))
	res, err := s.db.ExecContext(ctx, query, tenantID, id)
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

// ListLinks lista os ShortLinks de um tenant com suporte a filtros.
func (s *SQLStore) ListLinks(ctx context.Context, tenantID string, filter ListFilter) ([]ShortLink, error) {
	clauses := []string{fmt.Sprintf("tenant_id = %s", s.ph(1))}
	args := []any{tenantID}
	argIdx := 2

	if filter.Domain != "" {
		clauses = append(clauses, fmt.Sprintf("domain = %s", s.ph(argIdx)))
		args = append(args, NormalizeDomain(filter.Domain))
		argIdx++
	}
	if filter.Active != nil {
		clauses = append(clauses, fmt.Sprintf("active = %s", s.ph(argIdx)))
		args = append(args, *filter.Active)
		argIdx++
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		p1, p2, p3 := s.ph(argIdx), s.ph(argIdx+1), s.ph(argIdx+2)
		clauses = append(clauses, fmt.Sprintf("(LOWER(slug) LIKE %s OR LOWER(title) LIKE %s OR LOWER(destination_url) LIKE %s)", p1, p2, p3))
		args = append(args, like, like, like)
		argIdx += 3
	}

	query := fmt.Sprintf(`SELECT %s FROM shortlinks WHERE %s ORDER BY created_at DESC`,
		selectShortLinkCols, strings.Join(clauses, " AND "))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tagFilter := strings.ToLower(strings.TrimSpace(filter.Tag))
	var out []ShortLink
	for rows.Next() {
		link, err := scanShortLink(rows)
		if err != nil {
			return nil, err
		}
		if tagFilter != "" && !hasTag(link.Tags, tagFilter) {
			continue
		}
		out = append(out, link)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return nil, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

// IncrementClickCount incrementa click_count atomicamente respeitando maxClicks.
func (s *SQLStore) IncrementClickCount(ctx context.Context, tenantID, linkID string, maxClicks int64) (ShortLink, error) {
	var query string
	var args []any
	if maxClicks > 0 {
		query = fmt.Sprintf(`UPDATE shortlinks SET click_count = click_count + 1 WHERE tenant_id = %s AND id = %s AND click_count < %s`,
			s.ph(1), s.ph(2), s.ph(3))
		args = []any{tenantID, linkID, maxClicks}
	} else {
		query = fmt.Sprintf(`UPDATE shortlinks SET click_count = click_count + 1 WHERE tenant_id = %s AND id = %s`,
			s.ph(1), s.ph(2))
		args = []any{tenantID, linkID}
	}
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return ShortLink{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return ShortLink{}, err
	}
	if affected == 0 {
		if maxClicks > 0 {
			return ShortLink{}, ErrMaxClicksReached
		}
		return ShortLink{}, ErrNotFound
	}
	return s.GetLink(ctx, tenantID, linkID)
}

// CreateContactLink grava um registro na tabela shortlink_contact_links.
func (s *SQLStore) CreateContactLink(ctx context.Context, cl ContactLink) error {
	metaJSON := "{}"
	if len(cl.CustomMetadata) > 0 {
		b, err := json.Marshal(cl.CustomMetadata)
		if err != nil {
			return err
		}
		metaJSON = string(b)
	}
	query := fmt.Sprintf(`INSERT INTO shortlink_contact_links (
		id, tenant_id, short_link_id, token, contact_id, channel, campaign_id, custom_metadata_json, created_at
	) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s)`,
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7), s.ph(8), s.ph(9))
	_, err := s.db.ExecContext(ctx, query,
		cl.ID, cl.TenantID, cl.ShortLinkID, cl.Token, cl.ContactID,
		cl.Channel, cl.CampaignID, metaJSON, cl.CreatedAt.UTC(),
	)
	return err
}

// GetContactLinkByToken recupera um ContactLink pelo token emitido para o ShortLink.
func (s *SQLStore) GetContactLinkByToken(ctx context.Context, tenantID, shortLinkID, token string) (ContactLink, error) {
	query := fmt.Sprintf(`SELECT id, tenant_id, short_link_id, token, contact_id, channel, campaign_id, custom_metadata_json, created_at
		FROM shortlink_contact_links
		WHERE tenant_id = %s AND short_link_id = %s AND token = %s`,
		s.ph(1), s.ph(2), s.ph(3))
	var cl ContactLink
	var metaJSON string
	err := s.db.QueryRowContext(ctx, query, tenantID, shortLinkID, token).Scan(
		&cl.ID, &cl.TenantID, &cl.ShortLinkID, &cl.Token, &cl.ContactID,
		&cl.Channel, &cl.CampaignID, &metaJSON, &cl.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ContactLink{}, ErrNotFound
		}
		return ContactLink{}, err
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &cl.CustomMetadata)
	}
	cl.CreatedAt = cl.CreatedAt.UTC()
	return cl, nil
}

// RecordClick persiste um ClickEvent na tabela shortlink_clicks.
func (s *SQLStore) RecordClick(ctx context.Context, click ClickEvent) error {
	utmsJSON, err := marshalOrDefault(click.UTMs, "{}")
	if err != nil {
		return err
	}
	metaJSON := "{}"
	if len(click.CustomMetadata) > 0 {
		metaJSON, err = marshalOrDefault(click.CustomMetadata, "{}")
		if err != nil {
			return err
		}
	}
	placeholders := make([]string, 18)
	for i := range placeholders {
		placeholders[i] = s.ph(i + 1)
	}
	query := fmt.Sprintf(`INSERT INTO shortlink_clicks (
		id, tenant_id, short_link_id, contact_link_id, contact_id, visitor_id,
		channel, campaign_id, clicked_at, ip_hash, user_agent, device, os,
		browser, referrer, variant_key, utms_json, custom_metadata_json
	) VALUES (%s)`, strings.Join(placeholders, ", "))

	_, err = s.db.ExecContext(ctx, query,
		click.ID, click.TenantID, click.ShortLinkID, click.ContactLinkID,
		click.ContactID, click.VisitorID, click.Channel, click.CampaignID,
		click.ClickedAt.UTC(), click.IPHash, click.UserAgent, click.Device,
		click.OS, click.Browser, click.Referrer, click.VariantKey,
		utmsJSON, metaJSON,
	)
	return err
}

const selectClickCols = `id, tenant_id, short_link_id, contact_link_id, contact_id, visitor_id, channel, campaign_id, clicked_at, ip_hash, user_agent, device, os, browser, referrer, variant_key, utms_json, custom_metadata_json`

func scanClickEvent(row interface{ Scan(...any) error }) (ClickEvent, error) {
	var c ClickEvent
	var utmsJSON, metaJSON string
	err := row.Scan(
		&c.ID, &c.TenantID, &c.ShortLinkID, &c.ContactLinkID, &c.ContactID,
		&c.VisitorID, &c.Channel, &c.CampaignID, &c.ClickedAt, &c.IPHash,
		&c.UserAgent, &c.Device, &c.OS, &c.Browser, &c.Referrer,
		&c.VariantKey, &utmsJSON, &metaJSON,
	)
	if err != nil {
		return ClickEvent{}, err
	}
	if utmsJSON != "" && utmsJSON != "{}" {
		_ = json.Unmarshal([]byte(utmsJSON), &c.UTMs)
	}
	if metaJSON != "" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &c.CustomMetadata)
	}
	c.ClickedAt = c.ClickedAt.UTC()
	return c, nil
}

// ListLinkClicks retorna todos os cliques de um ShortLink na janela [from, to].
func (s *SQLStore) ListLinkClicks(ctx context.Context, tenantID, linkID string, from, to *time.Time) ([]ClickEvent, error) {
	clauses := []string{
		fmt.Sprintf("tenant_id = %s", s.ph(1)),
		fmt.Sprintf("short_link_id = %s", s.ph(2)),
	}
	args := []any{tenantID, linkID}
	idx := 3
	if from != nil {
		clauses = append(clauses, fmt.Sprintf("clicked_at >= %s", s.ph(idx)))
		args = append(args, from.UTC())
		idx++
	}
	if to != nil {
		clauses = append(clauses, fmt.Sprintf("clicked_at <= %s", s.ph(idx)))
		args = append(args, to.UTC())
		idx++
	}
	query := fmt.Sprintf(`SELECT %s FROM shortlink_clicks WHERE %s ORDER BY clicked_at ASC`,
		selectClickCols, strings.Join(clauses, " AND "))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ClickEvent
	for rows.Next() {
		c, err := scanClickEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListContactClicks retorna os cliques identificados de um contato no tenant.
func (s *SQLStore) ListContactClicks(ctx context.Context, tenantID, contactID string, limit int) ([]ClickEvent, error) {
	query := fmt.Sprintf(`SELECT %s FROM shortlink_clicks WHERE tenant_id = %s AND contact_id = %s ORDER BY clicked_at DESC`,
		selectClickCols, s.ph(1), s.ph(2))
	args := []any{tenantID, contactID}
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ClickEvent
	for rows.Next() {
		c, err := scanClickEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate")
}
