package markdown

import (
	"strings"
	"sync"
	"testing"
)

func TestParseFrontmatterAndDecode(t *testing.T) {
	src := `---
title: "Guia de Go"
published: true
views: 42
rating: 4.9
tags: [go, sdk, "markdown"]
authors:
  - Luiz
  - Promovaweb
---

# Introdução

Corpo do documento.`

	meta, body, has, err := ParseFrontmatter(src)
	if err != nil {
		t.Fatalf("ParseFrontmatter erro inesperado: %v", err)
	}
	if !has {
		t.Fatal("esperava hasFrontmatter=true")
	}
	if meta["title"] != "Guia de Go" {
		t.Errorf("title = %v, quer Guia de Go", meta["title"])
	}
	if meta["published"] != true {
		t.Errorf("published = %v, quer true", meta["published"])
	}
	if meta["views"] != int64(42) {
		t.Errorf("views = %v (%T), quer int64(42)", meta["views"], meta["views"])
	}
	if !strings.HasPrefix(body, "# Introdução") {
		t.Errorf("body inesperado: %q", body)
	}

	type PostMeta struct {
		Title     string   `json:"title"`
		Published bool     `json:"published"`
		Views     int      `json:"views"`
		Rating    float64  `json:"rating"`
		Tags      []string `json:"tags"`
		Authors   []string `json:"authors"`
	}

	decoded, body2, err := DecodeFrontmatter[PostMeta](src)
	if err != nil {
		t.Fatalf("DecodeFrontmatter erro inesperado: %v", err)
	}
	if decoded.Title != "Guia de Go" || !decoded.Published || decoded.Views != 42 {
		t.Errorf("decoded inesperado: %+v", decoded)
	}
	if len(decoded.Tags) != 3 || decoded.Tags[2] != "markdown" {
		t.Errorf("tags inesperadas: %+v", decoded.Tags)
	}
	if len(decoded.Authors) != 2 || decoded.Authors[0] != "Luiz" {
		t.Errorf("authors inesperados: %+v", decoded.Authors)
	}
	if body2 != body {
		t.Errorf("body2 != body")
	}

	// Sem frontmatter
	metaNone, bodyNone, hasNone, err := ParseFrontmatter("# Só título")
	if err != nil || hasNone || metaNone != nil || bodyNone != "# Só título" {
		t.Errorf("sem frontmatter inesperado: meta=%v body=%q has=%v err=%v", metaNone, bodyNone, hasNone, err)
	}
}

func TestRenderHTMLAllElements(t *testing.T) {
	src := `# Introdução à Arquitetura

Texto com **negrito**, *itálico*, ~~tachado~~ e ` + "`código inline`" + `.

> Uma citação importante.

---

- Item A
- Item B

- [x] Tarefa feita
- [ ] Tarefa pendente

1. Primeiro
2. Segundo

| Recurso | Status |
| :--- | ---: |
| Frontmatter | OK |
| Tabelas GFM | OK |

` + "```go\nfmt.Println(\"ok\")\n```" + `

Veja [site](https://promovaweb.com) e ![logo](/img/logo.png).`

	html := RenderHTML(src, WithOpenExternalLinksInNewTab(true))

	checks := []string{
		`<h1 id="introducao-a-arquitetura">Introdução à Arquitetura</h1>`,
		`<strong>negrito</strong>`,
		`<em>itálico</em>`,
		`<del>tachado</del>`,
		`<code>código inline</code>`,
		`<blockquote>`,
		`<hr>`,
		`<li>Item A</li>`,
		`<li class="task-list-item"><input type="checkbox" disabled checked> Tarefa feita</li>`,
		`<li class="task-list-item"><input type="checkbox" disabled> Tarefa pendente</li>`,
		`<ol>`,
		`<li>Primeiro</li>`,
		`<table>`,
		`<th style="text-align:left">Recurso</th>`,
		`<th style="text-align:right">Status</th>`,
		`<td style="text-align:left">Frontmatter</td>`,
		`<pre><code class="language-go">fmt.Println(&#34;ok&#34;)`,
		`<a href="https://promovaweb.com" target="_blank" rel="noopener noreferrer">site</a>`,
		`<img src="/img/logo.png" alt="logo">`,
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("RenderHTML não contém %q\nSaída:\n%s", want, html)
		}
	}

	// Sem heading IDs
	noID := RenderHTML("# Título", WithHeadingIDs(false))
	if !strings.Contains(noID, "<h1>Título</h1>") {
		t.Errorf("esperava heading sem id, obteve: %s", noID)
	}
}

