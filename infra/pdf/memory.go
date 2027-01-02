package pdf

import (
	"context"
	"fmt"
	"sync"
)

// MemoryCall records a single invocation made to MemoryRenderer.
type MemoryCall struct {
	Kind              string // "pdf" or "screenshot"
	Input             HTMLInput
	PDFOptions        PDFOptions
	ScreenshotOptions ScreenshotOptions
}

// MemoryRenderer is a thread-safe in-memory Renderer for offline tests.
// By default it returns minimal valid %PDF-1.4 bytes for RenderPDF and a valid
// 1x1 PNG image for RenderScreenshot.
type MemoryRenderer struct {
	mu                 sync.Mutex
	calls              []MemoryCall
	pdfResponse        []byte
	screenshotResponse []byte
	err                error
}

// NewMemoryRenderer creates a MemoryRenderer with valid default PDF and PNG payloads.
func NewMemoryRenderer() *MemoryRenderer {
	return &MemoryRenderer{
		pdfResponse:        append([]byte(nil), defaultMinimalPDF...),
		screenshotResponse: append([]byte(nil), defaultMinimalPNG...),
	}
}

// SetPDFResponse overrides the bytes returned by RenderPDF.
func (m *MemoryRenderer) SetPDFResponse(data []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pdfResponse = append([]byte(nil), data...)
}

// SetScreenshotResponse overrides the bytes returned by RenderScreenshot.
func (m *MemoryRenderer) SetScreenshotResponse(data []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.screenshotResponse = append([]byte(nil), data...)
}

// SetError configures an error to be returned by subsequent render calls.
func (m *MemoryRenderer) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.err = err
}

// RenderPDF validates inputs, records the call, and returns the configured PDF bytes.
func (m *MemoryRenderer) RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRenderFailed, err)
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, MemoryCall{
		Kind:       "pdf",
		Input:      input,
		PDFOptions: opts,
	})
	if m.err != nil {
		return nil, m.err
	}
	return append([]byte(nil), m.pdfResponse...), nil
}

// RenderScreenshot validates inputs, records the call, and returns the configured image bytes.
func (m *MemoryRenderer) RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRenderFailed, err)
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, MemoryCall{
		Kind:              "screenshot",
		Input:             input,
		ScreenshotOptions: opts,
	})
	if m.err != nil {
		return nil, m.err
	}
	return append([]byte(nil), m.screenshotResponse...), nil
}

// Calls returns a snapshot copy of all recorded render calls.
func (m *MemoryRenderer) Calls() []MemoryCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]MemoryCall, len(m.calls))
	copy(out, m.calls)
	return out
}

// Reset clears all recorded calls.
func (m *MemoryRenderer) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = nil
}

var defaultMinimalPDF = []byte("%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Count 0/Kids[]>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n")

// 1x1 transparent PNG.
var defaultMinimalPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}
