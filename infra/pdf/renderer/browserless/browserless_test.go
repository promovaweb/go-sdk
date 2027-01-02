package browserless_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/pdf"
	"github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless"
)

func TestNewConfig(t *testing.T) {
	t.Run("missing endpoint", func(t *testing.T) {
		_, err := browserless.New(browserless.Config{})
		if !errors.Is(err, pdf.ErrInvalidOption) {
			t.Fatalf("expected ErrInvalidOption, got %v", err)
		}
	})

	t.Run("invalid endpoint", func(t *testing.T) {
		_, err := browserless.New(browserless.Config{Endpoint: "://bad-url"})
		if !errors.Is(err, pdf.ErrInvalidOption) {
			t.Fatalf("expected ErrInvalidOption, got %v", err)
		}
	})

	t.Run("unsupported scheme", func(t *testing.T) {
		_, err := browserless.New(browserless.Config{Endpoint: "ftp://chrome.example.com"})
		if !errors.Is(err, pdf.ErrInvalidOption) {
			t.Fatalf("expected ErrInvalidOption, got %v", err)
		}
	})

	t.Run("valid config with defaults and trailing slash", func(t *testing.T) {
		r, err := browserless.New(browserless.Config{
			Endpoint: "http://localhost:3000///",
			Token:    "tok-123",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r == nil {
			t.Fatal("expected non-nil renderer")
		}
	})

	t.Run("custom http client and timeout", func(t *testing.T) {
		customClient := &http.Client{Timeout: 10 * time.Second}
		r, err := browserless.New(browserless.Config{
			Endpoint:   "https://chrome.browserless.io",
			Token:      "tok-456",
			HTTPClient: customClient,
			Timeout:    15 * time.Second,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if r == nil {
			t.Fatal("expected non-nil renderer")
		}
	})
}

func TestRenderPDF(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotToken  string
		gotCT     string
		gotBody   map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotToken = r.URL.Query().Get("token")
		gotCT = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4\n%browserless-test\n"))
	}))
	defer srv.Close()

	r, err := browserless.New(browserless.Config{
		Endpoint: srv.URL,
		Token:    "secret-pdf-token",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	input := pdf.HTMLInput{
		HTML:      "<html><body><h1>Hello</h1></body></html>",
		CSS:       "h1 { color: navy; }",
		WaitUntil: "networkidle0",
	}
	opts := pdf.PDFOptions{
		Format:              pdf.FormatA4,
		Landscape:           true,
		PrintBackground:     true,
		Scale:               1.25,
		Margins:             pdf.Margins{Top: "10mm", Right: "12mm", Bottom: "10mm", Left: "12mm"},
		HeaderHTML:          "<div>Header</div>",
		FooterHTML:          "<div>Footer</div>",
		DisplayHeaderFooter: true,
		PageRanges:          "1-3",
		PreferCSSPageSize:   true,
	}

	out, err := r.RenderPDF(context.Background(), input, opts)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-1.4")) {
		t.Fatalf("expected PDF payload, got %q", string(out))
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/pdf" {
		t.Errorf("path = %q, want /pdf", gotPath)
	}
	if gotToken != "secret-pdf-token" {
		t.Errorf("token = %q, want secret-pdf-token", gotToken)
	}
	if gotCT != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotCT)
	}
	if gotBody["html"] != input.HTML {
		t.Errorf("html = %v, want %q", gotBody["html"], input.HTML)
	}

	styleTags, ok := gotBody["addStyleTag"].([]any)
	if !ok || len(styleTags) != 1 {
		t.Fatalf("addStyleTag = %#v, want 1 item", gotBody["addStyleTag"])
	}
	firstStyle := styleTags[0].(map[string]any)
	if firstStyle["content"] != input.CSS {
		t.Errorf("addStyleTag[0].content = %v, want %q", firstStyle["content"], input.CSS)
	}

	gotoOpts := gotBody["gotoOptions"].(map[string]any)
	if gotoOpts["waitUntil"] != "networkidle0" {
		t.Errorf("gotoOptions.waitUntil = %v, want networkidle0", gotoOpts["waitUntil"])
	}

	reqOpts := gotBody["options"].(map[string]any)
	if reqOpts["format"] != "A4" {
		t.Errorf("options.format = %v, want A4", reqOpts["format"])
	}
	if reqOpts["landscape"] != true {
		t.Errorf("options.landscape = %v, want true", reqOpts["landscape"])
	}
	if reqOpts["printBackground"] != true {
		t.Errorf("options.printBackground = %v, want true", reqOpts["printBackground"])
	}
	if reqOpts["scale"] != 1.25 {
		t.Errorf("options.scale = %v, want 1.25", reqOpts["scale"])
	}
	if reqOpts["headerTemplate"] != "<div>Header</div>" {
		t.Errorf("options.headerTemplate = %v", reqOpts["headerTemplate"])
	}
	if reqOpts["footerTemplate"] != "<div>Footer</div>" {
		t.Errorf("options.footerTemplate = %v", reqOpts["footerTemplate"])
	}
	if reqOpts["displayHeaderFooter"] != true {
		t.Errorf("options.displayHeaderFooter = %v", reqOpts["displayHeaderFooter"])
	}
	if reqOpts["pageRanges"] != "1-3" {
		t.Errorf("options.pageRanges = %v", reqOpts["pageRanges"])
	}
	if reqOpts["preferCSSPageSize"] != true {
		t.Errorf("options.preferCSSPageSize = %v", reqOpts["preferCSSPageSize"])
	}
	margin := reqOpts["margin"].(map[string]any)
	if margin["top"] != "10mm" || margin["right"] != "12mm" || margin["bottom"] != "10mm" || margin["left"] != "12mm" {
		t.Errorf("options.margin = %#v", margin)
	}

	t.Run("validation errors", func(t *testing.T) {
		if _, err := r.RenderPDF(context.Background(), pdf.HTMLInput{}, pdf.DefaultPDFOptions()); !errors.Is(err, pdf.ErrEmptyDocument) {
			t.Fatalf("expected ErrEmptyDocument, got %v", err)
		}
		badOpts := pdf.PDFOptions{Format: "Tabloid"}
		if _, err := r.RenderPDF(context.Background(), input, badOpts); !errors.Is(err, pdf.ErrInvalidOption) {
			t.Fatalf("expected ErrInvalidOption, got %v", err)
		}
	})
}

