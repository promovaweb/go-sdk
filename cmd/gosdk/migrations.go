package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"
	"time"
)

const laravelPrefixLayout = "2006_01_02_150405"

var (
	sqlBlockCommentRe = regexp.MustCompile(`(?s)/\*.*?\*/`)
	sqlLineCommentRe  = regexp.MustCompile(`(?m)--[^\n]*`)
	createTableRe     = regexp.MustCompile(`(?i)\bCREATE\s+(?:TEMP(?:ORARY)?\s+)?TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([^\s(;]+)`)
)

type migrationFile struct {
	Name    string
	AbsPath string
	Content string
	Tables  []string
}

type migrationModule struct {
	Module string          `json:"module"`
	Files  []string        `json:"files"`
	Tables []string        `json:"tables"`
	files  []migrationFile `json:"-"`
}

func runMigrations(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("migrations: subcommand required (expected: list, export)")
	}

	sub := args[0]
	rest := args[1:]

	switch sub {
	case "list":
		return runMigrationsList(rest, stdout)
	case "export":
		return runMigrationsExport(rest, stdout)
	default:
		return fmt.Errorf("migrations: unknown subcommand %q (expected: list, export)", sub)
	}
}

func runMigrationsList(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("migrations list", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "repository root directory")
	asJSON := fs.Bool("json", false, "output structured JSON")

	pos, err := parseInterspersed(fs, args, map[string]bool{"json": true})
	if err != nil {
		return fmt.Errorf("migrations list: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("migrations list: unexpected argument %q", pos[0])
	}

	mods, err := discoverMigrations(*root)
	if err != nil {
		return fmt.Errorf("migrations list: %w", err)
	}

	if *asJSON {
		if mods == nil {
			mods = []migrationModule{}
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(mods)
	}

	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "MODULE\tFILES\tTABLES")
	totalFiles := 0
	for _, m := range mods {
		totalFiles += len(m.Files)
		fmt.Fprintf(tw, "%s\t%s\t%s\n", m.Module, strings.Join(m.Files, ", "), strings.Join(m.Tables, ", "))
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "\nTotal: %d module(s), %d migration file(s)\n", len(mods), totalFiles)
	return nil
}

func runMigrationsExport(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("migrations export", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	modulesFlag := fs.String("modules", "", "comma-separated module names/paths or 'all'")
	formatFlag := fs.String("format", "", "export format: sql or laravel")
	outFlag := fs.String("out", "", "output directory")
	root := fs.String("root", ".", "repository root directory")
	prefixFlag := fs.String("prefix", "", "Laravel timestamp prefix (YYYY_MM_DD_HHMMSS)")

	pos, err := parseInterspersed(fs, args, nil)
	if err != nil {
		return fmt.Errorf("migrations export: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("migrations export: unexpected argument %q", pos[0])
	}

	if strings.TrimSpace(*modulesFlag) == "" {
		return fmt.Errorf("migrations export: --modules is required (comma-separated list or 'all')")
	}

	format := strings.ToLower(strings.TrimSpace(*formatFlag))
	if format != "sql" && format != "laravel" {
		return fmt.Errorf("migrations export: invalid --format %q (expected: sql, laravel)", *formatFlag)
	}

	outDir := strings.TrimSpace(*outFlag)
	if outDir == "" {
		return fmt.Errorf("migrations export: --out is required")
	}

	var baseTime time.Time
	if strings.TrimSpace(*prefixFlag) != "" {
		parsed, err := time.Parse(laravelPrefixLayout, strings.TrimSpace(*prefixFlag))
		if err != nil {
			return fmt.Errorf("migrations export: invalid --prefix %q (expected YYYY_MM_DD_HHMMSS): %w", *prefixFlag, err)
		}
		baseTime = parsed
	} else {
		baseTime = time.Now().UTC()
	}

	discovered, err := discoverMigrations(*root)
	if err != nil {
		return fmt.Errorf("migrations export: %w", err)
	}

	selected, err := selectMigrationModules(discovered, *modulesFlag)
	if err != nil {
		return fmt.Errorf("migrations export: %w", err)
	}
	if len(selected) == 0 {
		return fmt.Errorf("migrations export: no migration modules found")
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("migrations export: create output dir %q: %w", outDir, err)
	}

	seq := 1
	ts := baseTime
	for _, mod := range selected {
		for _, mf := range mod.files {
			var outName string
			var data []byte

			switch format {
			case "sql":
				modSlug := sanitizeSlug(mod.Module)
				outName = fmt.Sprintf("%04d_%s_%s", seq, modSlug, mf.Name)
				data = []byte(mf.Content)
			case "laravel":
				shortSlug := sanitizeSlug(filepath.Base(mod.Module))
				outName = fmt.Sprintf("%s_create_gosdk_%s_tables.php", ts.Format(laravelPrefixLayout), shortSlug)
				data = []byte(renderLaravelMigration(mf.Content, mf.Tables))
				ts = ts.Add(time.Second)
			}

			outPath := filepath.Join(outDir, outName)
			if err := os.WriteFile(outPath, data, 0o644); err != nil {
				return fmt.Errorf("migrations export: write %s: %w", outPath, err)
			}
			fmt.Fprintf(stdout, "exported %s\n", outPath)
			seq++
		}
	}

	return nil
}

func discoverMigrations(rootDir string) ([]migrationModule, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve root %q: %w", rootDir, err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("stat root %q: %w", rootDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("root %q is not a directory", rootDir)
	}

	var mods []migrationModule
	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() {
			return nil
		}
		name := d.Name()
		if path != absRoot && (skipDirs[name] || strings.HasPrefix(name, ".")) {
			return filepath.SkipDir
		}
		if name != "migrations" || path == absRoot {
			return nil
		}

		entries, err := os.ReadDir(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		var sqlNames []string
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
				sqlNames = append(sqlNames, entry.Name())
			}
		}
		if len(sqlNames) == 0 {
			return filepath.SkipDir
		}
		sort.Strings(sqlNames)

		modDir := filepath.Dir(path)
		relMod, err := filepath.Rel(absRoot, modDir)
		if err != nil {
			return err
		}
		relMod = filepath.ToSlash(relMod)

		var files []migrationFile
		var allTables []string
		seenTables := make(map[string]bool)

		for _, sqlName := range sqlNames {
			absFile := filepath.Join(path, sqlName)
			raw, err := os.ReadFile(absFile)
			if err != nil {
				return fmt.Errorf("read %s: %w", absFile, err)
			}
			content := string(raw)
			tables := extractCreateTables(content)
			files = append(files, migrationFile{
				Name:    sqlName,
				AbsPath: absFile,
				Content: content,
				Tables:  tables,
			})
			for _, t := range tables {
				if !seenTables[t] {
					seenTables[t] = true
					allTables = append(allTables, t)
				}
			}
		}

		if allTables == nil {
			allTables = []string{}
		}

		mods = append(mods, migrationModule{
			Module: relMod,
			Files:  sqlNames,
			Tables: allTables,
			files:  files,
		})
		return filepath.SkipDir
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(mods, func(i, j int) bool {
		return mods[i].Module < mods[j].Module
	})
	return mods, nil
}

func selectMigrationModules(discovered []migrationModule, spec string) ([]migrationModule, error) {
	trimmed := strings.TrimSpace(spec)
	if strings.EqualFold(trimmed, "all") {
		return discovered, nil
	}

	byPath := make(map[string]migrationModule, len(discovered))
	byBase := make(map[string][]migrationModule, len(discovered))
	for _, m := range discovered {
		byPath[m.Module] = m
		base := filepath.Base(m.Module)
		byBase[base] = append(byBase[base], m)
	}

	parts := strings.Split(trimmed, ",")
	var selected []migrationModule
	added := make(map[string]bool)

	for _, raw := range parts {
		req := strings.TrimSpace(raw)
		if req == "" {
			return nil, fmt.Errorf("invalid --modules list %q: empty module entry", spec)
		}
		reqNorm := filepath.ToSlash(strings.Trim(req, "/"))

		if m, ok := byPath[reqNorm]; ok {
			if !added[m.Module] {
				added[m.Module] = true
				selected = append(selected, m)
			}
			continue
		}

		matches := byBase[reqNorm]
		if len(matches) == 1 {
			m := matches[0]
			if !added[m.Module] {
				added[m.Module] = true
				selected = append(selected, m)
			}
			continue
		}
		if len(matches) > 1 {
			var paths []string
			for _, m := range matches {
				paths = append(paths, m.Module)
			}
			return nil, fmt.Errorf("ambiguous module %q (matches: %s); use full relative path", req, strings.Join(paths, ", "))
		}

		return nil, fmt.Errorf("unknown module %q (no migrations/*.sql found)", req)
	}

	return selected, nil
}

func extractCreateTables(sqlContent string) []string {
	cleaned := sqlBlockCommentRe.ReplaceAllString(sqlContent, " ")
	cleaned = sqlLineCommentRe.ReplaceAllString(cleaned, " ")

	matches := createTableRe.FindAllStringSubmatch(cleaned, -1)
	var tables []string
	seen := make(map[string]bool)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		name := normalizeTableName(m[1])
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		tables = append(tables, name)
	}
	return tables
}

