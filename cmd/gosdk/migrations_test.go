package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func setupMigrationsFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	writeTestFile(t, filepath.Join(root, "modules", "billing", "migrations", "0001_create_billing_tables.sql"), `-- billing schema
CREATE TABLE IF NOT EXISTS "billing_customers" (
    id TEXT PRIMARY KEY
);

CREATE TABLE IF NOT EXISTS billing_invoices (
    id TEXT PRIMARY KEY,
    customer_id TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_billing_invoices_customer ON billing_invoices (customer_id);
`)

	writeTestFile(t, filepath.Join(root, "modules", "users", "migrations", "0001_create_users_tables.sql"), `-- users schema
CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL
);
`)

	writeTestFile(t, filepath.Join(root, "infra", "scheduler", "migrations", "0001_create_scheduler_tables.sql"), `-- scheduler schema
CREATE TABLE IF NOT EXISTS `+"`scheduler_jobs`"+` (
    id TEXT PRIMARY KEY
);
CREATE TABLE IF NOT EXISTS scheduler_runs (
    id TEXT PRIMARY KEY,
    job_id TEXT NOT NULL
);
`)

	return root
}

func TestMigrationsListTextAndJSON(t *testing.T) {
	root := setupMigrationsFixture(t)

	var out, errBuf bytes.Buffer
	code := run([]string{"migrations", "list", "--root", root}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("migrations list exited %d: %s", code, errBuf.String())
	}

	got := out.String()
	for _, want := range []string{
		"infra/scheduler",
		"0001_create_scheduler_tables.sql",
		"scheduler_jobs, scheduler_runs",
		"modules/billing",
		"0001_create_billing_tables.sql",
		"billing_customers, billing_invoices",
		"modules/users",
		"0001_create_users_tables.sql",
		"users",
		"Total: 3 module(s), 3 migration file(s)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("text output missing %q:\n%s", want, got)
		}
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{"migrations", "list", "--root", root, "--json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("migrations list --json exited %d: %s", code, errBuf.String())
	}

	var items []migrationModule
	if err := json.Unmarshal(out.Bytes(), &items); err != nil {
		t.Fatalf("unmarshal json: %v\noutput: %s", err, out.String())
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 modules, got %d", len(items))
	}
	if items[0].Module != "infra/scheduler" || len(items[0].Tables) != 2 || items[0].Tables[0] != "scheduler_jobs" || items[0].Tables[1] != "scheduler_runs" {
		t.Errorf("unexpected first item: %+v", items[0])
	}
	if items[1].Module != "modules/billing" || len(items[1].Tables) != 2 || items[1].Tables[0] != "billing_customers" || items[1].Tables[1] != "billing_invoices" {
		t.Errorf("unexpected second item: %+v", items[1])
	}
	if items[2].Module != "modules/users" || len(items[2].Tables) != 1 || items[2].Tables[0] != "users" {
		t.Errorf("unexpected third item: %+v", items[2])
	}
}

func TestMigrationsExportSQL(t *testing.T) {
	root := setupMigrationsFixture(t)
	outDir := filepath.Join(t.TempDir(), "sql-out")

	var out, errBuf bytes.Buffer
	code := run([]string{
		"migrations", "export",
		"--root", root,
		"--modules", "billing,modules/users",
		"--format", "sql",
		"--out", outDir,
	}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("migrations export sql exited %d: %s", code, errBuf.String())
	}

	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("readdir %s: %v", outDir, err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 exported files, got %d", len(entries))
	}
	if entries[0].Name() != "0001_modules_billing_0001_create_billing_tables.sql" {
		t.Errorf("unexpected first file: %s", entries[0].Name())
	}
	if entries[1].Name() != "0002_modules_users_0001_create_users_tables.sql" {
		t.Errorf("unexpected second file: %s", entries[1].Name())
	}

	raw, err := os.ReadFile(filepath.Join(outDir, entries[0].Name()))
	if err != nil {
		t.Fatalf("read exported sql: %v", err)
	}
	if !strings.Contains(string(raw), "billing_invoices") {
		t.Errorf("exported sql missing expected content: %s", string(raw))
	}
}

func TestMigrationsExportLaravel(t *testing.T) {
	root := setupMigrationsFixture(t)
	outDir := filepath.Join(t.TempDir(), "laravel-out")

	var out, errBuf bytes.Buffer
	code := run([]string{
		"migrations", "export",
		"--root", root,
		"--modules", "all",
		"--format", "laravel",
		"--out", outDir,
		"--prefix", "2026_05_01_120000",
	}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("migrations export laravel exited %d: %s", code, errBuf.String())
	}

	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("readdir %s: %v", outDir, err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 exported files, got %d", len(entries))
	}

	wantNames := []string{
		"2026_05_01_120000_create_gosdk_scheduler_tables.php",
		"2026_05_01_120001_create_gosdk_billing_tables.php",
		"2026_05_01_120002_create_gosdk_users_tables.php",
	}
	for i, want := range wantNames {
		if entries[i].Name() != want {
			t.Errorf("file[%d] = %q, want %q", i, entries[i].Name(), want)
		}
	}

	billingBytes, err := os.ReadFile(filepath.Join(outDir, wantNames[1]))
	if err != nil {
		t.Fatalf("read billing migration: %v", err)
	}
	php := string(billingBytes)

	for _, want := range []string{
		"<?php",
		"use Illuminate\\Database\\Migrations\\Migration;",
		"use Illuminate\\Support\\Facades\\DB;",
		"return new class extends Migration {",
		"public function up(): void",
		"DB::unprepared(<<<'SQL'",
		"CREATE TABLE IF NOT EXISTS \"billing_customers\"",
		"public function down(): void",
		"DROP TABLE IF EXISTS billing_invoices;\nDROP TABLE IF EXISTS billing_customers;",
	} {
		if !strings.Contains(php, want) {
			t.Errorf("laravel migration missing %q:\n%s", want, php)
		}
	}
}

func TestMigrationsExportErrors(t *testing.T) {
	root := setupMigrationsFixture(t)
	outDir := filepath.Join(t.TempDir(), "err-out")

	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "invalid format",
			args:    []string{"migrations", "export", "--root", root, "--modules", "all", "--format", "prisma", "--out", outDir},
			wantErr: "invalid --format",
		},
		{
			name:    "unknown module",
			args:    []string{"migrations", "export", "--root", root, "--modules", "nonexistent", "--format", "sql", "--out", outDir},
			wantErr: "unknown module",
		},
		{
			name:    "missing modules",
			args:    []string{"migrations", "export", "--root", root, "--format", "sql", "--out", outDir},
			wantErr: "--modules is required",
		},
		{
			name:    "invalid prefix",
			args:    []string{"migrations", "export", "--root", root, "--modules", "all", "--format", "laravel", "--out", outDir, "--prefix", "bad-date"},
			wantErr: "invalid --prefix",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := run(tc.args, &out, &errBuf)
			if code == 0 {
				t.Fatalf("expected non-zero exit code for %s", tc.name)
			}
			if !strings.Contains(errBuf.String(), tc.wantErr) {
				t.Errorf("stderr = %q, want substring %q", errBuf.String(), tc.wantErr)
			}
		})
	}
}
