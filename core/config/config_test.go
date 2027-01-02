package config

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestParseDotEnv(t *testing.T) {
	input := `
# Full line comment
   # Indented comment

APP_NAME = my-app
export APP_ENV=production
SINGLE_QUOTED = 'hello \n # not a comment'
DOUBLE_QUOTED = "line1\nline2\t\"quoted\"\\" # trailing comment
UNQUOTED_INLINE = value123 # inline comment
EMPTY_VAL =
SPACED_VAL =   trimmed value   
export   TAB_EXPORT=ok
`
	got, err := ParseDotEnv(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseDotEnv unexpected error: %v", err)
	}

	want := map[string]string{
		"APP_NAME":        "my-app",
		"APP_ENV":         "production",
		"SINGLE_QUOTED":   `hello \n # not a comment`,
		"DOUBLE_QUOTED":   "line1\nline2\t\"quoted\"\\",
		"UNQUOTED_INLINE": "value123",
		"EMPTY_VAL":       "",
		"SPACED_VAL":      "trimmed value",
		"TAB_EXPORT":      "ok",
	}

	if len(got) != len(want) {
		t.Fatalf("got %d keys, want %d: %#v", len(got), len(want), got)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("key %q = %q, want %q", k, got[k], w)
		}
	}
}

func TestParseDotEnvErrors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"missing equals", "INVALID_LINE"},
		{"empty key", "=value"},
		{"unterminated double quote", `KEY="unterminated`},
		{"unterminated single quote", `KEY='unterminated`},
		{"trailing garbage after quote", `KEY="ok" trailing`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseDotEnv(strings.NewReader(tc.input))
			if !errors.Is(err, ErrInvalidDotEnv) {
				t.Fatalf("got err %v, want ErrInvalidDotEnv", err)
			}
		})
	}
}

