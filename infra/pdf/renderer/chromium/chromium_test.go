package chromium_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/infra/pdf"
	"github.com/promovaweb/go-sdk/infra/pdf/renderer/chromium"
)

var (
	samplePDF = []byte("%PDF-1.4\n1 0 obj<</Type/Catalog>>endobj\n%%EOF\n")
	samplePNG = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x00}
)

// extractOutputPath finds the output file path passed to Chromium, Playwright, or Puppeteer.
func extractOutputPath(args []string) string {
	for i, arg := range args {
		if strings.HasPrefix(arg, "--print-to-pdf=") {
			return strings.TrimPrefix(arg, "--print-to-pdf=")
		}
		if strings.HasPrefix(arg, "--screenshot=") {
			return strings.TrimPrefix(arg, "--screenshot=")
		}
		if strings.HasPrefix(arg, "--output=") {
			return strings.TrimPrefix(arg, "--output=")
		}
		if arg == "-e" && i+3 < len(args) {
			return args[i+3]
		}
	}
	// Playwright passes <target> <outPath> as the last two positional arguments.
	if len(args) >= 2 {
		return args[len(args)-1]
	}
	return ""
}

func makeOutputWriter(payload []byte) func(context.Context, string, []string) ([]byte, []byte, error) {
	return func(_ context.Context, _ string, args []string) ([]byte, []byte, error) {
		outPath := extractOutputPath(args)
		if outPath == "" {
			return nil, []byte("missing output path"), errors.New("missing output path")
		}
		if err := os.WriteFile(outPath, payload, 0o600); err != nil {
			return nil, []byte(err.Error()), err
		}
		return nil, nil, nil
	}
}

func TestRenderPDF_EngineChromium_HTMLAndCleanup(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("chromium", "/usr/bin/chromium")

	var capturedHTMLPath string
	runner.SetRunFunc(func(_ context.Context, _ string, args []string) ([]byte, []byte, error) {
		target := args[len(args)-1]
		if !strings.HasPrefix(target, "file://") {
			t.Errorf("expected file:// target, got %q", target)
		}
		capturedHTMLPath = strings.TrimPrefix(target, "file://")
		htmlBytes, err := os.ReadFile(capturedHTMLPath)
		if err != nil {
			t.Errorf("expected temp html file to exist during execution: %v", err)
		}
		if !strings.Contains(string(htmlBytes), "<h1>Relatório</h1>") {
			t.Errorf("temp html missing body content: %s", string(htmlBytes))
		}
		if !strings.Contains(string(htmlBytes), "<style>body{color:#111;}</style>") {
			t.Errorf("temp html missing injected css: %s", string(htmlBytes))
		}

		outPath := extractOutputPath(args)
		if err := os.WriteFile(outPath, samplePDF, 0o600); err != nil {
			return nil, nil, err
		}
		return nil, nil, nil
	})

	r, err := chromium.New(chromium.Config{
		Engine:    chromium.EngineChromium,
		NoSandbox: true,
		ExtraArgs: []string{"--disable-dev-shm-usage"},
		Runner:    runner,
	})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	got, err := r.RenderPDF(context.Background(), pdf.HTMLInput{
		HTML: "<html><head></head><body><h1>Relatório</h1></body></html>",
		CSS:  "body{color:#111;}",
	}, pdf.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("RenderPDF() unexpected error: %v", err)
	}
	if !bytes.Equal(got, samplePDF) {
		t.Fatalf("unexpected pdf bytes: got %q, want %q", got, samplePDF)
	}

	// Verify temporary directory was cleaned up after RenderPDF returned.
	if _, err := os.Stat(filepath.Dir(capturedHTMLPath)); !os.IsNotExist(err) {
		t.Fatalf("expected temp dir %q to be removed, stat err: %v", filepath.Dir(capturedHTMLPath), err)
	}

	calls := runner.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(calls))
	}
	args := calls[0].Args
	for _, want := range []string{"--headless", "--no-sandbox", "--disable-setuid-sandbox", "--disable-dev-shm-usage"} {
		if !slices.Contains(args, want) {
			t.Errorf("expected arg %q in %v", want, args)
		}
	}
}

