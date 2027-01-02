package reports

import (
	"context"
	"slices"
	"sync"
)

var (
	defaultPDFBytes = []byte("%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n")
	defaultPNGBytes = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R'}
)

// PDFCall registra uma chamada feita a RenderPDF no MemoryRenderer.
type PDFCall struct {
	Input HTMLInput
	Opts  PDFOptions
}

// ScreenshotCall registra uma chamada feita a RenderScreenshot no MemoryRenderer.
type ScreenshotCall struct {
	Input HTMLInput
	Opts  ScreenshotOptions
}

// MemoryRenderer é uma implementação thread-safe de Renderer para testes offline.
type MemoryRenderer struct {
	mu              sync.RWMutex
	PDFBytes        []byte
	ScreenshotBytes []byte
	Err             error
	PDFCalls        []PDFCall
	ScreenshotCalls []ScreenshotCall
}

// RenderPDF valida a entrada e opções, registra a chamada e retorna bytes de PDF.
func (m *MemoryRenderer) RenderPDF(ctx context.Context, input HTMLInput, opts PDFOptions) ([]byte, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.PDFCalls = append(m.PDFCalls, PDFCall{Input: input, Opts: opts})
	if m.Err != nil {
		return nil, m.Err
	}
	if len(m.PDFBytes) > 0 {
		return slices.Clone(m.PDFBytes), nil
	}
	return slices.Clone(defaultPDFBytes), nil
}

// RenderScreenshot valida a entrada e opções, registra a chamada e retorna bytes de imagem.
func (m *MemoryRenderer) RenderScreenshot(ctx context.Context, input HTMLInput, opts ScreenshotOptions) ([]byte, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.ScreenshotCalls = append(m.ScreenshotCalls, ScreenshotCall{Input: input, Opts: opts})
	if m.Err != nil {
		return nil, m.Err
	}
	if len(m.ScreenshotBytes) > 0 {
		return slices.Clone(m.ScreenshotBytes), nil
	}
	return slices.Clone(defaultPNGBytes), nil
}

// GetPDFCalls retorna uma cópia segura das chamadas registradas de PDF.
func (m *MemoryRenderer) GetPDFCalls() []PDFCall {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Clone(m.PDFCalls)
}

// GetScreenshotCalls retorna uma cópia segura das chamadas registradas de screenshot.
func (m *MemoryRenderer) GetScreenshotCalls() []ScreenshotCall {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return slices.Clone(m.ScreenshotCalls)
}

// Reset limpa o histórico de chamadas registradas.
func (m *MemoryRenderer) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.PDFCalls = nil
	m.ScreenshotCalls = nil
}