func TestPrecedenceAndTenantIsolation(t *testing.T) {
	store := NewMemoryStore()
	ctx := t.Context()

	if err := store.Set(ctx, "acme", "LOG_LEVEL", "debug"); err != nil {
		t.Fatalf("store.Set acme: %v", err)
	}
	if err := store.Set(ctx, "beta", "LOG_LEVEL", "error"); err != nil {
		t.Fatalf("store.Set beta: %v", err)
	}

	dotEnv := strings.NewReader(`
ONLY_DOTENV=from-dotenv
DOTENV_AND_ENV=from-dotenv
LOG_LEVEL=warn
`)

	cfg, err := New(
		WithSchema(
			KeySpec{Key: "ONLY_DEFAULT", Default: "from-default"},
			KeySpec{Key: "ONLY_DOTENV", Default: "from-default"},
			KeySpec{Key: "DOTENV_AND_ENV", Default: "from-default"},
			KeySpec{Key: "LOG_LEVEL", Default: "info"},
		),
		WithDotEnv(dotEnv),
		WithEnvMap(map[string]string{
			"DOTENV_AND_ENV": "from-env",
			"LOG_LEVEL":      "fatal",
		}),
		WithStore(store),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// No tenant in ctx: default < .env < env
	check := func(c context.Context, key, want string) {
		t.Helper()
		got, err := cfg.String(c, key)
		if err != nil {
			t.Fatalf("String(%q): %v", key, err)
		}
		if got != want {
			t.Errorf("String(%q) = %q, want %q", key, got, want)
		}
	}

	check(ctx, "ONLY_DEFAULT", "from-default")
	check(ctx, "ONLY_DOTENV", "from-dotenv")
	check(ctx, "DOTENV_AND_ENV", "from-env")
	check(ctx, "LOG_LEVEL", "fatal")

	// Tenant acme overrides env
	ctxAcme := tenant.MustWithTenant(ctx, "acme")
	check(ctxAcme, "LOG_LEVEL", "debug")
	check(ctxAcme, "DOTENV_AND_ENV", "from-env")

	// Tenant beta has its own isolated override
	ctxBeta := tenant.MustWithTenant(ctx, "beta")
	check(ctxBeta, "LOG_LEVEL", "error")

	// Deleting acme override falls back to env
	if err := store.Delete(ctx, "acme", "LOG_LEVEL"); err != nil {
		t.Fatalf("store.Delete: %v", err)
	}
	check(ctxAcme, "LOG_LEVEL", "fatal")
}

func TestValidateRequired(t *testing.T) {
	cfg, err := New(
		WithSchema(
			KeySpec{Key: "DB_URL", Required: true, Secret: true},
			KeySpec{Key: "API_KEY", Required: true, Secret: true},
			KeySpec{Key: "PORT", Default: "8080", Required: true},
		),
		WithEnvMap(map[string]string{
			"DB_URL": "postgres://localhost/app",
		}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = cfg.Validate(t.Context())
	if !errors.Is(err, ErrMissingRequired) {
		t.Fatalf("Validate got %v, want ErrMissingRequired", err)
	}
	if !strings.Contains(err.Error(), "API_KEY") {
		t.Fatalf("Validate error %q should mention API_KEY", err.Error())
	}

	// Satisfied via tenant store
	store := NewMemoryStore()
	_ = store.Set(t.Context(), "acme", "API_KEY", "secret-123")
	cfg2, err := New(
		WithSchema(
			KeySpec{Key: "DB_URL", Required: true},
			KeySpec{Key: "API_KEY", Required: true},
		),
		WithEnvMap(map[string]string{"DB_URL": "postgres://localhost/app"}),
		WithStore(store),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctxAcme := tenant.MustWithTenant(t.Context(), "acme")
	if err := cfg2.Validate(ctxAcme); err != nil {
		t.Fatalf("Validate with tenant override failed: %v", err)
	}
}

func TestTypedReaders(t *testing.T) {
	cfg, err := New(
		WithEnvMap(map[string]string{
			"STR":          "hello",
			"PORT":         "8080",
			"BAD_INT":      "abc",
			"DEBUG":        "true",
			"BAD_BOOL":     "nope",
			"TIMEOUT":      "250ms",
			"BAD_DURATION": "forever",
			"ORIGINS":      " https://a.com , , https://b.com,https://c.com ",
		}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := t.Context()

	if v, err := cfg.String(ctx, "STR"); err != nil || v != "hello" {
		t.Fatalf("String: got (%q, %v)", v, err)
	}
	if v, err := cfg.Int(ctx, "PORT"); err != nil || v != 8080 {
		t.Fatalf("Int: got (%d, %v)", v, err)
	}
	if _, err := cfg.Int(ctx, "BAD_INT"); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("Int BAD_INT: got %v, want ErrInvalidValue", err)
	}
	if v, err := cfg.Bool(ctx, "DEBUG"); err != nil || !v {
		t.Fatalf("Bool: got (%v, %v)", v, err)
	}
	if _, err := cfg.Bool(ctx, "BAD_BOOL"); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("Bool BAD_BOOL: got %v, want ErrInvalidValue", err)
	}
	if v, err := cfg.Duration(ctx, "TIMEOUT"); err != nil || v != 250*time.Millisecond {
		t.Fatalf("Duration: got (%v, %v)", v, err)
	}
	if _, err := cfg.Duration(ctx, "BAD_DURATION"); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("Duration BAD_DURATION: got %v, want ErrInvalidValue", err)
	}
	if v, err := cfg.Slice(ctx, "ORIGINS"); err != nil || !slices.Equal(v, []string{"https://a.com", "https://b.com", "https://c.com"}) {
		t.Fatalf("Slice: got (%#v, %v)", v, err)
	}
	if _, err := cfg.String(ctx, "MISSING"); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("String MISSING: got %v, want ErrKeyNotFound", err)
	}
}

func TestSnapshotRedactsSecrets(t *testing.T) {
	store := NewMemoryStore()
	ctx := tenant.MustWithTenant(t.Context(), "acme")
	_ = store.Set(ctx, "acme", "WEBHOOK_SECRET", "whsec_tenant_override")
	_ = store.Set(ctx, "acme", "FEATURE_FLAG", "on")

	cfg, err := New(
		WithSchema(
			KeySpec{Key: "APP_PORT", Default: "8080"},
			KeySpec{Key: "DB_PASSWORD", Secret: true},
			KeySpec{Key: "WEBHOOK_SECRET", Secret: true},
		),
		WithEnvMap(map[string]string{
			"DB_PASSWORD":    "super-secret",
			"WEBHOOK_SECRET": "whsec_global",
		}),
		WithStore(store),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	snap, err := cfg.Snapshot(ctx)
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}

	if snap["APP_PORT"] != "8080" {
		t.Errorf("APP_PORT = %q, want 8080", snap["APP_PORT"])
	}
	if snap["FEATURE_FLAG"] != "on" {
		t.Errorf("FEATURE_FLAG = %q, want on", snap["FEATURE_FLAG"])
	}
	if snap["DB_PASSWORD"] != RedactedValue {
		t.Errorf("DB_PASSWORD = %q, want %q", snap["DB_PASSWORD"], RedactedValue)
	}
	if snap["WEBHOOK_SECRET"] != RedactedValue {
		t.Errorf("WEBHOOK_SECRET = %q, want %q", snap["WEBHOOK_SECRET"], RedactedValue)
	}
}

func TestDotEnvFileOptions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("FILE_KEY=from-file\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := New(
		WithDotEnvFile(path),
		WithOptionalDotEnvFile(filepath.Join(dir, ".env.local")),
		WithEnvMap(map[string]string{}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	got, err := cfg.String(t.Context(), "FILE_KEY")
	if err != nil || got != "from-file" {
		t.Fatalf("String(FILE_KEY) = (%q, %v), want from-file", got, err)
	}
}

// --- In-memory database/sql/driver for 100% offline SQLStore testing ---

var (
	memDriverOnce sync.Once
	memDriverInst *memSQLDriver
)

func openMemSQLDB(t *testing.T) *sql.DB {
	t.Helper()
	memDriverOnce.Do(func() {
		memDriverInst = &memSQLDriver{
			tables: make(map[string]map[string]map[string]string),
		}
		sql.Register("config_mem_test", memDriverInst)
	})
	dsn := t.Name()
	db, err := sql.Open("config_mem_test", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type memSQLDriver struct {
	mu     sync.Mutex
	tables map[string]map[string]map[string]string // dsn -> tenant -> key -> val
}

func (d *memSQLDriver) Open(name string) (driver.Conn, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.tables[name]; !ok {
		d.tables[name] = make(map[string]map[string]string)
	}
	return &memSQLConn{drv: d, dsn: name}, nil
}

type memSQLConn struct {
	drv *memSQLDriver
	dsn string
}

func (c *memSQLConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *memSQLConn) Close() error                        { return nil }
func (c *memSQLConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }

func (c *memSQLConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	q := strings.TrimSpace(strings.ToUpper(query))
	c.drv.mu.Lock()
	defer c.drv.mu.Unlock()

	db := c.drv.tables[c.dsn]
	switch {
	case strings.HasPrefix(q, "CREATE TABLE"):
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(q, "INSERT INTO"):
		tid := args[0].Value.(string)
		key := args[1].Value.(string)
		val := args[2].Value.(string)
		if _, ok := db[tid]; !ok {
			db[tid] = make(map[string]string)
		}
		db[tid][key] = val
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "DELETE FROM"):
		tid := args[0].Value.(string)
		key := args[1].Value.(string)
		if tMap, ok := db[tid]; ok {
			delete(tMap, key)
		}
		return driver.RowsAffected(1), nil
	default:
		return nil, errors.New("unsupported exec query: " + query)
	}
}

func (c *memSQLConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q := strings.TrimSpace(strings.ToUpper(query))
	c.drv.mu.Lock()
	defer c.drv.mu.Unlock()

	db := c.drv.tables[c.dsn]
	switch {
	case strings.HasPrefix(q, "SELECT CONFIG_VALUE"):
		tid := args[0].Value.(string)
		key := args[1].Value.(string)
		var rows [][]driver.Value
		if tMap, ok := db[tid]; ok {
			if val, exists := tMap[key]; exists {
				rows = append(rows, []driver.Value{val})
			}
		}
		return &memSQLRows{cols: []string{"config_value"}, rows: rows}, nil
	case strings.HasPrefix(q, "SELECT CONFIG_KEY, CONFIG_VALUE"):
		tid := args[0].Value.(string)
		var rows [][]driver.Value
		if tMap, ok := db[tid]; ok {
			for k, v := range tMap {
				rows = append(rows, []driver.Value{k, v})
			}
		}
		return &memSQLRows{cols: []string{"config_key", "config_value"}, rows: rows}, nil
	default:
		return nil, errors.New("unsupported query: " + query)
	}
}

type memSQLRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *memSQLRows) Columns() []string { return r.cols }
func (r *memSQLRows) Close() error      { return nil }
func (r *memSQLRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func TestSQLStore(t *testing.T) {
	db := openMemSQLDB(t)
	store, err := NewSQLStore(db, "")
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	ctx := t.Context()
	if err := store.EnsureSchema(ctx); err != nil {
		t.Fatalf("EnsureSchema: %v", err)
	}

	if err := store.Set(ctx, "acme", "RATE_LIMIT", "100"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := store.Set(ctx, "acme", "RATE_LIMIT", "250"); err != nil {
		t.Fatalf("Set upsert: %v", err)
	}

	val, ok, err := store.Get(ctx, "acme", "RATE_LIMIT")
	if err != nil || !ok || val != "250" {
		t.Fatalf("Get: got (%q, %v, %v), want (250, true, nil)", val, ok, err)
	}

	cfg, err := New(
		WithSchema(KeySpec{Key: "RATE_LIMIT", Default: "60"}),
		WithEnvMap(map[string]string{}),
		WithStore(store),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctxAcme := tenant.MustWithTenant(ctx, "acme")
	n, err := cfg.Int(ctxAcme, "RATE_LIMIT")
	if err != nil || n != 250 {
		t.Fatalf("cfg.Int(RATE_LIMIT) = (%d, %v), want 250", n, err)
	}

	list, err := store.List(ctx, "acme")
	if err != nil || list["RATE_LIMIT"] != "250" {
		t.Fatalf("List: got (%#v, %v)", list, err)
	}

	if err := store.Delete(ctx, "acme", "RATE_LIMIT"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	n, err = cfg.Int(ctxAcme, "RATE_LIMIT")
	if err != nil || n != 60 {
		t.Fatalf("after delete cfg.Int(RATE_LIMIT) = (%d, %v), want 60", n, err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	store := NewMemoryStore()
	cfg, err := New(
		WithSchema(
			KeySpec{Key: "THEME", Default: "light"},
			KeySpec{Key: "API_TOKEN", Secret: true, Default: "tok_default"},
		),
		WithEnvMap(map[string]string{"THEME": "dark"}),
		WithStore(store),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx := t.Context()
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			tid := "tenant-a"
			if id%2 == 1 {
				tid = "tenant-b"
			}
			tCtx := tenant.MustWithTenant(ctx, tid)
			for j := 0; j < 50; j++ {
				_ = store.Set(ctx, tid, "THEME", "custom")
				_, _ = cfg.String(tCtx, "THEME")
				_, _ = cfg.Snapshot(tCtx)
				_ = store.Delete(ctx, tid, "THEME")
			}
		}(i)
	}
	wg.Wait()
}
