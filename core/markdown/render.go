package markdown

import (
	"html"
	"strings"
	"unicode"
)

// RenderHTML converte Markdown em HTML seguro (fail-closed contra XSS por padrão).
func RenderHTML(src string, opts ...Option) string {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	normalized := normalizeNewlines(src)
	lines := strings.Split(normalized, "\n")
	var out strings.Builder
	usedIDs := make(map[string]int)

	for i := 0; i < len(lines); {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			i++
			continue
		}

		// Bloco de código cercado (``` ou ~~~)
		if fence, lang, ok := parseFenceOpen(trimmed); ok {
			var codeLines []string
			i++
			for i < len(lines) {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
					i++
					break
				}
				codeLines = append(codeLines, lines[i])
				i++
			}
			out.WriteString("<pre><code")
			if lang != "" {
				out.WriteString(` class="language-`)
				out.WriteString(html.EscapeString(lang))
				out.WriteString(`"`)
			}
			out.WriteString(">")
			out.WriteString(html.EscapeString(strings.Join(codeLines, "\n")))
			if len(codeLines) > 0 {
				out.WriteByte('\n')
			}
			out.WriteString("</code></pre>\n")
			continue
		}

		// Régua horizontal
		if isHorizontalRule(trimmed) {
			out.WriteString("<hr>\n")
			i++
			continue
		}

		// Heading (# .. ######)
		if level, title, ok := parseHeading(trimmed); ok {
			out.WriteString("<h")
			out.WriteByte('0' + byte(level))
			if cfg.headingIDs {
				id := uniqueSlug(title, usedIDs)
				out.WriteString(` id="`)
				out.WriteString(html.EscapeString(id))
				out.WriteString(`"`)
			}
			out.WriteByte('>')
			out.WriteString(renderInline(title, cfg))
			out.WriteString("</h")
			out.WriteByte('0' + byte(level))
			out.WriteString(">\n")
			i++
			continue
		}

		// Tabela GFM
		if i+1 < len(lines) && isTableRow(trimmed) && isTableSeparator(strings.TrimSpace(lines[i+1])) {
			headers := splitTableRow(trimmed)
			aligns := parseTableAligns(strings.TrimSpace(lines[i+1]), len(headers))
			i += 2
			out.WriteString("<table>\n<thead>\n<tr>")
			for col, h := range headers {
				out.WriteString("<th")
				writeAlignAttr(&out, aligns, col)
				out.WriteByte('>')
				out.WriteString(renderInline(h, cfg))
				out.WriteString("</th>")
			}
			out.WriteString("</tr>\n</thead>\n<tbody>\n")
			for i < len(lines) {
				rowTrim := strings.TrimSpace(lines[i])
				if rowTrim == "" || !isTableRow(rowTrim) {
					break
				}
				cells := splitTableRow(rowTrim)
				out.WriteString("<tr>")
				for col := 0; col < len(headers); col++ {
					cell := ""
					if col < len(cells) {
						cell = cells[col]
					}
					out.WriteString("<td")
					writeAlignAttr(&out, aligns, col)
					out.WriteByte('>')
					out.WriteString(renderInline(cell, cfg))
					out.WriteString("</td>")
				}
				out.WriteString("</tr>\n")
				i++
			}
			out.WriteString("</tbody>\n</table>\n")
			continue
		}

		// Blockquote
		if strings.HasPrefix(trimmed, ">") {
			var quoteLines []string
			for i < len(lines) {
				qt := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(qt, ">") {
					break
				}
				content := strings.TrimPrefix(qt, ">")
				content = strings.TrimPrefix(content, " ")
				quoteLines = append(quoteLines, content)
				i++
			}
			inner := RenderHTML(strings.Join(quoteLines, "\n"), func(c *config) { *c = cfg })
			out.WriteString("<blockquote>\n")
			out.WriteString(inner)
			out.WriteString("</blockquote>\n")
			continue
		}

		// Lista não-ordenada ou task list
		if _, _, ok := parseUnorderedListItem(trimmed); ok {
			out.WriteString("<ul>\n")
			for i < len(lines) {
				lt := strings.TrimSpace(lines[i])
				if lt == "" {
					break
				}
				content, isTask, checked := parseTaskOrUnorderedItem(lt)
				if !isTask && content == "" {
					if _, ok2 := isSimpleUnordered(lt); !ok2 {
						break
					}
				}
				if isTask {
					out.WriteString(`<li class="task-list-item"><input type="checkbox" disabled`)
					if checked {
						out.WriteString(" checked")
					}
					out.WriteString("> ")
					out.WriteString(renderInline(content, cfg))
					out.WriteString("</li>\n")
				} else {
					rawContent, ok2 := isSimpleUnordered(lt)
					if !ok2 {
						break
					}
					out.WriteString("<li>")
					out.WriteString(renderInline(rawContent, cfg))
					out.WriteString("</li>\n")
				}
				i++
			}
			out.WriteString("</ul>\n")
			continue
		}

		// Lista ordenada
		if _, ok := parseOrderedListItem(trimmed); ok {
			out.WriteString("<ol>\n")
			for i < len(lines) {
				lt := strings.TrimSpace(lines[i])
				content, ok2 := parseOrderedListItem(lt)
				if !ok2 {
					break
				}
				out.WriteString("<li>")
				out.WriteString(renderInline(content, cfg))
				out.WriteString("</li>\n")
				i++
			}
			out.WriteString("</ol>\n")
			continue
		}

		// Parágrafo
		var paraLines []string
		for i < len(lines) {
			pt := strings.TrimSpace(lines[i])
			if pt == "" || isBlockStart(lines, i) {
				break
			}
			paraLines = append(paraLines, pt)
			i++
		}
		if len(paraLines) > 0 {
			out.WriteString("<p>")
			out.WriteString(renderInline(strings.Join(paraLines, " "), cfg))
			out.WriteString("</p>\n")
		}
	}

	return out.String()
}