func TestRenderScreenshot(t *testing.T) {
	var (
		gotPath  string
		gotToken string
		gotBody  map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.URL.Query().Get("token")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write([]byte{0xFF, 0xD8, 0xFF, 0xE0})
	}))
	defer srv.Close()

	r, err := browserless.New(browserless.Config{
		Endpoint: srv.URL,
		Token:    "secret-shot-token",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	input := pdf.HTMLInput{
		URL:       "https://example.com/dashboard",
		WaitUntil: "load",
	}
	opts := pdf.ScreenshotOptions{
		Width:             1440,
		Height:            900,
		FullPage:          true,
		Type:              pdf.ScreenshotJPEG,
		Quality:           85,
		OmitBackground:    true,
		DeviceScaleFactor: 2.0,
	}

	out, err := r.RenderScreenshot(context.Background(), input, opts)
	if err != nil {
		t.Fatalf("RenderScreenshot: %v", err)
	}
	if len(out) != 4 || out[0] != 0xFF || out[1] != 0xD8 {
		t.Fatalf("unexpected screenshot bytes: %x", out)
	}
	if gotPath != "/screenshot" {
		t.Errorf("path = %q, want /screenshot", gotPath)
	}
	if gotToken != "secret-shot-token" {
		t.Errorf("token = %q, want secret-shot-token", gotToken)
	}
	if gotBody["url"] != input.URL {
		t.Errorf("url = %v, want %q", gotBody["url"], input.URL)
	}

	vp := gotBody["viewport"].(map[string]any)
	if vp["width"] != float64(1440) || vp["height"] != float64(900) || vp["deviceScaleFactor"] != float64(2.0) {
		t.Errorf("viewport = %#v", vp)
	}

	reqOpts := gotBody["options"].(map[string]any)
	if reqOpts["fullPage"] != true || reqOpts["type"] != "jpeg" || reqOpts["quality"] != float64(85) || reqOpts["omitBackground"] != true {
		t.Errorf("options = %#v", reqOpts)
	}

	if _, err := r.RenderScreenshot(context.Background(), pdf.HTMLInput{}, opts); !errors.Is(err, pdf.ErrEmptyDocument) {
		t.Fatalf("expected ErrEmptyDocument, got %v", err)
	}
	if _, err := r.RenderScreenshot(context.Background(), input, pdf.ScreenshotOptions{Quality: 150}); !errors.Is(err, pdf.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption, got %v", err)
	}
}

func TestFetchContent(t *testing.T) {
	var (
		gotPath  string
		gotToken string
		gotBody  map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.URL.Query().Get("token")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body><div id='app'>Hydrated SPA</div></body></html>"))
	}))
	defer srv.Close()

	r, err := browserless.New(browserless.Config{
		Endpoint: srv.URL,
		Token:    "secret-content-token",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	html, err := r.FetchContent(context.Background(), "https://spa.example.com", "networkidle2")
	if err != nil {
		t.Fatalf("FetchContent: %v", err)
	}
	if !strings.Contains(html, "Hydrated SPA") {
		t.Fatalf("unexpected HTML: %q", html)
	}
	if gotPath != "/content" {
		t.Errorf("path = %q, want /content", gotPath)
	}
	if gotToken != "secret-content-token" {
		t.Errorf("token = %q, want secret-content-token", gotToken)
	}
	if gotBody["url"] != "https://spa.example.com" {
		t.Errorf("url = %v", gotBody["url"])
	}
	gotoOpts := gotBody["gotoOptions"].(map[string]any)
	if gotoOpts["waitUntil"] != "networkidle2" {
		t.Errorf("gotoOptions.waitUntil = %v", gotoOpts["waitUntil"])
	}

	if _, err := r.FetchContent(context.Background(), "   ", ""); !errors.Is(err, pdf.ErrInvalidOption) {
		t.Fatalf("expected ErrInvalidOption for empty URL, got %v", err)
	}
}

func TestAPIErrorsAndTokenRedaction(t *testing.T) {
	const secretToken = "SUPER_SECRET_TOKEN_987654321"

	cases := []struct {
		name       string
		statusCode int
		body       string
	}{
		{
			name:       "HTTP 401 unauthorized echoing token",
			statusCode: http.StatusUnauthorized,
			body:       "Unauthorized for token=" + secretToken,
		},
		{
			name:       "HTTP 500 internal error echoing token",
			statusCode: http.StatusInternalServerError,
			body:       "chromium crashed on request ?token=" + secretToken,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			r, err := browserless.New(browserless.Config{
				Endpoint: srv.URL,
				Token:    secretToken,
			})
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			_, err = r.RenderPDF(context.Background(), pdf.HTMLInput{HTML: "<p>test</p>"}, pdf.DefaultPDFOptions())
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if !errors.Is(err, pdf.ErrRenderFailed) {
				t.Errorf("expected errors.Is(err, pdf.ErrRenderFailed), got %v", err)
			}

			var apiErr *browserless.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *browserless.APIError, got %T", err)
			}
			if apiErr.StatusCode != tc.statusCode {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, tc.statusCode)
			}
			if strings.Contains(err.Error(), secretToken) {
				t.Errorf("token leaked in Error(): %s", err.Error())
			}
			if strings.Contains(apiErr.Endpoint, secretToken) || strings.Contains(apiErr.Endpoint, "token=") {
				t.Errorf("token leaked in APIError.Endpoint: %s", apiErr.Endpoint)
			}
			if strings.Contains(apiErr.Body, secretToken) {
				t.Errorf("token leaked in APIError.Body: %s", apiErr.Body)
			}
			if !strings.Contains(apiErr.Body, "[REDACTED]") {
				t.Errorf("expected [REDACTED] in APIError.Body, got %q", apiErr.Body)
			}
		})
	}

	t.Run("transport error redacts token from URL", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		closedURL := srv.URL
		srv.Close()

		r, err := browserless.New(browserless.Config{
			Endpoint: closedURL,
			Token:    secretToken,
			Timeout:  2 * time.Second,
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		_, err = r.RenderPDF(context.Background(), pdf.HTMLInput{HTML: "<p>test</p>"}, pdf.DefaultPDFOptions())
		if err == nil {
			t.Fatal("expected transport error, got nil")
		}
		if !errors.Is(err, pdf.ErrRenderFailed) {
			t.Errorf("expected ErrRenderFailed, got %v", err)
		}
		if strings.Contains(err.Error(), secretToken) {
			t.Errorf("token leaked in transport error: %s", err.Error())
		}
	})
}

