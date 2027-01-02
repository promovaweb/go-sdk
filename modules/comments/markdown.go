package comments

import (
	"html"
	"regexp"
	"strings"
)

var (
	orderedListRe = regexp.MustCompile(`^\d+\.\s+(.*)$`)
	imageRe       = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	linkRe        = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	boldRe        = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	strikeRe      = regexp.MustCompile(`~~([^~]+)~~`)
	italicRe      = regexp.MustCompile(`\*([^*]+)\*`)
	fencedBlockRe = regexp.MustCompile("(?s)```[^\\n]*\\n.*?```")
	inlineCodeRe  = regexp.MustCompile("`[^`]+`")
	mentionRe     = regexp.MustCompile(`(^|[^a-zA-Z0-9._-])@([a-zA-Z0-9][a-zA-Z0-9._-]{0,63})`)
)

// RenderMarkdownHTML renders a safe subset of Markdown into HTML using only the
// Go standard library. All raw HTML is escaped to prevent XSS, and link/image
// URLs are validated to block dangerous schemes such as javascript:, data:, and
// vbscript:.
func RenderMarkdownHTML(md string) string {
	md = strings.ReplaceAll(md, "\r\n", "\n")
	md = strings.ReplaceAll(md, "\r", "\n")
	if strings.TrimSpace(md) == "" {
		return ""
	}

	lines := strings.Split(md, "\n")
	var out strings.Builder

	i := 0
	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			i++
			continue
		}

		// Fenced code block.
		if strings.HasPrefix(trimmed, "```") {
			lang := sanitizeLang(strings.TrimSpace(strings.TrimPrefix(trimmed, "```")))
			i++
			var codeLines []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				codeLines = append(codeLines, lines[i])
				i++
			}
			if i < len(lines) {
				i++ // consume closing fence
			}
			code := html.EscapeString(strings.Join(codeLines, "\n"))
			if lang != "" {
				out.WriteString(`<pre><code class="language-` + lang + `">` + code + `</code></pre>`)
			} else {
				out.WriteString(`<pre><code>` + code + `</code></pre>`)
			}
			out.WriteByte('\n')
			continue
		}

		// Headings (# through ######).
		if level, text, ok := parseHeading(trimmed); ok {
			tag := "h" + string(rune('0'+level))
			out.WriteString("<" + tag + ">" + renderInline(text) + "</" + tag + ">\n")
			i++
			continue
		}

		// Blockquote.
		if strings.HasPrefix(trimmed, ">") {
			var qLines []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				q := strings.TrimSpace(lines[i])
				q = strings.TrimPrefix(q, ">")
				q = strings.TrimPrefix(q, " ")
				qLines = append(qLines, renderInline(q))
				i++
			}
			out.WriteString("<blockquote><p>" + strings.Join(qLines, "<br>") + "</p></blockquote>\n")
			continue
		}

		// Unordered list.
		if isUnorderedListItem(trimmed) {
			out.WriteString("<ul>\n")
			for i < len(lines) && isUnorderedListItem(strings.TrimSpace(lines[i])) {
				item := strings.TrimSpace(lines[i])[2:]
				out.WriteString("<li>" + renderInline(strings.TrimSpace(item)) + "</li>\n")
				i++
			}
			out.WriteString("</ul>\n")
			continue
		}

		// Ordered list.
		if m := orderedListRe.FindStringSubmatch(trimmed); m != nil {
			out.WriteString("<ol>\n")
			for i < len(lines) {
				sm := orderedListRe.FindStringSubmatch(strings.TrimSpace(lines[i]))
				if sm == nil {
					break
				}
				out.WriteString("<li>" + renderInline(strings.TrimSpace(sm[1])) + "</li>\n")
				i++
			}
			out.WriteString("</ol>\n")
			continue
		}

		// Paragraph: accumulate until blank line or another block starter.
		var pLines []string
		for i < len(lines) {
			t := strings.TrimSpace(lines[i])
			if t == "" || strings.HasPrefix(t, "```") || strings.HasPrefix(t, ">") || isUnorderedListItem(t) || orderedListRe.MatchString(t) {
				break
			}
			if _, _, ok := parseHeading(t); ok {
				break
			}
			pLines = append(pLines, renderInline(t))
			i++
		}
		out.WriteString("<p>" + strings.Join(pLines, "<br>") + "</p>\n")
	}

	return strings.TrimRight(out.String(), "\n")
}

