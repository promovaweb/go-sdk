package db_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/db"
)

func TestNewMigratorValidation(t *testing.T) {
	t.Parallel()

	if _, err := db.NewMigrator(nil); !errors.Is(err, db.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	store := newMemStore()
	conn := store.openDB()
	defer func() { _ = conn.Close() }()

	invalidNames := []string{
		"",
		"schema-migrations",
		"schema.migrations",
		"schema migrations",
		"schema_migrations; DROP TABLE users;--",
		"schema'migrations",
		strings.Repeat("a", 129),
	}
	for _, name := range invalidNames {
		if _, err := db.NewMigrator(conn, db.WithTableName(name)); !errors.Is(err, db.ErrInvalidTableName) {
			t.Fatalf("table name %q: expected ErrInvalidTableName, got %v", name, err)
		}
	}

	mig, err := db.NewMigrator(conn, db.WithTableName("app_migrations_v2"))
	if err != nil {
		t.Fatalf("unexpected error for valid table name: %v", err)
	}
	if mig.TableName() != "app_migrations_v2" {
		t.Fatalf("expected table name app_migrations_v2, got %q", mig.TableName())
	}
}

func TestMigratorUpIdempotentPendingAppliedAndDown(t *testing.T) {
	t.Parallel()

	store := newMemStore()
	conn := store.openDB()
	defer func() { _ = conn.Close() }()

	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	mig, err := db.NewMigrator(conn, db.WithClock(func() time.Time {
		t := fixedNow
		fixedNow = fixedNow.Add(time.Minute)
		return t
	}))
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	// Intentionally out of order to verify sorting by Version.
	migrations := []db.Migration{
		{
			Version: "002",
			Name:    "create_orders",
			UpFunc: func(ctx context.Context, tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, "CREATE TABLE orders (id INT)")
				return err
			},
			DownFunc: func(ctx context.Context, tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, "DROP TABLE orders")
				return err
			},
		},
		{
			Version: "001",
			Name:    "create_users",
			UpSQL:   "CREATE TABLE users (id INT)",
			DownSQL: "DROP TABLE users",
		},
		{
			Version: "003",
			Name:    "create_invoices",
			UpSQL:   "CREATE TABLE invoices (id INT)",
			DownSQL: "DROP TABLE invoices",
		},
	}

	ctx := context.Background()

	// All 3 should be pending in ascending order.
	pending, err := mig.Pending(ctx, migrations)
	if err != nil {
		t.Fatalf("Pending failed: %v", err)
	}
	if len(pending) != 3 || pending[0].Version != "001" || pending[1].Version != "002" || pending[2].Version != "003" {
		t.Fatalf("unexpected pending list: %+v", pending)
	}

	// Apply all migrations.
	appliedCount, err := mig.Up(ctx, migrations)
	if err != nil {
		t.Fatalf("Up failed: %v", err)
	}
	if appliedCount != 3 {
		t.Fatalf("expected 3 applied migrations, got %d", appliedCount)
	}

	// Verify idempotency: running Up again applies 0.
	appliedAgain, err := mig.Up(ctx, migrations)
	if err != nil {
		t.Fatalf("second Up failed: %v", err)
	}
	if appliedAgain != 0 {
		t.Fatalf("expected 0 applied migrations on second Up, got %d", appliedAgain)
	}

	// Pending should now be empty.
	pending, err = mig.Pending(ctx, migrations)
	if err != nil {
		t.Fatalf("Pending after Up failed: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("expected 0 pending migrations, got %d", len(pending))
	}

	// Applied should list 001, 002, 003 with deterministic timestamps.
	applied, err := mig.Applied(ctx)
	if err != nil {
		t.Fatalf("Applied failed: %v", err)
	}
	if len(applied) != 3 {
		t.Fatalf("expected 3 applied records, got %d", len(applied))
	}
	if applied[0].Version != "001" || applied[0].Name != "create_users" || !applied[0].AppliedAt.Equal(time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected first applied record: %+v", applied[0])
	}
	if applied[2].Version != "003" || applied[2].Name != "create_invoices" {
		t.Fatalf("unexpected third applied record: %+v", applied[2])
	}

	// Verify execution order of SQL statements.
	stmts := store.snapshotStatements()
	wantStmts := []string{
		"CREATE TABLE users (id INT)",
		"CREATE TABLE orders (id INT)",
		"CREATE TABLE invoices (id INT)",
	}
	if len(stmts) != len(wantStmts) {
		t.Fatalf("expected %d statements, got %d: %v", len(wantStmts), len(stmts), stmts)
	}
	for i := range wantStmts {
		if stmts[i] != wantStmts[i] {
			t.Fatalf("statement[%d]: want %q, got %q", i, wantStmts[i], stmts[i])
		}
	}

	// Down 2 steps should revert 003 then 002.
	reverted, err := mig.Down(ctx, migrations, 2)
	if err != nil {
		t.Fatalf("Down(2) failed: %v", err)
	}
	if reverted != 2 {
		t.Fatalf("expected 2 reverted migrations, got %d", reverted)
	}

	applied, err = mig.Applied(ctx)
	if err != nil {
		t.Fatalf("Applied after Down failed: %v", err)
	}
	if len(applied) != 1 || applied[0].Version != "001" {
		t.Fatalf("expected only 001 applied, got %+v", applied)
	}

	pending, err = mig.Pending(ctx, migrations)
	if err != nil {
		t.Fatalf("Pending after Down failed: %v", err)
	}
	if len(pending) != 2 || pending[0].Version != "002" || pending[1].Version != "003" {
		t.Fatalf("expected 002 and 003 pending, got %+v", pending)
	}

	// Down with steps > remaining applied reverts remaining without error.
	reverted, err = mig.Down(ctx, migrations, 5)
	if err != nil {
		t.Fatalf("Down(5) failed: %v", err)
	}
	if reverted != 1 {
		t.Fatalf("expected 1 reverted migration, got %d", reverted)
	}
}

