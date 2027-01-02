package main

import (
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

	mods, err := discoverGoMods(*root)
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

	if len(violations) > 0 {
		return fmt.Errorf("check failed with %d violation(s):\n  - %s", len(violations), strings.Join(violations, "\n  - "))
	}

	fmt.Fprintf(stdout, "OK: %d go.mod file(s) validated (go %s, zero replace directives, README.md present)\n", len(mods), requiredGoVersion)
	return nil
}
