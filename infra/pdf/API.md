# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/pdf`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 13 tipo(s), 19 função(ões), 24 método(s), 6 constante(s), 3 variável(is)

## Pacote `pdf`

```go
import "github.com/promovaweb/go-sdk/infra/pdf"
```

Package pdf provides a programmatic PDF document builder with customizable
HTML/CSS layouts, print-ready @page styling, XSS-safe text escaping, and a
pluggable Renderer interface.

It uses only the Go standard library (zero external dependencies) and ships
with a thread-safe MemoryRenderer for fast, offline testing.

### Constantes

- `FormatA4` = `"A4"`: Supported standard page formats for PDF rendering.
- `FormatLegal` = `"Legal"`: Supported standard page formats for PDF rendering.
- `FormatLetter` = `"Letter"`: Supported standard page formats for PDF rendering.
- `ScreenshotJPEG` = `"jpeg"`: Supported image formats for screenshot rendering.
- `ScreenshotPNG` = `"png"`: Supported image formats for screenshot rendering.
- `ScreenshotWEBP` = `"webp"`: Supported image formats for screenshot rendering.

### Variáveis e Erros

- `ErrEmptyDocument`: ErrEmptyDocument is returned when building or rendering a document with no content.
- `ErrInvalidOption`: ErrInvalidOption is returned when PDF, screenshot, or renderer options are invalid.
- `ErrRenderFailed`: ErrRenderFailed is returned when a Renderer fails to produce output.

### Tipos

#### `type Block` (interface)

```go
type Block interface {
	renderHTML(b *strings.Builder)
}
```

Block represents a renderable element inside a Document, Section, or Column.

**Construtores:**

```go
func CalloutBlock(kind, title, body string) Block
```

- **Parâmetros:** `kind string`, `title string`, `body string`
- **Retornos:** `Block`

CalloutBlock creates a Callout Block.

```go
func ColumnsBlock(cols ...[]Block) Block
```

- **Parâmetros:** `cols ...[]Block`
- **Retornos:** `Block`

ColumnsBlock creates a Columns Block.

```go
func CoverBlock(c Cover) Block
```

- **Parâmetros:** `c Cover`
- **Retornos:** `Block`

CoverBlock creates a Cover Block.

```go
func DividerBlock() Block
```

- **Retornos:** `Block`

DividerBlock creates a horizontal divider Block.

```go
func HeadingBlock(level int, text string) Block
```

- **Parâmetros:** `level int`, `text string`
- **Retornos:** `Block`

HeadingBlock creates a Heading Block.

```go
func ImageBlock(img Image) Block
```

- **Parâmetros:** `img Image`
- **Retornos:** `Block`

ImageBlock creates an Image Block.

```go
func PageBreakBlock() Block
```

- **Retornos:** `Block`

PageBreakBlock creates an explicit page break Block.

```go
func ParagraphBlock(text string) Block
```

- **Parâmetros:** `text string`
- **Retornos:** `Block`

ParagraphBlock creates a Paragraph Block.

```go
func RawHTMLBlock(rawHTML string) Block
```

- **Parâmetros:** `rawHTML string`
- **Retornos:** `Block`

RawHTMLBlock creates a raw HTML Block.

```go
func SectionBlock(title string, blocks ...Block) Block
```

- **Parâmetros:** `title string`, `blocks ...Block`
- **Retornos:** `Block`

SectionBlock creates a Section Block.

```go
func TableBlock(t Table) Block
```

- **Parâmetros:** `t Table`
- **Retornos:** `Block`

TableBlock creates a Table Block.

#### `type Cover` (struct)

```go
type Cover struct {
	Title           string
	Subtitle        string
	Author          string
	Date            string
	LogoURL         string
	BackgroundColor string
}
```

Cover defines a full-width cover page block.

**Campos:**

- `Title` (`string`)
- `Subtitle` (`string`)
- `Author` (`string`)
- `Date` (`string`)
- `LogoURL` (`string`)
- `BackgroundColor` (`string`)

#### `type DocOption` (named)

```go
type DocOption func(*Document)
```

DocOption configures a Document created by NewDocument.

**Construtores:**

```go
func WithFooter(rawHTML string) DocOption
```

- **Parâmetros:** `rawHTML string`
- **Retornos:** `DocOption`

WithFooter sets raw HTML rendered at the bottom of the document body.

```go
func WithHeader(rawHTML string) DocOption
```

- **Parâmetros:** `rawHTML string`
- **Retornos:** `DocOption`

WithHeader sets raw HTML rendered at the top of the document body.

```go
func WithLayout(htmlTemplate string) DocOption
```

- **Parâmetros:** `htmlTemplate string`
- **Retornos:** `DocOption`

WithLayout sets a custom HTML layout template for the document.
Supported placeholders: {{title}}, {{css}}, {{header}}, {{content}}, {{footer}}.

```go
func WithStylesheet(css string) DocOption
```

- **Parâmetros:** `css string`
- **Retornos:** `DocOption`