func isBlockStart(lines []string, i int) bool {
	trimmed := strings.TrimSpace(lines[i])
	if _, _, ok := parseFenceOpen(trimmed); ok {
		return true
	}
	if isHorizontalRule(trimmed) {
		return true
	}
	if _, _, ok := parseHeading(trimmed); ok {
		return true
	}
	if strings.HasPrefix(trimmed, ">") {
		return true
	}
	if _, _, ok := parseUnorderedListItem(trimmed); ok {
		return true
	}
	if _, ok := parseOrderedListItem(trimmed); ok {
		return true
	}
	if i+1 < len(lines) && isTableRow(trimmed) && isTableSeparator(strings.TrimSpace(lines[i+1])) {
		return true
	}
	return false
}

func parseFenceOpen(trimmed string) (fence, lang string, ok bool) {
	if strings.HasPrefix(trimmed, "```") {
		return "```", strings.TrimSpace(trimmed[3:]), true
	}
	if strings.HasPrefix(trimmed, "~~~") {
		return "~~~", strings.TrimSpace(trimmed[3:]), true
	}
	return "", "", false
}

func parseHeading(trimmed string) (level int, title string, ok bool) {
	if !strings.HasPrefix(trimmed, "#") {
		return 0, "", false
	}
	n := 0
	for n < len(trimmed) && n < 6 && trimmed[n] == '#' {
		n++
	}
	if n == 0 || n >= len(trimmed) || (trimmed[n] != ' ' && trimmed[n] != '\t') {
		return 0, "", false
	}
	title = strings.TrimSpace(trimmed[n:])
	title = strings.TrimRight(title, " \t#")
	title = strings.TrimSpace(title)
	return n, title, true
}

func isHorizontalRule(trimmed string) bool {
	if len(trimmed) < 3 {
		return false
	}
	ch := trimmed[0]
	if ch != '-' && ch != '*' && ch != '_' {
		return false
	}
	count := 0
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] == ch {
			count++
		} else if trimmed[i] != ' ' && trimmed[i] != '\t' {
			return false
		}
	}
	return count >= 3
}

func isSimpleUnordered(trimmed string) (string, bool) {
	if len(trimmed) >= 2 && (trimmed[0] == '-' || trimmed[0] == '*' || trimmed[0] == '+') && trimmed[1] == ' ' {
		return strings.TrimSpace(trimmed[2:]), true
	}
	return "", false
}

func parseUnorderedListItem(trimmed string) (content string, isTask bool, ok bool) {
	c, isOk := isSimpleUnordered(trimmed)
	if !isOk {
		return "", false, false
	}
	if strings.HasPrefix(c, "[ ] ") || strings.HasPrefix(c, "[x] ") || strings.HasPrefix(c, "[X] ") {
		return strings.TrimSpace(c[4:]), true, true
	}
	return c, false, true
}