func TestMigratorDuplicateAndInvalidMigrations(t *testing.T) {
	t.Parallel()

	store := newMemStore()
	conn := store.openDB()
	defer func() { _ = conn.Close() }()

	mig, err := db.NewMigrator(conn)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	ctx := context.Background()

	// Duplicate versions.
	_, err = mig.Up(ctx, []db.Migration{
		{Version: "001", Name: "first", UpSQL: "CREATE TABLE a (id INT)"},
		{Version: "001", Name: "dup", UpSQL: "CREATE TABLE b (id INT)"},
	})
	if !errors.Is(err, db.ErrDuplicateMigration) {
		t.Fatalf("expected ErrDuplicateMigration, got %v", err)
	}

	// Empty version.
	_, err = mig.Up(ctx, []db.Migration{
		{Version: "   ", Name: "empty", UpSQL: "CREATE TABLE a (id INT)"},
	})
	if !errors.Is(err, db.ErrInvalidMigration) {
		t.Fatalf("expected ErrInvalidMigration for empty version, got %v", err)
	}

	// Missing UpSQL and UpFunc.
	_, err = mig.Up(ctx, []db.Migration{
		{Version: "001", Name: "noop"},
	})
	if !errors.Is(err, db.ErrInvalidMigration) {
		t.Fatalf("expected ErrInvalidMigration for missing up step, got %v", err)
	}

	// Invalid steps on Down.
	if _, err := mig.Down(ctx, nil, 0); !errors.Is(err, db.ErrInvalidSteps) {
		t.Fatalf("expected ErrInvalidSteps for steps=0, got %v", err)
	}
	if _, err := mig.Down(ctx, nil, -1); !errors.Is(err, db.ErrInvalidSteps) {
		t.Fatalf("expected ErrInvalidSteps for steps=-1, got %v", err)
	}
}

