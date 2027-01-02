package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
)

const (
	githubRepoBase = "https://github.com/promovaweb/go-sdk"
	githubRawBase  = "https://raw.githubusercontent.com/promovaweb/go-sdk/main"
)

type catalogEntry struct {
	Path          string `json:"path"`
	ImportPath    string `json:"import_path"`
	Module        string `json:"module"`
	GoVersion     string `json:"go_version"`
	Category      string `json:"category"`
	Family        string `json:"family"`
	StdlibOnly    bool   `json:"stdlib_only"`
	Summary       string `json:"summary"`
	HasMCP        bool   `json:"has_mcp"`
	HasMigrations bool   `json:"has_migrations"`
	ReadmePath       string `json:"readme_path,omitempty"`
	APIDocPath       string `json:"api_doc_path,omitempty"`
	DocPath          string `json:"doc_path,omitempty"`
	SkillRefPath     string `json:"skill_ref_path,omitempty"`
	GitHubURL        string `json:"github_url"`
	RawReadmeURL     string `json:"raw_readme_url,omitempty"`
	ExportedPackages int    `json:"exported_packages,omitempty"`
	ExportedTypes    int    `json:"exported_types,omitempty"`
	ExportedFuncs    int    `json:"exported_funcs,omitempty"`
	ExportedMethods  int    `json:"exported_methods,omitempty"`
	ExportedConsts   int    `json:"exported_consts,omitempty"`
	ExportedVars     int    `json:"exported_vars,omitempty"`
}

type catalogReport struct {
	Root         string         `json:"root"`
	Repository   string         `json:"repository"`
	Total        int            `json:"total"`
	Counts       map[string]int `json:"counts"`
	FamilyCounts map[string]int `json:"family_counts"`
	Entries      []catalogEntry `json:"entries"`
}

func runCatalog(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("catalog", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "repository root directory")
	asJSON := fs.Bool("json", false, "output structured JSON")
	writeFile := fs.Bool("write", false, "write catalog.json to disk")
	outPath := fs.String("out", "", "custom output path when --write is set (default: <root>/catalog.json)")

	pos, err := parseInterspersed(fs, args, map[string]bool{"json": true, "write": true})
	if err != nil {
		return fmt.Errorf("catalog: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("catalog: unexpected argument %q", pos[0])
	}

	report, err := buildCatalogReport(*root)
	if err != nil {
		return fmt.Errorf("catalog: %w", err)
	}

	if *writeFile {
		target := strings.TrimSpace(*outPath)
		if target == "" {
			target = filepath.Join(report.Root, "catalog.json")
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("catalog: create parent dir for %q: %w", target, err)
		}
		// Use relative/portable root in persisted catalog.json.
		persisted := report
		persisted.Root = "."
		data, err := json.MarshalIndent(persisted, "", "  ")
		if err != nil {
			return fmt.Errorf("catalog: marshal json: %w", err)
		}
		data = append(data, '\n')
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("catalog: write %q: %w", target, err)
		}
		apiReport, apiErr := buildAPICatalogReport(report.Root)
		if apiErr != nil {
			return fmt.Errorf("catalog: build api-catalog: %w", apiErr)
		}
		apiTarget := filepath.Join(filepath.Dir(target), "api-catalog.json")
		if err := writeAPICatalogJSON(apiTarget, apiReport); err != nil {
			return fmt.Errorf("catalog: %w", err)
		}
		fmt.Fprintf(stdout, "wrote %s (%d modules) and %s\n", target, report.Total, apiTarget)
		return nil
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(report)
	}

	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CATEGORY\tPATH\tMODULE\tGO\tSTDLIB")
	for _, m := range report.Entries {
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
		report.Total,
		report.Counts["foundation"],
		report.Counts["module"],
		report.Counts["connector"],
		report.Counts["connector-mcp"],
		report.Counts["cmd"],
	)
	return nil
}

func buildCatalogReport(rootDir string) (catalogReport, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return catalogReport{}, fmt.Errorf("resolve root: %w", err)
	}

	mods, err := discoverGoMods(absRoot)
	if err != nil {
		return catalogReport{}, err
	}

	counts := map[string]int{
		"foundation":    0,
		"module":        0,
		"connector":     0,
		"connector-mcp": 0,
		"cmd":           0,
	}
	familyCounts := map[string]int{
		"core":       0,
		"runtime":    0,
		"infra":      0,
		"ai":         0,
		"modules":    0,
		"connectors": 0,
		"cmd":        0,
		"examples":   0,
	}

	entries := make([]catalogEntry, 0, len(mods))
	for _, m := range mods {
		counts[m.Category]++
		fam := classifyFamily(m.Path)
		familyCounts[fam]++

		modDir := filepath.Dir(m.FileAbsPath)
		readmeAbs := filepath.Join(modDir, "README.md")
		readmeRel := ""
		summary := ""
		if fileExists(readmeAbs) {
			if m.Path == "." {
				readmeRel = "README.md"
			} else {
				readmeRel = m.Path + "/README.md"
			}
			summary = extractReadmeSummary(readmeAbs)
		}

		hasMCP := strings.HasSuffix(m.Path, "/mcp") || m.Path == "runtime/mcp" || fileExists(filepath.Join(modDir, "mcp", "go.mod"))
		hasMig := hasSQLMigrations(filepath.Join(modDir, "migrations"))

		docRel := findDocPath(absRoot, m.Path)
		skillRel := findSkillRefPath(absRoot, m.Path)

		ghURL := githubRepoBase + "/tree/main/" + m.Path
		rawReadmeURL := ""
		if readmeRel != "" {
			ghURL = githubRepoBase + "/blob/main/" + readmeRel
			rawReadmeURL = githubRawBase + "/" + readmeRel
		}

		apiDocRel := "API.md"
		if m.Path != "." {
			apiDocRel = m.Path + "/API.md"
		}
		modDoc, _ := extractModuleAPI(absRoot, modDir, m.Module)

		entries = append(entries, catalogEntry{
			Path:             m.Path,
			ImportPath:       m.Module,
			Module:           m.Module,
			GoVersion:        m.GoVersion,
			Category:         m.Category,
			Family:           fam,
			StdlibOnly:       m.StdlibOnly,
			Summary:          summary,
			HasMCP:           hasMCP,
			HasMigrations:    hasMig,
			ReadmePath:       readmeRel,
			APIDocPath:       apiDocRel,
			DocPath:          docRel,
			SkillRefPath:     skillRel,
			GitHubURL:        ghURL,
			RawReadmeURL:     rawReadmeURL,
			ExportedPackages: modDoc.PackageCount,
			ExportedTypes:    modDoc.TypeCount,
			ExportedFuncs:    modDoc.FuncCount,
			ExportedMethods:  modDoc.MethodCount,
			ExportedConsts:   modDoc.ConstCount,
			ExportedVars:     modDoc.VarCount,
		})
	}

	return catalogReport{
		Root:         absRoot,
		Repository:   githubRepoBase,
		Total:        len(entries),
		Counts:       counts,
		FamilyCounts: familyCounts,
		Entries:      entries,
	}, nil
}