func TestDocumentIntegration(t *testing.T) {
	var receivedHTML string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pdf" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var payload struct {
			HTML string `json:"html"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		receivedHTML = payload.HTML
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4\n%%EOF\n"))
	}))
	defer srv.Close()

	r, err := browserless.New(browserless.Config{
		Endpoint: srv.URL,
		Token:    "doc-integration-token",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	doc := pdf.NewDocument("Relatório Browserless",
		pdf.WithHeader("<div>Promovaweb</div>"),
		pdf.WithFooter("<div>Confidencial</div>"),
	).
		AddCover(pdf.Cover{
			Title:    "Relatório Browserless",
			Subtitle: "Integração Ponta a Ponta",
			Author:   "Equipe SDK",
		}).
		AddSection("Resumo",
			pdf.ParagraphBlock("Renderizado via Browserless REST API."),
		).
		AddTable(pdf.Table{
			Headers: []string{"Item", "Status"},
			Rows:    [][]string{{"Driver", "OK"}},
		})

	pdfBytes, err := doc.Render(context.Background(), r, pdf.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("doc.Render: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-1.4")) {
		t.Fatalf("expected PDF bytes, got %q", string(pdfBytes))
	}
	if !strings.Contains(receivedHTML, "Relatório Browserless") || !strings.Contains(receivedHTML, "Renderizado via Browserless REST API.") {
		t.Fatalf("compiled document HTML did not reach Browserless: %q", receivedHTML)
	}
}

func TestConcurrency(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pdf":
			_, _ = w.Write([]byte("%PDF-1.4\n"))
		case "/screenshot":
			_, _ = w.Write([]byte{0x89, 'P', 'N', 'G'})
		case "/content":
			_, _ = w.Write([]byte("<html>ok</html>"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	r, err := browserless.New(browserless.Config{
		Endpoint: srv.URL,
		Token:    "concurrent-token",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers*3)

	for range workers {
		wg.Add(3)
		go func() {
			defer wg.Done()
			if _, err := r.RenderPDF(context.Background(), pdf.HTMLInput{HTML: "<p>pdf</p>"}, pdf.DefaultPDFOptions()); err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := r.RenderScreenshot(context.Background(), pdf.HTMLInput{HTML: "<p>shot</p>"}, pdf.DefaultScreenshotOptions()); err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := r.FetchContent(context.Background(), "https://example.com", "load"); err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("concurrent call failed: %v", err)
	}
}
