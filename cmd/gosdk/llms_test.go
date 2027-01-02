package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupRichRepoFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	writeFixtureFile(t, filepath.Join(root, "core", "tenant", "go.mod"), "module github.com/promovaweb/go-sdk/core/tenant\n\ngo 1.27\n")
	writeFixtureFile(t, filepath.Join(root, "core", "tenant", "README.md"), "# core/tenant\n\nMulti-tenancy context and tenant isolation helpers.\n")
	writeFixtureFile(t, filepath.Join(root, "docs", "modules", "tenant.md"), "# Tenant\n")
	writeFixtureFile(t, filepath.Join(root, "skills", "go-sdk", "references", "tenant.md"), "# Tenant Ref\n")

	writeFixtureFile(t, filepath.Join(root, "modules", "billing", "go.mod"), "module github.com/promovaweb/go-sdk/modules/billing\n\ngo 1.27\n")
	writeFixtureFile(t, filepath.Join(root, "modules", "billing", "README.md"), "# modules/billing\n\nPlans, subscriptions, and metered billing.\n")
	writeFixtureFile(t, filepath.Join(root, "modules", "billing", "migrations", "0001_init.sql"), "CREATE TABLE billing_plans (id TEXT PRIMARY KEY);\n")

	writeFixtureFile(t, filepath.Join(root, "connectors", "asaas", "go.mod"), "module github.com/promovaweb/go-sdk/connectors/asaas\n\ngo 1.27\n")
	writeFixtureFile(t, filepath.Join(root, "connectors", "asaas", "README.md"), "# connectors/asaas\n\nAsaas payments HTTP client.\n")

	writeFixtureFile(t, filepath.Join(root, "connectors", "asaas", "mcp", "go.mod"), "module github.com/promovaweb/go-sdk/connectors/asaas/mcp\n\ngo 1.27\n")
	writeFixtureFile(t, filepath.Join(root, "connectors", "asaas", "mcp", "README.md"), "# connectors/asaas/mcp\n\nMCP server for Asaas.\n")

	writeFixtureFile(t, filepath.Join(root, "cmd", "gosdk", "go.mod"), "module github.com/promovaweb/go-sdk/cmd/gosdk\n\ngo 1.27\n")
	writeFixtureFile(t, filepath.Join(root, "cmd", "gosdk", "README.md"), "# cmd/gosdk\n\nMonorepo CLI.\n")

	return root
}

func TestCatalogWriteAndMetadata(t *testing.T) {
	root := setupRichRepoFixture(t)

	code, out, errOut := execCLI("catalog", "--root", root, "--write")
	if code != 0 {
		t.Fatalf("catalog --write exit = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "catalog.json") || !strings.Contains(out, "5 modules") {
		t.Fatalf("unexpected catalog --write output: %q", out)
	}

	raw, err := os.ReadFile(filepath.Join(root, "catalog.json"))
	if err != nil {
		t.Fatalf("read catalog.json: %v", err)
	}

	var report catalogReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatalf("unmarshal catalog.json: %v", err)
	}
	if report.Total != 5 {
		t.Fatalf("report.Total = %d, want 5", report.Total)
	}

	byPath := make(map[string]catalogEntry, len(report.Entries))
	for _, e := range report.Entries {
		byPath[e.Path] = e
	}

	tenant := byPath["core/tenant"]
	if tenant.ImportPath != "github.com/promovaweb/go-sdk/core/tenant" {
		t.Errorf("tenant.ImportPath = %q", tenant.ImportPath)
	}
	if tenant.Family != "core" {
		t.Errorf("tenant.Family = %q, want core", tenant.Family)
	}
	if tenant.Summary != "Multi-tenancy context and tenant isolation helpers." {
		t.Errorf("tenant.Summary = %q", tenant.Summary)
	}
	if tenant.ReadmePath != "core/tenant/README.md" {
		t.Errorf("tenant.ReadmePath = %q", tenant.ReadmePath)
	}
	if tenant.DocPath != "docs/modules/tenant.md" {
		t.Errorf("tenant.DocPath = %q", tenant.DocPath)
	}
	if tenant.SkillRefPath != "skills/go-sdk/references/tenant.md" {
		t.Errorf("tenant.SkillRefPath = %q", tenant.SkillRefPath)
	}
	if !strings.Contains(tenant.GitHubURL, "github.com/promovaweb/go-sdk/blob/main/core/tenant/README.md") {
		t.Errorf("tenant.GitHubURL = %q", tenant.GitHubURL)
	}
	if !strings.Contains(tenant.RawReadmeURL, "raw.githubusercontent.com/promovaweb/go-sdk/main/core/tenant/README.md") {
		t.Errorf("tenant.RawReadmeURL = %q", tenant.RawReadmeURL)
	}

	billing := byPath["modules/billing"]
	if !billing.HasMigrations {
		t.Errorf("expected modules/billing has_migrations=true")
	}
	if billing.Family != "modules" {
		t.Errorf("billing.Family = %q, want modules", billing.Family)
	}

	asaas := byPath["connectors/asaas"]
	if !asaas.HasMCP {
		t.Errorf("expected connectors/asaas has_mcp=true")
	}

	// Custom --out path.
	customOut := filepath.Join(root, "dist", "custom-catalog.json")
	code, _, errOut = execCLI("catalog", "--root", root, "--write", "--out", customOut)
	if code != 0 {
		t.Fatalf("catalog --write --out exit = %d, stderr = %q", code, errOut)
	}
	if !fileExists(customOut) {
		t.Fatalf("expected custom catalog file at %s", customOut)
	}
}