func TestRenderPDF_EngineChromium_URL(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("google-chrome", "/usr/bin/google-chrome")
	runner.SetRunFunc(makeOutputWriter(samplePDF))

	r, err := chromium.New(chromium.Config{
		Runner: runner,
	})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	if r.Binary() != "/usr/bin/google-chrome" {
		t.Fatalf("expected auto-detected google-chrome, got %q", r.Binary())
	}

	got, err := r.RenderPDF(context.Background(), pdf.HTMLInput{
		URL: "https://example.com/invoice/42",
	}, pdf.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("RenderPDF(URL) unexpected error: %v", err)
	}
	if !bytes.Equal(got, samplePDF) {
		t.Fatalf("unexpected pdf payload")
	}

	calls := runner.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(calls))
	}
	lastArg := calls[0].Args[len(calls[0].Args)-1]
	if lastArg != "https://example.com/invoice/42" {
		t.Fatalf("expected URL target, got %q", lastArg)
	}
}

func TestRenderPDF_EnginePlaywright(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("playwright", "/usr/local/bin/playwright")
	runner.SetRunFunc(makeOutputWriter(samplePDF))

	r, err := chromium.New(chromium.Config{
		Engine: chromium.EnginePlaywright,
		Runner: runner,
	})
	if err != nil {
		t.Fatalf("New(playwright) unexpected error: %v", err)
	}

	got, err := r.RenderPDF(context.Background(), pdf.HTMLInput{
		URL: "https://example.com/report",
	}, pdf.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("RenderPDF(playwright) unexpected error: %v", err)
	}
	if !bytes.Equal(got, samplePDF) {
		t.Fatalf("unexpected pdf payload")
	}

	args := runner.Calls()[0].Args
	if !slices.Contains(args, "pdf") || !slices.Contains(args, "--paper-format=A4") {
		t.Fatalf("unexpected playwright args: %v", args)
	}
}

func TestRenderPDF_EnginePuppeteer(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("puppeteer", "/usr/local/bin/puppeteer")
	runner.SetRunFunc(makeOutputWriter(samplePDF))

	r, err := chromium.New(chromium.Config{
		Engine:    chromium.EnginePuppeteer,
		NoSandbox: true,
		Runner:    runner,
	})
	if err != nil {
		t.Fatalf("New(puppeteer) unexpected error: %v", err)
	}

	got, err := r.RenderPDF(context.Background(), pdf.HTMLInput{
		HTML: "<html><body>Puppeteer PDF</body></html>",
	}, pdf.PDFOptions{Format: pdf.FormatLetter, Landscape: true})
	if err != nil {
		t.Fatalf("RenderPDF(puppeteer) unexpected error: %v", err)
	}
	if !bytes.Equal(got, samplePDF) {
		t.Fatalf("unexpected pdf payload")
	}

	args := runner.Calls()[0].Args
	for _, want := range []string{"pdf", "--format=Letter", "--landscape", "--no-sandbox"} {
		if !slices.Contains(args, want) {
			t.Errorf("expected puppeteer arg %q in %v", want, args)
		}
	}
}

func TestRenderPDF_EnginePuppeteer_NodeFallback(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("node", "/usr/bin/node")
	runner.SetRunFunc(makeOutputWriter(samplePDF))

	r, err := chromium.New(chromium.Config{
		Engine: chromium.EnginePuppeteer,
		Runner: runner,
	})
	if err != nil {
		t.Fatalf("New(puppeteer/node) unexpected error: %v", err)
	}

	got, err := r.RenderPDF(context.Background(), pdf.HTMLInput{
		URL: "https://example.com",
	}, pdf.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("RenderPDF(puppeteer/node) unexpected error: %v", err)
	}
	if !bytes.Equal(got, samplePDF) {
		t.Fatalf("unexpected pdf payload")
	}
	if runner.Calls()[0].Args[0] != "-e" {
		t.Fatalf("expected node -e invocation, got %v", runner.Calls()[0].Args)
	}
}

func TestRenderScreenshot_WidthHeight(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("chromium", "/usr/bin/chromium")
	runner.SetRunFunc(makeOutputWriter(samplePNG))

	r, err := chromium.New(chromium.Config{
		Engine: chromium.EngineChromium,
		Runner: runner,
	})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	opts := pdf.DefaultScreenshotOptions()
	opts.Width = 1440
	opts.Height = 900

	got, err := r.RenderScreenshot(context.Background(), pdf.HTMLInput{
		HTML: "<html><body>Screenshot</body></html>",
	}, opts)
	if err != nil {
		t.Fatalf("RenderScreenshot() unexpected error: %v", err)
	}
	if !bytes.Equal(got, samplePNG) {
		t.Fatalf("unexpected png payload")
	}

	args := runner.Calls()[0].Args
	if !slices.Contains(args, "--window-size=1440,900") {
		t.Fatalf("expected --window-size=1440,900 in %v", args)
	}
	hasScreenshotFlag := false
	for _, a := range args {
		if strings.HasPrefix(a, "--screenshot=") && strings.HasSuffix(a, ".png") {
			hasScreenshotFlag = true
			break
		}
	}
	if !hasScreenshotFlag {
		t.Fatalf("expected --screenshot=*.png in %v", args)
	}
}

