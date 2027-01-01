package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"text/tabwriter"
)

type catalogReport struct {
	Root    string         `json:"root"`
	Total   int            `json:"total"`
	Counts  map[string]int `json:"counts"`
	Entries []goModInfo    `json:"entries"`
}

func runCatalog(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("catalog", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "repository root directory")
	asJSON := fs.Bool("json", false, "output structured JSON")

	pos, err := parseInterspersed(fs, args, map[string]bool{"json": true})
	if err != nil {
		return fmt.Errorf("catalog: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("catalog: unexpected argument %q", pos[0])
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		return fmt.Errorf("catalog: resolve root: %w", err)
	}

	mods, err := discoverGoMods(absRoot)
	if err != nil {
		return fmt.Errorf("catalog: %w", err)
	}

	counts := map[string]int{
		"foundation":    0,
		"module":        0,
		"connector":     0,
		"connector-mcp": 0,
		"cmd":           0,
	}
	for _, m := range mods {
		counts[m.Category]++
	}

	if *asJSON {
		report := catalogReport{
			Root:    absRoot,
			Total:   len(mods),
			Counts:  counts,
			Entries: mods,
		}
		if report.Entries == nil {
			report.Entries = []goModInfo{}
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}

	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CATEGORY\tPATH\tMODULE\tGO\tSTDLIB")
	for _, m := range mods {
		stdlib := "no"
		if m.StdlibOnly {
			stdlib = "yes"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", m.Category, m.Path, m.Module, m.GoVersion, stdlib)
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "\nTotal: %d (foundation=%d, module=%d, connector=%d, connector-mcp=%d, cmd=%d)\n",
		len(mods),
		counts["foundation"],
		counts["module"],
		counts["connector"],
		counts["connector-mcp"],
		counts["cmd"],
	)
	return nil
}