WithStylesheet appends custom CSS rules to the compiled document stylesheet.

#### `type Document` (struct)

```go
type Document struct {
	title      string
	layout     string
	stylesheet string
	header     string
	footer     string
	blocks     []Block
}
```

Document is a fluent programmatic builder for print-ready HTML/CSS PDF documents.

**Construtores:**

```go
func NewDocument(title string, opts ...DocOption) *Document
```

- **Parâmetros:** `title string`, `opts ...DocOption`
- **Retornos:** `*Document`

NewDocument creates a new Document with the given title and optional configuration.

**Métodos:**

```go
func (d *Document) AddBlock(blocks ...Block) *Document
```

- **Parâmetros:** `blocks ...Block`
- **Retornos:** `*Document`

AddBlock appends one or more Block elements directly to the document.

```go
func (d *Document) AddCallout(kind, title, body string) *Document
```

- **Parâmetros:** `kind string`, `title string`, `body string`
- **Retornos:** `*Document`

AddCallout appends a highlighted callout box (e.g. info, warning, success, danger).

```go
func (d *Document) AddColumns(cols ...[]Block) *Document
```

- **Parâmetros:** `cols ...[]Block`
- **Retornos:** `*Document`

AddColumns appends a multi-column flex layout where each column holds its own blocks.

```go
func (d *Document) AddCover(c Cover) *Document
```

- **Parâmetros:** `c Cover`
- **Retornos:** `*Document`

AddCover appends a cover page block to the document.

```go
func (d *Document) AddDivider() *Document
```

- **Retornos:** `*Document`

AddDivider appends a horizontal rule divider.

```go
func (d *Document) AddHeading(level int, text string) *Document
```

- **Parâmetros:** `level int`, `text string`
- **Retornos:** `*Document`

AddHeading appends a heading (levels 1 through 6, clamped automatically).

```go
func (d *Document) AddImage(img Image) *Document
```

- **Parâmetros:** `img Image`
- **Retornos:** `*Document`

AddImage appends an image figure.

```go
func (d *Document) AddPageBreak() *Document
```

- **Retornos:** `*Document`

AddPageBreak appends an explicit print page break.

```go
func (d *Document) AddParagraph(text string) *Document
```

- **Parâmetros:** `text string`
- **Retornos:** `*Document`

AddParagraph appends an escaped text paragraph.

```go
func (d *Document) AddRawHTML(rawHTML string) *Document
```

- **Parâmetros:** `rawHTML string`
- **Retornos:** `*Document`

AddRawHTML appends unescaped raw HTML directly to the document.

```go
func (d *Document) AddSection(title string, blocks ...Block) *Document
```

- **Parâmetros:** `title string`, `blocks ...Block`
- **Retornos:** `*Document`

AddSection appends a titled section containing nested blocks.

```go
func (d *Document) AddTable(t Table) *Document
```

- **Parâmetros:** `t Table`
- **Retornos:** `*Document`

AddTable appends a structured data table.

```go
func (d *Document) BuildHTML() (HTMLInput, error)
```

- **Retornos:** `HTMLInput`, `error`

BuildHTML compiles the document into deterministic, print-ready HTMLInput.

