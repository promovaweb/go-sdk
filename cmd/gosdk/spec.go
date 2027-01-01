package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

var validSpecStatuses = map[string]bool{
	"draft":       true,
	"ready":       true,
	"in_progress": true,
	"done":        true,
	"dropped":     true,
}

var requiredSpecSections = []string{
	"Objetivo",
	"Módulos afetados",
	"Requisitos",
	"Uso",
	"Superfície",
	"Operação / HTTP",
	"Variáveis",
	"Erros",
	"Testes",
	"Tarefas",
	"Notas",
}

var specFilenamePattern = regexp.MustCompile(`^(\d{4})-([a-z0-9]+(?:-[a-z0-9]+)*)\.md$`)

type specDoc struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Status   string   `json:"status"`
	Release  string   `json:"release"`
	File     string   `json:"file"`
	Sections []string `json:"-"`
	Raw      string   `json:"-"`
}

type indexRow struct {
	ID      string
	Title   string
	Release string
	Status  string
}

func runSpec(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("spec: missing subcommand (expected list, new, status, or check)")
	}
	sub := args[0]
	rest := args[1:]

	switch sub {
	case "list":
		return runSpecList(rest, stdout)
	case "new":
		return runSpecNew(rest, stdout)
	case "status":
		return runSpecStatus(rest, stdout)
	case "check":
		return runSpecCheck(rest, stdout)
	default:
		return fmt.Errorf("spec: unknown subcommand %q (expected list, new, status, or check)", sub)
	}
}

