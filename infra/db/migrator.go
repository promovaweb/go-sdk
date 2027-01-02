package db

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	// DefaultTableName is the default table used to track applied migrations.
	DefaultTableName = "schema_migrations"
	maxTableNameLen  = 128
)

// Migration defines a single forward and optional rollback database migration.
// When UpFunc is set, it takes precedence over UpSQL. Likewise, DownFunc takes
// precedence over DownSQL.
type Migration struct {
	Version  string
	Name     string
	UpSQL    string
	DownSQL  string
	UpFunc   func(ctx context.Context, tx *sql.Tx) error
	DownFunc func(ctx context.Context, tx *sql.Tx) error
}

// MigrationRecord represents a migration persisted in the migrations table.
type MigrationRecord struct {
	Version   string
	Name      string
	AppliedAt time.Time
}

type migratorConfig struct {
	tableName string
	clock     func() time.Time
}

// MigratorOption configures a Migrator instance.
type MigratorOption func(*migratorConfig)

// WithTableName sets the table name used to store migration records.
// The name must be non-empty and contain only ASCII letters, digits, and
// underscores ([a-zA-Z0-9_]).
func WithTableName(name string) MigratorOption {
	return func(cfg *migratorConfig) {
		cfg.tableName = name
	}
}

// WithClock overrides the clock function used to record AppliedAt timestamps.
// If fn is nil, the default UTC wall clock is retained.
func WithClock(fn func() time.Time) MigratorOption {
	return func(cfg *migratorConfig) {
		if fn != nil {
			cfg.clock = fn
		}
	}
}

// Migrator manages schema migrations on a *sql.DB connection.
type Migrator struct {
	db        *sql.DB
	tableName string
	clock     func() time.Time
}

// NewMigrator creates a Migrator bound to conn with optional configuration.
func NewMigrator(conn *sql.DB, opts ...MigratorOption) (*Migrator, error) {
	if conn == nil {
		return nil, ErrNilDB
	}

	cfg := migratorConfig{
		tableName: DefaultTableName,
		clock:     func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if err := validateTableName(cfg.tableName); err != nil {
		return nil, err
	}

	return &Migrator{
		db:        conn,
		tableName: cfg.tableName,
		clock:     cfg.clock,
	}, nil
}

// TableName returns the validated migrations tracking table name.
func (m *Migrator) TableName() string {
	return m.tableName
}

// EnsureTable creates the migrations tracking table if it does not already exist.
func (m *Migrator) EnsureTable(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	query := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (version VARCHAR(255) PRIMARY KEY, name VARCHAR(255) NOT NULL, applied_at TIMESTAMP NOT NULL)",
		m.tableName,
	)
	if _, err := m.db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("db: ensure migrations table: %w", err)
	}
	return nil
}

