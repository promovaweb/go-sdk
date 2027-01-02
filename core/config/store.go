package config

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// Store persists dynamic per-tenant configuration overrides.
type Store interface {
	Get(ctx context.Context, tenantID, key string) (string, bool, error)
	Set(ctx context.Context, tenantID, key, value string) error
	Delete(ctx context.Context, tenantID, key string) error
	List(ctx context.Context, tenantID string) (map[string]string, error)
}

// MemoryStore is an in-memory, concurrency-safe implementation of Store.
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]map[string]string
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]map[string]string),
	}
}

// Get retrieves the override value for tenantID and key.
func (s *MemoryStore) Get(ctx context.Context, tenantID, key string) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	if err := tenant.Validate(tenantID); err != nil {
		return "", false, err
	}
	if strings.TrimSpace(key) == "" {
		return "", false, ErrInvalidKey
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	tMap, ok := s.data[tenantID]
	if !ok {
		return "", false, nil
	}
	val, exists := tMap[key]
	return val, exists, nil
}

// Set creates or updates the override value for tenantID and key.
func (s *MemoryStore) Set(ctx context.Context, tenantID, key, value string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if strings.TrimSpace(key) == "" {
		return ErrInvalidKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tMap, ok := s.data[tenantID]
	if !ok {
		tMap = make(map[string]string)
		s.data[tenantID] = tMap
	}
	tMap[key] = value
	return nil
}

// Delete removes the override for tenantID and key.
func (s *MemoryStore) Delete(ctx context.Context, tenantID, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if strings.TrimSpace(key) == "" {
		return ErrInvalidKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if tMap, ok := s.data[tenantID]; ok {
		delete(tMap, key)
		if len(tMap) == 0 {
			delete(s.data, tenantID)
		}
	}
	return nil
}

// List returns a defensive copy of all overrides for tenantID.
func (s *MemoryStore) List(ctx context.Context, tenantID string) (map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	tMap, ok := s.data[tenantID]
	if !ok {
		return map[string]string{}, nil
	}
	return maps.Clone(tMap), nil
}

// DefaultTableName is the default SQL table used by SQLStore.
const DefaultTableName = "config_overrides"

// SQLStore persists per-tenant configuration overrides in a *sql.DB database.
type SQLStore struct {
	db    *sql.DB
	table string
}

// NewSQLStore creates a SQLStore backed by db using tableName (or DefaultTableName if empty).
func NewSQLStore(db *sql.DB, tableName string) (*SQLStore, error) {
	if db == nil {
		return nil, errors.New("config: sql db is nil")
	}
	if tableName == "" {
		tableName = DefaultTableName
	}
	if !isSafeIdentifier(tableName) {
		return nil, fmt.Errorf("config: invalid table name %q", tableName)
	}
	return &SQLStore{
		db:    db,
		table: tableName,
	}, nil
}

// EnsureSchema creates the overrides table if it does not already exist.
func (s *SQLStore) EnsureSchema(ctx context.Context) error {
	query := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		tenant_id TEXT NOT NULL,
		config_key TEXT NOT NULL,
		config_value TEXT NOT NULL,
		PRIMARY KEY (tenant_id, config_key)
	)`, s.table)
	_, err := s.db.ExecContext(ctx, query)
	return err
}

// Get retrieves the override value for tenantID and key from SQL.
func (s *SQLStore) Get(ctx context.Context, tenantID, key string) (string, bool, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return "", false, err
	}
	if strings.TrimSpace(key) == "" {
		return "", false, ErrInvalidKey
	}

	query := fmt.Sprintf(`SELECT config_value FROM %s WHERE tenant_id = ? AND config_key = ?`, s.table)
	var val string
	err := s.db.QueryRowContext(ctx, query, tenantID, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// Set inserts or updates the override value for tenantID and key in SQL.
func (s *SQLStore) Set(ctx context.Context, tenantID, key, value string) error {
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if strings.TrimSpace(key) == "" {
		return ErrInvalidKey
	}

	query := fmt.Sprintf(
		`INSERT INTO %s (tenant_id, config_key, config_value) VALUES (?, ?, ?) ON CONFLICT (tenant_id, config_key) DO UPDATE SET config_value = EXCLUDED.config_value`,
		s.table,
	)
	_, err := s.db.ExecContext(ctx, query, tenantID, key, value)
	return err
}

// Delete removes the override for tenantID and key from SQL.
func (s *SQLStore) Delete(ctx context.Context, tenantID, key string) error {
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if strings.TrimSpace(key) == "" {
		return ErrInvalidKey
	}

	query := fmt.Sprintf(`DELETE FROM %s WHERE tenant_id = ? AND config_key = ?`, s.table)
	_, err := s.db.ExecContext(ctx, query, tenantID, key)
	return err
}

// List returns all overrides for tenantID from SQL.
func (s *SQLStore) List(ctx context.Context, tenantID string) (map[string]string, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`SELECT config_key, config_value FROM %s WHERE tenant_id = ?`, s.table)
	rows, err := s.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func isSafeIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLetter {
			return false
		}
		if !isLetter && !isDigit {
			return false
		}
	}
	return true
}