func runSpecList(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("spec list", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "directory containing SDKSPEC.md and sdkspec/")
	asJSON := fs.Bool("json", false, "output structured JSON")

	pos, err := parseInterspersed(fs, args, map[string]bool{"json": true})
	if err != nil {
		return fmt.Errorf("spec list: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("spec list: unexpected argument %q", pos[0])
	}

	specs, err := loadSpecDir(filepath.Join(*root, "sdkspec"))
	if err != nil {
		return fmt.Errorf("spec list: %w", err)
	}

	if *asJSON {
		if specs == nil {
			specs = []specDoc{}
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(specs)
	}

	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tSTATUS\tRELEASE\tTITLE\tFILE")
	for _, s := range specs {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", s.ID, s.Status, s.Release, s.Title, s.File)
	}
	return tw.Flush()
}

func runSpecNew(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("spec new", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "directory containing SDKSPEC.md and sdkspec/")
	title := fs.String("title", "", "spec title")
	idFlag := fs.String("id", "", "4-digit spec ID (auto-incremented if omitted)")
	status := fs.String("status", "draft", "initial spec status")
	release := fs.String("release", "unreleased", "target release version")

	pos, err := parseInterspersed(fs, args, nil)
	if err != nil {
		return fmt.Errorf("spec new: %w", err)
	}
	if *title == "" && len(pos) > 0 {
		*title = strings.Join(pos, " ")
	}
	*title = strings.TrimSpace(*title)
	if *title == "" {
		return fmt.Errorf("spec new: --title is required")
	}
	if !validSpecStatuses[*status] {
		return fmt.Errorf("spec new: invalid status %q (valid: draft, ready, in_progress, done, dropped)", *status)
	}
	*release = strings.TrimSpace(*release)
	if *release == "" {
		return fmt.Errorf("spec new: --release cannot be empty")
	}

	specDir := filepath.Join(*root, "sdkspec")
	if err := os.MkdirAll(specDir, 0o755); err != nil {
		return fmt.Errorf("spec new: create sdkspec dir: %w", err)
	}

	existing, err := loadSpecDir(specDir)
	if err != nil {
		return fmt.Errorf("spec new: %w", err)
	}

	var specID string
	if *idFlag != "" {
		normalized, err := normalizeSpecID(*idFlag)
		if err != nil {
			return fmt.Errorf("spec new: %w", err)
		}
		for _, s := range existing {
			if s.ID == normalized {
				return fmt.Errorf("spec new: spec ID %s already exists (%s)", normalized, s.File)
			}
		}
		specID = normalized
	} else {
		maxID := 0
		for _, s := range existing {
			if n, err := strconv.Atoi(s.ID); err == nil && n > maxID {
				maxID = n
			}
		}
		specID = fmt.Sprintf("%04d", maxID+1)
	}

	slug := slugify(*title)
	if slug == "" {
		return fmt.Errorf("spec new: could not derive ASCII slug from title %q", *title)
	}

	filename := fmt.Sprintf("%s-%s.md", specID, slug)
	fullPath := filepath.Join(specDir, filename)
	if _, err := os.Stat(fullPath); err == nil {
		return fmt.Errorf("spec new: file already exists: %s", fullPath)
	}

	today := time.Now().Format("2006-01-02")
	content := renderSpecTemplate(specID, *title, *status, *release, today)
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("spec new: write %s: %w", fullPath, err)
	}

	indexPath := filepath.Join(*root, "SDKSPEC.md")
	if _, err := os.Stat(indexPath); err == nil {
		if err := appendSpecToIndex(indexPath, indexRow{
			ID:      specID,
			Title:   *title,
			Release: *release,
			Status:  *status,
		}); err != nil {
			return fmt.Errorf("spec new: update SDKSPEC.md: %w", err)
		}
	}

	fmt.Fprintf(stdout, "created %s\n", filepath.ToSlash(filepath.Join("sdkspec", filename)))
	return nil
}

func runSpecStatus(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("spec status", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "directory containing SDKSPEC.md and sdkspec/")
	idFlag := fs.String("id", "", "4-digit spec ID")
	status := fs.String("status", "", "new spec status")
	release := fs.String("release", "", "optional new release version")

	pos, err := parseInterspersed(fs, args, nil)
	if err != nil {
		return fmt.Errorf("spec status: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("spec status: unexpected argument %q", pos[0])
	}
	if *idFlag == "" {
		return fmt.Errorf("spec status: --id is required")
	}
	if *status == "" {
		return fmt.Errorf("spec status: --status is required")
	}
	if !validSpecStatuses[*status] {
		return fmt.Errorf("spec status: invalid status %q (valid: draft, ready, in_progress, done, dropped)", *status)
	}

	specID, err := normalizeSpecID(*idFlag)
	if err != nil {
		return fmt.Errorf("spec status: %w", err)
	}

	specDir := filepath.Join(*root, "sdkspec")
	specs, err := loadSpecDir(specDir)
	if err != nil {
		return fmt.Errorf("spec status: %w", err)
	}

	var target *specDoc
	for i := range specs {
		if specs[i].ID == specID {
			target = &specs[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("spec status: spec %s not found in %s", specID, specDir)
	}

	updated := replaceHeaderField(target.Raw, "Status", *status)
	if *release != "" {
		updated = replaceHeaderField(updated, "Release", strings.TrimSpace(*release))
	}

	fullPath := filepath.Join(specDir, target.File)
	if err := os.WriteFile(fullPath, []byte(updated), 0o644); err != nil {
		return fmt.Errorf("spec status: write %s: %w", fullPath, err)
	}

	indexPath := filepath.Join(*root, "SDKSPEC.md")
	if _, err := os.Stat(indexPath); err == nil {
		if err := updateSpecInIndex(indexPath, specID, *status, strings.TrimSpace(*release)); err != nil {
			return fmt.Errorf("spec status: update SDKSPEC.md: %w", err)
		}
	}

	fmt.Fprintf(stdout, "updated spec %s status to %s\n", specID, *status)
	return nil
}

func runSpecCheck(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("spec check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "directory containing SDKSPEC.md and sdkspec/")

	pos, err := parseInterspersed(fs, args, nil)
	if err != nil {
		return fmt.Errorf("spec check: %w", err)
	}
	if len(pos) > 0 {
		return fmt.Errorf("spec check: unexpected argument %q", pos[0])
	}

	var errs []string

	indexPath := filepath.Join(*root, "SDKSPEC.md")
	indexRows, err := parseSpecIndex(indexPath)
	if err != nil {
		errs = append(errs, fmt.Sprintf("SDKSPEC.md: %v", err))
	}

	specDir := filepath.Join(*root, "sdkspec")
	entries, err := os.ReadDir(specDir)
	if err != nil {
		errs = append(errs, fmt.Sprintf("sdkspec/: %v", err))
	}

	specByID := make(map[string]specDoc)
	fileCount := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		fileCount++
		name := entry.Name()
		match := specFilenamePattern.FindStringSubmatch(name)
		if match == nil {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: filename must match NNNN-slug.md", name))
			continue
		}
		fileID := match[1]
		rawBytes, readErr := os.ReadFile(filepath.Join(specDir, name))
		if readErr != nil {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: %v", name, readErr))
			continue
		}

		doc := parseSpecContent(name, string(rawBytes))
		if doc.ID == "" {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: missing header '# %s <Title>'", name, fileID))
		} else if doc.ID != fileID {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: header ID %q does not match filename ID %q", name, doc.ID, fileID))
		}
		if doc.Title == "" {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: missing title in header", name))
		}
		if doc.Status == "" {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: missing 'Status:' field", name))
		} else if !validSpecStatuses[doc.Status] {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: invalid status %q", name, doc.Status))
		}
		if doc.Release == "" {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: missing 'Release:' field", name))
		}

		errs = append(errs, validateSectionOrder(name, doc.Sections)...)

		if doc.Status == "done" {
			errs = append(errs, validateDoneCheckboxes(name, doc.Raw)...)
		}

		if prev, dup := specByID[fileID]; dup {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: duplicate spec ID %s (already in %s)", name, fileID, prev.File))
		} else {
			specByID[fileID] = doc
		}
	}

	if indexRows != nil {
		indexByID := make(map[string]indexRow)
		for _, row := range indexRows {
			if _, dup := indexByID[row.ID]; dup {
				errs = append(errs, fmt.Sprintf("SDKSPEC.md: duplicate spec ID %s in ## Specs table", row.ID))
				continue
			}
			indexByID[row.ID] = row

			if !validSpecStatuses[row.Status] {
				errs = append(errs, fmt.Sprintf("SDKSPEC.md: spec %s has invalid status %q", row.ID, row.Status))
			}

			doc, exists := specByID[row.ID]
			if !exists {
				errs = append(errs, fmt.Sprintf("SDKSPEC.md: spec %s listed in ## Specs but missing in sdkspec/", row.ID))
				continue
			}
			if doc.Status != "" && doc.Status != row.Status {
				errs = append(errs, fmt.Sprintf("SDKSPEC.md: spec %s status %q disagrees with sdkspec/%s (%q)", row.ID, row.Status, doc.File, doc.Status))
			}
			if doc.Release != "" && doc.Release != row.Release {
				errs = append(errs, fmt.Sprintf("SDKSPEC.md: spec %s release %q disagrees with sdkspec/%s (%q)", row.ID, row.Release, doc.File, doc.Release))
			}
		}

		var sortedIDs []string
		for id := range specByID {
			sortedIDs = append(sortedIDs, id)
		}
		sort.Strings(sortedIDs)
		for _, id := range sortedIDs {
			if _, ok := indexByID[id]; !ok {
				errs = append(errs, fmt.Sprintf("sdkspec/%s: spec %s is missing from SDKSPEC.md ## Specs table", specByID[id].File, id))
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("spec check failed with %d issue(s):\n  - %s", len(errs), strings.Join(errs, "\n  - "))
	}

	fmt.Fprintf(stdout, "OK: %d spec(s) validated and synced with SDKSPEC.md\n", fileCount)
	return nil
}

func loadSpecDir(specDir string) ([]specDoc, error) {
	entries, err := os.ReadDir(specDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", specDir, err)
	}

	var specs []specDoc
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(specDir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name(), err)
		}
		doc := parseSpecContent(entry.Name(), string(data))
		if doc.ID == "" {
			if match := specFilenamePattern.FindStringSubmatch(entry.Name()); match != nil {
				doc.ID = match[1]
			}
		}
		specs = append(specs, doc)
	}

	sort.Slice(specs, func(i, j int) bool {
		if specs[i].ID != specs[j].ID {
			return specs[i].ID < specs[j].ID
		}
		return specs[i].File < specs[j].File
	})
	return specs, nil
}

func parseSpecContent(filename, content string) specDoc {
	doc := specDoc{
		File: filename,
		Raw:  content,
	}

	inHeader := true
	inCodeBlock := false
	lines := strings.Split(content, "\n")

	for _, rawLine := range lines {
		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock {
			continue
		}

		if strings.HasPrefix(line, "## ") {
			inHeader = false
			doc.Sections = append(doc.Sections, strings.TrimSpace(strings.TrimPrefix(line, "## ")))
			continue
		}

		if inHeader {
			if doc.ID == "" && strings.HasPrefix(line, "# ") {
				rest := strings.TrimSpace(strings.TrimPrefix(line, "# "))
				parts := strings.SplitN(rest, " ", 2)
				if len(parts) >= 1 && isFourDigits(parts[0]) {
					doc.ID = parts[0]
					if len(parts) == 2 {
						doc.Title = strings.TrimSpace(parts[1])
					}
				}
				continue
			}
			if val, ok := strings.CutPrefix(trimmed, "Status:"); ok {
				doc.Status = strings.TrimSpace(val)
				continue
			}
			if val, ok := strings.CutPrefix(trimmed, "Release:"); ok {
				doc.Release = strings.TrimSpace(val)
				continue
			}
		}
	}

	return doc
}

func validateSectionOrder(filename string, got []string) []string {
	var errs []string
	positions := make(map[string]int, len(got))
	for i, s := range got {
		if _, exists := positions[s]; !exists {
			positions[s] = i
		}
	}

	lastPos := -1
	var lastName string
	for _, req := range requiredSpecSections {
		pos, ok := positions[req]
		if !ok {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: missing required section '## %s'", filename, req))
			continue
		}
		if pos < lastPos {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: section '## %s' appears out of order (must follow '## %s')", filename, req, lastName))
		} else {
			lastPos = pos
			lastName = req
		}
	}
	return errs
}

func validateDoneCheckboxes(filename, content string) []string {
	var errs []string
	currentSection := ""
	inCodeBlock := false

	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(strings.TrimRight(rawLine, "\r"))
		if strings.HasPrefix(line, "```") {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock {
			continue
		}
		if strings.HasPrefix(line, "## ") {
			currentSection = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			continue
		}
		if (currentSection == "Testes" || currentSection == "Tarefas") && strings.HasPrefix(line, "- [ ] ") {
			errs = append(errs, fmt.Sprintf("sdkspec/%s: done spec has unchecked item in '## %s': %s", filename, currentSection, line))
		}
	}
	return errs
}

func parseSpecIndex(indexPath string) ([]indexRow, error) {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	inSpecs := false
	foundSection := false
	var rows []indexRow

	for _, rawLine := range lines {
		line := strings.TrimSpace(strings.TrimRight(rawLine, "\r"))
		if strings.HasPrefix(line, "## ") {
			sec := strings.TrimSpace(strings.TrimPrefix(line, "## "))
			if sec == "Specs" {
				inSpecs = true
				foundSection = true
				continue
			}
			if inSpecs {
				break
			}
		}
		if !inSpecs {
			continue
		}
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cols := splitMarkdownRow(line)
		if len(cols) < 4 {
			continue
		}
		// Skip header and separator rows.
		if strings.EqualFold(cols[0], "ID") || strings.HasPrefix(cols[0], "---") {
			continue
		}
		rows = append(rows, indexRow{
			ID:      cols[0],
			Title:   cols[1],
			Release: cols[2],
			Status:  cols[3],
		})
	}

	if !foundSection {
		return nil, fmt.Errorf("missing '## Specs' section")
	}
	return rows, nil
}

func splitMarkdownRow(line string) []string {
	trimmed := strings.TrimSpace(line)
	trimmed = strings.TrimPrefix(trimmed, "|")
	trimmed = strings.TrimSuffix(trimmed, "|")
	parts := strings.Split(trimmed, "|")
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = strings.TrimSpace(p)
	}
	return out
}

func appendSpecToIndex(indexPath string, row indexRow) error {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")

	inSpecs := false
	insertIdx := -1
	for i, rawLine := range lines {
		line := strings.TrimSpace(strings.TrimRight(rawLine, "\r"))
		if strings.HasPrefix(line, "## ") {
			sec := strings.TrimSpace(strings.TrimPrefix(line, "## "))
			if sec == "Specs" {
				inSpecs = true
				continue
			}
			if inSpecs {
				break
			}
		}
		if inSpecs && strings.HasPrefix(line, "|") {
			insertIdx = i + 1
		}
	}

	if insertIdx == -1 {
		return fmt.Errorf("missing '## Specs' table in %s", indexPath)
	}

	newLine := fmt.Sprintf("| %s | %s | %s | %s |", row.ID, row.Title, row.Release, row.Status)
	updated := make([]string, 0, len(lines)+1)
	updated = append(updated, lines[:insertIdx]...)
	updated = append(updated, newLine)
	updated = append(updated, lines[insertIdx:]...)

	return os.WriteFile(indexPath, []byte(strings.Join(updated, "\n")), 0o644)
}

func updateSpecInIndex(indexPath, specID, newStatus, newRelease string) error {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")

	inSpecs := false
	found := false
	for i, rawLine := range lines {
		line := strings.TrimSpace(strings.TrimRight(rawLine, "\r"))
		if strings.HasPrefix(line, "## ") {
			sec := strings.TrimSpace(strings.TrimPrefix(line, "## "))
			if sec == "Specs" {
				inSpecs = true
				continue
			}
			if inSpecs {
				break
			}
		}
		if !inSpecs || !strings.HasPrefix(line, "|") {
			continue
		}
		cols := splitMarkdownRow(line)
		if len(cols) >= 4 && cols[0] == specID {
			rel := cols[2]
			if newRelease != "" {
				rel = newRelease
			}
			lines[i] = fmt.Sprintf("| %s | %s | %s | %s |", cols[0], cols[1], rel, newStatus)
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("spec %s not found in SDKSPEC.md ## Specs table", specID)
	}
	return os.WriteFile(indexPath, []byte(strings.Join(lines, "\n")), 0o644)
}

func replaceHeaderField(content, key, value string) string {
	lines := strings.Split(content, "\n")
	prefix := key + ":"
	replaced := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimRight(line, "\r"))
		if strings.HasPrefix(trimmed, "## ") {
			break
		}
		if strings.HasPrefix(trimmed, prefix) {
			lines[i] = fmt.Sprintf("%s: %s", key, value)
			replaced = true
			break
		}
	}
	if !replaced {
		// Insert after title line if missing.
		if len(lines) > 0 {
			out := make([]string, 0, len(lines)+1)
			out = append(out, lines[0], fmt.Sprintf("%s: %s", key, value))
			out = append(out, lines[1:]...)
			return strings.Join(out, "\n")
		}
	}
	return strings.Join(lines, "\n")
}

func renderSpecTemplate(id, title, status, release, date string) string {
	return fmt.Sprintf(`# %s %s

Status: %s
Release: %s

## Objetivo

Descreva o objetivo desta entrega e o que fica fora do escopo.

## Módulos afetados

- Liste os arquivos go.mod ou diretórios afetados.

## Requisitos

- R1: Descreva o requisito verificável por teste offline.

## Uso

`+"```go"+`
// Exemplo de uso.
`+"```"+`

## Superfície

| Módulo / Nome | Mudança | Descrição |
| --- | --- | --- |
| `+"`modulo`"+` | novo | Descrição breve |

## Operação / HTTP

Nada muda.

## Variáveis

Nenhuma obrigatória.

## Erros

| Situação | Erro |
| --- | --- |
| Entrada inválida | erro descritivo |

## Testes

- [ ] R1: TestExample: descreva o que o teste comprova

## Tarefas

- [ ] Implementar a mudança
- [ ] Validar com go vet ./... e go test -race ./...

## Notas

- %s: Spec criada via gosdk spec new.
`, id, title, status, release, date)
}

func normalizeSpecID(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("spec ID cannot be empty")
	}
	n, err := strconv.Atoi(trimmed)
	if err != nil || n <= 0 || n > 9999 {
		return "", fmt.Errorf("invalid spec ID %q (expected 1..9999)", raw)
	}
	return fmt.Sprintf("%04d", n), nil
}

func isFourDigits(s string) bool {
	if len(s) != 4 {
		return false
	}
	for i := 0; i < 4; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"Á", "a", "À", "a", "Â", "a", "Ã", "a", "Ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"É", "e", "È", "e", "Ê", "e", "Ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"Í", "i", "Ì", "i", "Î", "i", "Ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"Ó", "o", "Ò", "o", "Ô", "o", "Õ", "o", "Ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"Ú", "u", "Ù", "u", "Û", "u", "Ü", "u",
	"ç", "c", "Ç", "c",
	"ñ", "n", "Ñ", "n",
)

func slugify(input string) string {
	s := strings.ToLower(accentReplacer.Replace(input))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}
