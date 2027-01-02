package reports

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Erros sentinela do pacote reports.
var (
	ErrEmptyInput      = errors.New("reports: empty input")
	ErrInvalidTemplate = errors.New("reports: invalid template")
	ErrInvalidOption   = errors.New("reports: invalid option")
	ErrRenderFailed    = errors.New("reports: render failed")
)

// HTMLInput representa a entrada para renderização de PDF ou screenshot.
// Pelo menos HTML ou URL deve ser informado.
type HTMLInput struct {
	HTML      string
	URL       string
	WaitUntil string
	CSS       string
	Title     string
}

// Validate verifica se HTML ou URL foi informado.
func (in HTMLInput) Validate() error {
	if strings.TrimSpace(in.HTML) == "" && strings.TrimSpace(in.URL) == "" {
		return fmt.Errorf("%w: html or url is required", ErrEmptyInput)
	}
	return nil
}

// PDFOptions define as opções de geração de PDF.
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

// DefaultPDFOptions retorna opções padrão recomendadas para geração de PDF.
func DefaultPDFOptions() PDFOptions {
	return PDFOptions{
		Format:          "A4",
		PrintBackground: true,
		Scale:           1.0,
		MarginTop:       "16mm",
		MarginBottom:    "16mm",
		MarginLeft:      "16mm",
		MarginRight:     "16mm",
	}
}

// Validate verifica se as opções de PDF são válidas.
func (o PDFOptions) Validate() error {
	if o.Format != "" {
		switch o.Format {
		case "A4", "Letter", "Legal":
		default:
			return fmt.Errorf("%w: unsupported pdf format %q", ErrInvalidOption, o.Format)
		}
	}
	if o.Scale != 0 && (o.Scale < 0.1 || o.Scale > 2.0) {
		return fmt.Errorf("%w: pdf scale must be between 0.1 and 2.0", ErrInvalidOption)
	}
	return nil
}

// ScreenshotOptions define as opções de captura de tela.
type ScreenshotOptions struct {
	Width             int
	Height            int
	FullPage          bool
	Type              string
	Quality           int
	OmitBackground    bool
	DeviceScaleFactor float64
}

// DefaultScreenshotOptions retorna opções padrão para captura de tela.
func DefaultScreenshotOptions() ScreenshotOptions {
	return ScreenshotOptions{
		Width:             1280,
		Height:            720,
		Type:              "png",
		Quality:           0,
		DeviceScaleFactor: 1.0,
	}
}

// Validate verifica se as opções de captura de tela são válidas.
func (o ScreenshotOptions) Validate() error {
	if o.Width < 0 || o.Height < 0 {
		return fmt.Errorf("%w: width and height must be non-negative", ErrInvalidOption)
	}
	if o.Type != "" {
		switch o.Type {
		case "png", "jpeg", "webp":
		default:
			return fmt.Errorf("%w: unsupported screenshot type %q", ErrInvalidOption, o.Type)
		}
	}
	if o.Quality < 0 || o.Quality > 100 {
		return fmt.Errorf("%w: quality must be between 0 and 100", ErrInvalidOption)
	}
	if o.DeviceScaleFactor < 0 {
		return fmt.Errorf("%w: device scale factor must be non-negative", ErrInvalidOption)
	}
	return nil
}

// RenderResult representa o resultado de uma renderização concluída.
type RenderResult struct {
	Data        []byte
	ContentType string
	Format      string
	ByteSize    int
	RenderedAt  time.Time
}

// Renderer define o contrato para motores de renderização de PDF e screenshot.
type Renderer interface {
	RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)
	RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error)
}
