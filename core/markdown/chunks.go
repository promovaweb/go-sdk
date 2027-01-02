package markdown

import (
	"strings"
)

// Chunk representa um segmento semântico de um documento Markdown para uso em RAG.
type Chunk struct {
	Index           int
	Breadcrumb      []string
	Heading         string
	Content         string
	CharCount       int
	EstimatedTokens int
}

// ChunkOptions define os limites de tamanho para o fatiamento semântico.
type ChunkOptions struct {
	MaxChars  int
	MaxTokens int
}

// ChunkByHeadings divide um documento Markdown por seções/headings, respeitando
// MaxChars/MaxTokens e preservando o caminho hierárquico (Breadcrumb) em cada chunk.
func ChunkByHeadings(src string, opts ChunkOptions) []Chunk {
	maxChars := opts.MaxChars
	if maxChars <= 0 && opts.MaxTokens > 0 {
		maxChars = opts.MaxTokens * 4
	} else if maxChars > 0 && opts.MaxTokens > 0 {
		if tokenLimit := opts.MaxTokens * 4; tokenLimit < maxChars {
			maxChars = tokenLimit
		}
	}
	if maxChars <= 0 {
		maxChars = 1600
	}

	body := stripFrontmatterBestEffort(src)
	lines := strings.Split(normalizeNewlines(body), "\n")

	type section struct {
		breadcrumb []string
		heading    string
		content    string
	}

	var sections []section
	var stack []struct {
		level int
		title string
	}
	var curLines []string
	curHeading := ""
	inFence := ""

	flushSection := func() {
		text := strings.TrimSpace(strings.Join(curLines, "\n"))
		if text == "" && curHeading == "" {
			return
		}
		bc := make([]string, len(stack))
		for i, item := range stack {
			bc[i] = item.title
		}
		if text != "" {
			sections = append(sections, section{
				breadcrumb: bc,
				heading:    curHeading,
				content:    text,
			})
		}
		curLines = nil
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fence, _, ok := parseFenceOpen(trimmed); ok {
			if inFence == "" {
				inFence = fence
			} else if strings.HasPrefix(trimmed, inFence) {
				inFence = ""
			}
			curLines = append(curLines, line)
			continue
		}
		if inFence == "" {
			if level, title, ok := parseHeading(trimmed); ok {
				flushSection()
				for len(stack) > 0 && stack[len(stack)-1].level >= level {
					stack = stack[:len(stack)-1]
				}
				stack = append(stack, struct {
					level int
					title string
				}{level: level, title: title})
				curHeading = title
				continue
			}
		}
		curLines = append(curLines, line)
	}
	flushSection()

	var chunks []Chunk
	for _, sec := range sections {
		parts := splitTextByLimit(sec.content, maxChars)
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			charCount := len([]rune(part))
			chunks = append(chunks, Chunk{
				Index:           len(chunks),
				Breadcrumb:      append([]string(nil), sec.breadcrumb...),
				Heading:         sec.heading,
				Content:         part,
				CharCount:       charCount,
				EstimatedTokens: (charCount + 3) / 4,
			})
		}
	}

	return chunks
}

func splitTextByLimit(text string, maxChars int) []string {
	if len([]rune(text)) <= maxChars {
		return []string{text}
	}
	paragraphs := strings.Split(text, "\n\n")
	var out []string
	var cur strings.Builder

	flush := func() {
		if cur.Len() > 0 {
			out = append(out, strings.TrimSpace(cur.String()))
			cur.Reset()
		}
	}

	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		pLen := len([]rune(p))
		if pLen > maxChars {
			flush()
			runes := []rune(p)
			for start := 0; start < len(runes); start += maxChars {
				end := start + maxChars
				if end > len(runes) {
					end = len(runes)
				}
				out = append(out, strings.TrimSpace(string(runes[start:end])))
			}
			continue
		}
		curLen := len([]rune(cur.String()))
		sepLen := 0
		if cur.Len() > 0 {
			sepLen = 2
		}
		if curLen+sepLen+pLen > maxChars {
			flush()
		}
		if cur.Len() > 0 {
			cur.WriteString("\n\n")
		}
		cur.WriteString(p)
	}
	flush()
	return out
}