```go
func (d *Document) Render(ctx context.Context, renderer Renderer, opts PDFOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `renderer Renderer`, `opts PDFOptions`
- **Retornos:** `[]byte`, `error`

Render compiles the document to HTML and delegates PDF generation to renderer.

#### `type HTMLInput` (struct)

```go
type HTMLInput struct {
	HTML      string
	URL       string
	CSS       string
	WaitUntil string
	Title     string
}
```

HTMLInput describes the HTML or URL source to render.

**Campos:**

- `HTML` (`string`)
- `URL` (`string`)
- `CSS` (`string`)
- `WaitUntil` (`string`)
- `Title` (`string`)

**Métodos:**

```go
func (in HTMLInput) Validate() error
```

- **Retornos:** `error`

Validate checks that HTMLInput has at least HTML content or a target URL.

#### `type Image` (struct)

```go
type Image struct {
	Src     string
	Alt     string
	Caption string
	Width   string
}
```

Image defines an image figure with optional caption and CSS width.

**Campos:**

- `Src` (`string`)
- `Alt` (`string`)
- `Caption` (`string`)
- `Width` (`string`)

#### `type Margins` (struct)

```go
type Margins struct {
	Top    string
	Right  string
	Bottom string
	Left   string
}
```

Margins defines page margins using CSS length units (e.g. "15mm", "1in", "20px").

**Campos:**

- `Top` (`string`)
- `Right` (`string`)
- `Bottom` (`string`)
- `Left` (`string`)

#### `type MemoryCall` (struct)

```go
type MemoryCall struct {
	Kind              string // "pdf" or "screenshot"
	Input             HTMLInput
	PDFOptions        PDFOptions
	ScreenshotOptions ScreenshotOptions
}
```

MemoryCall records a single invocation made to MemoryRenderer.

**Campos:**

- `Kind` (`string`): "pdf" or "screenshot"
- `Input` (`HTMLInput`)
- `PDFOptions` (`PDFOptions`)
- `ScreenshotOptions` (`ScreenshotOptions`)

#### `type MemoryRenderer` (struct)

```go
type MemoryRenderer struct {
	mu                 sync.Mutex
	calls              []MemoryCall
	pdfResponse        []byte
	screenshotResponse []byte
	err                error
}
```

MemoryRenderer is a thread-safe in-memory Renderer for offline tests.
By default it returns minimal valid %PDF-1.4 bytes for RenderPDF and a valid
1x1 PNG image for RenderScreenshot.

**Construtores:**

```go
func NewMemoryRenderer() *MemoryRenderer
```

- **Retornos:** `*MemoryRenderer`

NewMemoryRenderer creates a MemoryRenderer with valid default PDF and PNG payloads.

**Métodos:**

```go
func (m *MemoryRenderer) Calls() []MemoryCall
```

- **Retornos:** `[]MemoryCall`

Calls returns a snapshot copy of all recorded render calls.

```go
func (m *MemoryRenderer) RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input HTMLInput`, `opts PDFOptions`
- **Retornos:** `[]byte`, `error`

RenderPDF validates inputs, records the call, and returns the configured PDF bytes.

```go
func (m *MemoryRenderer) RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input HTMLInput`, `opts ScreenshotOptions`
- **Retornos:** `[]byte`, `error`

RenderScreenshot validates inputs, records the call, and returns the configured image bytes.

```go
func (m *MemoryRenderer) Reset()
```

Reset clears all recorded calls.

```go
func (m *MemoryRenderer) SetError(err error)
```

- **Parâmetros:** `err error`

SetError configures an error to be returned by subsequent render calls.

```go
func (m *MemoryRenderer) SetPDFResponse(data []byte)
```

- **Parâmetros:** `data []byte`

SetPDFResponse overrides the bytes returned by RenderPDF.

```go
func (m *MemoryRenderer) SetScreenshotResponse(data []byte)
```

- **Parâmetros:** `data []byte`

SetScreenshotResponse overrides the bytes returned by RenderScreenshot.

#### `type PDFOptions` (struct)

```go
type PDFOptions struct {
	Format              string
	Landscape           bool
	PrintBackground     bool
	Scale               float64
	Margins             Margins
	HeaderHTML          string
	FooterHTML          string
	DisplayHeaderFooter bool
	PageRanges          string
	PreferCSSPageSize   bool
}
```

PDFOptions configures PDF page layout and rendering behavior.

**Campos:**

- `Format` (`string`)
- `Landscape` (`bool`)
- `PrintBackground` (`bool`)
- `Scale` (`float64`)
- `Margins` (`Margins`)
- `HeaderHTML` (`string`)
- `FooterHTML` (`string`)
- `DisplayHeaderFooter` (`bool`)
- `PageRanges` (`string`)
- `PreferCSSPageSize` (`bool`)

**Construtores:**

```go
func DefaultPDFOptions() PDFOptions
```

- **Retornos:** `PDFOptions`

DefaultPDFOptions returns sensible print defaults (A4 portrait, 15mm margins,
background graphics enabled, scale 1.0).

**Métodos:**

```go
func (o PDFOptions) Validate() error
```

- **Retornos:** `error`

Validate checks that PDFOptions values are within valid bounds.

#### `type Renderer` (interface)

```go
type Renderer interface {
	RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)
	RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error)
}
```

Renderer converts HTMLInput into PDF or image bytes.

**Métodos da interface:**

- `RenderPDF` (`func(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)`)
- `RenderScreenshot` (`func(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error)`)

#### `type ScreenshotOptions` (struct)

```go
type ScreenshotOptions struct {
	Width             int
	Height            int
	FullPage          bool
	Type              string
	Quality           int
	OmitBackground    bool
	DeviceScaleFactor float64
}
```

ScreenshotOptions configures viewport and encoding options for screenshots.

**Campos:**

- `Width` (`int`)
- `Height` (`int`)
- `FullPage` (`bool`)
- `Type` (`string`)
- `Quality` (`int`)
- `OmitBackground` (`bool`)
- `DeviceScaleFactor` (`float64`)

**Construtores:**

```go
func DefaultScreenshotOptions() ScreenshotOptions
```

- **Retornos:** `ScreenshotOptions`

DefaultScreenshotOptions returns sensible defaults (1280x720 PNG, scale 1.0).

**Métodos:**

```go
func (o ScreenshotOptions) Validate() error
```

- **Retornos:** `error`

Validate checks that ScreenshotOptions values are within valid bounds.

#### `type Table` (struct)

```go
type Table struct {
	Headers []string
	Rows    [][]string
	Align   []string
	Striped bool
	Footer  []string
}
```

Table defines a structured data table with optional alignment, striping, and footer.

**Campos:**

- `Headers` (`[]string`)
- `Rows` (`[][]string`)
- `Align` (`[]string`)
- `Striped` (`bool`)
- `Footer` (`[]string`)