func classifyFamily(relDir string) string {
	switch {
	case relDir == "core" || strings.HasPrefix(relDir, "core/"):
		return "core"
	case relDir == "runtime" || strings.HasPrefix(relDir, "runtime/"):
		return "runtime"
	case relDir == "infra" || strings.HasPrefix(relDir, "infra/"):
		return "infra"
	case relDir == "ai" || strings.HasPrefix(relDir, "ai/"):
		return "ai"
	case relDir == "modules" || strings.HasPrefix(relDir, "modules/"):
		return "modules"
	case relDir == "connectors" || strings.HasPrefix(relDir, "connectors/"):
		return "connectors"
	case relDir == "cmd" || strings.HasPrefix(relDir, "cmd/"):
		return "cmd"
	case relDir == "examples" || strings.HasPrefix(relDir, "examples/"):
		return "examples"
	default:
		return "other"
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func hasSQLMigrations(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".sql") {
			return true
		}
	}
	return false
}

func extractReadmeSummary(readmePath string) string {
	f, err := os.Open(readmePath)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	inCodeBlock := false
	inHTMLComment := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "```") {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock {
			continue
		}
		if strings.HasPrefix(line, "<!--") {
			if !strings.Contains(line, "-->") {
				inHTMLComment = true
			}
			continue
		}
		if inHTMLComment {
			if strings.Contains(line, "-->") {
				inHTMLComment = false
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[![") || strings.HasPrefix(line, "<") || strings.HasPrefix(line, "---") || strings.HasPrefix(line, ">") {
			continue
		}
		// Clean up inline backticks/bold slightly only if needed; keep readable plain text.
		line = strings.TrimPrefix(line, "- ")
		if len(line) > 220 {
			line = strings.TrimSpace(line[:217]) + "..."
		}
		return line
	}
	return ""
}

func candidateDocNames(relPath string) []string {
	parts := strings.Split(relPath, "/")
	base := parts[len(parts)-1]
	var candidates []string

	// Specific patterns used in docs/modules/ and skills/go-sdk/references/.
	joined := strings.Join(parts, "-")
	candidates = append(candidates, joined+".md")

	if len(parts) >= 2 {
		withoutFirst := strings.Join(parts[1:], "-")
		candidates = append(candidates, withoutFirst+".md")
		// e.g. modules/billing/driver/stripe -> billing-stripe.md
		// e.g. infra/cache/store/cloudflare -> cache-cloudflare.md
		// e.g. ai/provider/openai -> ai-openai.md
		if len(parts) >= 3 && (parts[len(parts)-2] == "driver" || parts[len(parts)-2] == "store" || parts[len(parts)-2] == "provider") {
			if parts[0] == "ai" {
				candidates = append(candidates, "ai-"+base+".md")
			} else if len(parts) >= 4 {
				candidates = append(candidates, parts[1]+"-"+base+".md")
			}
		}
		if parts[0] == "connectors" {
			if len(parts) == 2 {
				candidates = append(candidates, "connectors/"+base+".md", "connector-"+base+".md")
			} else if len(parts) == 3 && parts[2] == "mcp" {
				candidates = append(candidates, "connectors/"+parts[1]+"-mcp.md", "connectors/"+parts[1]+".md")
			}
		}
		if parts[0] == "modules" && len(parts) == 2 {
			candidates = append(candidates, "modules/"+base+".md")
		}
	}

	candidates = append(candidates, base+".md")
	return candidates
}

func findDocPath(absRoot, relPath string) string {
	for _, cand := range candidateDocNames(relPath) {
		rel := filepath.ToSlash(filepath.Join("docs", "modules", cand))
		if fileExists(filepath.Join(absRoot, filepath.FromSlash(rel))) {
			return rel
		}
	}
	return ""
}

func findSkillRefPath(absRoot, relPath string) string {
	for _, cand := range candidateDocNames(relPath) {
		rel := filepath.ToSlash(filepath.Join("skills", "go-sdk", "references", cand))
		if fileExists(filepath.Join(absRoot, filepath.FromSlash(rel))) {
			return rel
		}
	}
	return ""
}
