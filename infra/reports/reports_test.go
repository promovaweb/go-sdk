package reports_test

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/promovaweb/go-sdk/infra/reports"
)

func TestHTMLInputValidate(t *testing.T) {
	if err := (reports.HTMLInput{}).Validate(); !errors.Is(err, reports.ErrEmptyInput) {
		t.Fatalf("expected ErrEmptyInput, got %v", err)
	}
	if err := (reports.HTMLInput{HTML: "   "}).Validate(); !errors.Is(err, reports.ErrEmptyInput) {
		t.Fatalf("expected ErrEmptyInput for whitespace html, got %v", err)
	}
	if err := (reports.HTMLInput{HTML: "<h1>OK</h1>"}).Validate(); err != nil {
		t.Fatalf("unexpected error for html input: %v", err)
	}
	if err := (reports.HTMLInput{URL: "https://example.com"}).Validate(); err != nil {
		t.Fatalf("unexpected error for url input: %v", err)
	}
}

func TestPDFOptionsValidate(t *testing.T) {
	opts := reports.DefaultPDFOptions()
	if opts.Format != "A4" || !opts.PrintBackground || opts.Scale != 1.0 {
		t.Fatalf("unexpected default pdf options: %+v", opts)
	}
	if err := opts.Validate(); err != nil {
		t.Fatalf("default pdf options should be valid: %v", err)
	}

	for _, format := range []string{"A4", "Letter", "Legal", ""} {
		if err := (reports.PDFOptions{Format: format}).Validate(); err != nil {
			t.Fatalf("format %q should be valid, got %v", format, err)
		}
	}

	if err := (reports.PDFOptions{Format: "A3"}).Validate(); !errors.Is(err, reports.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption for A3, got %v", err)
	}
	if err := (reports.PDFOptions{Scale: 0.05}).Validate(); !errors.Is(err, reports.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption for scale 0.05, got %v", err)
	}
	if err := (reports.PDFOptions{Scale: 2.5}).Validate(); !errors.Is(err, reports.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption for scale 2.5, got %v", err)
	}
}

func TestScreenshotOptionsValidate(t *testing.T) {
	opts := reports.DefaultScreenshotOptions()
	if opts.Type != "png" || opts.Width != 1280 || opts.Height != 720 {
		t.Fatalf("unexpected default screenshot options: %+v", opts)
	}
	if err := opts.Validate(); err != nil {
		t.Fatalf("default screenshot options should be valid: %v", err)
	}

	for _, typ := range []string{"png", "jpeg", "webp", ""} {
		if err := (reports.ScreenshotOptions{Type: typ, Quality: 80}).Validate(); err != nil {
			t.Fatalf("type %q should be valid, got %v", typ, err)
		}
	}

	cases := []reports.ScreenshotOptions{
		{Width: -1},
		{Height: -10},
		{Type: "gif"},
		{Quality: -1},
		{Quality: 101},
		{DeviceScaleFactor: -1},
	}
	for _, tc := range cases {
		if err := tc.Validate(); !errors.Is(err, reports.ErrInvalidOption) {
			t.Fatalf("expected ErrInvalidOption for %+v, got %v", tc, err)
		}
	}
}

