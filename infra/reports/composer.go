package reports

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"strings"
	"time"
)

// DefaultBaseCSS fornece regras CSS padrão amigáveis para impressão e paginação A4.
const DefaultBaseCSS = `@page { size: A4; margin: 16mm; }
@media print {
  * { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  body { margin: 0; }
  thead { display: table-header-group; }
  tr, img { break-inside: avoid; page-break-inside: avoid; }
  .page-break { break-before: page; page-break-before: always; }
}`

// DefaultFuncMap retorna o mapa de funções padrão embutido no Composer.
func DefaultFuncMap() template.FuncMap {
	return template.FuncMap{
		"formatBRL":        formatBRL,
		"formatMoney":      formatMoney,
		"formatDateBR":     formatDateBR,
		"formatDateTimeBR": formatDateTimeBR,
		"upper":            strings.ToUpper,
		"lower":            strings.ToLower,
		"join":             strings.Join,
		"safeCSS":          safeCSS,
		"safeHTML":         safeHTML,
	}
}

func formatBRL(cents int64) string {
	return formatCurrency(cents, "R$", ".", ",")
}

func formatMoney(cents int64, currency string) string {
	code := strings.ToUpper(strings.TrimSpace(currency))
	switch code {
	case "", "BRL":
		return formatBRL(cents)
	case "USD":
		return formatCurrency(cents, "$", ",", ".")
	case "EUR":
		return formatCurrency(cents, "€", ".", ",")
	default:
		return formatCurrency(cents, code, ".", ",")
	}
}

func formatCurrency(cents int64, symbol, thousandsSep, decimalSep string) string {
	neg := cents < 0
	var abs uint64
	if neg {
		abs = uint64(-(cents + 1)) + 1
	} else {
		abs = uint64(cents)
	}

	whole := abs / 100
	frac := abs % 100

	wholeStr := fmt.Sprintf("%d", whole)
	var b strings.Builder
	rem := len(wholeStr) % 3
	if rem > 0 {
		b.WriteString(wholeStr[:rem])
		if len(wholeStr) > rem {
			b.WriteString(thousandsSep)
		}
	}
	for i := rem; i < len(wholeStr); i += 3 {
		if i > rem {
			b.WriteString(thousandsSep)
		}
		b.WriteString(wholeStr[i : i+3])
	}

	prefix := ""
	if neg {
		prefix = "-"
	}
	return fmt.Sprintf("%s%s %s%s%02d", prefix, symbol, b.String(), decimalSep, frac)
}

func formatDateBR(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("02/01/2006")
}

func formatDateTimeBR(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("02/01/2006 15:04:05")
}

func safeCSS(s string) template.CSS {
	return template.CSS(s)
}

func safeHTML(s string) template.HTML {
	return template.HTML(s)
}

type composerConfig struct {
	funcs   template.FuncMap
	baseCSS string
}

// ComposerOption configura o Composer.
type ComposerOption func(*composerConfig)

// WithFuncMap adiciona ou sobrescreve funções no template.FuncMap do Composer.
func WithFuncMap(funcs template.FuncMap) ComposerOption {
	return func(cfg *composerConfig) {
		maps.Copy(cfg.funcs, funcs)
	}
}

// WithBaseCSS define o CSS base injetado automaticamente por ComposeInput.
func WithBaseCSS(css string) ComposerOption {
	return func(cfg *composerConfig) {
		cfg.baseCSS = css
	}
}

// Composer compõe documentos HTML a partir de templates html/template.
type Composer struct {
	tmpl    *template.Template
	baseCSS string
}

func buildComposerConfig(opts []ComposerOption) composerConfig {
	cfg := composerConfig{
		funcs:   DefaultFuncMap(),
		baseCSS: DefaultBaseCSS,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// NewComposer cria um Composer carregando todos os arquivos de template de fsys.
func NewComposer(fsys fs.FS, opts ...ComposerOption) (*Composer, error) {
	if fsys == nil {
		return nil, fmt.Errorf("%w: nil filesystem", ErrInvalidTemplate)
	}

	cfg := buildComposerConfig(opts)
	root := template.New("").Funcs(cfg.funcs)
	count := 0

	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		if _, err := root.New(path).Parse(string(data)); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		count++
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidTemplate, err)
	}
	if count == 0 {
		return nil, fmt.Errorf("%w: no templates found", ErrInvalidTemplate)
	}

	return &Composer{
		tmpl:    root,
		baseCSS: cfg.baseCSS,
	}, nil
}