func parseHeading(line string) (int, string, bool) {
	level := 0
	for level < len(line) && level < 6 && line[level] == '#' {
		level++
	}
	if level == 0 || level >= len(line) || line[level] != ' ' {
		return 0, "", false
	}
	return level, strings.TrimSpace(line[level+1:]), true
}

func isUnorderedListItem(line string) bool {
	return strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ")
}

func sanitizeLang(lang string) string {
	var b strings.Builder
	for i := 0; i < len(lang); i++ {
		c := lang[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// renderInline escapes raw HTML and applies safe inline Markdown formatting
// while keeping inline code spans untouched.
func renderInline(s string) string {
	var out strings.Builder
	for len(s) > 0 {
		start := strings.IndexByte(s, '`')
		if start < 0 {
			out.WriteString(renderInlineText(s))
			break
		}
		end := strings.IndexByte(s[start+1:], '`')
		if end < 0 {
			out.WriteString(renderInlineText(s))
			break
		}
		out.WriteString(renderInlineText(s[:start]))
		code := s[start+1 : start+1+end]
		out.WriteString("<code>" + html.EscapeString(code) + "</code>")
		s = s[start+1+end+1:]
	}
	return out.String()
}

func renderInlineText(s string) string {
	escaped := html.EscapeString(s)

	// Images first so they are not matched by linkRe.
	escaped = imageRe.ReplaceAllStringFunc(escaped, func(match string) string {
		parts := imageRe.FindStringSubmatch(match)
		alt, rawURL := parts[1], parts[2]
		if !isSafeURL(html.UnescapeString(rawURL)) {
			return alt
		}
		return `<img src="` + rawURL + `" alt="` + alt + `">`
	})

	// Links.
	escaped = linkRe.ReplaceAllStringFunc(escaped, func(match string) string {
		parts := linkRe.FindStringSubmatch(match)
		label, rawURL := parts[1], parts[2]
		if !isSafeURL(html.UnescapeString(rawURL)) {
			return label
		}
		return `<a href="` + rawURL + `" rel="noopener noreferrer">` + label + `</a>`
	})

	// Bold, strikethrough, italic.
	escaped = boldRe.ReplaceAllString(escaped, "<strong>$1</strong>")
	escaped = strikeRe.ReplaceAllString(escaped, "<del>$1</del>")
	escaped = italicRe.ReplaceAllString(escaped, "<em>$1</em>")
	return escaped
}

// isSafeURL allows only http, https, mailto, and relative URLs, blocking
// javascript:, data:, vbscript:, and control characters.
func isSafeURL(raw string) bool {
	u := strings.TrimSpace(raw)
	if u == "" {
		return false
	}
	for i := 0; i < len(u); i++ {
		if u[i] < 0x20 || u[i] == 0x7f {
			return false
		}
	}
	lower := strings.ToLower(u)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") {
		return true
	}
	if strings.HasPrefix(lower, "/") && !strings.HasPrefix(lower, "//") {
		return true
	}
	if strings.HasPrefix(lower, "#") {
		return true
	}
	// Reject any other explicit scheme (javascript:, data:, vbscript:, etc.).
	if strings.Contains(lower, ":") {
		return false
	}
	return true
}

// ExtractMentions parses unique @username mentions from Markdown text,
// ignoring fenced code blocks, inline code spans, and email addresses.
func ExtractMentions(md string) []string {
	cleaned := fencedBlockRe.ReplaceAllString(md, " ")
	cleaned = inlineCodeRe.ReplaceAllString(cleaned, " ")

	matches := mentionRe.FindAllStringSubmatch(cleaned, -1)
	if len(matches) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		user := strings.TrimRight(m[2], ".-")
		if user == "" {
			continue
		}
		key := strings.ToLower(user)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, user)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
