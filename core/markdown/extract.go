package markdown

import (
	"strings"
)

// TOCEntry representa uma entrada do sumário (Table of Contents).
type TOCEntry struct {
	Level int
	ID    string
	Title string
}

// Link representa um link ou imagem encontrado no documento Markdown.
type Link struct {
	Text    string
	URL     string
	IsImage bool
}

// CodeBlock representa um bloco de código cercado (```lang ... ```).
type CodeBlock struct {
	Language string
	Code     string
}

// ExtractTOC extrai os headings (# .. ######) em ordem, com seus IDs determinísticos.
func ExtractTOC(src string) []TOCEntry {
	body := stripFrontmatterBestEffort(src)
	lines := strings.Split(normalizeNewlines(body), "\n")
	usedIDs := make(map[string]int)
	var entries []TOCEntry
	inFence := ""

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fence, _, ok := parseFenceOpen(trimmed); ok {
			if inFence == "" {
				inFence = fence
			} else if strings.HasPrefix(trimmed, inFence) {
				inFence = ""
			}
			continue
		}
		if inFence != "" {
			continue
		}
		if level, title, ok := parseHeading(trimmed); ok {
			entries = append(entries, TOCEntry{
				Level: level,
				ID:    uniqueSlug(title, usedIDs),
				Title: title,
			})
		}
	}
	return entries
}

// ExtractLinks extrai todos os links [texto](url) e imagens ![alt](url) fora de
// blocos de código.
func ExtractLinks(src string) []Link {
	body := stripFrontmatterBestEffort(src)
	lines := strings.Split(normalizeNewlines(body), "\n")
	var links []Link
	inFence := ""

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fence, _, ok := parseFenceOpen(trimmed); ok {
			if inFence == "" {
				inFence = fence
			} else if strings.HasPrefix(trimmed, inFence) {
				inFence = ""
			}
			continue
		}
		if inFence != "" {
			continue
		}

		for i := 0; i < len(line); i++ {
			if line[i] == '`' {
				end := strings.IndexByte(line[i+1:], '`')
				if end >= 0 {
					i += end + 1
					continue
				}
			}
			if line[i] == '!' && i+1 < len(line) && line[i+1] == '[' {
				if alt, url, next, ok := parseBracketLink(line, i+1); ok {
					links = append(links, Link{Text: alt, URL: url, IsImage: true})
					i = next - 1
					continue
				}
			}
			if line[i] == '[' {
				if text, url, next, ok := parseBracketLink(line, i); ok {
					links = append(links, Link{Text: text, URL: url, IsImage: false})
					i = next - 1
					continue
				}
			}
		}
	}
	return links
}

// ExtractCodeBlocks extrai todos os blocos de código cercados do documento.
func ExtractCodeBlocks(src string) []CodeBlock {
	body := stripFrontmatterBestEffort(src)
	lines := strings.Split(normalizeNewlines(body), "\n")
	var blocks []CodeBlock

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		fence, lang, ok := parseFenceOpen(trimmed)
		if !ok {
			continue
		}
		var codeLines []string
		i++
		for i < len(lines) {
			if strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
				break
			}
			codeLines = append(codeLines, lines[i])
			i++
		}
		blocks = append(blocks, CodeBlock{
			Language: lang,
			Code:     strings.Join(codeLines, "\n"),
		})
	}
	return blocks
}

// PlainText remove frontmatter e sintaxe Markdown, devolvendo texto puro pronto
// para busca e indexação.
func PlainText(src string) string {
	body := stripFrontmatterBestEffort(src)
	lines := strings.Split(normalizeNewlines(body), "\n")
	var out []string
	inFence := ""

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fence, _, ok := parseFenceOpen(trimmed); ok {
			if inFence == "" {
				inFence = fence
			} else if strings.HasPrefix(trimmed, inFence) {
				inFence = ""
			}
			continue
		}
		if inFence != "" {
			if trimmed != "" {
				out = append(out, trimmed)
			}
			continue
		}
		if trimmed == "" || isHorizontalRule(trimmed) || isTableSeparator(trimmed) {
			continue
		}
		if _, title, ok := parseHeading(trimmed); ok {
			out = append(out, stripInlineMarkdown(title))
			continue
		}
		if strings.HasPrefix(trimmed, ">") {
			trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
		}
		if content, _, ok := parseUnorderedListItem(trimmed); ok {
			trimmed = content
		} else if content, ok := parseOrderedListItem(trimmed); ok {
			trimmed = content
		}
		if isTableRow(trimmed) {
			cells := splitTableRow(trimmed)
			for idx, c := range cells {
				cells[idx] = stripInlineMarkdown(c)
			}
			out = append(out, strings.Join(cells, " "))
			continue
		}
		out = append(out, stripInlineMarkdown(trimmed))
	}

	return strings.TrimSpace(strings.Join(out, "\n"))
}

// ReadingTime estima o tempo de leitura em minutos e a contagem de palavras.
// Quando wordsPerMinute <= 0, utiliza 200 palavras por minuto.
func ReadingTime(src string, wordsPerMinute int) (minutes int, words int) {
	if wordsPerMinute <= 0 {
		wordsPerMinute = 200
	}
	plain := PlainText(src)
	if plain == "" {
		return 0, 0
	}
	words = len(strings.Fields(plain))
	if words == 0 {
		return 0, 0
	}
	minutes = (words + wordsPerMinute - 1) / wordsPerMinute
	return minutes, words
}

func stripFrontmatterBestEffort(src string) string {
	_, body, has, err := ParseFrontmatter(src)
	if err != nil || !has {
		return src
	}
	return body
}

func stripInlineMarkdown(s string) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '`' {
			end := strings.IndexByte(s[i+1:], '`')
			if end >= 0 {
				out.WriteString(s[i+1 : i+1+end])
				i += end + 2
				continue
			}
		}
		if s[i] == '!' && i+1 < len(s) && s[i+1] == '[' {
			if alt, _, next, ok := parseBracketLink(s, i+1); ok {
				out.WriteString(alt)
				i = next
				continue
			}
		}
		if s[i] == '[' {
			if text, _, next, ok := parseBracketLink(s, i); ok {
				out.WriteString(stripInlineMarkdown(text))
				i = next
				continue
			}
		}
		if strings.HasPrefix(s[i:], "**") || strings.HasPrefix(s[i:], "~~") {
			i += 2
			continue
		}
		if s[i] == '*' {
			i++
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return strings.TrimSpace(out.String())
}
