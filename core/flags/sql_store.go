package flags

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

// WithPostgresPlaceholders troca placeholders posicionais de '?' para '$1, $2, ...'
// e utiliza sintaxe ON CONFLICT compatível com PostgreSQL.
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

func (s *SQLStore) UpsertFlag(ctx context.Context, flag Flag) error {
	if err := flag.Validate(); err != nil {
		return err
	}
	now := time.Now().UTC()
	if flag.CreatedAt.IsZero() {
		flag.CreatedAt = now
	}
	flag.UpdatedAt = now

	defJSON, err := json.Marshal(flag.DefaultValue)
	if err != nil {
		return err
	}
	rules := flag.Rules
	if rules == nil {
		rules = []TargetingRule{}
	}
	rulesJSON, err := json.Marshal(rules)
	if err != nil {
		return err
	}
	overrides := flag.TenantOverrides
	if overrides == nil {
		overrides = map[string]any{}
	}
	overridesJSON, err := json.Marshal(overrides)
	if err != nil {
		return err
	}

	var query string
	if s.postgres {
		query = fmt.Sprintf(`INSERT INTO feature_flags (
			id, tenant_id, flag_key, name, description, kind, enabled,
			default_value_json, rollout_percent, entitlement_feature,
			rules_json, tenant_overrides_json, created_at, updated_at
		) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)
		ON CONFLICT (tenant_id, flag_key) DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			kind = EXCLUDED.kind,
			enabled = EXCLUDED.enabled,
			default_value_json = EXCLUDED.default_value_json,
			rollout_percent = EXCLUDED.rollout_percent,
			entitlement_feature = EXCLUDED.entitlement_feature,
			rules_json = EXCLUDED.rules_json,
			tenant_overrides_json = EXCLUDED.tenant_overrides_json,
			updated_at = EXCLUDED.updated_at`,
			s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7),
			s.ph(8), s.ph(9), s.ph(10), s.ph(11), s.ph(12), s.ph(13), s.ph(14),
		)
	} else {
		query = fmt.Sprintf(`INSERT INTO feature_flags (
			id, tenant_id, flag_key, name, description, kind, enabled,
			default_value_json, rollout_percent, entitlement_feature,
			rules_json, tenant_overrides_json, created_at, updated_at
		) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)
		ON CONFLICT (tenant_id, flag_key) DO UPDATE SET
			name = excluded.name,
			description = excluded.description,
			kind = excluded.kind,
			enabled = excluded.enabled,
			default_value_json = excluded.default_value_json,
			rollout_percent = excluded.rollout_percent,
			entitlement_feature = excluded.entitlement_feature,
			rules_json = excluded.rules_json,
			tenant_overrides_json = excluded.tenant_overrides_json,
			updated_at = excluded.updated_at`,
			s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7),
			s.ph(8), s.ph(9), s.ph(10), s.ph(11), s.ph(12), s.ph(13), s.ph(14),
		)
	}

	_, err = s.db.ExecContext(ctx, query,
		flag.ID, flag.TenantID, flag.Key, flag.Name, flag.Description, string(flag.Kind),
		flag.Enabled, string(defJSON), flag.RolloutPercent, flag.EntitlementFeature,
		string(rulesJSON), string(overridesJSON), flag.CreatedAt, flag.UpdatedAt,
	)
	return err
}

func (s *SQLStore) GetFlag(ctx context.Context, tenantID, key string) (Flag, error) {
	query := fmt.Sprintf(`SELECT
		id, tenant_id, flag_key, name, description, kind, enabled,
		default_value_json, rollout_percent, entitlement_feature,
		rules_json, tenant_overrides_json, created_at, updated_at
		FROM feature_flags WHERE tenant_id = %s AND flag_key = %s`,
		s.ph(1), s.ph(2),
	)
	row := s.db.QueryRowContext(ctx, query, tenantID, key)
	f, err := scanFlag(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Flag{}, ErrNotFound
	}
	return f, err
}

func (s *SQLStore) ListFlags(ctx context.Context, tenantID string) ([]Flag, error) {
	query := fmt.Sprintf(`SELECT
		id, tenant_id, flag_key, name, description, kind, enabled,
		default_value_json, rollout_percent, entitlement_feature,
		rules_json, tenant_overrides_json, created_at, updated_at
		FROM feature_flags WHERE tenant_id = %s ORDER BY flag_key ASC`,
		s.ph(1),
	)
	rows, err := s.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Flag, 0)
	for rows.Next() {
		f, err := scanFlag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *SQLStore) DeleteFlag(ctx context.Context, tenantID, key string) error {
	query := fmt.Sprintf(`DELETE FROM feature_flags WHERE tenant_id = %s AND flag_key = %s`,
		s.ph(1), s.ph(2),
	)
	res, err := s.db.ExecContext(ctx, query, tenantID, key)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanFlag(sc scanner) (Flag, error) {
	var f Flag
	var kindStr, defJSON, rulesJSON, overridesJSON string
	if err := sc.Scan(
		&f.ID, &f.TenantID, &f.Key, &f.Name, &f.Description, &kindStr,
		&f.Enabled, &defJSON, &f.RolloutPercent, &f.EntitlementFeature,
		&rulesJSON, &overridesJSON, &f.CreatedAt, &f.UpdatedAt,
	); err != nil {
		return Flag{}, err
	}
	f.Kind = FlagKind(kindStr)
	if defJSON != "" {
		if err := json.Unmarshal([]byte(defJSON), &f.DefaultValue); err != nil {
			return Flag{}, err
		}
	}
	if rulesJSON != "" {
		if err := json.Unmarshal([]byte(rulesJSON), &f.Rules); err != nil {
			return Flag{}, err
		}
	}
	if overridesJSON != "" {
		if err := json.Unmarshal([]byte(overridesJSON), &f.TenantOverrides); err != nil {
			return Flag{}, err
		}
	}
	return f, nil
}