// Applied returns all applied migration records ordered by version ascending.
func (m *Migrator) Applied(ctx context.Context) ([]MigrationRecord, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := m.EnsureTable(ctx); err != nil {
		return nil, err
	}

	query := fmt.Sprintf(
		"SELECT version, name, applied_at FROM %s ORDER BY version ASC",
		m.tableName,
	)
	rows, err := m.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("db: query applied migrations: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var records []MigrationRecord
	for rows.Next() {
		var rec MigrationRecord
		var rawTime any
		if err := rows.Scan(&rec.Version, &rec.Name, &rawTime); err != nil {
			return nil, fmt.Errorf("db: scan migration record: %w", err)
		}
		parsed, err := parseAppliedAt(rawTime)
		if err != nil {
			return nil, fmt.Errorf("db: parse applied_at for %s: %w", rec.Version, err)
		}
		rec.AppliedAt = parsed
		records = append(records, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: iterate applied migrations: %w", err)
	}

	return records, nil
}

// Pending returns the subset of migrations that have not yet been applied,
// sorted by Version ascending.
func (m *Migrator) Pending(ctx context.Context, migrations []Migration) ([]Migration, error) {
	sorted, err := validateAndSortMigrations(migrations, false)
	if err != nil {
		return nil, err
	}

	applied, err := m.Applied(ctx)
	if err != nil {
		return nil, err
	}

	appliedSet := make(map[string]struct{}, len(applied))
	for _, rec := range applied {
		appliedSet[rec.Version] = struct{}{}
	}

	var pending []Migration
	for _, mig := range sorted {
		if _, ok := appliedSet[mig.Version]; !ok {
			pending = append(pending, mig)
		}
	}
	return pending, nil
}

// Up validates, sorts by Version ascending, and applies all pending migrations.
// Each migration runs inside its own atomic transaction together with its
// tracking record insert. It returns the number of migrations applied.
func (m *Migrator) Up(ctx context.Context, migrations []Migration) (int, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	sorted, err := validateAndSortMigrations(migrations, true)
	if err != nil {
		return 0, err
	}

	applied, err := m.Applied(ctx)
	if err != nil {
		return 0, err
	}

	appliedSet := make(map[string]struct{}, len(applied))
	for _, rec := range applied {
		appliedSet[rec.Version] = struct{}{}
	}

	insertQuery := fmt.Sprintf(
		"INSERT INTO %s (version, name, applied_at) VALUES (?, ?, ?)",
		m.tableName,
	)

	count := 0
	for _, mig := range sorted {
		if _, ok := appliedSet[mig.Version]; ok {
			continue
		}

		err := WithTx(ctx, m.db, nil, func(txCtx context.Context, tx *sql.Tx) error {
			if mig.UpFunc != nil {
				if err := mig.UpFunc(txCtx, tx); err != nil {
					return err
				}
			} else {
				if _, err := tx.ExecContext(txCtx, mig.UpSQL); err != nil {
					return err
				}
			}

			if _, err := tx.ExecContext(txCtx, insertQuery, mig.Version, mig.Name, m.clock().UTC()); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			return count, fmt.Errorf("db: apply migration %s (%s): %w", mig.Version, mig.Name, err)
		}
		count++
	}

	return count, nil
}

// Down reverts up to steps applied migrations in reverse Version order.
// Each rollback runs inside its own atomic transaction together with removing
// its tracking record. It returns the number of migrations reverted.
func (m *Migrator) Down(ctx context.Context, migrations []Migration, steps int) (int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if steps <= 0 {
		return 0, ErrInvalidSteps
	}

	sorted, err := validateAndSortMigrations(migrations, false)
	if err != nil {
		return 0, err
	}

	byVersion := make(map[string]Migration, len(sorted))
	for _, mig := range sorted {
		byVersion[mig.Version] = mig
	}

	applied, err := m.Applied(ctx)
	if err != nil {
		return 0, err
	}

	deleteQuery := fmt.Sprintf(
		"DELETE FROM %s WHERE version = ?",
		m.tableName,
	)

	count := 0
	for i := len(applied) - 1; i >= 0 && count < steps; i-- {
		rec := applied[i]
		mig, ok := byVersion[rec.Version]
		if !ok {
			return count, fmt.Errorf("%w: %s", ErrMigrationNotFound, rec.Version)
		}
		if mig.DownFunc == nil && strings.TrimSpace(mig.DownSQL) == "" {
			return count, fmt.Errorf("%w: %s", ErrNoDownMigration, rec.Version)
		}

		err := WithTx(ctx, m.db, nil, func(txCtx context.Context, tx *sql.Tx) error {
			if mig.DownFunc != nil {
				if err := mig.DownFunc(txCtx, tx); err != nil {
					return err
				}
			} else {
				if _, err := tx.ExecContext(txCtx, mig.DownSQL); err != nil {
					return err
				}
			}

			if _, err := tx.ExecContext(txCtx, deleteQuery, rec.Version); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			return count, fmt.Errorf("db: revert migration %s (%s): %w", rec.Version, rec.Name, err)
		}
		count++
	}

	return count, nil
}

func validateTableName(name string) error {
	if name == "" || len(name) > maxTableNameLen {
		return fmt.Errorf("%w: %q", ErrInvalidTableName, name)
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlphaNum && c != '_' {
			return fmt.Errorf("%w: disallowed character %q in %q", ErrInvalidTableName, c, name)
		}
	}
	return nil
}

func validateAndSortMigrations(migrations []Migration, requireUp bool) ([]Migration, error) {
	sorted := slices.Clone(migrations)
	seen := make(map[string]struct{}, len(sorted))
	for _, mig := range sorted {
		if strings.TrimSpace(mig.Version) == "" {
			return nil, fmt.Errorf("%w: empty version", ErrInvalidMigration)
		}
		if _, exists := seen[mig.Version]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateMigration, mig.Version)
		}
		seen[mig.Version] = struct{}{}

		if requireUp && mig.UpFunc == nil && strings.TrimSpace(mig.UpSQL) == "" {
			return nil, fmt.Errorf("%w: migration %s has neither UpSQL nor UpFunc", ErrInvalidMigration, mig.Version)
		}
	}

	slices.SortFunc(sorted, func(a, b Migration) int {
		return strings.Compare(a.Version, b.Version)
	})
	return sorted, nil
}

func parseAppliedAt(raw any) (time.Time, error) {
	switch v := raw.(type) {
	case time.Time:
		return v.UTC(), nil
	case string:
		return parseTimeString(v)
	case []byte:
		return parseTimeString(string(v))
	default:
		return time.Time{}, fmt.Errorf("unsupported timestamp type %T", raw)
	}
}

func parseTimeString(s string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse timestamp %q", s)
}
