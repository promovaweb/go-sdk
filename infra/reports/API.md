# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/reports`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 11 tipo(s), 8 função(ões), 12 método(s), 1 constante(s), 4 variável(is)

## Pacote `reports`

```go
import "github.com/promovaweb/go-sdk/infra/reports"
```

Package reports fornece composição de templates HTML e contratos para
renderização de documentos PDF e capturas de tela (screenshots), usando
apenas a biblioteca padrão do Go.

### Constantes

- `DefaultBaseCSS` = ``@page { size: A4; margin: 16mm; }
@media print {
  * { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  body { margin: 0; }
  thead { display: table-header-group; }
  tr, img { break-inside: avoid; page-break-inside: avoid; }
  .page-break { break-before: page; page-break-before: always; }
}``: DefaultBaseCSS fornece regras CSS padrão amigáveis para impressão e paginação A4.

### Variáveis e Erros

- `ErrEmptyInput`: Erros sentinela do pacote reports.
- `ErrInvalidOption`: Erros sentinela do pacote reports.
- `ErrInvalidTemplate`: Erros sentinela do pacote reports.
- `ErrRenderFailed`: Erros sentinela do pacote reports.

### Funções

```go
func DefaultFuncMap() template.FuncMap
```

- **Retornos:** `template.FuncMap`

DefaultFuncMap retorna o mapa de funções padrão embutido no Composer.

### Tipos

#### `type Composer` (struct)

```go
type Composer struct {
	tmpl    *template.Template
	baseCSS string
}
```

Composer compõe documentos HTML a partir de templates html/template.

**Construtores:**

```go
func NewComposer(fsys fs.FS, opts ...ComposerOption) (*Composer, error)
```

- **Parâmetros:** `fsys fs.FS`, `opts ...ComposerOption`
- **Retornos:** `*Composer`, `error`

NewComposer cria um Composer carregando todos os arquivos de template de fsys.

```go
func NewComposerFromStrings(templates map[string]string, opts ...ComposerOption) (*Composer, error)
```

- **Parâmetros:** `templates map[string]string`, `opts ...ComposerOption`
- **Retornos:** `*Composer`, `error`

NewComposerFromStrings cria um Composer a partir de um mapa nome -> conteúdo.

**Métodos:**

```go
func (c *Composer) Compose(templateName string, data any) (string, error)
```

- **Parâmetros:** `templateName string`, `data any`
- **Retornos:** `string`, `error`

Compose renderiza o template informado com os dados fornecidos.

```go
func (c *Composer) ComposeInput(templateName string, data any) (HTMLInput, error)
```

- **Parâmetros:** `templateName string`, `data any`
- **Retornos:** `HTMLInput`, `error`

ComposeInput renderiza o template e retorna um HTMLInput com o CSS base injetado.

#### `type ComposerOption` (named)

```go
type ComposerOption func(*composerConfig)
```

ComposerOption configura o Composer.

**Construtores:**

```go
func WithBaseCSS(css string) ComposerOption
```

- **Parâmetros:** `css string`
- **Retornos:** `ComposerOption`

WithBaseCSS define o CSS base injetado automaticamente por ComposeInput.

```go
func WithFuncMap(funcs template.FuncMap) ComposerOption
```

- **Parâmetros:** `funcs template.FuncMap`
- **Retornos:** `ComposerOption`

WithFuncMap adiciona ou sobrescreve funções no template.FuncMap do Composer.

#### `type HTMLInput` (struct)

```go
type HTMLInput struct {
	HTML      string
	URL       string
	WaitUntil string
	CSS       string
	Title     string
}
```

HTMLInput representa a entrada para renderização de PDF ou screenshot.
Pelo menos HTML ou URL deve ser informado.

**Campos:**

- `HTML` (`string`)
- `URL` (`string`)
- `WaitUntil` (`string`)
- `CSS` (`string`)
- `Title` (`string`)

**Métodos:**

```go
func (in HTMLInput) Validate() error
```

- **Retornos:** `error`

Validate verifica se HTML ou URL foi informado.

#### `type MemoryRenderer` (struct)

```go
type MemoryRenderer struct {
	mu              sync.RWMutex
	PDFBytes        []byte
	ScreenshotBytes []byte
	Err             error
	PDFCalls        []PDFCall
	ScreenshotCalls []ScreenshotCall
}
```

MemoryRenderer é uma implementação thread-safe de Renderer para testes offline.

**Campos:**

- `PDFBytes` (`[]byte`)
- `ScreenshotBytes` (`[]byte`)
- `Err` (`error`)
- `PDFCalls` (`[]PDFCall`)
- `ScreenshotCalls` (`[]ScreenshotCall`)

**Métodos:**

```go
func (m *MemoryRenderer) GetPDFCalls() []PDFCall
```

- **Retornos:** `[]PDFCall`

GetPDFCalls retorna uma cópia segura das chamadas registradas de PDF.

```go
func (m *MemoryRenderer) GetScreenshotCalls() []ScreenshotCall
```

- **Retornos:** `[]ScreenshotCall`

GetScreenshotCalls retorna uma cópia segura das chamadas registradas de screenshot.

```go
func (m *MemoryRenderer) RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input HTMLInput`, `opts PDFOptions`
- **Retornos:** `[]byte`, `error`

RenderPDF valida a entrada e opções, registra a chamada e retorna bytes de PDF.

```go
func (m *MemoryRenderer) RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input HTMLInput`, `opts ScreenshotOptions`
- **Retornos:** `[]byte`, `error`

RenderScreenshot valida a entrada e opções, registra a chamada e retorna bytes de imagem.

```go
func (m *MemoryRenderer) Reset()
```

Reset limpa o histórico de chamadas registradas.

#### `type PDFCall` (struct)

```go
type PDFCall struct {
	Input HTMLInput
	Opts  PDFOptions
}
```

PDFCall registra uma chamada feita a RenderPDF no MemoryRenderer.

**Campos:**

- `Input` (`HTMLInput`)
- `Opts` (`PDFOptions`)

#### `type PDFOptions` (struct)

```go
type PDFOptions struct {
	Format              string
	Landscape           bool
	PrintBackground     bool
	Scale               float64
	MarginTop           string
	MarginBottom        string
	MarginLeft          string
	MarginRight         string
	HeaderHTML          string
	FooterHTML          string
	DisplayHeaderFooter bool
	PageRanges          string
	PreferCSSPageSize   bool
}
```

PDFOptions define as opções de geração de PDF.

**Campos:**

- `Format` (`string`)
- `Landscape` (`bool`)
- `PrintBackground` (`bool`)
- `Scale` (`float64`)
- `MarginTop` (`string`)
- `MarginBottom` (`string`)
- `MarginLeft` (`string`)
- `MarginRight` (`string`)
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

DefaultPDFOptions retorna opções padrão recomendadas para geração de PDF.

**Métodos:**

```go
func (o PDFOptions) Validate() error
```

- **Retornos:** `error`

Validate verifica se as opções de PDF são válidas.

#### `type RenderResult` (struct)

```go
type RenderResult struct {
	Data        []byte
	ContentType string
	Format      string
	ByteSize    int
	RenderedAt  time.Time
}
```

RenderResult representa o resultado de uma renderização concluída.

**Campos:**

- `Data` (`[]byte`)
- `ContentType` (`string`)
- `Format` (`string`)
- `ByteSize` (`int`)
- `RenderedAt` (`time.Time`)

#### `type Renderer` (interface)

```go
type Renderer interface {
	RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)
	RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error)
}
```

Renderer define o contrato para motores de renderização de PDF e screenshot.

**Métodos da interface:**

- `RenderPDF` (`func(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)`)
- `RenderScreenshot` (`func(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error)`)

#### `type ScreenshotCall` (struct)

```go
type ScreenshotCall struct {
	Input HTMLInput
	Opts  ScreenshotOptions
}
```

ScreenshotCall registra uma chamada feita a RenderScreenshot no MemoryRenderer.

**Campos:**

- `Input` (`HTMLInput`)
- `Opts` (`ScreenshotOptions`)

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

ScreenshotOptions define as opções de captura de tela.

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

DefaultScreenshotOptions retorna opções padrão para captura de tela.

**Métodos:**

```go
func (o ScreenshotOptions) Validate() error
```

- **Retornos:** `error`

Validate verifica se as opções de captura de tela são válidas.

#### `type Service` (struct)

```go
type Service struct {
	composer *Composer
	renderer Renderer
}
```

Service combina um Composer e um Renderer para gerar PDFs e screenshots.

**Construtores:**

```go
func NewService(composer *Composer, renderer Renderer) *Service
```

- **Parâmetros:** `composer *Composer`, `renderer Renderer`
- **Retornos:** `*Service`

NewService cria um Service combinando Composer e Renderer.

**Métodos:**

```go
func (s *Service) GeneratePDF(ctx context.Context, templateName string, data any, opts PDFOptions) (RenderResult, error)
```

- **Parâmetros:** `ctx context.Context`, `templateName string`, `data any`, `opts PDFOptions`
- **Retornos:** `RenderResult`, `error`

GeneratePDF compõe o template e renderiza o documento em PDF.

```go
func (s *Service) GenerateScreenshot(ctx context.Context, templateName string, data any, opts ScreenshotOptions) (RenderResult, error)
```

- **Parâmetros:** `ctx context.Context`, `templateName string`, `data any`, `opts ScreenshotOptions`
- **Retornos:** `RenderResult`, `error`

GenerateScreenshot compõe o template e gera uma captura de tela.

