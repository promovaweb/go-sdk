package markdown

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Option configura o comportamento de renderização e parsing do Markdown.
type Option func(*config)

type config struct {
	allowRawHTML              bool
	headingIDs                bool
	openExternalLinksInNewTab bool
}

func defaultConfig() config {
	return config{
		allowRawHTML:              false,
		headingIDs:                true,
		openExternalLinksInNewTab: false,
	}
}

// WithAllowRawHTML permite HTML cru na saída renderizada quando true.
// Por padrão (false), todo HTML cru é escapado (fail-closed contra XSS).
func WithAllowRawHTML(allow bool) Option {
	return func(c *config) {
		c.allowRawHTML = allow
	}
}

// WithHeadingIDs habilita ou desabilita a geração automática de atributos id
// nos headings (# .. ######). O padrão é true.
func WithHeadingIDs(enable bool) Option {
	return func(c *config) {
		c.headingIDs = enable
	}
}

// WithOpenExternalLinksInNewTab adiciona target="_blank" rel="noopener noreferrer"
// em links externos (http:// e https://).
func WithOpenExternalLinksInNewTab(open bool) Option {
	return func(c *config) {
		c.openExternalLinksInNewTab = open
	}
}

// Document representa o resultado completo do parsing de um documento Markdown.
type Document struct {
	Frontmatter    map[string]any
	Body           string
	HTML           string
	TOC            []TOCEntry
	Links          []Link
	CodeBlocks     []CodeBlock
	ReadingMinutes int
	WordCount      int
}

// Parse analisa o documento completo: frontmatter, HTML seguro, TOC, links,
// blocos de código e tempo estimado de leitura.
func Parse(src string, opts ...Option) (Document, error) {
	meta, body, _, err := ParseFrontmatter(src)
	if err != nil {
		return Document{}, err
	}
	mins, words := ReadingTime(body, 0)
	return Document{
		Frontmatter:    meta,
		Body:           body,
		HTML:           RenderHTML(body, opts...),
		TOC:            ExtractTOC(body),
		Links:          ExtractLinks(body),
		CodeBlocks:     ExtractCodeBlocks(body),
		ReadingMinutes: mins,
		WordCount:      words,
	}, nil
}

// ParseFrontmatter separa metadados YAML simples delimitados por "---" do corpo
// Markdown. Suporta key: value, strings com aspas, booleans, ints/floats,
// listas inline [a, b] e listas multi-linha "- item".
func ParseFrontmatter(src string) (meta map[string]any, body string, hasFrontmatter bool, err error) {
	normalized := normalizeNewlines(src)
	if !strings.HasPrefix(normalized, "---\n") {
		return nil, src, false, nil
	}

	rest := normalized[len("---\n"):]
	lines := strings.Split(rest, "\n")
	endIdx := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "---" || trimmed == "..." {
			endIdx = i
			break
		}
	}
	if endIdx == -1 {
		return nil, "", false, fmt.Errorf("markdown: frontmatter sem delimitador de fechamento ---")
	}

	fmLines := lines[:endIdx]
	bodyLines := lines[endIdx+1:]
	body = strings.Join(bodyLines, "\n")
	body = strings.TrimPrefix(body, "\n")

	meta, err = parseSimpleYAML(fmLines)
	if err != nil {
		return nil, "", true, err
	}
	return meta, body, true, nil
}

// DecodeFrontmatter faz o parsing do frontmatter e decodifica os metadados em
// uma struct tipada via JSON round-trip.
func DecodeFrontmatter[T any](src string) (meta T, body string, err error) {
	raw, body, has, err := ParseFrontmatter(src)
	if err != nil {
		return meta, "", err
	}
	if !has || len(raw) == 0 {
		return meta, body, nil
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return meta, "", fmt.Errorf("markdown: erro ao serializar frontmatter: %w", err)
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return meta, "", fmt.Errorf("markdown: erro ao decodificar frontmatter: %w", err)
	}
	return meta, body, nil
}

func parseSimpleYAML(lines []string) (map[string]any, error) {
	result := make(map[string]any)
	var currentListKey string
	var currentList []any

	flushList := func() {
		if currentListKey != "" {
			result[currentListKey] = currentList
			currentListKey = ""
			currentList = nil
		}
	}

	for i, rawLine := range lines {
		line := strings.TrimRight(rawLine, " \t")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Item de lista multi-linha: "- valor"
		if strings.HasPrefix(trimmed, "- ") || trimmed == "-" {
			if currentListKey == "" {
				return nil, fmt.Errorf("markdown: item de lista YAML sem chave na linha %d", i+1)
			}
			itemStr := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
			currentList = append(currentList, parseScalar(itemStr))
			continue
		}

		flushList()

		colonIdx := strings.IndexByte(trimmed, ':')
		if colonIdx <= 0 {
			return nil, fmt.Errorf("markdown: linha YAML inválida na linha %d: %q", i+1, trimmed)
		}

		key := strings.TrimSpace(trimmed[:colonIdx])
		valStr := strings.TrimSpace(trimmed[colonIdx+1:])

		if valStr == "" {
			currentListKey = key
			currentList = []any{}
			continue
		}

		if strings.HasPrefix(valStr, "[") && strings.HasSuffix(valStr, "]") {
			inner := strings.TrimSpace(valStr[1 : len(valStr)-1])
			result[key] = parseInlineList(inner)
			continue
		}

		result[key] = parseScalar(valStr)
	}

	flushList()
	return result, nil
}

func parseInlineList(inner string) []any {
	if inner == "" {
		return []any{}
	}
	parts := splitRespectingQuotes(inner, ',')
	out := make([]any, 0, len(parts))
	for _, p := range parts {
		item := strings.TrimSpace(p)
		if item == "" {
			continue
		}
		out = append(out, parseScalar(item))
	}
	return out
}

func splitRespectingQuotes(s string, sep byte) []string {
	var parts []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch ch {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
			cur.WriteByte(ch)
		case '"':
			if !inSingle && (i == 0 || s[i-1] != '\\') {
				inDouble = !inDouble
			}
			cur.WriteByte(ch)
		case sep:
			if !inSingle && !inDouble {
				parts = append(parts, cur.String())
				cur.Reset()
				continue
			}
			cur.WriteByte(ch)
		default:
			cur.WriteByte(ch)
		}
	}
	parts = append(parts, cur.String())
	return parts
}

func parseScalar(s string) any {
	if s == "" {
		return ""
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if unq, err := strconv.Unquote(s); err == nil {
			return unq
		}
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}

	// Remove comentário inline simples fora de aspas.
	if idx := strings.Index(s, " #"); idx >= 0 {
		s = strings.TrimSpace(s[:idx])
	}

	lower := strings.ToLower(s)
	switch lower {
	case "true":
		return true
	case "false":
		return false
	case "null", "~":
		return nil
	}

	if iv, err := strconv.ParseInt(s, 10, 64); err == nil {
		return iv
	}
	if fv, err := strconv.ParseFloat(s, 64); err == nil {
		return fv
	}
	return s
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}