func parseTaskOrUnorderedItem(trimmed string) (content string, isTask bool, checked bool) {
	c, isOk := isSimpleUnordered(trimmed)
	if !isOk {
		return "", false, false
	}
	if strings.HasPrefix(c, "[ ] ") {
		return strings.TrimSpace(c[4:]), true, false
	}
	if strings.HasPrefix(c, "[x] ") || strings.HasPrefix(c, "[X] ") {
		return strings.TrimSpace(c[4:]), true, true
	}
	return "", false, false
}

func parseOrderedListItem(trimmed string) (string, bool) {
	i := 0
	for i < len(trimmed) && trimmed[i] >= '0' && trimmed[i] <= '9' {
		i++
	}
	if i == 0 || i+1 >= len(trimmed) {
		return "", false
	}
	if (trimmed[i] == '.' || trimmed[i] == ')') && trimmed[i+1] == ' ' {
		return strings.TrimSpace(trimmed[i+2:]), true
	}
	return "", false
}

func isTableRow(trimmed string) bool {
	return strings.Contains(trimmed, "|")
}

func isTableSeparator(trimmed string) bool {
	if !strings.Contains(trimmed, "|") || !strings.Contains(trimmed, "-") {
		return false
	}
	parts := splitTableRow(trimmed)
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts {
		s := strings.TrimSpace(p)
		s = strings.TrimPrefix(s, ":")
		s = strings.TrimSuffix(s, ":")
		if len(s) == 0 {
			return false
		}
		for i := 0; i < len(s); i++ {
			if s[i] != '-' {
				return false
			}
		}
	}
	return true
}

func splitTableRow(row string) []string {
	r := strings.TrimSpace(row)
	r = strings.TrimPrefix(r, "|")
	r = strings.TrimSuffix(r, "|")
	parts := strings.Split(r, "|")
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = strings.TrimSpace(p)
	}
	return out
}

func parseTableAligns(sepRow string, cols int) []string {
	parts := splitTableRow(sepRow)
	aligns := make([]string, cols)
	for i := 0; i < cols && i < len(parts); i++ {
		p := strings.TrimSpace(parts[i])
		left := strings.HasPrefix(p, ":")
		right := strings.HasSuffix(p, ":")
		switch {
		case left && right:
			aligns[i] = "center"
		case right:
			aligns[i] = "right"
		case left:
			aligns[i] = "left"
		}
	}
	return aligns
}

func writeAlignAttr(out *strings.Builder, aligns []string, col int) {
	if col < len(aligns) && aligns[col] != "" {
		out.WriteString(` style="text-align:`)
		out.WriteString(aligns[col])
		out.WriteString(`"`)
	}
}

