# Referência: `core/markdown`

Processador Markdown em stdlib pura do Go (`github.com/promovaweb/go-sdk/core/markdown`, pacote `markdown`, `go 1.27`). Zero dependências externas e zero CGO.

## Quando usar

- Parsing de frontmatter YAML simples (`ParseFrontmatter`, `DecodeFrontmatter[T]`).
- Renderização HTML segura anti-XSS (*fail-closed* por padrão) com `RenderHTML`.
- Extração de sumário (`ExtractTOC`), links/imagens (`ExtractLinks`), blocos de código (`ExtractCodeBlocks`), texto puro para busca (`PlainText`) e tempo de leitura (`ReadingTime`).
- Fatiamento semântico por headings com `Breadcrumb` para RAG (`ChunkByHeadings`).

## Principais assinaturas

```go
func Parse(src string, opts ...Option) (Document, error)
func ParseFrontmatter(src string) (meta map[string]any, body string, hasFrontmatter bool, err error)
func DecodeFrontmatter[T any](src string) (meta T, body string, err error)

func RenderHTML(src string, opts ...Option) string
func WithAllowRawHTML(allow bool) Option
func WithHeadingIDs(enable bool) Option
func WithOpenExternalLinksInNewTab(open bool) Option

func ExtractTOC(src string) []TOCEntry
func ExtractLinks(src string) []Link
func ExtractCodeBlocks(src string) []CodeBlock
func PlainText(src string) string
func ReadingTime(src string, wordsPerMinute int) (minutes int, words int)

func ChunkByHeadings(src string, opts ChunkOptions) []Chunk
```

## Tipos principais

- `Document`: `Frontmatter map[string]any`, `Body`, `HTML`, `TOC`, `Links`, `CodeBlocks`, `ReadingMinutes`, `WordCount`.
- `TOCEntry`: `Level int`, `ID string`, `Title string`.
- `Link`: `Text string`, `URL string`, `IsImage bool`.
- `CodeBlock`: `Language string`, `Code string`.
- `Chunk`: `Index int`, `Breadcrumb []string`, `Heading string`, `Content string`, `CharCount int`, `EstimatedTokens int`.
- `ChunkOptions`: `MaxChars int`, `MaxTokens int`.

## Segurança anti-XSS

- HTML cru é escapado por padrão (`WithAllowRawHTML(false)`).
- URLs `javascript:`, `vbscript:` e `data:` são bloqueadas em links e imagens.
- Apenas `http://`, `https://`, `mailto:`, `#` e caminhos relativos seguros passam.
- Use `WithAllowRawHTML(true)` somente para entradas internas confiáveis.

## Exemplo rápido

```go
type Meta struct {
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

meta, body, err := markdown.DecodeFrontmatter[Meta](src)
html := markdown.RenderHTML(body, markdown.WithOpenExternalLinksInNewTab(true))
chunks := markdown.ChunkByHeadings(body, markdown.ChunkOptions{MaxChars: 800})
```

## Verificação offline

```bash
cd core/markdown && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