func TestDefaultFuncMap(t *testing.T) {
	funcs := reports.DefaultFuncMap()

	formatBRL := funcs["formatBRL"].(func(int64) string)
	brlCases := []struct {
		in   int64
		want string
	}{
		{0, "R$ 0,00"},
		{5, "R$ 0,05"},
		{123456, "R$ 1.234,56"},
		{-123456, "-R$ 1.234,56"},
		{100000000, "R$ 1.000.000,00"},
	}
	for _, tc := range brlCases {
		if got := formatBRL(tc.in); got != tc.want {
			t.Errorf("formatBRL(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}

	formatMoney := funcs["formatMoney"].(func(int64, string) string)
	if got := formatMoney(123456, "USD"); got != "$ 1,234.56" {
		t.Errorf("formatMoney USD = %q, want %q", got, "$ 1,234.56")
	}
	if got := formatMoney(-123456, "EUR"); got != "-€ 1.234,56" {
		t.Errorf("formatMoney EUR = %q, want %q", got, "-€ 1.234,56")
	}

	dt := time.Date(2026, 3, 15, 14, 30, 5, 0, time.UTC)
	formatDateBR := funcs["formatDateBR"].(func(time.Time) string)
	if got := formatDateBR(dt); got != "15/03/2026" {
		t.Errorf("formatDateBR = %q, want 15/03/2026", got)
	}
	if got := formatDateBR(time.Time{}); got != "" {
		t.Errorf("formatDateBR(zero) = %q, want empty", got)
	}

	formatDateTimeBR := funcs["formatDateTimeBR"].(func(time.Time) string)
	if got := formatDateTimeBR(dt); got != "15/03/2026 14:30:05" {
		t.Errorf("formatDateTimeBR = %q, want 15/03/2026 14:30:05", got)
	}

	safeCSS := funcs["safeCSS"].(func(string) template.CSS)
	if got := safeCSS("color: #111;"); got != template.CSS("color: #111;") {
		t.Errorf("safeCSS = %q", got)
	}
}

func TestComposerAndComposeInput(t *testing.T) {
	fsys := fstest.MapFS{
		"invoice.html": &fstest.MapFile{
			Data: []byte(`<style>{{ safeCSS .Style }}</style><h1>{{ upper .Title }}</h1><p>{{ formatBRL .TotalCents }} - {{ formatDateBR .IssuedAt }}</p><p>{{ join .Tags ", " }}</p>`),
		},
	}

	composer, err := reports.NewComposer(fsys)
	if err != nil {
		t.Fatalf("NewComposer failed: %v", err)
	}

	data := map[string]any{
		"Style":      "body { font-family: sans-serif; }",
		"Title":      "Fatura #42",
		"TotalCents": int64(123456),
		"IssuedAt":   time.Date(2026, 5, 20, 0, 0, 0, 0, time.UTC),
		"Tags":       []string{"pago", "mensal"},
	}

	input, err := composer.ComposeInput("invoice.html", data)
	if err != nil {
		t.Fatalf("ComposeInput failed: %v", err)
	}

	if !strings.Contains(input.HTML, "FATURA #42") {
		t.Errorf("expected upper title in html: %s", input.HTML)
	}
	if !strings.Contains(input.HTML, "R$ 1.234,56") {
		t.Errorf("expected formatted BRL in html: %s", input.HTML)
	}
	if !strings.Contains(input.HTML, "20/05/2026") {
		t.Errorf("expected formatted date in html: %s", input.HTML)
	}
	if !strings.Contains(input.HTML, "pago, mensal") {
		t.Errorf("expected joined tags in html: %s", input.HTML)
	}
	if !strings.Contains(input.CSS, "@page { size: A4; margin: 16mm; }") {
		t.Errorf("expected DefaultBaseCSS in ComposeInput.CSS, got %q", input.CSS)
	}

	if _, err := composer.Compose("missing.html", nil); !errors.Is(err, reports.ErrInvalidTemplate) {
		t.Fatalf("expected ErrInvalidTemplate for missing template, got %v", err)
	}
}

func TestNewComposerFromStringsAndOptions(t *testing.T) {
	customCSS := "@page { size: Letter; margin: 10mm; }"
	composer, err := reports.NewComposerFromStrings(
		map[string]string{
			"card.html": `<div>{{ greet .Name }}</div>`,
		},
		reports.WithFuncMap(template.FuncMap{
			"greet": func(name string) string { return "Olá, " + name },
		}),
		reports.WithBaseCSS(customCSS),
	)
	if err != nil {
		t.Fatalf("NewComposerFromStrings failed: %v", err)
	}

	input, err := composer.ComposeInput("card.html", map[string]string{"Name": "Maria"})
	if err != nil {
		t.Fatalf("ComposeInput failed: %v", err)
	}
	if input.HTML != "<div>Olá, Maria</div>" {
		t.Errorf("unexpected html: %q", input.HTML)
	}
	if input.CSS != customCSS {
		t.Errorf("unexpected css: %q", input.CSS)
	}

	if _, err := reports.NewComposerFromStrings(nil); !errors.Is(err, reports.ErrInvalidTemplate) {
		t.Fatalf("expected ErrInvalidTemplate for empty map, got %v", err)
	}
}

func TestServiceAndMemoryRenderer(t *testing.T) {
	fsys := fstest.MapFS{
		"report.html": &fstest.MapFile{
			Data: []byte(`<html><body><h1>{{ .Title }}</h1></body></html>`),
		},
	}
	composer, err := reports.NewComposer(fsys)
	if err != nil {
		t.Fatalf("NewComposer failed: %v", err)
	}

	mem := &reports.MemoryRenderer{}
	svc := reports.NewService(composer, mem)

	pdfRes, err := svc.GeneratePDF(context.Background(), "report.html", map[string]string{"Title": "Resumo"}, reports.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("GeneratePDF failed: %v", err)
	}
	if !bytes.HasPrefix(pdfRes.Data, []byte("%PDF-1.4")) {
		t.Errorf("expected PDF header, got %q", pdfRes.Data)
	}
	if pdfRes.ContentType != "application/pdf" || pdfRes.Format != "pdf" || pdfRes.ByteSize != len(pdfRes.Data) {
		t.Errorf("unexpected pdf result metadata: %+v", pdfRes)
	}
	if pdfRes.RenderedAt.IsZero() {
		t.Errorf("expected RenderedAt to be set")
	}

	shotRes, err := svc.GenerateScreenshot(context.Background(), "report.html", map[string]string{"Title": "Resumo"}, reports.DefaultScreenshotOptions())
	if err != nil {
		t.Fatalf("GenerateScreenshot failed: %v", err)
	}
	if !bytes.HasPrefix(shotRes.Data, []byte{0x89, 'P', 'N', 'G'}) {
		t.Errorf("expected PNG header, got %x", shotRes.Data)
	}
	if shotRes.ContentType != "image/png" || shotRes.Format != "png" || shotRes.ByteSize != len(shotRes.Data) {
		t.Errorf("unexpected screenshot result metadata: %+v", shotRes)
	}

	if got := len(mem.GetPDFCalls()); got != 1 {
		t.Errorf("expected 1 PDF call, got %d", got)
	}
	if got := len(mem.GetScreenshotCalls()); got != 1 {
		t.Errorf("expected 1 Screenshot call, got %d", got)
	}

	// Custom error injection
	mem.Err = errors.New("backend unavailable")
	if _, err := svc.GeneratePDF(context.Background(), "report.html", nil, reports.DefaultPDFOptions()); !errors.Is(err, reports.ErrRenderFailed) {
		t.Fatalf("expected ErrRenderFailed, got %v", err)
	}
}

func TestMemoryRendererConcurrency(t *testing.T) {
	composer, err := reports.NewComposerFromStrings(map[string]string{
		"doc.html": `<p>{{ .ID }}</p>`,
	})
	if err != nil {
		t.Fatalf("NewComposerFromStrings failed: %v", err)
	}

	mem := &reports.MemoryRenderer{}
	svc := reports.NewService(composer, mem)

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers * 2)

	for i := range workers {
		go func(id int) {
			defer wg.Done()
			if _, err := svc.GeneratePDF(context.Background(), "doc.html", map[string]int{"ID": id}, reports.DefaultPDFOptions()); err != nil {
				t.Errorf("GeneratePDF %d failed: %v", id, err)
			}
		}(i)
		go func(id int) {
			defer wg.Done()
			if _, err := svc.GenerateScreenshot(context.Background(), "doc.html", map[string]int{"ID": id}, reports.DefaultScreenshotOptions()); err != nil {
				t.Errorf("GenerateScreenshot %d failed: %v", id, err)
			}
		}(i)
	}

	wg.Wait()

	if got := len(mem.GetPDFCalls()); got != workers {
		t.Errorf("expected %d PDF calls, got %d", workers, got)
	}
	if got := len(mem.GetScreenshotCalls()); got != workers {
		t.Errorf("expected %d Screenshot calls, got %d", workers, got)
	}
}