func TestLLMsGenerateAndWrite(t *testing.T) {
	root := setupRichRepoFixture(t)

	code, out, errOut := execCLI("llms", "--root", root)
	if code != 0 {
		t.Fatalf("llms stdout exit = %d, stderr = %q", code, errOut)
	}
	for _, want := range []string{
		"# Promovaweb Go SDK",
		"https://github.com/promovaweb/go-sdk",
		"npx skills add promovaweb/go-sdk",
		"https://raw.githubusercontent.com/promovaweb/go-sdk/main/catalog.json",
		"## Mapa de Intenções Rápido",
		"github.com/promovaweb/go-sdk/core/tenant",
		"github.com/promovaweb/go-sdk/modules/billing",
		"github.com/promovaweb/go-sdk/connectors/asaas",
		"github.com/promovaweb/go-sdk/connectors/asaas/mcp",
		"github.com/promovaweb/go-sdk/cmd/gosdk",
		"https://raw.githubusercontent.com/promovaweb/go-sdk/main/core/tenant/README.md",
		"docs/modules/tenant.md",
		"skills/go-sdk/references/tenant.md",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("llms output missing %q", want)
		}
	}

	code, writeOut, errOut := execCLI("llms", "--root", root, "--write")
	if code != 0 {
		t.Fatalf("llms --write exit = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(writeOut, "llms.txt") {
		t.Fatalf("unexpected llms --write output: %q", writeOut)
	}
	if !fileExists(filepath.Join(root, "llms.txt")) {
		t.Fatalf("expected llms.txt to be created")
	}

	customOut := filepath.Join(root, "out", "llms-custom.txt")
	code, _, errOut = execCLI("llms", "--root", root, "--write", "--out", customOut)
	if code != 0 {
		t.Fatalf("llms --write --out exit = %d, stderr = %q", code, errOut)
	}
	if !fileExists(customOut) {
		t.Fatalf("expected custom llms file at %s", customOut)
	}
}

func TestCheckCatalogLLMsAndSkillGuards(t *testing.T) {
	t.Run("passes when catalog.json, llms.txt, and SKILL.md cover 100% of modules", func(t *testing.T) {
		root := setupRichRepoFixture(t)
		writeFixtureFile(t, filepath.Join(root, "skills", "go-sdk", "SKILL.md"), "# Go SDK\n\n- core/tenant\n- modules/billing\n")

		if code, _, errOut := execCLI("apidoc", "--root", root, "--write"); code != 0 {
			t.Fatalf("apidoc --write failed: %s", errOut)
		}
		if code, _, errOut := execCLI("catalog", "--root", root, "--write"); code != 0 {
			t.Fatalf("catalog --write failed: %s", errOut)
		}
		if code, _, errOut := execCLI("llms", "--root", root, "--write"); code != 0 {
			t.Fatalf("llms --write failed: %s", errOut)
		}

		code, out, errOut := execCLI("check", "--root", root)
		if code != 0 {
			t.Fatalf("check exit = %d, stderr = %q", code, errOut)
		}
		if !strings.Contains(out, "OK: 5 go.mod file(s)") {
			t.Fatalf("unexpected check output: %q", out)
		}
	})

	t.Run("fails when a module is missing from catalog.json or llms.txt", func(t *testing.T) {
		root := setupRichRepoFixture(t)
		writeFixtureFile(t, filepath.Join(root, "skills", "go-sdk", "SKILL.md"), "# Go SDK\n\n- core/tenant\n- modules/billing\n- core/newmod\n")

		// Generate catalog.json and llms.txt BEFORE adding core/newmod.
		if code, _, errOut := execCLI("apidoc", "--root", root, "--write"); code != 0 {
			t.Fatalf("apidoc --write failed: %s", errOut)
		}
		if code, _, errOut := execCLI("catalog", "--root", root, "--write"); code != 0 {
			t.Fatalf("catalog --write failed: %s", errOut)
		}
		if code, _, errOut := execCLI("llms", "--root", root, "--write"); code != 0 {
			t.Fatalf("llms --write failed: %s", errOut)
		}

		// Now add a new module without updating catalog.json and llms.txt.
		writeFixtureFile(t, filepath.Join(root, "core", "newmod", "go.mod"), "module github.com/promovaweb/go-sdk/core/newmod\n\ngo 1.27\n")
		writeFixtureFile(t, filepath.Join(root, "core", "newmod", "README.md"), "# core/newmod\n\nNew module.\n")

		code, _, errOut := execCLI("check", "--root", root)
		if code == 0 {
			t.Fatalf("expected check to fail when core/newmod is missing from catalog.json and llms.txt")
		}
		for _, want := range []string{
			`catalog.json: missing module "core/newmod"`,
			`llms.txt: missing module "core/newmod"`,
		} {
			if !strings.Contains(errOut, want) {
				t.Errorf("expected stderr to contain %q, got:\n%s", want, errOut)
			}
		}
	})

	t.Run("fails when a main module is missing from skills/go-sdk/SKILL.md", func(t *testing.T) {
		root := setupRichRepoFixture(t)
		// Omit modules/billing from SKILL.md.
		writeFixtureFile(t, filepath.Join(root, "skills", "go-sdk", "SKILL.md"), "# Go SDK\n\n- core/tenant\n")

		code, _, errOut := execCLI("check", "--root", root)
		if code == 0 {
			t.Fatalf("expected check to fail when modules/billing is missing from SKILL.md")
		}
		if !strings.Contains(errOut, `skills/go-sdk/SKILL.md: missing reference to main module "modules/billing"`) {
			t.Errorf("unexpected stderr:\n%s", errOut)
		}
	})
}