func TestRenderHTMLXSSProtection(t *testing.T) {
	src := `<script>alert(1)</script>
<img src=x onerror="alert(2)">
[clique](javascript:alert(3))
[vb](vbscript:msgbox(4))
[data](data:text/html,<script>alert(5)</script>)
![evil](javascript:alert(6))
[seguro](https://example.com)
[email](mailto:contato@example.com)
[ancora](#secao)`

	out := RenderHTML(src)
	forbidden := []string{
		`<script>`,
		`<img src=x`,
		`href="javascript:`,
		`href="vbscript:`,
		`href="data:`,
		`src="javascript:`,
	}
	for _, f := range forbidden {
		if strings.Contains(strings.ToLower(out), strings.ToLower(f)) {
			t.Errorf("XSS não bloqueado: encontrou %q em:\n%s", f, out)
		}
	}
	if !strings.Contains(out, `&lt;script&gt;alert(1)&lt;/script&gt;`) {
		t.Errorf("HTML cru deveria estar escapado:\n%s", out)
	}
	if !strings.Contains(out, `href="https://example.com"`) ||
		!strings.Contains(out, `href="mailto:contato@example.com"`) ||
		!strings.Contains(out, `href="#secao"`) {
		t.Errorf("links seguros foram bloqueados indevidamente:\n%s", out)
	}

	// Opt-in explícito
	raw := RenderHTML(`<b>ok</b>`, WithAllowRawHTML(true))
	if !strings.Contains(raw, `<b>ok</b>`) {
		t.Errorf("WithAllowRawHTML(true) deveria manter <b>ok</b>, obteve: %s", raw)
	}
}

func TestExtractorsAndParse(t *testing.T) {
	src := `---
title: Doc
---
# Visão Geral
Texto com **negrito** e [link](https://promovaweb.com) e ![img](/a.png).

## Instalação
` + "```bash\ngo get github.com/promovaweb/go-sdk/core/markdown\n```" + `

## Uso
Mais palavras para testar tempo de leitura.`

	doc, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse erro inesperado: %v", err)
	}
	if len(doc.TOC) != 3 {
		t.Fatalf("TOC len = %d, quer 3", len(doc.TOC))
	}
	if doc.TOC[0].ID != "visao-geral" || doc.TOC[1].Level != 2 {
		t.Errorf("TOC inesperado: %+v", doc.TOC)
	}
	if len(doc.Links) != 2 || doc.Links[0].IsImage || !doc.Links[1].IsImage {
		t.Errorf("Links inesperados: %+v", doc.Links)
	}
	if len(doc.CodeBlocks) != 1 || doc.CodeBlocks[0].Language != "bash" {
		t.Errorf("CodeBlocks inesperados: %+v", doc.CodeBlocks)
	}
	plain := PlainText(src)
	if strings.Contains(plain, "**") || strings.Contains(plain, "---") || strings.Contains(plain, "https://promovaweb.com") {
		t.Errorf("PlainText ainda contém sintaxe Markdown: %q", plain)
	}
	mins, words := ReadingTime(src, 0)
	if mins < 1 || words == 0 {
		t.Errorf("ReadingTime inesperado: mins=%d words=%d", mins, words)
	}
}

func TestChunkByHeadings(t *testing.T) {
	src := `# Guia
Introdução curta.

## Instalação
Passo 1 com detalhes suficientes.

Passo 2 com mais detalhes.

### Windows
Instale via winget.`

	chunks := ChunkByHeadings(src, ChunkOptions{MaxChars: 60})
	if len(chunks) < 3 {
		t.Fatalf("esperava ao menos 3 chunks, obteve %d: %+v", len(chunks), chunks)
	}
	last := chunks[len(chunks)-1]
	if last.Heading != "Windows" {
		t.Errorf("último heading = %q, quer Windows", last.Heading)
	}
	if strings.Join(last.Breadcrumb, " > ") != "Guia > Instalação > Windows" {
		t.Errorf("breadcrumb inesperado: %v", last.Breadcrumb)
	}
	for i, ch := range chunks {
		if ch.Index != i {
			t.Errorf("chunk[%d].Index = %d", i, ch.Index)
		}
		if ch.CharCount == 0 || ch.EstimatedTokens == 0 {
			t.Errorf("chunk[%d] contadores zerados: %+v", i, ch)
		}
	}
}

func TestConcurrency(t *testing.T) {
	src := "---\ntitle: Race\n---\n# A\nTexto **bold** e [link](https://example.com)."
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = Parse(src)
			_ = ChunkByHeadings(src, ChunkOptions{MaxChars: 40})
			_ = PlainText(src)
		}()
	}
	wg.Wait()
}
