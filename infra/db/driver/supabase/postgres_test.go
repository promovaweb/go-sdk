package supabase_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/infra/db/driver/supabase"
)

func TestPostgresConfigBuildDSN_Direct(t *testing.T) {
	cfg := supabase.PostgresConfig{
		Mode:            supabase.ModeDirect,
		ProjectRef:      "abcdefgh1234",
		Password:        "p@ss:w/rd?#% 123",
		ApplicationName: "billing-api",
	}

	dsn, err := cfg.BuildDSN()
	if err != nil {
		t.Fatalf("BuildDSN() unexpected error: %v", err)
	}

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("url.Parse(%q) error: %v", dsn, err)
	}
	if u.Scheme != "postgres" {
		t.Errorf("scheme = %q, want postgres", u.Scheme)
	}
	if u.Host != "db.abcdefgh1234.supabase.co:5432" {
		t.Errorf("host = %q, want db.abcdefgh1234.supabase.co:5432", u.Host)
	}
	if u.Path != "/postgres" {
		t.Errorf("path = %q, want /postgres", u.Path)
	}
	if u.User.Username() != "postgres" {
		t.Errorf("user = %q, want postgres", u.User.Username())
	}
	pass, ok := u.User.Password()
	if !ok || pass != cfg.Password {
		t.Errorf("password = %q (ok=%v), want %q", pass, ok, cfg.Password)
	}

	q := u.Query()
	if q.Get("sslmode") != "require" {
		t.Errorf("sslmode = %q, want require", q.Get("sslmode"))
	}
	if q.Get("application_name") != "billing-api" {
		t.Errorf("application_name = %q, want billing-api", q.Get("application_name"))
	}
	if q.Get("default_query_exec_mode") != "" {
		t.Errorf("unexpected default_query_exec_mode in direct mode: %q", q.Get("default_query_exec_mode"))
	}
}

func TestPostgresConfigBuildDSN_SessionPooler(t *testing.T) {
	cfg := supabase.PostgresConfig{
		Mode:       supabase.ModeSessionPooler,
		ProjectRef: "projxyz",
		PoolerHost: "aws-0-sa-east-1.pooler.supabase.com",
		Password:   "s3cr3t!",
		Database:   "appdb",
		SSLMode:    "verify-full",
	}

	dsn, err := cfg.BuildDSN()
	if err != nil {
		t.Fatalf("BuildDSN() unexpected error: %v", err)
	}

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("url.Parse error: %v", err)
	}
	if u.Host != "aws-0-sa-east-1.pooler.supabase.com:5432" {
		t.Errorf("host = %q, want aws-0-sa-east-1.pooler.supabase.com:5432", u.Host)
	}
	if u.User.Username() != "postgres.projxyz" {
		t.Errorf("user = %q, want postgres.projxyz", u.User.Username())
	}
	if u.Path != "/appdb" {
		t.Errorf("path = %q, want /appdb", u.Path)
	}
	if u.Query().Get("sslmode") != "verify-full" {
		t.Errorf("sslmode = %q, want verify-full", u.Query().Get("sslmode"))
	}
	if u.Query().Get("prefer_simple_protocol") != "" {
		t.Errorf("unexpected prefer_simple_protocol in session pooler mode")
	}
}

func TestPostgresConfigBuildDSN_TransactionPooler(t *testing.T) {
	cfg := supabase.PostgresConfig{
		Mode:       supabase.ModeTransactionPooler,
		ProjectRef: "projtx",
		PoolerHost: "aws-0-sa-east-1.pooler.supabase.com",
		Password:   "tx-secret",
		Params: map[string]string{
			"connect_timeout": "10",
		},
	}

	dsn, err := cfg.BuildDSN()
	if err != nil {
		t.Fatalf("BuildDSN() unexpected error: %v", err)
	}

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("url.Parse error: %v", err)
	}
	if u.Host != "aws-0-sa-east-1.pooler.supabase.com:6543" {
		t.Errorf("host = %q, want aws-0-sa-east-1.pooler.supabase.com:6543", u.Host)
	}
	if u.User.Username() != "postgres.projtx" {
		t.Errorf("user = %q, want postgres.projtx", u.User.Username())
	}

	q := u.Query()
	if q.Get("sslmode") != "require" {
		t.Errorf("sslmode = %q, want require", q.Get("sslmode"))
	}
	if q.Get("default_query_exec_mode") != "simple_protocol" {
		t.Errorf("default_query_exec_mode = %q, want simple_protocol", q.Get("default_query_exec_mode"))
	}
	if q.Get("prefer_simple_protocol") != "true" {
		t.Errorf("prefer_simple_protocol = %q, want true", q.Get("prefer_simple_protocol"))
	}
	if q.Get("connect_timeout") != "10" {
		t.Errorf("connect_timeout = %q, want 10", q.Get("connect_timeout"))
	}
}

