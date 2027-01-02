// Package db provides lightweight database migrations, panic-safe transaction
// management, health checks, and fail-closed multi-tenant transaction scoping
// built exclusively on the Go standard library (database/sql).
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	// ErrNilDB indicates that a nil *sql.DB connection was provided.
	ErrNilDB = errors.New("db: nil database connection")
	// ErrNilFunc indicates that a nil callback function was provided.
	ErrNilFunc = errors.New("db: nil callback function")
	// ErrInvalidTableName indicates that a migrations table name failed validation.
	ErrInvalidTableName = errors.New("db: invalid table name")
	// ErrInvalidMigration indicates that a migration definition is incomplete or invalid.
	ErrInvalidMigration = errors.New("db: invalid migration")
	// ErrDuplicateMigration indicates that two migrations share the same version.
	ErrDuplicateMigration = errors.New("db: duplicate migration version")
	// ErrMigrationNotFound indicates that an applied migration version was not found in the supplied list.
	ErrMigrationNotFound = errors.New("db: migration not found")
	// ErrNoDownMigration indicates that a migration has neither DownFunc nor DownSQL defined.
	ErrNoDownMigration = errors.New("db: migration has no down step")
	// ErrInvalidSteps indicates that a non-positive step count was passed to Down.
	ErrInvalidSteps = errors.New("db: steps must be greater than zero")
	// ErrInvalidTimeout indicates that a negative timeout was passed to HealthCheck.
	ErrInvalidTimeout = errors.New("db: timeout must not be negative")
	// ErrMissingTenant indicates that no tenant identifier was provided.
	ErrMissingTenant = errors.New("db: missing tenant id")
	// ErrInvalidTenant indicates that a tenant identifier failed validation.
	ErrInvalidTenant = errors.New("db: invalid tenant id")
)

// WithTx executes fn inside a database transaction. If fn returns an error or
// panics, the transaction is rolled back automatically; panics are re-thrown
// after rollback. If fn succeeds, the transaction is committed.
func WithTx(
	ctx context.Context,
	conn *sql.DB,
	opts *sql.TxOptions,
	fn func(ctx context.Context, tx *sql.Tx) error,
) error {
	if conn == nil {
		return ErrNilDB
	}
	if fn == nil {
		return ErrNilFunc
	}
	if ctx == nil {
		ctx = context.Background()
	}

	tx, err := conn.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("db: begin tx: %w", err)
	}

	done := false
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			panic(r)
		}
		if !done {
			_ = tx.Rollback()
		}
	}()

	if err := fn(ctx, tx); err != nil {
		done = true
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			return errors.Join(err, fmt.Errorf("db: rollback tx: %w", rbErr))
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		done = true
		return fmt.Errorf("db: commit tx: %w", err)
	}
	done = true
	return nil
}

// HealthCheck verifies database connectivity by calling PingContext with the
// given timeout. If timeout is zero, ctx is used as-is. A negative timeout
// returns ErrInvalidTimeout.
func HealthCheck(ctx context.Context, conn *sql.DB, timeout time.Duration) error {
	if conn == nil {
		return ErrNilDB
	}
	if timeout < 0 {
		return ErrInvalidTimeout
	}
	if ctx == nil {
		ctx = context.Background()
	}

	pingCtx := ctx
	var cancel context.CancelFunc
	if timeout > 0 {
		pingCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	if err := conn.PingContext(pingCtx); err != nil {
		return fmt.Errorf("db: health check: %w", err)
	}
	return nil
}
