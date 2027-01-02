package pdf_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/infra/pdf"
)

func TestDocumentBuilderAllBlocks(t *testing.T) {
	doc := pdf.NewDocument(
		"Relatório Anual 2027",
		pdf.WithHeader(`<div class="brand">Promovaweb</div>`),
		pdf.WithFooter(`<div class="foot">Confidencial</div>`),
		pdf.WithStylesheet(`.brand { font-weight: bold; }`),
	).
		AddCover(pdf.Cover{
			Title:           "Relatório Anual",
			Subtitle:        "Resultados Consolidados",
			Author:          "Equipe de Engenharia",
			Date:            "02/01/2027",
			LogoURL:         "https://example.com/logo.png",
			BackgroundColor: "#0f172a",
		}).
		AddSection("Resumo Executivo",
			pdf.ParagraphBlock("Crescimento sustentado ao longo do ano."),
			pdf.CalloutBlock("success", "Meta Atingida", "115% do objetivo anual."),
		).
		AddHeading(0, "Nível Clamped Min").
		AddHeading(3, "Subtítulo Nível 3").
		AddHeading(9, "Nível Clamped Max").
		AddParagraph("Parágrafo principal com texto simples.").
		AddColumns(
			[]pdf.Block{pdf.HeadingBlock(4, "Coluna A"), pdf.ParagraphBlock("Conteúdo A")},
			[]pdf.Block{pdf.HeadingBlock(4, "Coluna B"), pdf.ParagraphBlock("Conteúdo B")},
		).
		AddTable(pdf.Table{
			Headers: []string{"Item", "Qtd", "Valor"},
			Rows: [][]string{
				{"Plano Pro", "10", "R$ 1.000,00"},
				{"Plano Enterprise", "2", "R$ 4.000,00"},
			},
			Align:   []string{"left", "center", "right"},
			Striped: true,
			Footer:  []string{"Total", "12", "R$ 5.000,00"},
		}).
		AddImage(pdf.Image{
			Src:     "https://example.com/chart.png",
			Alt:     "Gráfico de Receita",
			Caption: "Figura 1: Evolução mensal",
			Width:   "80%",
		}).
		AddCallout("warning", "Atenção", "Valores preliminares.").
		AddDivider().
		AddPageBreak().
		AddRawHTML(`<div data-custom="ok"><strong>HTML Bruto</strong></div>`)

	in1, err := doc.BuildHTML()
	if err != nil {
		t.Fatalf("BuildHTML() unexpected error: %v", err)
	}
	in2, err := doc.BuildHTML()
	if err != nil {
		t.Fatalf("second BuildHTML() unexpected error: %v", err)
	}
	if in1.HTML != in2.HTML || in1.CSS != in2.CSS {
		t.Fatal("BuildHTML() must be deterministic across calls")
	}

	checks := []string{
		"<!DOCTYPE html>",
		"<title>Relatório Anual 2027</title>",
		"@page",
		".brand { font-weight: bold; }",
		`<header class="pdf-header"><div class="brand">Promovaweb</div></header>`,
		`<footer class="pdf-footer"><div class="foot">Confidencial</div></footer>`,
		`<section class="pdf-cover" style="background-color:#0f172a">`,
		`<img class="pdf-cover-logo" src="https://example.com/logo.png" alt="Logo">`,
		`<h1 class="pdf-cover-title">Relatório Anual</h1>`,
		`<p class="pdf-cover-subtitle">Resultados Consolidados</p>`,
		`<span class="pdf-cover-author">Equipe de Engenharia</span>`,
		`<span class="pdf-cover-date">02/01/2027</span>`,
		`<h2 class="pdf-section-title">Resumo Executivo</h2>`,
		`<h1 class="pdf-heading pdf-h1">Nível Clamped Min</h1>`,
		`<h3 class="pdf-heading pdf-h3">Subtítulo Nível 3</h3>`,
		`<h6 class="pdf-heading pdf-h6">Nível Clamped Max</h6>`,
		`<div class="pdf-columns">`,
		`<div class="pdf-column"><h4 class="pdf-heading pdf-h4">Coluna A</h4>`,
		`<table class="pdf-table pdf-table-striped">`,
		`<th style="text-align:right">Valor</th>`,
		`<tfoot><tr><td style="text-align:left">Total</td><td style="text-align:center">12</td><td style="text-align:right">R$ 5.000,00</td></tr></tfoot>`,
		`<img src="https://example.com/chart.png" alt="Gráfico de Receita" style="width:80%">`,
		`<figcaption class="pdf-image-caption">Figura 1: Evolução mensal</figcaption>`,
		`<aside class="pdf-callout pdf-callout-warning">`,
		`<hr class="pdf-divider">`,
		`<div class="pdf-page-break"></div>`,
		`<div data-custom="ok"><strong>HTML Bruto</strong></div>`,
	}
	for _, want := range checks {
		if !strings.Contains(in1.HTML, want) {
			t.Errorf("generated HTML missing %q", want)
		}
	}
}