func TestMigratorRollbackOnError(t *testing.T) {
	t.Parallel()

	store := newMemStore()
	conn := store.openDB()
	defer func() { _ = conn.Close() }()

	boom := errors.New("syntax error")
	store.setExecErrOnSubstr("BROKEN SQL", boom)

	mig, err := db.NewMigrator(conn)
	if err != nil {
		t.Fatalf("NewMigrator failed: %v", err)
	}

	migrations := []db.Migration{
		{Version: "001", Name: "ok", UpSQL: "CREATE TABLE ok_table (id INT)"},
		{Version: "002", Name: "bad", UpSQL: "BROKEN SQL"},
		{Version: "003", Name: "never_runs", UpSQL: "CREATE TABLE never_table (id INT)"},
	}

	ctx := context.Background()
	count, err := mig.Up(ctx, migrations)
	if !errors.Is(err, boom) {
		t.Fatalf("expected boom error, got %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 applied before failure, got %d", count)
	}

	applied, err := mig.Applied(ctx)
	if err != nil {
		t.Fatalf("Applied failed: %v", err)
	}
	if len(applied) != 1 || applied[0].Version != "001" {
		t.Fatalf("expected only 001 committed after rollback of 002, got %+v", applied)
	}

	// Down when migration has no down step returns ErrNoDownMigration.
	if _, err := mig.Down(ctx, migrations, 1); !errors.Is(err, db.ErrNoDownMigration) {
		t.Fatalf("expected ErrNoDownMigration, got %v", err)
	}

	// Down when applied migration is missing from supplied slice returns ErrMigrationNotFound.
	if _, err := mig.Down(ctx, []db.Migration{{Version: "999", DownSQL: "DROP TABLE x"}}, 1); !errors.Is(err, db.ErrMigrationNotFound) {
		t.Fatalf("expected ErrMigrationNotFound, got %v", err)
	}
}

