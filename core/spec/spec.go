// Package spec fornece parser, validador, calculador de progresso e gerador de
// índice para especificações técnicas em Markdown com frontmatter YAML,
// utilizando exclusivamente a biblioteca padrão do Go.
package spec

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
)

// Status válidos para uma especificação.
const (
	StatusDraft      = "draft"
	StatusReady      = "ready"
	StatusInProgress = "in_progress"
	StatusDone       = "done"
	StatusBlocked    = "blocked"
)

// Erros sentinela retornados pelo parser e carregador.
var (
	ErrNilReader           = errors.New("spec: reader is nil")
	ErrNilFS               = errors.New("spec: filesystem is nil")
	ErrUnclosedFrontmatter = errors.New("spec: unclosed YAML frontmatter")
	ErrInvalidFrontmatter  = errors.New("spec: invalid YAML frontmatter line")
)

// Document representa uma especificação Markdown com frontmatter YAML e checklist de tarefas.
type Document struct {
	ID            string
	Slug          string
	Title         string
	Status        string
	TargetRelease string
	Modules       []string
	Meta          map[string]string
	Body          string
	Tasks         []Task
	Progress      Progress
}

// Task representa um item de checklist Markdown (- [ ] / - [x] / - [X]).
type Task struct {
	Text string
	Done bool
	Line int
}

// Progress agrega as métricas de conclusão das tarefas de um Document.
type Progress struct {
	Total   int
	Done    int
	Pending int
	Percent float64
}

// ValidationError descreve uma violação de regra de validação em um Document.
type ValidationError struct {
	Field   string
	Message string
}

// Error implementa a interface error.
func (e ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Parse lê uma especificação Markdown com frontmatter YAML opcional de r.
func Parse(r io.Reader) (*Document, error) {
	if r == nil {
		return nil, ErrNilReader
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	content := strings.TrimPrefix(string(raw), "\xef\xbb\xbf")
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")

	lines := strings.Split(content, "\n")

	doc := &Document{
		Meta: make(map[string]string),
	}

	bodyStart := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		endIdx := -1
		for i := 1; i < len(lines); i++ {
			trimmed := strings.TrimSpace(lines[i])
			if trimmed == "---" || trimmed == "..." {
				endIdx = i
				break
			}
		}
		if endIdx == -1 {
			return nil, ErrUnclosedFrontmatter
		}
		if err := parseFrontmatter(lines[1:endIdx], doc); err != nil {
			return nil, err
		}
		bodyStart = endIdx + 1
	}

	bodyLines := lines[bodyStart:]
	doc.Body = strings.TrimLeft(strings.Join(bodyLines, "\n"), "\n")
	doc.Tasks = parseTasks(bodyLines, bodyStart+1)
	doc.Progress = computeProgress(doc.Tasks)

	return doc, nil
}

// ParseFile lê e faz parsing de uma especificação a partir de um arquivo em disco.
func ParseFile(filePath string) (*Document, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}

// LoadDir carrega todos os arquivos .md de dir em fsys, retornando-os ordenados por ID.
func LoadDir(fsys fs.FS, dir string) ([]*Document, error) {
	if fsys == nil {
		return nil, ErrNilFS
	}
	if dir == "" {
		dir = "."
	}

	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}

	docs := make([]*Document, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".md") {
			continue
		}

		fullPath := path.Join(dir, name)
		f, err := fsys.Open(fullPath)
		if err != nil {
			return nil, err
		}
		doc, parseErr := Parse(f)
		closeErr := f.Close()
		if parseErr != nil {
			return nil, fmt.Errorf("%s: %w", fullPath, parseErr)
		}
		if closeErr != nil {
			return nil, closeErr
		}
		docs = append(docs, doc)
	}

	sort.SliceStable(docs, func(i, j int) bool {
		if docs[i].ID != docs[j].ID {
			return docs[i].ID < docs[j].ID
		}
		if docs[i].Slug != docs[j].Slug {
			return docs[i].Slug < docs[j].Slug
		}
		return docs[i].Title < docs[j].Title
	})

	return docs, nil
}

// Validate verifica se os campos obrigatórios do Document estão preenchidos e se Status é válido.
func Validate(doc *Document) []ValidationError {
	if doc == nil {
		return []ValidationError{{Field: "document", Message: "document is nil"}}
	}

	var errs []ValidationError
	if strings.TrimSpace(doc.ID) == "" {
		errs = append(errs, ValidationError{Field: "id", Message: "id is required"})
	}
	if strings.TrimSpace(doc.Slug) == "" {
		errs = append(errs, ValidationError{Field: "slug", Message: "slug is required"})
	}
	if strings.TrimSpace(doc.Title) == "" {
		errs = append(errs, ValidationError{Field: "title", Message: "title is required"})
	}
	if !isValidStatus(doc.Status) {
		errs = append(errs, ValidationError{
			Field:   "status",
			Message: fmt.Sprintf("invalid status %q (expected one of: draft, ready, in_progress, done, blocked)", doc.Status),
		})
	}
	return errs
}

