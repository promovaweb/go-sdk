package cloudflare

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

	"github.com/promovaweb/go-sdk/infra/reports"
)

func TestNewConfigValidation(t *testing.T) {
	t.Parallel()

	if _, err := New(Config{APIToken: "tok"}); !errors.Is(err, ErrMissingAccountID) {
		t.Fatalf("expected ErrMissingAccountID, got %v", err)
	}
	if _, err := New(Config{AccountID: "acc"}); !errors.Is(err, ErrMissingAPIToken) {
		t.Fatalf("expected ErrMissingAPIToken, got %v", err)
	}

	r, err := New(Config{
		AccountID: "acc-123",
		APIToken:  "secret-token",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.baseURL != DefaultBaseURL {
		t.Fatalf("expected default base URL %q, got %q", DefaultBaseURL, r.baseURL)
	}
	if r.httpClient == nil || r.httpClient.Timeout != DefaultTimeout {
		t.Fatalf("expected default timeout %v, got %v", DefaultTimeout, r.httpClient)
	}
}

func TestRenderPDFWithHTMLCSSAndOptions(t *testing.T) {
	t.Parallel()

	const (
		accountID = "acc-pdf-01"
		apiToken  = "cf-secret-token-pdf"
	)
	expectedPDF := []byte("%PDF-1.7\nfake-pdf-content")

	var capturedAuth, capturedCT, capturedPath string
	var capturedBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		capturedCT = r.Header.Get("Content-Type")
		capturedPath = r.URL.Path

		if err := json.NewDecoder(r.Body).Decode(&capturedBody); err != nil {
			t.Errorf("decode body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(expectedPDF)
	}))
	defer srv.Close()

	renderer, err := New(Config{
		AccountID: accountID,
		APIToken:  apiToken,
		BaseURL:   srv.URL,
		Timeout:   5 * time.Second,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	input := reports.HTMLInput{
		HTML: "<h1>Relatório</h1>",
		CSS:  "body { font-family: sans-serif; }",
	}
	opts := reports.PDFOptions{
		Format:              "A4",
		Landscape:           true,
		PrintBackground:     true,
		Scale:               1.2,
		MarginTop:           "10mm",
		MarginBottom:        "12mm",
		MarginLeft:          "14mm",
		MarginRight:         "16mm",
		HeaderHTML:          "<div>Header</div>",
		FooterHTML:          "<div>Footer</div>",
		DisplayHeaderFooter: true,
		PageRanges:          "1-3",
		PreferCSSPageSize:   true,
	}

	got, err := renderer.RenderPDF(context.Background(), input, opts)
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if !bytes.Equal(got, expectedPDF) {
		t.Fatalf("unexpected pdf bytes: %q", got)
	}
	if capturedAuth != "Bearer "+apiToken {
		t.Fatalf("unexpected Authorization header: %q", capturedAuth)
	}
	if capturedCT != "application/json" {
		t.Fatalf("unexpected Content-Type: %q", capturedCT)
	}
	wantPath := "/accounts/" + accountID + "/browser-rendering/pdf"
	if capturedPath != wantPath {
		t.Fatalf("expected path %q, got %q", wantPath, capturedPath)
	}
	if capturedBody["html"] != input.HTML {
		t.Fatalf("expected html %q, got %v", input.HTML, capturedBody["html"])
	}

	styleTags, ok := capturedBody["addStyleTag"].([]any)
	if !ok || len(styleTags) != 1 {
		t.Fatalf("expected addStyleTag with 1 item, got %v", capturedBody["addStyleTag"])
	}
	firstTag := styleTags[0].(map[string]any)
	if firstTag["content"] != input.CSS {
		t.Fatalf("expected css %q, got %v", input.CSS, firstTag["content"])
	}

	pdfOpts, ok := capturedBody["pdfOptions"].(map[string]any)
	if !ok {
		t.Fatalf("expected pdfOptions map, got %T", capturedBody["pdfOptions"])
	}
	if pdfOpts["format"] != "A4" || pdfOpts["landscape"] != true || pdfOpts["printBackground"] != true {
		t.Fatalf("unexpected pdfOptions: %v", pdfOpts)
	}
	if pdfOpts["headerTemplate"] != opts.HeaderHTML || pdfOpts["footerTemplate"] != opts.FooterHTML {
		t.Fatalf("unexpected header/footer templates: %v", pdfOpts)
	}
	if pdfOpts["pageRanges"] != "1-3" || pdfOpts["preferCSSPageSize"] != true {
		t.Fatalf("unexpected pageRanges/preferCSSPageSize: %v", pdfOpts)
	}
	margin, ok := pdfOpts["margin"].(map[string]any)
	if !ok || margin["top"] != "10mm" || margin["bottom"] != "12mm" || margin["left"] != "14mm" || margin["right"] != "16mm" {
		t.Fatalf("unexpected margin: %v", pdfOpts["margin"])
	}
}

func TestRenderPDFWithURLAndWaitUntil(t *testing.T) {
	t.Parallel()

	var capturedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&capturedBody); err != nil {
			t.Errorf("decode: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte("%PDF-1.7\nok"))
	}))
	defer srv.Close()

	renderer, err := New(Config{
		AccountID: "acc-url",
		APIToken:  "tok-url",
		BaseURL:   srv.URL,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = renderer.RenderPDF(context.Background(), reports.HTMLInput{
		URL:       "https://example.com/report",
		WaitUntil: "networkidle0",
	}, reports.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}

	if capturedBody["url"] != "https://example.com/report" {
		t.Fatalf("expected url in payload, got %v", capturedBody["url"])
	}
	gotoOpts, ok := capturedBody["gotoOptions"].(map[string]any)
	if !ok || gotoOpts["waitUntil"] != "networkidle0" {
		t.Fatalf("expected gotoOptions.waitUntil=networkidle0, got %v", capturedBody["gotoOptions"])
	}
}

func TestRenderScreenshotWithViewportAndJPEGQuality(t *testing.T) {
	t.Parallel()

	expectedImg := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	var capturedPath string
	var capturedBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&capturedBody); err != nil {
			t.Errorf("decode: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(expectedImg)
	}))
	defer srv.Close()

	renderer, err := New(Config{
		AccountID: "acc-shot",
		APIToken:  "tok-shot",
		BaseURL:   srv.URL,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	got, err := renderer.RenderScreenshot(context.Background(), reports.HTMLInput{
		HTML: "<div>Card</div>",
		CSS:  "div { color: red; }",
	}, reports.ScreenshotOptions{
		Width:             1440,
		Height:            900,
		DeviceScaleFactor: 2.0,
		FullPage:          true,
		Type:              "jpeg",
		Quality:           85,
		OmitBackground:    true,
	})
	if err != nil {
		t.Fatalf("RenderScreenshot: %v", err)
	}
	if !bytes.Equal(got, expectedImg) {
		t.Fatalf("unexpected image bytes: %v", got)
	}
	if capturedPath != "/accounts/acc-shot/browser-rendering/screenshot" {
		t.Fatalf("unexpected path: %q", capturedPath)
	}

	vp, ok := capturedBody["viewport"].(map[string]any)
	if !ok || vp["width"] != float64(1440) || vp["height"] != float64(900) || vp["deviceScaleFactor"] != float64(2) {
		t.Fatalf("unexpected viewport: %v", capturedBody["viewport"])
	}

	shotOpts, ok := capturedBody["screenshotOptions"].(map[string]any)
	if !ok || shotOpts["fullPage"] != true || shotOpts["type"] != "jpeg" || shotOpts["quality"] != float64(85) || shotOpts["omitBackground"] != true {
		t.Fatalf("unexpected screenshotOptions: %v", capturedBody["screenshotOptions"])
	}
}

func TestHTTPErrorsRedactAPIToken(t *testing.T) {
	t.Parallel()

	const secretToken = "super-secret-cf-token-999"

	cases := []struct {
		name       string
		statusCode int
		body       string
		wantCode   int
	}{
		{
			name:       "401 JSON envelope echoing token",
			statusCode: http.StatusUnauthorized,
			body:       `{"success":false,"errors":[{"code":10000,"message":"Invalid token ` + secretToken + `"}]}`,
			wantCode:   10000,
		},
		{
			name:       "500 plain text echoing token",
			statusCode: http.StatusInternalServerError,
			body:       "internal failure for bearer " + secretToken,
			wantCode:   0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			renderer, err := New(Config{
				AccountID: "acc-err",
				APIToken:  secretToken,
				BaseURL:   srv.URL,
			})
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			_, err = renderer.RenderPDF(context.Background(), reports.HTMLInput{HTML: "<p>x</p>"}, reports.DefaultPDFOptions())
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.statusCode {
				t.Fatalf("expected status %d, got %d", tc.statusCode, apiErr.StatusCode)
			}
			if apiErr.Code != tc.wantCode {
				t.Fatalf("expected code %d, got %d", tc.wantCode, apiErr.Code)
			}
			if strings.Contains(apiErr.Error(), secretToken) || strings.Contains(apiErr.Message, secretToken) {
				t.Fatalf("api token leaked in error: %q", apiErr.Error())
			}
			if !strings.Contains(apiErr.Message, "[REDACTED]") {
				t.Fatalf("expected [REDACTED] in error message, got %q", apiErr.Message)
			}
		})
	}
}

func TestEndToEndWithReportsService(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/pdf"):
			_, _ = w.Write([]byte("%PDF-1.7\nservice-pdf"))
		case strings.HasSuffix(r.URL.Path, "/screenshot"):
			_, _ = w.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	composer, err := reports.NewComposerFromStrings(map[string]string{
		"fatura.html": `<h1>{{ .Title }}</h1><p>{{ formatBRL .TotalCents }}</p>`,
	})
	if err != nil {
		t.Fatalf("NewComposerFromStrings: %v", err)
	}

	cfRenderer, err := New(Config{
		AccountID: "acc-e2e",
		APIToken:  "tok-e2e",
		BaseURL:   srv.URL,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	svc := reports.NewService(composer, cfRenderer)

	pdfRes, err := svc.GeneratePDF(context.Background(), "fatura.html", map[string]any{
		"Title":      "Fatura #42",
		"TotalCents": int64(25000),
	}, reports.DefaultPDFOptions())
	if err != nil {
		t.Fatalf("GeneratePDF: %v", err)
	}
	if pdfRes.ContentType != "application/pdf" || pdfRes.ByteSize == 0 {
		t.Fatalf("unexpected pdf result: %+v", pdfRes)
	}

	shotRes, err := svc.GenerateScreenshot(context.Background(), "fatura.html", map[string]any{
		"Title":      "Fatura #42",
		"TotalCents": int64(25000),
	}, reports.DefaultScreenshotOptions())
	if err != nil {
		t.Fatalf("GenerateScreenshot: %v", err)
	}
	if shotRes.ContentType != "image/png" || shotRes.ByteSize == 0 {
		t.Fatalf("unexpected screenshot result: %+v", shotRes)
	}
}

func TestConcurrency(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/pdf") {
			_, _ = w.Write([]byte("%PDF-1.7\nconcurrent"))
			return
		}
		_, _ = w.Write([]byte{0x89, 'P', 'N', 'G'})
	}))
	defer srv.Close()

	renderer, err := New(Config{
		AccountID: "acc-race",
		APIToken:  "tok-race",
		BaseURL:   srv.URL,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := 0; i < workers; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := renderer.RenderPDF(context.Background(), reports.HTMLInput{HTML: "<p>pdf</p>"}, reports.DefaultPDFOptions()); err != nil {
				errCh <- err
			}
		}()
		go func() {
			defer wg.Done()
			if _, err := renderer.RenderScreenshot(context.Background(), reports.HTMLInput{HTML: "<p>shot</p>"}, reports.DefaultScreenshotOptions()); err != nil {
				errCh <- err
			}
		}()
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent render error: %v", err)
	}
}
