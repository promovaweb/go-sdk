package asaas

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// errReader always returns err on Read.
type errReader struct {
	// err is returned by Read.
	err error
}

// Read implements [io.Reader].
func (e errReader) Read([]byte) (int, error) { return 0, e.err }

// shortWriter returns fewer bytes than written with nil error to trigger
// [io.ErrShortWrite].
type shortWriter struct{}

// Write implements [io.Writer].
func (shortWriter) Write(p []byte) (int, error) {
	if len(p) > 0 {
		return len(p) - 1, nil
	}
	return 0, nil
}

// errWriter always returns err on Write.
type errWriter struct {
	// err is returned by Write.
	err error
}

// Write implements [io.Writer].
func (e errWriter) Write([]byte) (int, error) { return 0, e.err }

// failingAuth always fails authentication.
type failingAuth struct {
	// err is returned by Apply.
	err error
}

// Authenticate implements [Authenticator].
func (a failingAuth) Authenticate(context.Context, *http.Request) error { return a.err }

// TestWebhookVerifierBehavioralCoverage exercises all validation, error, and
// decoding failure paths in [WebhookVerifier] and [WebhookEvent].
func TestWebhookVerifierBehavioralCoverage(t *testing.T) {
	t.Parallel()

	if _, err := NewWebhookVerifier(Secret{}); err == nil {
		t.Errorf("NewWebhookVerifier(empty) = nil, want error")
	}
	if _, err := NewWebhookVerifier(NewSecret("tok"), nil); err == nil {
		t.Errorf("NewWebhookVerifier(nil opt) = nil, want error")
	}
	if _, err := NewWebhookVerifier(NewSecret("tok"), WithPreviousWebhookToken(Secret{})); err == nil {
		t.Errorf("WithPreviousWebhookToken(empty) = nil, want error")
	}
	if _, err := NewWebhookVerifier(NewSecret("tok"), WithWebhookMaxBodyBytes(0)); err == nil {
		t.Errorf("WithWebhookMaxBodyBytes(0) = nil, want error")
	}

	v, err := NewWebhookVerifier(NewSecret("tok"), WithWebhookMaxBodyBytes(64))
	if err != nil {
		t.Fatalf("NewWebhookVerifier: %v", err)
	}
	h := make(http.Header)
	h.Set(WebhookTokenHeader, "tok")
	if _, parseErr := v.Parse(bytes.Repeat([]byte("a"), 128), h); !errors.Is(parseErr, ErrWebhookBodyTooLarge) {
		t.Errorf("Parse(oversize) = %v, want ErrWebhookBodyTooLarge", parseErr)
	}
	if _, parseErr := v.Parse([]byte(`{bad`), h); parseErr == nil {
		t.Errorf("Parse(malformed) = nil, want error")
	}
	ev, err := v.Parse([]byte(`{"id":"evt_1","event":"PAYMENT_CREATED","payment":123}`), h)
	if err != nil {
		t.Fatalf("Parse(valid envelope): %v", err)
	}
	var p Payment
	if err := ev.DecodeField("payment", &p); err == nil {
		t.Errorf("DecodeField(bad field type) = nil, want error")
	}
	badEv := WebhookEvent{Raw: []byte(`{bad`)}
	if err := badEv.DecodeField("payment", &p); err == nil {
		t.Errorf("DecodeField(bad envelope) = nil, want error")
	}

	// ParseRequest: invalid token, body too large, empty body, read error.
	reqBadTok := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hook", strings.NewReader(`{"event":"PAYMENT_CREATED"}`))
	reqBadTok.Header.Set(WebhookTokenHeader, "wrong")
	if _, _, parseErr := v.ParseRequest(reqBadTok); !errors.Is(parseErr, ErrInvalidWebhookToken) {
		t.Errorf("ParseRequest(bad token) = %v, want ErrInvalidWebhookToken", parseErr)
	}

	reqBig := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hook", bytes.NewReader(bytes.Repeat([]byte("x"), 128)))
	reqBig.Header.Set(WebhookTokenHeader, "tok")
	if _, _, parseErr := v.ParseRequest(reqBig); !errors.Is(parseErr, ErrWebhookBodyTooLarge) {
		t.Errorf("ParseRequest(oversize) = %v, want ErrWebhookBodyTooLarge", parseErr)
	}

	reqEmpty := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hook", strings.NewReader(""))
	reqEmpty.Header.Set(WebhookTokenHeader, "tok")
	if _, _, parseErr := v.ParseRequest(reqEmpty); parseErr == nil {
		t.Errorf("ParseRequest(empty body) = nil, want error")
	}
	reqNilBody := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hook", nil)
	reqNilBody.Body = nil
	reqNilBody.Header.Set(WebhookTokenHeader, "tok")
	if _, _, parseErr := v.ParseRequest(reqNilBody); parseErr == nil {
		t.Errorf("ParseRequest(nil body) = nil, want error")
	}

	reqErr := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hook", errReader{err: errors.New("boom")})
	reqErr.Header.Set(WebhookTokenHeader, "tok")
	if _, _, parseErr := v.ParseRequest(reqErr); parseErr == nil {
		t.Errorf("ParseRequest(read error) = nil, want error")
	}
}