// RenderIndex gera uma tabela Markdown limpa listando as especificações informadas.
func RenderIndex(docs []*Document) string {
	var b strings.Builder
	b.WriteString("| ID | Slug | Title | Status | Release | Progress |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- |\n")

	for _, doc := range docs {
		if doc == nil {
			continue
		}
		release := doc.TargetRelease
		if release == "" {
			release = "-"
		}
		progress := fmt.Sprintf("%d/%d (%.0f%%)", doc.Progress.Done, doc.Progress.Total, doc.Progress.Percent)
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			escapeCell(doc.ID),
			escapeCell(doc.Slug),
			escapeCell(doc.Title),
			escapeCell(doc.Status),
			escapeCell(release),
			progress,
		)
	}

	return b.String()
}

func isValidStatus(status string) bool {
	switch status {
	case StatusDraft, StatusReady, StatusInProgress, StatusDone, StatusBlocked:
		return true
	default:
		return false
	}
}

func parseFrontmatter(lines []string, doc *Document) error {
	var currentListKey string

	for i, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Item de lista YAML em bloco: "  - valor"
		if strings.HasPrefix(trimmed, "- ") || trimmed == "-" {
			if currentListKey == "" {
				return fmt.Errorf("%w: line %d: unexpected list item", ErrInvalidFrontmatter, i+2)
			}
			item := ""
			if len(trimmed) > 2 {
				item = unquoteYAML(strings.TrimSpace(trimmed[2:]))
			}
			if item != "" {
				appendListValue(doc, currentListKey, item)
			}
			continue
		}

		colonIdx := strings.IndexByte(rawLine, ':')
		if colonIdx <= 0 {
			return fmt.Errorf("%w: line %d: missing ':'", ErrInvalidFrontmatter, i+2)
		}

		key := strings.TrimSpace(rawLine[:colonIdx])
		val := strings.TrimSpace(rawLine[colonIdx+1:])
		currentListKey = ""

		if val == "" {
			// Pode iniciar uma lista YAML nas linhas seguintes.
			currentListKey = strings.ToLower(key)
			continue
		}

		// Lista inline YAML: [a, b, c]
		if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
			items := parseInlineList(val[1 : len(val)-1])
			lowerKey := strings.ToLower(key)
			for _, item := range items {
				appendListValue(doc, lowerKey, item)
			}
			continue
		}

		val = unquoteYAML(val)
		assignScalar(doc, key, val)
	}

	return nil
}

func assignScalar(doc *Document, key, val string) {
	switch strings.ToLower(key) {
	case "id":
		doc.ID = val
	case "slug":
		doc.Slug = val
	case "title":
		doc.Title = val
	case "status":
		doc.Status = val
	case "target_release", "target-release", "release":
		doc.TargetRelease = val
	case "modules":
		if val != "" {
			doc.Modules = append(doc.Modules, val)
		}
	default:
		doc.Meta[key] = val
	}
}

func appendListValue(doc *Document, lowerKey, item string) {
	if lowerKey == "modules" {
		doc.Modules = append(doc.Modules, item)
		return
	}
	if prev, ok := doc.Meta[lowerKey]; ok && prev != "" {
		doc.Meta[lowerKey] = prev + "," + item
	} else {
		doc.Meta[lowerKey] = item
	}
}

func parseInlineList(inner string) []string {
	if strings.TrimSpace(inner) == "" {
		return nil
	}
	parts := strings.Split(inner, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		item := unquoteYAML(strings.TrimSpace(p))
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func unquoteYAML(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func parseTasks(lines []string, startLine int) []Task {
	var tasks []Task
	inFence := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}

		done, text, ok := parseTaskLine(trimmed)
		if !ok {
			continue
		}
		tasks = append(tasks, Task{
			Text: text,
			Done: done,
			Line: startLine + i,
		})
	}

	return tasks
}

func parseTaskLine(trimmed string) (done bool, text string, ok bool) {
	var rest string
	switch {
	case strings.HasPrefix(trimmed, "- ["):
		rest = trimmed[3:]
	case strings.HasPrefix(trimmed, "* ["):
		rest = trimmed[3:]
	default:
		return false, "", false
	}

	if len(rest) < 2 || rest[1] != ']' {
		return false, "", false
	}

	switch rest[0] {
	case ' ':
		done = false
	case 'x', 'X':
		done = true
	default:
		return false, "", false
	}

	text = strings.TrimSpace(rest[2:])
	return done, text, true
}

func computeProgress(tasks []Task) Progress {
	total := len(tasks)
	done := 0
	for _, t := range tasks {
		if t.Done {
			done++
		}
	}
	pending := total - done
	percent := 0.0
	if total > 0 {
		percent = float64(done) / float64(total) * 100
	}
	return Progress{
		Total:   total,
		Done:    done,
		Pending: pending,
		Percent: percent,
	}
}

func escapeCell(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "|", "\\|")
}
