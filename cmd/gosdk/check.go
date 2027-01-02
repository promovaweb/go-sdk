package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const requiredGoVersion = "1.27"

func isAllowedModulePath(p string) bool {
	if p == "ai" || p == "examples" {
		return true
	}
	for _, prefix := range []string{"core/", "runtime/", "infra/", "ai/", "modules/", "connectors/", "cmd/", "examples/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

func isMainFamilyModule(p string) bool {
	if p == "ai" {
		return true
	}
	parts := strings.Split(p, "/")
	if len(parts) != 2 {
		return false
	}
	switch parts[0] {
	case "core", "runtime", "infra", "ai", "modules":
		return true
	default:
		return false
	}
}

func runCheck(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "repository root directory")

	pos, err := parseInterspersed(fs, args, nil)
	if err != nil {
		return fmt.Errorf("check: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("check: unexpected argument %q", pos[0])
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		return fmt.Errorf("check: resolve root: %w", err)
	}

	mods, err := discoverGoMods(absRoot)
	if err != nil {
		return fmt.Errorf("check: %w", err)
	}
	if len(mods) == 0 {
		return fmt.Errorf("check: no go.mod files found under %q", *root)
	}

	var violations []string
	for _, m := range mods {
		modFile := m.Path + "/go.mod"
		readmeFile := m.Path + "/README.md"
		if m.Path == "." {
			modFile = "go.mod"
			readmeFile = "README.md"
		}
		if m.Module == "" {
			violations = append(violations, fmt.Sprintf("%s: missing module directive", modFile))
		}
		if m.GoVersion != requiredGoVersion {
			violations = append(violations, fmt.Sprintf("%s: expected 'go %s', got %q", modFile, requiredGoVersion, m.GoVersion))
		}
		if m.HasReplace {
			violations = append(violations, fmt.Sprintf("%s: forbidden replace directive found (%d entry/entries)", modFile, len(m.Replaces)))
		}
		if !isAllowedModulePath(m.Path) {
			violations = append(violations, fmt.Sprintf("%s: module must live under core/, runtime/, infra/, ai/, modules/, connectors/, cmd/ or examples/", modFile))
		}

		readmePath := filepath.Join(filepath.Dir(m.FileAbsPath), "README.md")
		info, statErr := os.Stat(readmePath)
		if statErr != nil {
			if errors.Is(statErr, os.ErrNotExist) {
				violations = append(violations, fmt.Sprintf("%s: missing README.md", readmeFile))
			} else {
				violations = append(violations, fmt.Sprintf("%s: cannot stat README.md: %v", readmeFile, statErr))
			}
		} else if info.IsDir() {
			violations = append(violations, fmt.Sprintf("%s: README.md must be a file, not a directory", readmeFile))
		} else {
			raw, readErr := os.ReadFile(readmePath)
			if readErr != nil {
				violations = append(violations, fmt.Sprintf("%s: cannot read README.md: %v", readmeFile, readErr))
			} else if strings.TrimSpace(string(raw)) == "" {
				violations = append(violations, fmt.Sprintf("%s: README.md is empty", readmeFile))
			} else {
				lower := strings.ToLower(string(raw))
				for _, banned := range []string{"spatie", "cal.com", "calendly"} {
					if strings.Contains(lower, banned) {
						violations = append(violations, fmt.Sprintf("%s: forbidden third-party reference %q", readmeFile, banned))
					}
				}
			}
		}
	}

	// Permanent CI guards: when catalog.json, llms.txt, or skills/go-sdk/SKILL.md exist in root,
	// require 100% module coverage.
	apiCatalogFile := filepath.Join(absRoot, "api-catalog.json")
	if fileExists(apiCatalogFile) {
		violations = append(violations, checkAPICatalogCoverage(apiCatalogFile, absRoot, mods)...)
	}

	catalogFile := filepath.Join(absRoot, "catalog.json")
	if fileExists(catalogFile) {
		violations = append(violations, checkCatalogCoverage(catalogFile, mods)...)
	}

	llmsFile := filepath.Join(absRoot, "llms.txt")
	if fileExists(llmsFile) {
		violations = append(violations, checkLLMsCoverage(llmsFile, mods)...)
	}

	skillFile := filepath.Join(absRoot, "skills", "go-sdk", "SKILL.md")
	if fileExists(skillFile) {
		violations = append(violations, checkSkillCoverage(skillFile, mods)...)
	}

	if len(violations) > 0 {
		return fmt.Errorf("check failed with %d violation(s):\n  - %s", len(violations), strings.Join(violations, "\n  - "))
	}

	fmt.Fprintf(stdout, "OK: %d go.mod file(s) validated (go %s, zero replace directives, README.md present)\n", len(mods), requiredGoVersion)
	return nil
}

func checkAPICatalogCoverage(apiCatalogFile, absRoot string, mods []goModInfo) []string {
	raw, err := os.ReadFile(apiCatalogFile)
	if err != nil {
		return []string{fmt.Sprintf("api-catalog.json: cannot read: %v", err)}
	}
	var report struct {
		Modules []struct {
			Path string `json:"path"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return []string{fmt.Sprintf("api-catalog.json: invalid JSON: %v", err)}
	}

	present := make(map[string]bool, len(report.Modules))
	for _, m := range report.Modules {
		present[filepath.ToSlash(strings.TrimSpace(m.Path))] = true
	}

	var violations []string
	for _, m := range mods {
		if !present[m.Path] {
			violations = append(violations, fmt.Sprintf("api-catalog.json: missing module %q (run 'gosdk apidoc --write')", m.Path))
		}
		apiFile := "API.md"
		if m.Path != "." {
			apiFile = m.Path + "/API.md"
		}
		apiAbs := filepath.Join(filepath.Dir(m.FileAbsPath), "API.md")
		if !fileExists(apiAbs) {
			violations = append(violations, fmt.Sprintf("%s: missing API.md (run 'gosdk apidoc --write')", apiFile))
		}
	}
	return violations
}

func checkCatalogCoverage(catalogFile string, mods []goModInfo) []string {
	raw, err := os.ReadFile(catalogFile)
	if err != nil {
		return []string{fmt.Sprintf("catalog.json: cannot read: %v", err)}
	}
	var report struct {
		Entries []struct {
			Path string `json:"path"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return []string{fmt.Sprintf("catalog.json: invalid JSON: %v", err)}
	}

	present := make(map[string]bool, len(report.Entries))
	for _, e := range report.Entries {
		present[filepath.ToSlash(strings.TrimSpace(e.Path))] = true
	}

	var violations []string
	for _, m := range mods {
		if !present[m.Path] {
			violations = append(violations, fmt.Sprintf("catalog.json: missing module %q (run 'gosdk catalog --write')", m.Path))
		}
	}
	return violations
}

func checkLLMsCoverage(llmsFile string, mods []goModInfo) []string {
	raw, err := os.ReadFile(llmsFile)
	if err != nil {
		return []string{fmt.Sprintf("llms.txt: cannot read: %v", err)}
	}
	content := string(raw)

	var violations []string
	for _, m := range mods {
		hasImport := m.Module != "" && strings.Contains(content, m.Module)
		hasPath := strings.Contains(content, m.Path)
		if !hasImport && !hasPath {
			violations = append(violations, fmt.Sprintf("llms.txt: missing module %q (run 'gosdk llms --write')", m.Path))
		}
	}
	return violations
}

func checkSkillCoverage(skillFile string, mods []goModInfo) []string {
	raw, err := os.ReadFile(skillFile)
	if err != nil {
		return []string{fmt.Sprintf("skills/go-sdk/SKILL.md: cannot read: %v", err)}
	}
	content := string(raw)

	var violations []string
	for _, m := range mods {
		if !isMainFamilyModule(m.Path) {
			continue
		}
		hasImport := m.Module != "" && strings.Contains(content, m.Module)
		hasPath := strings.Contains(content, m.Path)
		if !hasImport && !hasPath {
			violations = append(violations, fmt.Sprintf("skills/go-sdk/SKILL.md: missing reference to main module %q", m.Path))
		}
	}
	return violations
}
