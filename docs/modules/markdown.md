# Módulo `core/markdown`

O módulo `core/markdown` (`github.com/promovaweb/go-sdk/core/markdown`) fornece um processador Markdown completo escrito em biblioteca padrão pura do Go (`go 1.27`), sem dependências externas e sem CGO.

## Quando Usar

- Renderizar conteúdo de blogs, documentação, comentários, e-mails e propostas em HTML seguro.
- Extrair frontmatter YAML simples com tipagem forte em Go (`DecodeFrontmatter[T]`).
- Gerar sumário (`TOC`), extrair links/imagens e blocos de código por linguagem.
- Produzir texto puro (`PlainText`) para indexação em `infra/search`.
- Fatiar documentos longos por headings (`ChunkByHeadings`) preservando `Breadcrumb` para RAG (`modules/knowledge`, `ai/filesearch/gemini`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/markdown
```

## Frontmatter e Parsing Completo

`ParseFrontmatter` reconhece o bloco YAML delimitado por `--- ... ---` no início do documento e retorna:

- `meta map[string]any`
- `body string`
- `hasFrontmatter bool`
- `err error`

Tipos suportados no frontmatter:

- Strings simples e entre aspas simples/duplas
- Booleanos (`true`, `false`) e `null`/`~`
- Inteiros e floats
- Listas inline (`tags: [go, sdk]`)
- Listas multi-linha (`- item`)

Para decodificar diretamente em uma struct:

```go
type Frontmatter struct {
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

meta, body, err := markdown.DecodeFrontmatter[Frontmatter](src)
```

Para obter todas as extrações de uma vez:

```go
doc, err := markdown.Parse(src, markdown.WithHeadingIDs(true))
// doc.Frontmatter, doc.Body, doc.HTML, doc.TOC, doc.Links, doc.CodeBlocks, doc.ReadingMinutes, doc.WordCount
```

## Renderização HTML Segura

`RenderHTML(src, opts...)` suporta:

- Headings `#` até `######` com `id` slug determinístico (normalizando acentos PT-BR como `á`, `ã`, `ç`, `é`, `ê`, `ó`, `õ`, `ú`).
- Parágrafos, negrito (`**`), itálico (`*`), tachado (`~~`) e código inline (`` ` ``).
- Listas não-ordenadas (`-`, `*`, `+`), ordenadas (`1.`) e task lists (`- [x]`, `- [ ]`).
- Blockquotes (`>`), réguas horizontais (`---`), tabelas GFM com alinhamento (`:---`, `:---:`, `---:`).
- Blocos de código cercados (`` ```lang `` ou `~~~lang`).
- Links (`[texto](url)`) e imagens (`![alt](url)`).

### Política *Fail-Closed* Anti-XSS

- Todo HTML cru é escapado por padrão (`WithAllowRawHTML(false)`).
- URLs com esquemas perigosos (`javascript:`, `vbscript:`, `data:`) são bloqueadas em links e imagens.
- Apenas `http://`, `https://`, `mailto:`, âncoras `#` e caminhos relativos seguros são aceitos.

### Opções

| Opção | Padrão | Efeito |
| --- | --- | --- |
| `WithAllowRawHTML(bool)` | `false` | Permite HTML cru quando `true` |
| `WithHeadingIDs(bool)` | `true` | Adiciona atributo `id` nos headings |
| `WithOpenExternalLinksInNewTab(bool)` | `false` | Adiciona `target="_blank" rel="noopener noreferrer"` em links externos |

## Extração Estruturada

```go
toc := markdown.ExtractTOC(src)
links := markdown.ExtractLinks(src)
blocks := markdown.ExtractCodeBlocks(src)
plain := markdown.PlainText(src)
minutes, words := markdown.ReadingTime(src, 0) // padrão 200 ppm
```

## Chunking Semântico para RAG

`ChunkByHeadings` divide o documento por seções/headings respeitando `ChunkOptions{MaxChars, MaxTokens}` e mantendo o caminho hierárquico completo em `Breadcrumb`:

```go
chunks := markdown.ChunkByHeadings(src, markdown.ChunkOptions{
	MaxChars:  1200,
	MaxTokens: 300,
})
```

Cada `Chunk` inclui `Index`, `Breadcrumb`, `Heading`, `Content`, `CharCount` e `EstimatedTokens`.

## Validação Local

```bash
cd core/markdown
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