func TestPostgresConfigBuildDSN_Validation(t *testing.T) {
	cases := []struct {
		name string
		cfg  supabase.PostgresConfig
		want error
	}{
		{
			name: "missing password",
			cfg:  supabase.PostgresConfig{ProjectRef: "abc"},
			want: supabase.ErrMissingPassword,
		},
		{
			name: "missing project ref in direct mode",
			cfg:  supabase.PostgresConfig{Mode: supabase.ModeDirect, Password: "pw"},
			want: supabase.ErrMissingProjectRef,
		},
		{
			name: "missing pooler host in session pooler",
			cfg:  supabase.PostgresConfig{Mode: supabase.ModeSessionPooler, Password: "pw"},
			want: supabase.ErrMissingPoolerHost,
		},
		{
			name: "missing pooler host in transaction pooler",
			cfg:  supabase.PostgresConfig{Mode: supabase.ModeTransactionPooler, Password: "pw"},
			want: supabase.ErrMissingPoolerHost,
		},
		{
			name: "invalid mode",
			cfg:  supabase.PostgresConfig{Mode: supabase.ConnectionMode("invalid"), Password: "pw"},
			want: supabase.ErrInvalidMode,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.cfg.BuildDSN()
			if !errors.Is(err, tc.want) {
				t.Errorf("BuildDSN() error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPostgresConfigRedactedDSN(t *testing.T) {
	cfg := supabase.PostgresConfig{
		Mode:       supabase.ModeTransactionPooler,
		ProjectRef: "myproj",
		PoolerHost: "aws-0-us-east-1.pooler.supabase.com",
		Password:   "super-secret-password-999",
	}

	redacted := cfg.RedactedDSN()
	if strings.Contains(redacted, cfg.Password) {
		t.Fatalf("RedactedDSN leaked password: %q", redacted)
	}
	if !strings.Contains(redacted, ":REDACTED@") {
		t.Fatalf("RedactedDSN missing REDACTED marker: %q", redacted)
	}

	invalid := supabase.PostgresConfig{Mode: supabase.ModeDirect}
	if got := invalid.RedactedDSN(); got != "" {
		t.Errorf("invalid config RedactedDSN() = %q, want empty", got)
	}
}

// fakeDriver é um driver database/sql/driver em memória usado para testar OpenPostgres offline.
type fakeDriver struct {
	mu       sync.Mutex
	lastDSN  string
	execList []string
}

func (d *fakeDriver) Open(name string) (driver.Conn, error) {
	d.mu.Lock()
	d.lastDSN = name
	d.mu.Unlock()
	return &fakeConn{drv: d}, nil
}

type fakeConn struct {
	drv *fakeDriver
}

func (c *fakeConn) Prepare(query string) (driver.Stmt, error) { return &fakeStmt{}, nil }
func (c *fakeConn) Close() error                              { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)                 { return &fakeTx{}, nil }

func (c *fakeConn) Ping(_ context.Context) error { return nil }

func (c *fakeConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.drv.mu.Lock()
	c.drv.execList = append(c.drv.execList, query)
	c.drv.mu.Unlock()
	return driver.RowsAffected(1), nil
}

type fakeStmt struct{}

func (s *fakeStmt) Close() error                                    { return nil }
func (s *fakeStmt) NumInput() int                                   { return -1 }
func (s *fakeStmt) Exec(_ []driver.Value) (driver.Result, error)    { return driver.RowsAffected(1), nil }
func (s *fakeStmt) Query(_ []driver.Value) (driver.Rows, error)     { return &fakeRows{}, nil }

type fakeTx struct{}

func (t *fakeTx) Commit() error   { return nil }
func (t *fakeTx) Rollback() error { return nil }

type fakeRows struct{}

func (r *fakeRows) Columns() []string              { return []string{"ok"} }
func (r *fakeRows) Close() error                   { return nil }
func (r *fakeRows) Next(_ []driver.Value) error    { return io.EOF }

var (
	registerFakeOnce sync.Once
	testFakeDriver   = &fakeDriver{}
)

func TestOpenPostgres_WithFakeDriver(t *testing.T) {
	registerFakeOnce.Do(func() {
		sql.Register("supabase_fake_pg", testFakeDriver)
	})

	cfg := supabase.PostgresConfig{
		Mode:       supabase.ModeTransactionPooler,
		ProjectRef: "offlineproj",
		PoolerHost: "aws-0-sa-east-1.pooler.supabase.com",
		Password:   "offline-secret",
	}

	conn, err := supabase.OpenPostgres("supabase_fake_pg", cfg)
	if err != nil {
		t.Fatalf("OpenPostgres() error: %v", err)
	}
	defer conn.Close()

	if err := conn.PingContext(context.Background()); err != nil {
		t.Fatalf("PingContext() error: %v", err)
	}

	if _, err := conn.ExecContext(context.Background(), "SELECT 1"); err != nil {
		t.Fatalf("ExecContext() error: %v", err)
	}

	testFakeDriver.mu.Lock()
	gotDSN := testFakeDriver.lastDSN
	testFakeDriver.mu.Unlock()

	wantDSN, _ := cfg.BuildDSN()
	if gotDSN != wantDSN {
		t.Errorf("driver received DSN = %q, want %q", gotDSN, wantDSN)
	}
}

func TestOpenPostgres_Validation(t *testing.T) {
	cfg := supabase.PostgresConfig{
		ProjectRef: "proj",
		Password:   "secret-value",
	}

	if _, err := supabase.OpenPostgres("", cfg); !errors.Is(err, supabase.ErrMissingDriverName) {
		t.Errorf("OpenPostgres empty driver = %v, want ErrMissingDriverName", err)
	}

	if _, err := supabase.OpenPostgres("unregistered_driver_xyz", cfg); err == nil {
		t.Errorf("expected error for unregistered driver")
	} else if strings.Contains(err.Error(), cfg.Password) {
		t.Errorf("error leaked password: %v", err)
	}
}