// TestErrorsHelpersBehavioralCoverage covers remaining formatting and
// sanitization helpers in errors.go.
func TestErrorsHelpersBehavioralCoverage(t *testing.T) {
	t.Parallel()

	apiErr := &APIError{
		StatusCode: http.StatusBadRequest,
		Errors:     []ErrorItem{{Code: "invalid", Field: "value", Description: "must be positive"}},
	}
	if s := apiErr.Error(); !strings.Contains(s, "value") || !strings.Contains(s, "must be positive") {
		t.Errorf("APIError.Error() = %q, want field and description", s)
	}
	apiErrNoMsg := &APIError{
		StatusCode: http.StatusBadRequest,
		Errors: []ErrorItem{
			{Field: "a"},
			{Field: "b"},
			{Field: "c"},
			{Field: "d"},
		},
	}
	if s := apiErrNoMsg.Error(); !strings.Contains(s, "+1 more") {
		t.Errorf("APIError.Error() = %q, want '+1 more'", s)
	}
	apiErrLong := &APIError{
		StatusCode: http.StatusBadRequest,
		Message:    strings.Repeat("x", maxErrorStringBytes+50),
		Errors:     []ErrorItem{{Code: "c", Description: "d"}},
	}
	if len(apiErrLong.Error()) > maxErrorStringBytes {
		t.Errorf("APIError.Error() exceeded maxErrorStringBytes")
	}

	if got := truncateUTF8("hello", 0); got != "" {
		t.Errorf("truncateUTF8(max=0) = %q, want empty", got)
	}
	if got := truncateUTF8("hello", 2); got != ".." {
		t.Errorf("truncateUTF8(max=2) = %q, want '..'", got)
	}
	if got := stripURLSensitive("https://example.com/a?token=1"); got != "https://example.com/a" {
		t.Errorf("stripURLSensitive(with query) = %q", got)
	}
	if got := stripURLSensitive("https://example.com/a"); got != "https://example.com/a" {
		t.Errorf("stripURLSensitive(no query) = %q", got)
	}
	if got := stripURLSensitive("://bad-url?x=1"); got != "://bad-url" {
		t.Errorf("stripURLSensitive(unparseable with query) = %q", got)
	}
	if got := stripURLSensitive("://bad-url"); got != "://bad-url" {
		t.Errorf("stripURLSensitive(unparseable no query) = %q", got)
	}
	if isAPIKeyChar('\x7f') {
		t.Errorf("isAPIKeyChar(0x7f) = true, want false")
	}
	if (&APIError{StatusCode: http.StatusTeapot}).Is(ErrBadRequest) {
		t.Errorf("APIError(418).Is(ErrBadRequest) = true, want false")
	}
	if _, ok := maskContiguousLongDigits("11111111111111111111"); ok {
		t.Errorf("maskContiguousLongDigits(no valid luhn) = true, want false")
	}
	if isValidLuhn("1234a5678") {
		t.Errorf("isValidLuhn(non-digit) = true, want false")
	}
	if got := sanitizeURLError(errors.New("plain")); got.Error() != "plain" {
		t.Errorf("sanitizeURLError(plain) = %v", got)
	}
	if got := cloneSafeHeaders(nil); got != nil {
		t.Errorf("cloneSafeHeaders(nil) = %v, want nil", got)
	}
}