func renderInline(s string, cfg config) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		// Código inline `...`
		if s[i] == '`' {
			end := strings.IndexByte(s[i+1:], '`')
			if end >= 0 {
				out.WriteString("<code>")
				out.WriteString(html.EscapeString(s[i+1 : i+1+end]))
				out.WriteString("</code>")
				i += end + 2
				continue
			}
		}

		// Imagem ![alt](url)
		if s[i] == '!' && i+1 < len(s) && s[i+1] == '[' {
			if alt, url, next, ok := parseBracketLink(s, i+1); ok {
				if isSafeURL(url) {
					out.WriteString(`<img src="`)
					out.WriteString(html.EscapeString(url))
					out.WriteString(`" alt="`)
					out.WriteString(html.EscapeString(alt))
					out.WriteString(`">`)
				} else {
					out.WriteString(html.EscapeString(alt))
				}
				i = next
				continue
			}
		}

		// Link [text](url)
		if s[i] == '[' {
			if text, url, next, ok := parseBracketLink(s, i); ok {
				if isSafeURL(url) {
					out.WriteString(`<a href="`)
					out.WriteString(html.EscapeString(url))
					out.WriteString(`"`)
					if cfg.openExternalLinksInNewTab && isExternalURL(url) {
						out.WriteString(` target="_blank" rel="noopener noreferrer"`)
					}
					out.WriteByte('>')
					out.WriteString(renderInline(text, cfg))
					out.WriteString("</a>")
				} else {
					out.WriteString(renderInline(text, cfg))
				}
				i = next
				continue
			}
		}

		// Negrito **...**
		if strings.HasPrefix(s[i:], "**") {
			if end := strings.Index(s[i+2:], "**"); end > 0 {
				out.WriteString("<strong>")
				out.WriteString(renderInline(s[i+2:i+2+end], cfg))
				out.WriteString("</strong>")
				i += end + 4
				continue
			}
		}

		// Tachado ~~...~~
		if strings.HasPrefix(s[i:], "~~") {
			if end := strings.Index(s[i+2:], "~~"); end > 0 {
				out.WriteString("<del>")
				out.WriteString(renderInline(s[i+2:i+2+end], cfg))
				out.WriteString("</del>")
				i += end + 4
				continue
			}
		}

		// Itálico *...*
		if s[i] == '*' {
			if end := strings.IndexByte(s[i+1:], '*'); end > 0 {
				out.WriteString("<em>")
				out.WriteString(renderInline(s[i+1:i+1+end], cfg))
				out.WriteString("</em>")
				i += end + 2
				continue
			}
		}

		// HTML cru quando explicitamente permitido
		if cfg.allowRawHTML && s[i] == '<' {
			if end := strings.IndexByte(s[i:], '>'); end > 0 {
				out.WriteString(s[i : i+end+1])
				i += end + 1
				continue
			}
		}

		// Caractere normal (escapado contra XSS)
		switch s[i] {
		case '&':
			out.WriteString("&amp;")
		case '<':
			out.WriteString("&lt;")
		case '>':
			out.WriteString("&gt;")
		case '"':
			out.WriteString("&quot;")
		case '\'':
			out.WriteString("&#39;")
		default:
			out.WriteByte(s[i])
		}
		i++
	}
	return out.String()
}

func parseBracketLink(s string, start int) (text, url string, next int, ok bool) {
	closeBracket := strings.IndexByte(s[start+1:], ']')
	if closeBracket < 0 {
		return "", "", 0, false
	}
	textEnd := start + 1 + closeBracket
	if textEnd+1 >= len(s) || s[textEnd+1] != '(' {
		return "", "", 0, false
	}
	closeParen := strings.IndexByte(s[textEnd+2:], ')')
	if closeParen < 0 {
		return "", "", 0, false
	}
	urlEnd := textEnd + 2 + closeParen
	text = s[start+1 : textEnd]
	url = strings.TrimSpace(s[textEnd+2 : urlEnd])
	return text, url, urlEnd + 1, true
}

func isSafeURL(raw string) bool {
	u := strings.TrimSpace(raw)
	if u == "" {
		return false
	}
	// Remove caracteres de controle/espaços que navegadores ignoram em esquemas
	var cleaned strings.Builder
	for _, r := range u {
		if r <= 0x20 {
			continue
		}
		cleaned.WriteRune(unicode.ToLower(r))
	}
	lc := cleaned.String()

	if strings.HasPrefix(lc, "http://") || strings.HasPrefix(lc, "https://") ||
		strings.HasPrefix(lc, "mailto:") || strings.HasPrefix(lc, "#") {
		return true
	}

	// Rejeita qualquer esquema explícito não permitido (ex.: javascript:, data:, vbscript:)
	colon := strings.IndexByte(lc, ':')
	if colon >= 0 {
		slash := strings.IndexByte(lc, '/')
		if slash == -1 || colon < slash {
			return false
		}
	}

	// Caminho relativo seguro
	return true
}

func isExternalURL(raw string) bool {
	lc := strings.ToLower(strings.TrimSpace(raw))
	return strings.HasPrefix(lc, "http://") || strings.HasPrefix(lc, "https://")
}

func uniqueSlug(title string, used map[string]int) string {
	base := slugify(title)
	if base == "" {
		base = "section"
	}
	count := used[base]
	used[base] = count + 1
	if count == 0 {
		return base
	}
	return base + "-" + string(rune('0'+count))
}

func slugify(s string) string {
	var out strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(s) {
		r = normalizePTBRRune(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out.WriteRune(r)
			prevDash = false
		} else if !prevDash && out.Len() > 0 {
			out.WriteByte('-')
			prevDash = true
		}
	}
	res := out.String()
	return strings.TrimSuffix(res, "-")
}

func normalizePTBRRune(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	case 'ñ':
		return 'n'
	default:
		return r
	}
}