func normalizeTableName(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parts := strings.Split(raw, ".")
	for i, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Trim(p, "\"`'")
		if strings.HasPrefix(p, "[") && strings.HasSuffix(p, "]") && len(p) >= 2 {
			p = p[1 : len(p)-1]
		}
		parts[i] = p
	}
	return strings.Join(parts, ".")
}

func sanitizeSlug(s string) string {
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, ".", "_")
	return strings.ToLower(s)
}

func renderLaravelMigration(sqlContent string, tables []string) string {
	var b strings.Builder
	b.WriteString("<?php\n\n")
	b.WriteString("use Illuminate\\Database\\Migrations\\Migration;\n")
	b.WriteString("use Illuminate\\Support\\Facades\\DB;\n\n")
	b.WriteString("return new class extends Migration {\n")
	b.WriteString("    public function up(): void\n")
	b.WriteString("    {\n")
	b.WriteString("        DB::unprepared(<<<'SQL'\n")
	b.WriteString(strings.TrimRight(sqlContent, "\r\n"))
	b.WriteString("\nSQL);\n")
	b.WriteString("    }\n\n")
	b.WriteString("    public function down(): void\n")
	b.WriteString("    {\n")
	if len(tables) == 0 {
		b.WriteString("        // No CREATE TABLE statements detected.\n")
	} else {
		b.WriteString("        DB::unprepared(<<<'SQL'\n")
		for i := len(tables) - 1; i >= 0; i-- {
			fmt.Fprintf(&b, "DROP TABLE IF EXISTS %s;\n", tables[i])
		}
		b.WriteString("SQL);\n")
	}
	b.WriteString("    }\n")
	b.WriteString("};\n")
	return b.String()
}