// TestRequestEngineBehavioralCoverage covers request validation, redirects,
// origin checks, decode errors, streaming errors, and error payload parsing.
func TestRequestEngineBehavioralCoverage(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/empty-200":
			w.WriteHeader(http.StatusOK)
		case "/bad-json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{invalid`))
		case "/trailing-json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"1"} trailing`))
		case "/null-json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`null`))
		case "/err-multi":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":[{"code":"bad_req","description":"bad desc","field":"f1"},"skip",{"code":"","description":""}]}`))
		case "/err-map":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":{"field1":["err1",""],"field2":"err2","field3":123}}`))
		case "/err-nested":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":"nested_code","description":"nested desc"}}`))
		case "/stream-ok":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hello"))
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"1"}`))
		}
	}))
	t.Cleanup(srv.Close)

	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
	c, initErr := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))),
		WithEnvironment(Sandbox),
		WithHeader("X-Static", "1"),
		WithLogger(logger),
		WithRetry(RetryPolicy{MaxAttempts: 1}),
	)
	if initErr != nil {
		t.Fatalf("NewClient: %v", initErr)
	}
	c.retry.MaxAttempts = 0

	// Nil context guards.
	//nolint:staticcheck // testing nil context guard
	if _, doErr := c.do(nil, requestOptions{method: http.MethodGet, pathSegments: []string{"ok"}}, nil); doErr == nil {
		t.Errorf("do(nil ctx) = nil, want error")
	}
	//nolint:staticcheck // testing nil context guard
	if _, doErr := c.doMultipart(nil, requestOptions{method: http.MethodPost, pathSegments: []string{"ok"}}, uploadForm{}, nil); doErr == nil {
		t.Errorf("doMultipart(nil ctx) = nil, want error")
	}
	//nolint:staticcheck // testing nil context guard
	if r, _, doErr := c.doStream(nil, requestOptions{method: http.MethodGet, pathSegments: []string{"stream-ok"}}); doErr == nil {
		if r != nil && r.Body != nil {
			_ = r.Body.Close()
		}
		t.Errorf("doStream(nil ctx) = nil, want error")
	}

	// Non-encodable body and non-BRL MoneyText.
	if _, doErr := c.do(t.Context(), requestOptions{method: http.MethodPost, pathSegments: []string{"ok"}, body: func() {}}, nil); doErr == nil {
		t.Errorf("do(func body) = nil, want encode error")
	}
	usd, _ := NewMoney(100, USD)
	type mtPayload struct {
		// Amount is a non-BRL MoneyText field.
		Amount MoneyText `json:"amount"`
	}
	if _, err := c.do(t.Context(), requestOptions{method: http.MethodPost, pathSegments: []string{"ok"}, body: mtPayload{Amount: MoneyText(usd)}}, nil); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("do(USD MoneyText) = %v, want ErrCurrencyMismatch", err)
	}
	brl, _ := NewMoney(100, BRL)
	var okOut map[string]any
	if _, err := c.do(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"ok"},
		body:         mtPayload{Amount: MoneyText(brl)},
		headers:      http.Header{"X-Per-Req": []string{"2"}},
	}, &okOut); err != nil {
		t.Errorf("do(BRL MoneyText + headers) error = %v", err)
	}
	if _, err := c.do(t.Context(), requestOptions{method: "BAD\nMETHOD", pathSegments: []string{"ok"}}, nil); err == nil {
		t.Errorf("do(bad method) = nil, want error")
	}

	// 2xx decode error cases.
	var out struct {
		// ID is a test field.
		ID string `json:"id"`
	}
	var decodeErr *ResponseDecodeError
	if _, err := c.do(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"empty-200"}}, &out); !errors.As(err, &decodeErr) {
		t.Errorf("do(/empty-200) = %v, want ResponseDecodeError", err)
	}
	if _, err := c.do(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"bad-json"}}, &out); !errors.As(err, &decodeErr) {
		t.Errorf("do(/bad-json) = %v, want ResponseDecodeError", err)
	}
	if _, err := c.do(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"trailing-json"}}, &out); !errors.As(err, &decodeErr) {
		t.Errorf("do(/trailing-json) = %v, want ResponseDecodeError", err)
	}
	if _, err := c.do(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"null-json"}}, &out); !errors.As(err, &decodeErr) {
		t.Errorf("do(/null-json) = %v, want ResponseDecodeError", err)
	}

	// Multi-error, map-error, and nested-error payload parsing.
	for _, seg := range []string{"err-multi", "err-map", "err-nested"} {
		if _, err := c.do(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{seg}}, nil); err == nil {
			t.Errorf("do(/%s) = nil, want APIError", seg)
		}
	}
	if parseErrorItemsArray([]byte(`{bad`)) != nil {
		t.Errorf("parseErrorItemsArray(invalid) != nil")
	}
	if parseErrorItemsMap([]byte(`[]`)) != nil {
		t.Errorf("parseErrorItemsMap(invalid) != nil")
	}
	if parseJSONString([]byte(`123`)) != "" {
		t.Errorf("parseJSONString(number) != empty")
	}
	if parseJSONCode([]byte(`{}`)) != "" {
		t.Errorf("parseJSONCode(object) != empty")
	}
	if extractRequestID(nil) != "" {
		t.Errorf("extractRequestID(nil) != empty")
	}

	// doStream with headers, bad method, auth error, and transport error.
	httpResp, _, streamErr := c.doStream(t.Context(), requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"stream-ok"},
		headers:      http.Header{"X-Stream": []string{"1"}},
	})
	if streamErr != nil {
		t.Fatalf("doStream(/stream-ok): %v", streamErr)
	}
	_ = httpResp.Body.Close()
	if r, _, err := c.doStream(t.Context(), requestOptions{method: "BAD\nMETHOD", pathSegments: []string{"stream-ok"}}); err == nil {
		if r != nil && r.Body != nil {
			_ = r.Body.Close()
		}
		t.Errorf("doStream(bad method) = nil, want error")
	}
	cBadAuth, _ := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(failingAuth{err: errors.New("auth fail")}),
		WithEnvironment(Sandbox),
	)
	if r, _, err := cBadAuth.doStream(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"stream-ok"}}); err == nil {
		if r != nil && r.Body != nil {
			_ = r.Body.Close()
		}
		t.Errorf("doStream(auth fail) = nil, want error")
	}
	cBadNet, _ := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))),
		WithEnvironment(Sandbox),
		WithLogger(logger),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("net down")
		})}),
	)
	if r, _, err := cBadNet.doStream(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"stream-ok"}}); err == nil {
		if r != nil && r.Body != nil {
			_ = r.Body.Close()
		}
		t.Errorf("doStream(net down) = nil, want error")
	}

	// Redirect, origin, URL, and payload validation helpers.
	uHTTPS, _ := url.Parse("https://api.example.com/a")
	uHTTP, _ := url.Parse("http://api.example.com/a")
	uOtherHost, _ := url.Parse("https://other.example.com/a")
	uOtherPort, _ := url.Parse("https://api.example.com:8443/a")
	if sameOrigin(nil, uHTTPS) || sameOrigin(uHTTPS, uHTTP) || sameOrigin(uHTTPS, uOtherHost) || sameOrigin(uHTTPS, uOtherPort) {
		t.Errorf("sameOrigin returned unexpected true")
	}
	if effectivePort("https", "") != "443" || effectivePort("http", "") != "80" || effectivePort("ftp", "") != "" {
		t.Errorf("effectivePort mismatch")
	}
	reqGet, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.example.com/b", nil)
	reqPost, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.example.com/a", nil)
	if err := checkSameOriginRedirect(reqGet, nil); err != nil {
		t.Errorf("checkSameOriginRedirect(empty via) = %v", err)
	}
	if err := checkSameOriginRedirect(reqGet, []*http.Request{reqPost}); !errors.Is(err, errRedirectBlocked) {
		t.Errorf("checkSameOriginRedirect(POST->GET) = %v, want errRedirectBlocked", err)
	}
	baseEmptyPath, _ := url.Parse("https://api.example.com")
	if u, err := buildRequestURL(baseEmptyPath, nil, nil, false); err != nil || u.Path != "/" {
		t.Errorf("buildRequestURL(empty) = (%v, %v)", u, err)
	}
	if err := validateBRLPayload(nil); err != nil {
		t.Errorf("validateBRLPayload(nil) = %v", err)
	}
	drainAndClose(nil)

	// Body read error on 2xx produces ResponseDecodeError.
	cBadBody, _ := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))),
		WithEnvironment(Sandbox),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(errReader{err: errors.New("read fail")}),
			}, nil
		})}),
	)
	if _, err := cBadBody.do(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"ok"}}, &out); !errors.As(err, &decodeErr) {
		t.Errorf("do(2xx read error) = %v, want *ResponseDecodeError", err)
	}
}

// TestDownloadAndUploadBehavioralCoverage exercises remaining error and edge
// branches in download.go and upload.go.
func TestDownloadAndUploadBehavioralCoverage(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))),
		WithEnvironment(Sandbox),
		WithHeader("X-Static", "1"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// streamDownload / saveDownloadToFile nil context and invalid dest.
	fakeResp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/pdf"}},
		Body:       io.NopCloser(strings.NewReader("%PDF-1.4")),
	}
	//nolint:staticcheck // testing nil context guard
	if _, err := streamDownload(nil, fakeResp, io.Discard, DownloadOptions{}, time.Now); err == nil {
		t.Errorf("streamDownload(nil ctx) = nil, want error")
	}
	//nolint:staticcheck // testing nil context guard
	if _, err := saveDownloadToFile(nil, fakeResp, filepath.Join(t.TempDir(), "a.pdf"), DownloadOptions{}, time.Now); err == nil {
		t.Errorf("saveDownloadToFile(nil ctx) = nil, want error")
	}
	if _, err := saveDownloadToFile(t.Context(), fakeResp, filepath.Join(t.TempDir(), "missing", "a.pdf"), DownloadOptions{}, time.Now); err == nil {
		t.Errorf("saveDownloadToFile(missing dir) = nil, want error")
	}

	// FilenameFromHeader / ValidateFilename edge cases.
	if name, err := FilenameFromHeader(http.Header{"Content-Disposition": []string{"inline"}}); err != nil || name != "" {
		t.Errorf("FilenameFromHeader(no filename) = (%q, %v)", name, err)
	}
	if _, err := ValidateFilename("report."); !errors.Is(err, ErrUnsafeFilename) {
		t.Errorf("ValidateFilename(trailing dot) = %v, want ErrUnsafeFilename", err)
	}

	// copyBounded edge cases.
	if _, err := copyBounded(t.Context(), io.Discard, nil, 100, 10); !errors.Is(err, ErrTruncatedResponse) {
		t.Errorf("copyBounded(nil body, expected>0) = %v, want ErrTruncatedResponse", err)
	}
	if n, err := copyBounded(t.Context(), io.Discard, nil, 100, 0); err != nil || n != 0 {
		t.Errorf("copyBounded(nil body, expected=0) = (%d, %v)", n, err)
	}
	if _, err := copyBounded(t.Context(), io.Discard, strings.NewReader("123456"), 4, -1); !errors.Is(err, ErrFileTooLarge) {
		t.Errorf("copyBounded(exceed limit) = %v, want ErrFileTooLarge", err)
	}
	if _, err := copyBounded(t.Context(), errWriter{err: errors.New("disk full")}, strings.NewReader("abc"), 100, -1); err == nil {
		t.Errorf("copyBounded(write err) = nil, want error")
	}
	if _, err := copyBounded(t.Context(), shortWriter{}, strings.NewReader("abc"), 100, -1); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("copyBounded(short write) = %v, want io.ErrShortWrite", err)
	}
	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := copyBounded(canceledCtx, io.Discard, errReader{err: errors.New("io")}, 100, -1); !errors.Is(err, context.Canceled) {
		t.Errorf("copyBounded(canceled) = %v, want context.Canceled", err)
	}
	if _, err := copyBounded(t.Context(), io.Discard, errReader{err: io.ErrUnexpectedEOF}, 100, -1); !errors.Is(err, ErrTruncatedResponse) {
		t.Errorf("copyBounded(unexpected EOF) = %v, want ErrTruncatedResponse", err)
	}
	if _, err := copyBounded(t.Context(), io.Discard, errReader{err: errors.New("read fail")}, 100, -1); err == nil {
		t.Errorf("copyBounded(read err) = nil, want error")
	}

	// commitExclusiveFile edge cases.
	tmpDir := t.TempDir()
	existing := filepath.Join(tmpDir, "exists.pdf")
	if err := os.WriteFile(existing, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	tmpFile := filepath.Join(tmpDir, "real.tmp")
	if err := os.WriteFile(tmpFile, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := commitExclusiveFile(t.Context(), tmpFile, existing, os.Link); !errors.Is(err, ErrFileExists) {
		t.Errorf("commitExclusiveFile(exists) = %v, want ErrFileExists", err)
	}
	if err := commitExclusiveFile(t.Context(), filepath.Join(tmpDir, "missing.tmp"), filepath.Join(tmpDir, "new.pdf"), func(string, string) error {
		return errors.New("link unsupported")
	}); err == nil {
		t.Errorf("commitExclusiveFile(missing tmp fallback) = nil, want error")
	}

	// Upload validation and streaming edge cases.
	//nolint:staticcheck // testing nil context guard
	if _, err := newUploadRequest(nil, http.MethodPost, srv.URL, uploadForm{}); err == nil {
		t.Errorf("newUploadRequest(nil ctx) = nil, want error")
	}
	if _, err := newUploadRequest(t.Context(), "", srv.URL, uploadForm{}); err == nil {
		t.Errorf("newUploadRequest(empty method) = nil, want error")
	}
	if _, err := prepareUploadFile(UploadFile{FieldName: "bad\r\n", FileName: "a.txt", Reader: strings.NewReader("x")}); !errors.Is(err, ErrInvalidFieldName) {
		t.Errorf("prepareUploadFile(bad field) = %v, want ErrInvalidFieldName", err)
	}
	if _, err := prepareUploadFile(UploadFile{FieldName: "file", FileName: "a.txt", ContentType: "bad/type; ==", Reader: strings.NewReader("x")}); !errors.Is(err, ErrInvalidContentType) {
		t.Errorf("prepareUploadFile(bad content type) = %v, want ErrInvalidContentType", err)
	}
	if _, err := detectFromOpener(func() (io.ReadCloser, error) { return nil, errors.New("open fail") }); err == nil {
		t.Errorf("detectFromOpener(open fail) = nil, want error")
	}
	if _, err := detectFromOpener(func() (io.ReadCloser, error) { return io.NopCloser(errReader{err: errors.New("read fail")}), nil }); err == nil {
		t.Errorf("detectFromOpener(read fail) = nil, want error")
	}
	if ct, err := detectFromOpener(func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("")), nil }); err != nil || ct != "application/octet-stream" {
		t.Errorf("detectFromOpener(empty) = (%q, %v)", ct, err)
	}
	if ct, _, err := detectFromReader(strings.NewReader("")); err != nil || ct != "application/octet-stream" {
		t.Errorf("detectFromReader(empty) = (%q, %v)", ct, err)
	}
	if _, _, err := detectFromReader(errReader{err: errors.New("sniff fail")}); err == nil {
		t.Errorf("detectFromReader(err) = nil, want error")
	}
	if esc := escapeQuoted(`a\b"c`); esc != `a\\b\"c` {
		t.Errorf("escapeQuoted = %q", esc)
	}

	// Streamed multipart upload with unknown size (-1), headers, and io.ReadCloser.
	var upOut map[string]any
	if _, err := c.doMultipart(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"up"},
		headers:      http.Header{"X-Up": []string{"1"}},
	}, uploadForm{
		fields: []uploadField{{name: "k", value: "v"}},
		files:  []UploadFile{{FieldName: "file", FileName: `a"b.txt`, Reader: io.NopCloser(strings.NewReader("streamed-content")), Size: -1}},
	}, &upOut); err != nil {
		t.Errorf("doMultipart(unknown size ReadCloser) = %v", err)
	}
	// Streamed multipart upload with reader error.
	if _, err := c.doMultipart(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"up"},
	}, uploadForm{
		files: []UploadFile{{FieldName: "file", FileName: "err.txt", Reader: errReader{err: errors.New("read err")}, ContentType: "text/plain", Size: -1}},
	}, nil); err == nil {
		t.Errorf("doMultipart(reader error) = nil, want error")
	}

	// doMultipart 2xx decode error cases (empty, bad JSON, null, trailing, body read error, auth error).
	mpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/empty":
			w.WriteHeader(http.StatusOK)
		case "/bad":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{bad`))
		case "/null":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`null`))
		case "/trailing":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"1"} extra`))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(mpSrv.Close)
	cMP, _ := NewClient(WithBaseURL(mpSrv.URL), WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))), WithEnvironment(Sandbox))
	var mpOut struct {
		// ID is a test field.
		ID string `json:"id"`
	}
	for _, seg := range []string{"empty", "bad", "null", "trailing"} {
		var de *ResponseDecodeError
		if _, err := cMP.doMultipart(t.Context(), requestOptions{method: http.MethodPost, pathSegments: []string{seg}}, uploadForm{
			fields: []uploadField{{name: "k", value: "v"}},
		}, &mpOut); !errors.As(err, &de) {
			t.Errorf("doMultipart(/%s) = %v, want ResponseDecodeError", seg, err)
		}
	}
	if _, err := cMP.doMultipart(t.Context(), requestOptions{method: http.MethodPost, pathSegments: []string{"empty"}}, uploadForm{
		fields: []uploadField{{name: "k", value: "v"}},
	}, nil); err != nil {
		t.Errorf("doMultipart(/empty, out=nil) = %v, want nil", err)
	}
	cMPBadAuth, _ := NewClient(WithBaseURL(mpSrv.URL), WithAuth(failingAuth{err: errors.New("auth fail")}), WithEnvironment(Sandbox))
	if _, err := cMPBadAuth.doMultipart(t.Context(), requestOptions{method: http.MethodPost, pathSegments: []string{"ok"}}, uploadForm{
		fields: []uploadField{{name: "k", value: "v"}},
	}, nil); err == nil {
		t.Errorf("doMultipart(auth fail) = nil, want error")
	}
	cMPBadBody, _ := NewClient(
		WithBaseURL(mpSrv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test"))),
		WithEnvironment(Sandbox),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(errReader{err: errors.New("read fail")}),
			}, nil
		})}),
	)
	var de *ResponseDecodeError
	if _, err := cMPBadBody.doMultipart(t.Context(), requestOptions{method: http.MethodPost, pathSegments: []string{"ok"}}, uploadForm{
		fields: []uploadField{{name: "k", value: "v"}},
	}, &mpOut); !errors.As(err, &de) {
		t.Errorf("doMultipart(2xx read err) = %v, want ResponseDecodeError", err)
	}
}
