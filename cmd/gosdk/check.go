package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

const requiredGoVersion = "1.27"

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
		if m.Path == "." {
			modFile = "go.mod"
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
	}

	if len(violations) > 0 {
		return fmt.Errorf("check failed with %d violation(s):\n  - %s", len(violations), strings.Join(violations, "\n  - "))
	}

	fmt.Fprintf(stdout, "OK: %d go.mod file(s) validated (go %s, zero replace directives)\n", len(mods), requiredGoVersion)
	return nil
}
