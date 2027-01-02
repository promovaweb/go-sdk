# `core/markdown`: Processador Markdown em Stdlib Pura para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/markdown.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/markdown)

O pacote `markdown` (`github.com/promovaweb/go-sdk/core/markdown`) oferece parsing de frontmatter YAML simples, renderização HTML segura (*fail-closed* contra XSS), extração estruturada (`TOC`, links, blocos de código, `PlainText`, `ReadingTime`) e fatiamento semântico por headings para pipelines de RAG — tudo em biblioteca padrão pura do Go (`go 1.27`), sem dependências externas e sem CGO.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Características

```bash
go get github.com/promovaweb/go-sdk/core/markdown
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/markdown`
- **Pacote Go:** `markdown`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** nenhuma (100% stdlib pura, zero `replace`, zero CGO)

---

## Principais Recursos

1. **Frontmatter YAML simples (`frontmatter.go`):**
   - `ParseFrontmatter(src)` separa metadados (`map[string]any`) e corpo Markdown.
   - `DecodeFrontmatter[T](src)` preenche uma struct tipada via JSON round-trip.
   - Suporta `key: value`, strings com aspas, booleans, ints, floats, listas inline `[a, b]` e listas multi-linha `- item`.
   - `Parse(src, opts...)` retorna um `Document` completo com frontmatter, corpo, HTML, TOC, links, blocos de código, `ReadingMinutes` e `WordCount`.
2. **Renderização HTML Anti-XSS (`render.go`):**
   - `RenderHTML(src, opts...)` suporta headings `#`..`######` (com `id` slug normalizando acentos PT-BR), parágrafos, negrito `**`, itálico `*`, tachado `~~`, código inline `` ` ``, listas ordenadas, não-ordenadas, task lists `- [x]` / `- [ ]`, blockquotes `>`, réguas `---`, tabelas GFM com alinhamento, blocos de código cercados (` ```lang `), links e imagens.
   - Opções disponíveis: `WithAllowRawHTML(bool)`, `WithHeadingIDs(bool)` (padrão `true`) e `WithOpenExternalLinksInNewTab(bool)`.
3. **Extração Estruturada (`extract.go`):**
   - `ExtractTOC(src)` -> `[]TOCEntry{Level, ID, Title}`
   - `ExtractLinks(src)` -> `[]Link{Text, URL, IsImage}`
   - `ExtractCodeBlocks(src)` -> `[]CodeBlock{Language, Code}`
   - `PlainText(src)` -> texto limpo sem sintaxe Markdown nem frontmatter, pronto para indexação e busca (`infra/search`).
   - `ReadingTime(src, wordsPerMinute)` -> minutos estimados e total de palavras (padrão `200` ppm quando `<= 0`).
4. **Fatiamento Semântico para RAG (`chunks.go`):**
   - `ChunkByHeadings(src, opts)` divide documentos longos por seções/headings respeitando `MaxChars` e `MaxTokens`.
   - Preserva o caminho hierárquico (`Breadcrumb`) em cada `Chunk` para alimentar bases de conhecimento (`modules/knowledge`) e busca vetorial.

---

## Segurança Anti-XSS (*Fail-Closed*)

Por padrão, o renderizador trata todo texto de entrada como não confiável:

- **HTML cru escapado:** tags como `<script>`, `<img onerror=...>`, `<iframe>` e atributos inline são convertidos em entidades HTML (`&lt;`, `&gt;`, `&quot;`, `&#39;`, `&amp;`).
- **Esquemas de URL bloqueados:** links e imagens com `javascript:`, `vbscript:`, `data:` ou qualquer esquema não permitido têm a tag removida, preservando apenas o texto/alt escapado.
- **Esquemas permitidos:** `http://`, `https://`, `mailto:`, âncoras `#` e caminhos relativos seguros.
- **Opt-in explícito:** use `WithAllowRawHTML(true)` apenas para fontes internas 100% confiáveis e controladas.

---

## Exemplos de Uso

### 1. Parsing Completo com Frontmatter Tipado

```go
package main

import (
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/markdown"
)

type PostMeta struct {
	Title     string   `json:"title"`
	Published bool     `json:"published"`
	Tags      []string `json:"tags"`
}

func main() {
	src := `---