func TestDocumentXSSEscaping(t *testing.T) {
	xss := `<script>alert("xss")</script>`
	doc := pdf.NewDocument(xss).
		AddCover(pdf.Cover{
			Title:           xss,
			Subtitle:        xss,
			Author:          xss,
			Date:            xss,
			LogoURL:         `javascript:alert(1)`,
			BackgroundColor: `red; background:url(javascript:alert(1))`,
		}).
		AddSection(xss, pdf.ParagraphBlock(xss)).
		AddHeading(2, xss).
		AddTable(pdf.Table{
			Headers: []string{xss},
			Rows:    [][]string{{xss}},
			Footer:  []string{xss},
		}).
		AddImage(pdf.Image{
			Src:     "javascript:alert(2)",
			Alt:     xss,
			Caption: xss,
			Width:   `100%;"><script>alert(3)</script>`,
		}).
		AddCallout("info<script>", xss, xss)

	in, err := doc.BuildHTML()
	if err != nil {
		t.Fatalf("BuildHTML() error: %v", err)
	}
	if strings.Contains(in.HTML, "<script>") {
		t.Fatalf("unescaped <script> found in HTML: %s", in.HTML)
	}
	if strings.Contains(strings.ToLower(in.HTML), "javascript:") {
		t.Fatalf("javascript: URL was not neutralized in HTML: %s", in.HTML)
	}
	if !strings.Contains(in.HTML, "&lt;script&gt;alert(&#34;xss&#34;)&lt;/script&gt;") {
		t.Fatal("expected escaped script text in output")
	}
}

func TestDocumentCustomLayoutAndStylesheet(t *testing.T) {
	layout := `<html><head><title>{{title}}</title><style>{{css}}</style></head><body>{{header}}<article>{{content}}</article>{{footer}}</body></html>`
	doc := pdf.NewDocument(
		"Custom Doc",
		pdf.WithLayout(layout),
		pdf.WithStylesheet(`article { padding: 24px; }`),
		pdf.WithHeader(`<span>HDR</span>`),
		pdf.WithFooter(`<span>FTR</span>`),
	).AddParagraph("Corpo customizado")

	in, err := doc.BuildHTML()
	if err != nil {
		t.Fatalf("BuildHTML() error: %v", err)
	}
	if !strings.Contains(in.HTML, "<article><p class=\"pdf-paragraph\">Corpo customizado</p></article>") {
		t.Fatalf("custom layout not applied: %s", in.HTML)
	}
	if !strings.Contains(in.CSS, "article { padding: 24px; }") {
		t.Fatal("custom stylesheet missing from HTMLInput.CSS")
	}
}

func TestDocumentEmptyAndNilRenderer(t *testing.T) {
	empty := pdf.NewDocument("Vazio")
	if _, err := empty.BuildHTML(); !errors.Is(err, pdf.ErrEmptyDocument) {
		t.Fatalf("expected ErrEmptyDocument, got %v", err)
	}

	doc := pdf.NewDocument("Ok").AddParagraph("Texto")
	if _, err := doc.Render(context.Background(), nil, pdf.DefaultPDFOptions()); !errors.Is(err, pdf.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption for nil renderer, got %v", err)
	}
}

