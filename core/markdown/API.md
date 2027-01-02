# Referência Completa de API — `github.com/promovaweb/go-sdk/core/markdown`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 13 função(ões), 0 método(s), 0 constante(s), 0 variável(is)

## Pacote `markdown`

```go
import "github.com/promovaweb/go-sdk/core/markdown"
```

### Funções

```go
func DecodeFrontmatter[T any](src string) (meta T, body string, err error)
```

- **Parâmetros:** `src string`
- **Retornos:** `meta T`, `body string`, `err error`

DecodeFrontmatter faz o parsing do frontmatter e decodifica os metadados em
uma struct tipada via JSON round-trip.

```go
func ParseFrontmatter(src string) (meta map[string]any, body string, hasFrontmatter bool, err error)
```

- **Parâmetros:** `src string`
- **Retornos:** `meta map[string]any`, `body string`, `hasFrontmatter bool`, `err error`

ParseFrontmatter separa metadados YAML simples delimitados por "---" do corpo
Markdown. Suporta key: value, strings com aspas, booleans, ints/floats,
listas inline [a, b] e listas multi-linha "- item".

```go
func PlainText(src string) string
```

- **Parâmetros:** `src string`
- **Retornos:** `string`

PlainText remove frontmatter e sintaxe Markdown, devolvendo texto puro pronto
para busca e indexação.

```go
func ReadingTime(src string, wordsPerMinute int) (minutes int, words int)
```

- **Parâmetros:** `src string`, `wordsPerMinute int`
- **Retornos:** `minutes int`, `words int`

ReadingTime estima o tempo de leitura em minutos e a contagem de palavras.
Quando wordsPerMinute <= 0, utiliza 200 palavras por minuto.

```go
func RenderHTML(src string, opts ...Option) string
```

- **Parâmetros:** `src string`, `opts ...Option`
- **Retornos:** `string`

RenderHTML converte Markdown em HTML seguro (fail-closed contra XSS por padrão).

### Tipos

#### `type Chunk` (struct)

```go
type Chunk struct {
	Index           int
	Breadcrumb      []string
	Heading         string
	Content         string
	CharCount       int
	EstimatedTokens int
}
```

Chunk representa um segmento semântico de um documento Markdown para uso em RAG.

**Campos:**

- `Index` (`int`)
- `Breadcrumb` (`[]string`)
- `Heading` (`string`)
- `Content` (`string`)
- `CharCount` (`int`)
- `EstimatedTokens` (`int`)

**Construtores:**

```go
func ChunkByHeadings(src string, opts ChunkOptions) []Chunk
```

- **Parâmetros:** `src string`, `opts ChunkOptions`
- **Retornos:** `[]Chunk`

ChunkByHeadings divide um documento Markdown por seções/headings, respeitando
MaxChars/MaxTokens e preservando o caminho hierárquico (Breadcrumb) em cada chunk.

#### `type ChunkOptions` (struct)

```go
type ChunkOptions struct {
	MaxChars  int
	MaxTokens int
}
```

ChunkOptions define os limites de tamanho para o fatiamento semântico.

**Campos:**

- `MaxChars` (`int`)
- `MaxTokens` (`int`)

#### `type CodeBlock` (struct)

```go
type CodeBlock struct {
	Language string
	Code     string
}
```

CodeBlock representa um bloco de código cercado (```lang ... ```).

**Campos:**

- `Language` (`string`)
- `Code` (`string`)

**Construtores:**

```go
func ExtractCodeBlocks(src string) []CodeBlock
```

- **Parâmetros:** `src string`
- **Retornos:** `[]CodeBlock`

ExtractCodeBlocks extrai todos os blocos de código cercados do documento.

#### `type Document` (struct)

```go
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
```

Document representa o resultado completo do parsing de um documento Markdown.

**Campos:**

- `Frontmatter` (`map[string]any`)
- `Body` (`string`)
- `HTML` (`string`)
- `TOC` (`[]TOCEntry`)
- `Links` (`[]Link`)
- `CodeBlocks` (`[]CodeBlock`)
- `ReadingMinutes` (`int`)
- `WordCount` (`int`)

**Construtores:**

```go
func Parse(src string, opts ...Option) (Document, error)
```

- **Parâmetros:** `src string`, `opts ...Option`
- **Retornos:** `Document`, `error`

Parse analisa o documento completo: frontmatter, HTML seguro, TOC, links,
blocos de código e tempo estimado de leitura.

#### `type Link` (struct)

```go
type Link struct {
	Text    string
	URL     string
	IsImage bool
}
```

Link representa um link ou imagem encontrado no documento Markdown.

**Campos:**

- `Text` (`string`)
- `URL` (`string`)
- `IsImage` (`bool`)

**Construtores:**

```go
func ExtractLinks(src string) []Link
```

- **Parâmetros:** `src string`
- **Retornos:** `[]Link`

ExtractLinks extrai todos os links [texto](url) e imagens ![alt](url) fora de
blocos de código.

#### `type Option` (named)

```go
type Option func(*config)
```

Option configura o comportamento de renderização e parsing do Markdown.

**Construtores:**

```go
func WithAllowRawHTML(allow bool) Option
```

- **Parâmetros:** `allow bool`
- **Retornos:** `Option`

WithAllowRawHTML permite HTML cru na saída renderizada quando true.
Por padrão (false), todo HTML cru é escapado (fail-closed contra XSS).

```go
func WithHeadingIDs(enable bool) Option
```

- **Parâmetros:** `enable bool`
- **Retornos:** `Option`

WithHeadingIDs habilita ou desabilita a geração automática de atributos id
nos headings (# .. ######). O padrão é true.

```go
func WithOpenExternalLinksInNewTab(open bool) Option
```

- **Parâmetros:** `open bool`
- **Retornos:** `Option`

WithOpenExternalLinksInNewTab adiciona target="_blank" rel="noopener noreferrer"
em links externos (http:// e https://).

#### `type TOCEntry` (struct)

```go
type TOCEntry struct {
	Level int
	ID    string
	Title string
}
```

TOCEntry representa uma entrada do sumário (Table of Contents).

**Campos:**

- `Level` (`int`)
- `ID` (`string`)
- `Title` (`string`)

**Construtores:**

```go
func ExtractTOC(src string) []TOCEntry
```

- **Parâmetros:** `src string`
- **Retornos:** `[]TOCEntry`

ExtractTOC extrai os headings (# .. ######) em ordem, com seus IDs determinísticos.