func TestCheckDependencies_AndInstallHints(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("chromium", "/usr/bin/chromium")

	statuses := chromium.CheckDependencies(runner)
	if len(statuses) != 3 {
		t.Fatalf("expected 3 engine statuses, got %d", len(statuses))
	}

	for _, st := range statuses {
		for _, manager := range []string{"apt", "apk", "brew", "npx"} {
			if strings.TrimSpace(st.InstallHints[manager]) == "" {
				t.Errorf("engine %q missing install hint for %q", st.Engine, manager)
			}
		}
		if st.Engine == chromium.EngineChromium {
			if !st.Found || st.ResolvedPath != "/usr/bin/chromium" {
				t.Errorf("expected chromium to be found at /usr/bin/chromium, got %+v", st)
			}
		} else if st.Found {
			t.Errorf("expected %q not found, got %+v", st.Engine, st)
		}
	}
}

func TestNew_MissingBinaryAndInvalidEngine(t *testing.T) {
	emptyRunner := chromium.NewFakeRunner()

	_, err := chromium.New(chromium.Config{
		Engine: chromium.EngineChromium,
		Runner: emptyRunner,
	})
	if !errors.Is(err, pdf.ErrRenderFailed) {
		t.Fatalf("expected pdf.ErrRenderFailed for missing binary, got %v", err)
	}

	_, err = chromium.New(chromium.Config{
		Engine: chromium.Engine("unknown"),
		Runner: emptyRunner,
	})
	if !errors.Is(err, pdf.ErrInvalidOption) {
		t.Fatalf("expected pdf.ErrInvalidOption for unknown engine, got %v", err)
	}
}

func TestIntegration_DocumentRender(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("chromium", "/usr/bin/chromium")
	runner.SetRunFunc(makeOutputWriter(samplePDF))

	r, err := chromium.New(chromium.Config{
		Engine:    chromium.EngineChromium,
		NoSandbox: true,
		Runner:    runner,
	})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	doc := pdf.NewDocument("Fatura #101").
		AddHeading(1, "Fatura #101").
		AddParagraph("Pagamento confirmado.")

	data, err := doc.Render(context.Background(), r, pdf.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("doc.Render() unexpected error: %v", err)
	}
	if !bytes.Equal(data, samplePDF) {
		t.Fatalf("unexpected pdf output from doc.Render()")
	}
}

func TestConcurrency_Race(t *testing.T) {
	runner := chromium.NewFakeRunner()
	runner.SetPath("chromium", "/usr/bin/chromium")
	runner.SetRunFunc(func(_ context.Context, _ string, args []string) ([]byte, []byte, error) {
		outPath := extractOutputPath(args)
		payload := samplePDF
		if strings.HasSuffix(outPath, ".png") {
			payload = samplePNG
		}
		if err := os.WriteFile(outPath, payload, 0o600); err != nil {
			return nil, nil, err
		}
		return nil, nil, nil
	})

	r, err := chromium.New(chromium.Config{
		Engine: chromium.EngineChromium,
		Runner: runner,
	})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(id int) {
			defer wg.Done()
			if id%2 == 0 {
				if _, err := r.RenderPDF(context.Background(), pdf.HTMLInput{
					HTML: "<html><body>Concurrent PDF</body></html>",
				}, pdf.DefaultPDFOptions()); err != nil {
					t.Errorf("worker %d RenderPDF failed: %v", id, err)
				}
			} else {
				if _, err := r.RenderScreenshot(context.Background(), pdf.HTMLInput{
					URL: "https://example.com",
				}, pdf.DefaultScreenshotOptions()); err != nil {
					t.Errorf("worker %d RenderScreenshot failed: %v", id, err)
				}
			}
		}(i)
	}
	wg.Wait()

	if got := len(runner.Calls()); got != workers {
		t.Fatalf("expected %d recorded calls, got %d", workers, got)
	}
}