func TestWithTxCommitRollbackAndPanic(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	if err := db.WithTx(ctx, nil, nil, func(context.Context, *sql.Tx) error { return nil }); !errors.Is(err, db.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	store := newMemStore()
	conn := store.openDB()
	defer func() { _ = conn.Close() }()

	if err := db.WithTx(ctx, conn, nil, nil); !errors.Is(err, db.ErrNilFunc) {
		t.Fatalf("expected ErrNilFunc, got %v", err)
	}

	// 1. Successful commit.
	err := db.WithTx(ctx, conn, nil, func(txCtx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(txCtx, "INSERT INTO items VALUES (1)")
		return err
	})
	if err != nil {
		t.Fatalf("WithTx commit failed: %v", err)
	}
	if stmts := store.snapshotStatements(); len(stmts) != 1 {
		t.Fatalf("expected 1 committed statement, got %v", stmts)
	}

	// 2. Rollback on error.
	sentinel := errors.New("business rule failed")
	err = db.WithTx(ctx, conn, nil, func(txCtx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(txCtx, "INSERT INTO items VALUES (2)"); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}
	if stmts := store.snapshotStatements(); len(stmts) != 1 {
		t.Fatalf("expected rolled-back statement not to persist, got %v", stmts)
	}

	// 3. Rollback and re-panic on panic.
	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		_ = db.WithTx(ctx, conn, nil, func(txCtx context.Context, tx *sql.Tx) error {
			_, _ = tx.ExecContext(txCtx, "INSERT INTO items VALUES (3)")
			panic("unexpected crash")
		})
	}()
	if recovered != "unexpected crash" {
		t.Fatalf("expected re-thrown panic 'unexpected crash', got %v", recovered)
	}
	if stmts := store.snapshotStatements(); len(stmts) != 1 {
		t.Fatalf("expected panicked statement not to persist, got %v", stmts)
	}

	begins, commits, rollbacks := store.stats()
	if begins != 3 || commits != 1 || rollbacks != 2 {
		t.Fatalf("expected begins=3 commits=1 rollbacks=2, got begins=%d commits=%d rollbacks=%d", begins, commits, rollbacks)
	}
}

func TestHealthCheck(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	if err := db.HealthCheck(ctx, nil, time.Second); !errors.Is(err, db.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	store := newMemStore()
	conn := store.openDB()
	defer func() { _ = conn.Close() }()

	if err := db.HealthCheck(ctx, conn, -time.Second); !errors.Is(err, db.ErrInvalidTimeout) {
		t.Fatalf("expected ErrInvalidTimeout, got %v", err)
	}

	// Healthy ping.
	if err := db.HealthCheck(ctx, conn, time.Second); err != nil {
		t.Fatalf("expected healthy ping, got %v", err)
	}

	// Ping error propagation.
	pingFail := errors.New("connection refused")
	store.setPingErr(pingFail)
	if err := db.HealthCheck(ctx, conn, time.Second); !errors.Is(err, pingFail) {
		t.Fatalf("expected pingFail, got %v", err)
	}

	// Ping timeout.
	store.setPingErr(nil)
	store.setPingDelay(200 * time.Millisecond)
	if err := db.HealthCheck(ctx, conn, 20*time.Millisecond); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestTenantScopeFailClosed(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// RequireTenant validation.
	if _, err := db.RequireTenant(""); !errors.Is(err, db.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}
	invalidTenants := []string{
		"..",
		".",
		"acme/../other",
		"acme; DROP TABLE users",
		"acme corp",
		"acme/123",
		strings.Repeat("t", 129),
	}
	for _, tid := range invalidTenants {
		if _, err := db.RequireTenant(tid); !errors.Is(err, db.ErrInvalidTenant) {
			t.Fatalf("tenant %q: expected ErrInvalidTenant, got %v", tid, err)
		}
	}

	valid, err := db.RequireTenant("acme_prod-01.br")
	if err != nil || valid != "acme_prod-01.br" {
		t.Fatalf("expected valid tenant 'acme_prod-01.br', got %q, %v", valid, err)
	}

	store := newMemStore()
	conn := store.openDB()
	defer func() { _ = conn.Close() }()

	// Fail-closed: invalid tenant never opens a transaction.
	called := false
	err = db.WithTenantScope(ctx, conn, "", func(context.Context, *sql.Tx, string) error {
		called = true
		return nil
	})
	if !errors.Is(err, db.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}
	if called {
		t.Fatal("callback must not be called when tenant is missing")
	}
	if begins, _, _ := store.stats(); begins != 0 {
		t.Fatalf("expected 0 transactions opened on missing tenant, got %d", begins)
	}

	// Zero-value TenantScope also fails closed.
	var zeroScope db.TenantScope
	if err := zeroScope.Exec(ctx, conn, func(context.Context, *sql.Tx, string) error {
		return nil
	}); !errors.Is(err, db.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on zero TenantScope, got %v", err)
	}

	// Valid TenantScope executes inside a transaction and commits.
	scope, err := db.NewTenantScope("tenant_42")
	if err != nil {
		t.Fatalf("NewTenantScope failed: %v", err)
	}
	if scope.TenantID() != "tenant_42" {
		t.Fatalf("expected TenantID tenant_42, got %q", scope.TenantID())
	}

	var gotTenant string
	err = scope.Exec(ctx, conn, func(txCtx context.Context, tx *sql.Tx, tenantID string) error {
		gotTenant = tenantID
		_, err := tx.ExecContext(txCtx, "INSERT INTO tenant_audit VALUES ('tenant_42')")
		return err
	})
	if err != nil {
		t.Fatalf("scope.Exec failed: %v", err)
	}
	if gotTenant != "tenant_42" {
		t.Fatalf("expected callback tenantID 'tenant_42', got %q", gotTenant)
	}
	if begins, commits, _ := store.stats(); begins != 1 || commits != 1 {
		t.Fatalf("expected 1 begin and 1 commit, got begins=%d commits=%d", begins, commits)
	}
}