func TestOptionsValidation(t *testing.T) {
	if err := pdf.DefaultPDFOptions().Validate(); err != nil {
		t.Fatalf("DefaultPDFOptions().Validate() error: %v", err)
	}
	if err := pdf.DefaultScreenshotOptions().Validate(); err != nil {
		t.Fatalf("DefaultScreenshotOptions().Validate() error: %v", err)
	}

	badPDF := []pdf.PDFOptions{
		{Format: "A5"},
		{Format: pdf.FormatA4, Scale: 0.05},
		{Format: pdf.FormatLetter, Scale: 2.5},
	}
	for i, opt := range badPDF {
		if err := opt.Validate(); !errors.Is(err, pdf.ErrInvalidOption) {
			t.Errorf("badPDF[%d]: expected ErrInvalidOption, got %v", i, err)
		}
	}

	badShot := []pdf.ScreenshotOptions{
		{Width: -1},
		{Height: -10},
		{Type: "gif"},
		{Type: pdf.ScreenshotJPEG, Quality: 101},
		{Type: pdf.ScreenshotWEBP, Quality: -1},
		{DeviceScaleFactor: -0.5},
	}
	for i, opt := range badShot {
		if err := opt.Validate(); !errors.Is(err, pdf.ErrInvalidOption) {
			t.Errorf("badShot[%d]: expected ErrInvalidOption, got %v", i, err)
		}
	}

	if err := (pdf.HTMLInput{}).Validate(); !errors.Is(err, pdf.ErrEmptyDocument) {
		t.Fatalf("empty HTMLInput: expected ErrEmptyDocument, got %v", err)
	}
	if err := (pdf.HTMLInput{URL: "https://example.com"}).Validate(); err != nil {
		t.Fatalf("URL-only HTMLInput should be valid, got %v", err)
	}
}

func TestMemoryRendererDefaultsAndHooks(t *testing.T) {
	mr := pdf.NewMemoryRenderer()
	ctx := context.Background()

	doc := pdf.NewDocument("Fatura #42").AddParagraph("Total: R$ 199,00")
	pdfBytes, err := doc.Render(ctx, mr, pdf.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-1.4")) {
		t.Fatalf("expected %%PDF-1.4 prefix, got %q", pdfBytes[:min(len(pdfBytes), 16)])
	}

	pngBytes, err := mr.RenderScreenshot(ctx, pdf.HTMLInput{HTML: "<h1>Hi</h1>"}, pdf.DefaultScreenshotOptions())
	if err != nil {
		t.Fatalf("RenderScreenshot() error: %v", err)
	}
	pngSig := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	if !bytes.HasPrefix(pngBytes, pngSig) {
		t.Fatalf("expected valid PNG signature, got %x", pngBytes[:min(len(pngBytes), 8)])
	}

	calls := mr.Calls()
	if len(calls) != 2 || calls[0].Kind != "pdf" || calls[1].Kind != "screenshot" {
		t.Fatalf("unexpected recorded calls: %+v", calls)
	}

	// Custom error injection
	wantErr := fmt.Errorf("%w: browser crashed", pdf.ErrRenderFailed)
	mr.SetError(wantErr)
	if _, err := doc.Render(ctx, mr, pdf.DefaultPDFOptions()); !errors.Is(err, pdf.ErrRenderFailed) {
		t.Fatalf("expected ErrRenderFailed, got %v", err)
	}
	mr.SetError(nil)

	// Cancelled context
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := mr.RenderPDF(cctx, pdf.HTMLInput{HTML: "<p>x</p>"}, pdf.DefaultPDFOptions()); !errors.Is(err, pdf.ErrRenderFailed) {
		t.Fatalf("expected ErrRenderFailed on cancelled ctx, got %v", err)
	}

	mr.Reset()
	if len(mr.Calls()) != 0 {
		t.Fatal("expected 0 calls after Reset()")
	}
}

func TestMemoryRendererConcurrency(t *testing.T) {
	mr := pdf.NewMemoryRenderer()
	ctx := context.Background()

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers * 2)

	for i := range workers {
		go func(id int) {
			defer wg.Done()
			doc := pdf.NewDocument(fmt.Sprintf("Doc %d", id)).AddParagraph("Concorrência")
			out, err := doc.Render(ctx, mr, pdf.DefaultPDFOptions())
			if err != nil {
				t.Errorf("worker %d RenderPDF error: %v", id, err)
				return
			}
			if !bytes.HasPrefix(out, []byte("%PDF-1.4")) {
				t.Errorf("worker %d invalid PDF header", id)
			}
		}(i)

		go func(id int) {
			defer wg.Done()
			out, err := mr.RenderScreenshot(ctx, pdf.HTMLInput{HTML: fmt.Sprintf("<p>%d</p>", id)}, pdf.DefaultScreenshotOptions())
			if err != nil {
				t.Errorf("worker %d RenderScreenshot error: %v", id, err)
				return
			}
			if len(out) < 8 || out[0] != 0x89 || out[1] != 'P' {
				t.Errorf("worker %d invalid PNG header", id)
			}
		}(i)
	}

	wg.Wait()
	if got := len(mr.Calls()); got != workers*2 {
		t.Fatalf("expected %d recorded calls, got %d", workers*2, got)
	}
}