// NewComposerFromStrings cria um Composer a partir de um mapa nome -> conteúdo.
func NewComposerFromStrings(templates map[string]string, opts ...ComposerOption) (*Composer, error) {
	if len(templates) == 0 {
		return nil, fmt.Errorf("%w: no templates provided", ErrInvalidTemplate)
	}

	cfg := buildComposerConfig(opts)
	root := template.New("").Funcs(cfg.funcs)

	for name, content := range templates {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("%w: empty template name", ErrInvalidTemplate)
		}
		if _, err := root.New(name).Parse(content); err != nil {
			return nil, fmt.Errorf("%w: parse %s: %w", ErrInvalidTemplate, name, err)
		}
	}

	return &Composer{
		tmpl:    root,
		baseCSS: cfg.baseCSS,
	}, nil
}

// Compose renderiza o template informado com os dados fornecidos.
func (c *Composer) Compose(templateName string, data any) (string, error) {
	if c == nil || c.tmpl == nil {
		return "", fmt.Errorf("%w: composer not initialized", ErrInvalidTemplate)
	}
	t := c.tmpl.Lookup(templateName)
	if t == nil {
		return "", fmt.Errorf("%w: template %q not found", ErrInvalidTemplate, templateName)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("%w: execute %s: %w", ErrInvalidTemplate, templateName, err)
	}
	return buf.String(), nil
}

// ComposeInput renderiza o template e retorna um HTMLInput com o CSS base injetado.
func (c *Composer) ComposeInput(templateName string, data any) (HTMLInput, error) {
	html, err := c.Compose(templateName, data)
	if err != nil {
		return HTMLInput{}, err
	}
	return HTMLInput{
		HTML: html,
		CSS:  c.baseCSS,
	}, nil
}

// Service combina um Composer e um Renderer para gerar PDFs e screenshots.
type Service struct {
	composer *Composer
	renderer Renderer
}

// NewService cria um Service combinando Composer e Renderer.
func NewService(composer *Composer, renderer Renderer) *Service {
	return &Service{
		composer: composer,
		renderer: renderer,
	}
}

// GeneratePDF compõe o template e renderiza o documento em PDF.
func (s *Service) GeneratePDF(ctx context.Context, templateName string, data any, opts PDFOptions) (RenderResult, error) {
	if s == nil || s.composer == nil {
		return RenderResult{}, fmt.Errorf("%w: composer is nil", ErrInvalidTemplate)
	}
	if s.renderer == nil {
		return RenderResult{}, fmt.Errorf("%w: renderer is nil", ErrRenderFailed)
	}
	if err := opts.Validate(); err != nil {
		return RenderResult{}, err
	}
	if opts.Format == "" {
		opts.Format = "A4"
	}

	input, err := s.composer.ComposeInput(templateName, data)
	if err != nil {
		return RenderResult{}, err
	}

	raw, err := s.renderer.RenderPDF(ctx, input, opts)
	if err != nil {
		return RenderResult{}, fmt.Errorf("%w: %w", ErrRenderFailed, err)
	}

	return RenderResult{
		Data:        raw,
		ContentType: "application/pdf",
		Format:      "pdf",
		ByteSize:    len(raw),
		RenderedAt:  time.Now().UTC(),
	}, nil
}

// GenerateScreenshot compõe o template e gera uma captura de tela.
func (s *Service) GenerateScreenshot(ctx context.Context, templateName string, data any, opts ScreenshotOptions) (RenderResult, error) {
	if s == nil || s.composer == nil {
		return RenderResult{}, fmt.Errorf("%w: composer is nil", ErrInvalidTemplate)
	}
	if s.renderer == nil {
		return RenderResult{}, fmt.Errorf("%w: renderer is nil", ErrRenderFailed)
	}
	if err := opts.Validate(); err != nil {
		return RenderResult{}, err
	}
	if opts.Type == "" {
		opts.Type = "png"
	}

	input, err := s.composer.ComposeInput(templateName, data)
	if err != nil {
		return RenderResult{}, err
	}

	raw, err := s.renderer.RenderScreenshot(ctx, input, opts)
	if err != nil {
		return RenderResult{}, fmt.Errorf("%w: %w", ErrRenderFailed, err)
	}

	contentType := "image/png"
	switch opts.Type {
	case "jpeg":
		contentType = "image/jpeg"
	case "webp":
		contentType = "image/webp"
	}

	return RenderResult{
		Data:        raw,
		ContentType: contentType,
		Format:      opts.Type,
		ByteSize:    len(raw),
		RenderedAt:  time.Now().UTC(),
	}, nil
}
