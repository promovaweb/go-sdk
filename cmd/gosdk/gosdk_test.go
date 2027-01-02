package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func execCLI(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func writeFixtureFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestVersionAndHelp(t *testing.T) {
	code, out, errOut := execCLI("version")
	if code != 0 {
		t.Fatalf("version exit = %d, stderr = %q", code, errOut)
	}
	if strings.TrimSpace(out) != Version {
		t.Fatalf("version output = %q, want %q", strings.TrimSpace(out), Version)
	}

	code, out, _ = execCLI("help")
	if code != 0 || !strings.Contains(out, "gosdk "+Version) {
		t.Fatalf("help exit = %d, out = %q", code, out)
	}

	code, _, errOut = execCLI("nonexistent")
	if code == 0 || !strings.Contains(errOut, "unknown command") {
		t.Fatalf("unknown command exit = %d, stderr = %q", code, errOut)
	}
}

func TestCatalogTableAndJSON(t *testing.T) {
	root := t.TempDir()

	writeFixtureFile(t, filepath.Join(root, "identity", "go.mod"), "module github.com/promovaweb/go-sdk/identity\n\ngo 1.27\n")
	writeFixtureFile(t, filepath.Join(root, "vault", "go.mod"), "module github.com/promovaweb/go-sdk/vault\n\ngo 1.27\n\nrequire (\n\tgolang.org/x/crypto v0.33.0\n)\n")
	writeFixtureFile(t, filepath.Join(root, "connectors", "asaas", "go.mod"), "module github.com/promovaweb/go-sdk/connectors/asaas\n\ngo 1.27\n")
	writeFixtureFile(t, filepath.Join(root, "connectors", "asaas", "mcp", "go.mod"), "module github.com/promovaweb/go-sdk/connectors/asaas/mcp\n\ngo 1.27\n\nrequire github.com/promovaweb/go-sdk/runtime/mcp v0.2.0\n")
	writeFixtureFile(t, filepath.Join(root, "modules", "billing", "go.mod"), "module github.com/promovaweb/go-sdk/modules/billing\n\ngo 1.27\n")
	writeFixtureFile(t, filepath.Join(root, "cmd", "gosdk", "go.mod"), "module github.com/promovaweb/go-sdk/cmd/gosdk\n\ngo 1.27\n")
	// Hidden directories must be ignored.
	writeFixtureFile(t, filepath.Join(root, ".git", "go.mod"), "module ignored\n\ngo 1.20\n")

	code, out, errOut := execCLI("catalog", "--root", root)
	if code != 0 {
		t.Fatalf("catalog exit = %d, stderr = %q", code, errOut)
	}
	for _, want := range []string{"foundation", "module", "connector", "connector-mcp", "cmd", "Total: 6"} {
		if !strings.Contains(out, want) {
			t.Errorf("catalog table missing %q:\n%s", want, out)
		}
	}

	code, jsonOut, errOut := execCLI("catalog", "--root", root, "--json")
	if code != 0 {
		t.Fatalf("catalog --json exit = %d, stderr = %q", code, errOut)
	}

	var report catalogReport
	if err := json.Unmarshal([]byte(jsonOut), &report); err != nil {
		t.Fatalf("unmarshal catalog json: %v\n%s", err, jsonOut)
	}
	if report.Total != 6 {
		t.Fatalf("report.Total = %d, want 6", report.Total)
	}
	if report.Counts["foundation"] != 2 || report.Counts["module"] != 1 || report.Counts["connector"] != 1 || report.Counts["connector-mcp"] != 1 || report.Counts["cmd"] != 1 {
		t.Fatalf("unexpected counts: %+v", report.Counts)
	}

	stdlibByPath := make(map[string]bool)
	for _, entry := range report.Entries {
		stdlibByPath[entry.Path] = entry.StdlibOnly
	}
	if !stdlibByPath["identity"] {
		t.Errorf("expected identity to be stdlib_only=true")
	}
	if stdlibByPath["vault"] {
		t.Errorf("expected vault to be stdlib_only=false")
	}
	if !stdlibByPath["connectors/asaas"] {
		t.Errorf("expected connectors/asaas to be stdlib_only=true")
	}
	if stdlibByPath["connectors/asaas/mcp"] {
		t.Errorf("expected connectors/asaas/mcp to be stdlib_only=false")
	}
}

func TestSpecLifecycle(t *testing.T) {
	root := t.TempDir()
	baseIndex := `# Promovaweb Go SDK - SDKSPEC

## Specs

| ID | Título | Release | Status |
| --- | --- | --- | --- |

## Notas

- 2027-01-01: Fixture de teste.
`
	writeFixtureFile(t, filepath.Join(root, "SDKSPEC.md"), baseIndex)

	// Create first spec with auto-incremented ID.
	code, out, errOut := execCLI("spec", "new", "--root", root, "--title", "Connector Pagamento Ágil", "--release", "v0.6.0")
	if code != 0 {
		t.Fatalf("spec new exit = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "sdkspec/0001-connector-pagamento-agil.md") {
		t.Fatalf("unexpected spec new output: %q", out)
	}

	// Create second spec with explicit ID and status.
	code, out, errOut = execCLI("spec", "new", "--root", root, "--id", "5", "--title", "Módulo de Faturamento", "--status", "ready", "--release", "v0.7.0")
	if code != 0 {
		t.Fatalf("spec new (explicit id) exit = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "sdkspec/0005-modulo-de-faturamento.md") {
		t.Fatalf("unexpected spec new output: %q", out)
	}

	// List specs as table and JSON.
	code, out, errOut = execCLI("spec", "list", "--root", root)
	if code != 0 {
		t.Fatalf("spec list exit = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "0001") || !strings.Contains(out, "0005") {
		t.Fatalf("spec list missing entries:\n%s", out)
	}

	code, jsonOut, errOut := execCLI("spec", "list", "--root", root, "--json")
	if code != 0 {
		t.Fatalf("spec list --json exit = %d, stderr = %q", code, errOut)
	}
	var listed []specDoc
	if err := json.Unmarshal([]byte(jsonOut), &listed); err != nil {
		t.Fatalf("unmarshal spec list json: %v", err)
	}
	if len(listed) != 2 || listed[0].ID != "0001" || listed[1].ID != "0005" {
		t.Fatalf("unexpected spec list json: %+v", listed)
	}

	// Update status and release.
	code, _, errOut = execCLI("spec", "status", "--root", root, "--id", "0001", "--status", "in_progress", "--release", "v0.6.1")
	if code != 0 {
		t.Fatalf("spec status exit = %d, stderr = %q", code, errOut)
	}

	// Validate everything is in sync.
	code, out, errOut = execCLI("spec", "check", "--root", root)
	if code != 0 {
		t.Fatalf("spec check exit = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "OK: 2 spec(s)") {
		t.Fatalf("unexpected spec check output: %q", out)
	}

	// Verify SDKSPEC.md received the updated status and release.
	indexBytes, err := os.ReadFile(filepath.Join(root, "SDKSPEC.md"))
	if err != nil {
		t.Fatalf("read SDKSPEC.md: %v", err)
	}
	if !strings.Contains(string(indexBytes), "| 0001 | Connector Pagamento Ágil | v0.6.1 | in_progress |") {
		t.Fatalf("SDKSPEC.md not updated properly:\n%s", string(indexBytes))
	}
}

func TestSpecCheckViolations(t *testing.T) {
	t.Run("out of order sections and invalid status", func(t *testing.T) {
		root := t.TempDir()
		writeFixtureFile(t, filepath.Join(root, "SDKSPEC.md"), `# SDKSPEC

## Specs

| ID | Título | Release | Status |
| --- | --- | --- | --- |
| 0001 | Spec Quebrada | v0.1.0 | invalid_state |
`)
		writeFixtureFile(t, filepath.Join(root, "sdkspec", "0001-spec-quebrada.md"), `# 0001 Spec Quebrada

Status: invalid_state
Release: v0.1.0

## Módulos afetados

Nada muda.

## Objetivo

Ordem invertida.
`)
		code, _, errOut := execCLI("spec", "check", "--root", root)
		if code == 0 {
			t.Fatalf("expected spec check to fail")
		}
		for _, want := range []string{"invalid status", "missing required section", "out of order"} {
			if !strings.Contains(errOut, want) {
				t.Errorf("expected stderr to contain %q, got:\n%s", want, errOut)
			}
		}
	})

	t.Run("desync with SDKSPEC.md and unchecked done item", func(t *testing.T) {
		root := t.TempDir()
		writeFixtureFile(t, filepath.Join(root, "SDKSPEC.md"), `# SDKSPEC

## Specs

| ID | Título | Release | Status |
| --- | --- | --- | --- |
| 0001 | Primeira | v0.1.0 | draft |
| 0002 | Fantasma | v0.1.0 | done |
`)
		content := renderSpecTemplate("0001", "Primeira", "done", "v0.1.0", "2027-01-01")
		writeFixtureFile(t, filepath.Join(root, "sdkspec", "0001-primeira.md"), content)

		code, _, errOut := execCLI("spec", "check", "--root", root)
		if code == 0 {
			t.Fatalf("expected spec check to fail")
		}
		for _, want := range []string{"disagrees with", "missing in sdkspec/", "done spec has unchecked item"} {
			if !strings.Contains(errOut, want) {
				t.Errorf("expected stderr to contain %q, got:\n%s", want, errOut)
			}
		}
	})
}

func TestScaffoldConnectorAndModule(t *testing.T) {
	root := t.TempDir()

	// Scaffold a connector with hyphenated name.
	code, out, errOut := execCLI("scaffold", "connector", "stripe-pay", "--root", root)
	if code != 0 {
		t.Fatalf("scaffold connector exit = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "connectors/stripe-pay/go.mod") {
		t.Fatalf("unexpected scaffold output:\n%s", out)
	}

	// Scaffold a domain module.
	code, out, errOut = execCLI("scaffold", "module", "billing", "--root", root)
	if code != 0 {
		t.Fatalf("scaffold module exit = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "modules/billing/billing_test.go") {
		t.Fatalf("unexpected scaffold output:\n%s", out)
	}

	// Duplicate scaffold must fail.
	code, _, errOut = execCLI("scaffold", "module", "billing", "--root", root)
	if code == 0 || !strings.Contains(errOut, "already exists") {
		t.Fatalf("duplicate scaffold exit = %d, stderr = %q", code, errOut)
	}

	// Invalid name must fail.
	code, _, errOut = execCLI("scaffold", "connector", "Bad_Name", "--root", root)
	if code == 0 || !strings.Contains(errOut, "invalid name") {
		t.Fatalf("invalid name exit = %d, stderr = %q", code, errOut)
	}

	// Generated modules must pass gosdk check.
	code, _, errOut = execCLI("check", "--root", root)
	if code != 0 {
		t.Fatalf("check on scaffolded modules exit = %d, stderr = %q", code, errOut)
	}

	// Generated modules must compile and pass go vet and go test offline.
	if goBin, err := exec.LookPath("go"); err == nil {
		for _, rel := range []string{"connectors/stripe-pay", "modules/billing"} {
			dir := filepath.Join(root, rel)
			for _, subArgs := range [][]string{{"vet", "./..."}, {"test", "./..."}} {
				cmd := exec.Command(goBin, subArgs...)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOWORK=off")
				if combined, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("go %v in %s failed: %v\n%s", subArgs, rel, err, string(combined))
				}
			}
		}
	}
}

func TestCheckGoModIsolation(t *testing.T) {
	t.Run("valid modules pass", func(t *testing.T) {
		root := t.TempDir()
		writeFixtureFile(t, filepath.Join(root, "core", "identity", "go.mod"), "module github.com/promovaweb/go-sdk/core/identity\n\n// replace comment should be ignored\ngo 1.27\n")
		writeFixtureFile(t, filepath.Join(root, "core", "identity", "README.md"), "# identity\n\nIdentity module.\n")
		writeFixtureFile(t, filepath.Join(root, "connectors", "foo", "go.mod"), "module github.com/promovaweb/go-sdk/connectors/foo\n\ngo 1.27\n")
		writeFixtureFile(t, filepath.Join(root, "connectors", "foo", "README.md"), "# foo\n\nFoo connector.\n")

		code, out, errOut := execCLI("check", "--root", root)
		if code != 0 {
			t.Fatalf("check exit = %d, stderr = %q", code, errOut)
		}
		if !strings.Contains(out, "OK: 2 go.mod file(s)") {
			t.Fatalf("unexpected check output: %q", out)
		}
	})

	t.Run("loose root module outside 6 families fails", func(t *testing.T) {
		root := t.TempDir()
		writeFixtureFile(t, filepath.Join(root, "loosemod", "go.mod"), "module github.com/promovaweb/go-sdk/loosemod\n\ngo 1.27\n")
		writeFixtureFile(t, filepath.Join(root, "loosemod", "README.md"), "# loosemod\n\nLoose module.\n")

		code, _, errOut := execCLI("check", "--root", root)
		if code == 0 {
			t.Fatalf("expected check to fail for loose root module")
		}
		if !strings.Contains(errOut, "module must live under core/, runtime/, infra/") {
			t.Errorf("expected hierarchy error, got:\n%s", errOut)
		}
	})

	t.Run("forbidden third-party reference in README fails", func(t *testing.T) {
		root := t.TempDir()
		writeFixtureFile(t, filepath.Join(root, "modules", "demo", "go.mod"), "module github.com/promovaweb/go-sdk/modules/demo\n\ngo 1.27\n")
		writeFixtureFile(t, filepath.Join(root, "modules", "demo", "README.md"), "# demo\n\nInspired by Spatie.\n")

		code, _, errOut := execCLI("check", "--root", root)
		if code == 0 {
			t.Fatalf("expected check to fail for forbidden third-party reference")
		}
		if !strings.Contains(errOut, "forbidden third-party reference") {
			t.Errorf("expected forbidden reference error, got:\n%s", errOut)
		}
	})

	t.Run("replace directive and wrong go version fail", func(t *testing.T) {
		root := t.TempDir()
		writeFixtureFile(t, filepath.Join(root, "core", "a", "go.mod"), "module example.com/a\n\ngo 1.27\n\nreplace example.com/b => ../b\n")
		writeFixtureFile(t, filepath.Join(root, "core", "a", "README.md"), "# a\n")
		writeFixtureFile(t, filepath.Join(root, "core", "b", "go.mod"), "module example.com/b\n\ngo 1.26\n\nreplace (\n\texample.com/c => ../c\n)\n")
		writeFixtureFile(t, filepath.Join(root, "core", "b", "README.md"), "# b\n")

		code, _, errOut := execCLI("check", "--root", root)
		if code == 0 {
			t.Fatalf("expected check to fail")
		}
		for _, want := range []string{"core/a/go.mod: forbidden replace directive", "core/b/go.mod: expected 'go 1.27', got \"1.26\"", "core/b/go.mod: forbidden replace directive"} {
			if !strings.Contains(errOut, want) {
				t.Errorf("expected stderr to contain %q, got:\n%s", want, errOut)
			}
		}
	})

	t.Run("missing or empty README.md fails", func(t *testing.T) {
		root := t.TempDir()
		writeFixtureFile(t, filepath.Join(root, "core", "a", "go.mod"), "module example.com/a\n\ngo 1.27\n")
		writeFixtureFile(t, filepath.Join(root, "core", "b", "go.mod"), "module example.com/b\n\ngo 1.27\n")
		writeFixtureFile(t, filepath.Join(root, "core", "b", "README.md"), "   \n\t\n")
		writeFixtureFile(t, filepath.Join(root, "core", "c", "go.mod"), "module example.com/c\n\ngo 1.27\n")
		writeFixtureFile(t, filepath.Join(root, "core", "c", "README.md"), "# c\n\nDocumented.\n")

		code, _, errOut := execCLI("check", "--root", root)
		if code == 0 {
			t.Fatalf("expected check to fail when README.md is missing or empty")
		}
		for _, want := range []string{"core/a/README.md: missing README.md", "core/b/README.md: README.md is empty"} {
			if !strings.Contains(errOut, want) {
				t.Errorf("expected stderr to contain %q, got:\n%s", want, errOut)
			}
		}
		if strings.Contains(errOut, "core/c/README.md") {
			t.Errorf("unexpected violation for documented module c:\n%s", errOut)
		}
	})
}
