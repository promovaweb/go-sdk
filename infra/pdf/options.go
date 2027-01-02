package pdf

import (
	"context"
	"fmt"
	"strings"
)

// Supported standard page formats for PDF rendering.
const (
	FormatA4     = "A4"
	FormatLetter = "Letter"
	FormatLegal  = "Legal"
)

// Supported image formats for screenshot rendering.
const (
	ScreenshotPNG  = "png"
	ScreenshotJPEG = "jpeg"
	ScreenshotWEBP = "webp"
)

// HTMLInput describes the HTML or URL source to render.
type HTMLInput struct {
	HTML      string
	URL       string
	CSS       string
	WaitUntil string
	Title     string
}

// Validate checks that HTMLInput has at least HTML content or a target URL.
func (in HTMLInput) Validate() error {
	if strings.TrimSpace(in.HTML) == "" && strings.TrimSpace(in.URL) == "" {
		return fmt.Errorf("%w: HTML or URL is required", ErrEmptyDocument)
	}
	return nil
}

// Margins defines page margins using CSS length units (e.g. "15mm", "1in", "20px").
type Margins struct {
	Top    string
	Right  string
	Bottom string
	Left   string
}

// PDFOptions configures PDF page layout and rendering behavior.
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

// DefaultPDFOptions returns sensible print defaults (A4 portrait, 15mm margins,
// background graphics enabled, scale 1.0).
func DefaultPDFOptions() PDFOptions {
	return PDFOptions{
		Format:          FormatA4,
		Landscape:       false,
		PrintBackground: true,
		Scale:           1.0,
		Margins: Margins{
			Top:    "15mm",
			Right:  "15mm",
			Bottom: "15mm",
			Left:   "15mm",
		},
	}
}

// Validate checks that PDFOptions values are within valid bounds.
func (o PDFOptions) Validate() error {
	if o.Format != "" {
		switch o.Format {
		case FormatA4, FormatLetter, FormatLegal:
		default:
			return fmt.Errorf("%w: unsupported format %q (allowed: A4, Letter, Legal)", ErrInvalidOption, o.Format)
		}
	}
	if o.Scale != 0 && (o.Scale < 0.1 || o.Scale > 2.0) {
		return fmt.Errorf("%w: scale %.2f must be between 0.1 and 2.0", ErrInvalidOption, o.Scale)
	}
	return nil
}

// ScreenshotOptions configures viewport and encoding options for screenshots.
type ScreenshotOptions struct {
	Width             int
	Height            int
	FullPage          bool
	Type              string
	Quality           int
	OmitBackground    bool
	DeviceScaleFactor float64
}

// DefaultScreenshotOptions returns sensible defaults (1280x720 PNG, scale 1.0).
func DefaultScreenshotOptions() ScreenshotOptions {
	return ScreenshotOptions{
		Width:             1280,
		Height:            720,
		FullPage:          false,
		Type:              ScreenshotPNG,
		Quality:           0,
		OmitBackground:    false,
		DeviceScaleFactor: 1.0,
	}
}

// Validate checks that ScreenshotOptions values are within valid bounds.
func (o ScreenshotOptions) Validate() error {
	if o.Width < 0 || o.Height < 0 {
		return fmt.Errorf("%w: width (%d) and height (%d) must be non-negative", ErrInvalidOption, o.Width, o.Height)
	}
	if o.Type != "" {
		switch o.Type {
		case ScreenshotPNG, ScreenshotJPEG, ScreenshotWEBP:
		default:
			return fmt.Errorf("%w: unsupported screenshot type %q (allowed: png, jpeg, webp)", ErrInvalidOption, o.Type)
		}
	}
	if o.Quality < 0 || o.Quality > 100 {
		return fmt.Errorf("%w: quality %d must be between 0 and 100", ErrInvalidOption, o.Quality)
	}
	if o.DeviceScaleFactor < 0 {
		return fmt.Errorf("%w: device scale factor %.2f must be non-negative", ErrInvalidOption, o.DeviceScaleFactor)
	}
	return nil
}

// Renderer converts HTMLInput into PDF or image bytes.
type Renderer interface {
	RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error)
	RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error)
}