title: "Introdução ao Go SDK"
published: true
tags: [go, markdown, sdk]
---

# Introdução

Este artigo mostra como usar **core/markdown** com segurança.

## Instalação

` + "```bash\ngo get github.com/promovaweb/go-sdk/core/markdown\n```" + `
`

	meta, body, err := markdown.DecodeFrontmatter[PostMeta](src)
	if err != nil {
		log.Fatal(err)
	}

	doc, err := markdown.Parse(src, markdown.WithOpenExternalLinksInNewTab(true))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Título: %s (publicado=%v, tags=%v)\n", meta.Title, meta.Published, meta.Tags)
	fmt.Printf("Leitura: %d min (%d palavras)\n", doc.ReadingMinutes, doc.WordCount)
	fmt.Printf("TOC: %d seções | Corpo: %d bytes\n", len(doc.TOC), len(body))
}
```

### 2. Renderização HTML Segura para Comentários e E-mails

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/markdown"
)

func main() {
	untrusted := `Olá! Veja [este link](https://promovaweb.com) e não confie em <script>alert(1)</script> ou [xss](javascript:alert(2)).`

	safeHTML := markdown.RenderHTML(
		untrusted,
		markdown.WithHeadingIDs(true),
		markdown.WithOpenExternalLinksInNewTab(true),
	)

	fmt.Println(safeHTML)
}
```

### 3. Chunking Semântico para Pipelines de RAG

```go
package main

import (
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/core/markdown"
)

func main() {
	doc := `# Manual de Operações
Resumo executivo da plataforma.

## Autenticação
Tokens JWT têm validade de 1 hora e podem ser renovados via refresh token.

### Rotação de Chaves
As chaves são rotacionadas a cada 90 dias sem tempo de inatividade.
`

	chunks := markdown.ChunkByHeadings(doc, markdown.ChunkOptions{
		MaxChars:  400,
		MaxTokens: 120,
	})

	for _, ch := range chunks {
		fmt.Printf("[%d] %s (%d chars, ~%d tokens)\n%s\n\n",
			ch.Index,
			strings.Join(ch.Breadcrumb, " > "),
			ch.CharCount,
			ch.EstimatedTokens,
			ch.Content,
		)
	}
}
```

### 4. Extração de Texto Puro e Tempo de Leitura para Busca

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/markdown"
)

func main() {
	src := `---
title: Guia Rápido
---
# Guia Rápido
Consulte a [documentação](https://promovaweb.com) e execute ` + "`go test ./...`" + `.`

	plain := markdown.PlainText(src)
	mins, words := markdown.ReadingTime(src, 220)

	fmt.Printf("Indexável: %s\n", plain)
	fmt.Printf("Tempo estimado: %d min (%d palavras)\n", mins, words)
}
```

---

## API Pública

| Função / Tipo | Descrição |
| --- | --- |
| `Parse(src, opts...) (Document, error)` | Faz o parsing completo do documento |
| `ParseFrontmatter(src)` | Extrai frontmatter YAML simples em `map[string]any` |
| `DecodeFrontmatter[T](src)` | Decodifica frontmatter em struct tipada via JSON |
| `RenderHTML(src, opts...) string` | Renderiza Markdown em HTML seguro |
| `WithAllowRawHTML(bool)` | Permite HTML cru (padrão `false`) |
| `WithHeadingIDs(bool)` | Gera atributos `id` em headings (padrão `true`) |
| `WithOpenExternalLinksInNewTab(bool)` | Adiciona `target="_blank" rel="noopener noreferrer"` |
| `ExtractTOC(src) []TOCEntry` | Extrai sumário hierárquico com IDs determinísticos |
| `ExtractLinks(src) []Link` | Extrai links e imagens fora de blocos de código |
| `ExtractCodeBlocks(src) []CodeBlock` | Extrai blocos de código cercados por linguagem |
| `PlainText(src) string` | Remove sintaxe Markdown e frontmatter |
| `ReadingTime(src, wpm) (int, int)` | Calcula minutos de leitura e contagem de palavras |
| `ChunkByHeadings(src, opts) []Chunk` | Divide documento por headings com `Breadcrumb` |

---

## Testes Offline

A suíte é 100% offline e valida concorrência com `-race`:

```bash
cd core/markdown
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

---

## Licença

Distribuído sob a licença MIT.
