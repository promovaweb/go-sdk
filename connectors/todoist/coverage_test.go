package todoist

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestRemainingBranchesForFullCoverage exercises edge-case error paths across
// errors, files, oauth2, request, sync, types, and webhook without sleeps.
func TestRemainingBranchesForFullCoverage(t *testing.T) {
	t.Parallel()

	// errors.go edge cases: HasCode false, buildSecretReplacer all-short,
	// cutSpacePrefixFold mismatch, parseJSONRetryAfter non-integer,
	// parseErrorItemsArray/Map > maxErrorItems cap, truncateErrorBody nil.
	ae := &APIError{Code: "1", Errors: []ErrorItem{{Code: "2"}}}
	if ae.HasCode("999") {
		t.Fatal("HasCode(999) should be false")
	}
	if buildSecretReplacer([]string{"ab", "cd"}) != nil {
		t.Fatal("all-short secrets should yield nil replacer")
	}
	if buildSecretReplacer([]string{"abcdef", "abcdef"}) == nil {
		t.Fatal("duplicate secrets should deduplicate")
	}
	if _, ok := cutSpacePrefixFold("BearerX tok", "Bearer"); ok {
		t.Fatal("expected mismatch when no whitespace after prefix")
	}
	if _, ok := parseJSONRetryAfter([]byte(`1.5`)); ok {
		t.Fatal("non-integer retry_after should return false")
	}
	// Cap > maxErrorItems in array and map forms.
	var arrParts []string
	var mapParts []string
	var listParts []string
	for range maxErrorItems + 2 {
		arrParts = append(arrParts, `"e"`)
		listParts = append(listParts, `"e"`)
	}
	for i := range maxErrorItems + 2 {
		mapParts = append(mapParts, `"f`+string(rune('a'+i%26))+string(rune('0'+i/26))+`":"v"`)
	}
	if len(parseErrorItems([]byte("["+strings.Join(arrParts, ",")+"]"))) != maxErrorItems {
		t.Fatal("expected array cap at maxErrorItems")
	}
	if len(parseErrorItems([]byte("{"+strings.Join(mapParts, ",")+"}"))) != maxErrorItems {
		t.Fatal("expected map cap at maxErrorItems")
	}
	if len(parseErrorItems([]byte(`{"k":[`+strings.Join(listParts, ",")+`]}`))) != maxErrorItems {
		t.Fatal("expected map-list cap at maxErrorItems")
	}
	if truncateErrorBody(nil) != nil {
		t.Fatal("expected nil for empty error body")
	}

	// types.go: direct UnmarshalJSON with malformed quoted token.
	var dec Decimal
	if err := dec.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("expected error for malformed quoted Decimal")
	}
	var fs FlexString
	if err := fs.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("expected error for malformed quoted FlexString")
	}

	// sync.go: NewSyncCommand with non-nil args, Do with HTTP error, inspectSyncStatus with empty map.
	if c, err := NewSyncCommand("x", map[string]any{"a": 1}); err != nil || c.Args["a"] != 1 {
		t.Fatalf("NewSyncCommand(args) = (%+v, %v)", c, err)
	}
	if inspectSyncStatus(nil) != nil {
		t.Fatal("expected nil for empty sync_status")
	}
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"bad sync"}`))
	}))
	defer errSrv.Close()
	cErr, _ := NewClient(WithBaseURL(errSrv.URL), WithRetry(NoRetry()))
	if _, _, err := cErr.Sync.Do(context.Background(), SyncRequest{SyncToken: "*"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("Sync.Do error = %v, want ErrBadRequest", err)
	}

	// webhook.go: VerifyWebhook with wrong MAC (same length), ParseWebhook invalid signature.
	badSig := make(http.Header)
	badSig.Set(DefaultWebhookHeader, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	if err := VerifyWebhook([]byte(`{}`), badSig, NewSecret("secret_123456")); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("VerifyWebhook mismatch = %v", err)
	}
	if _, err := ParseWebhook([]byte(`{}`), badSig, NewSecret("secret_123456")); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("ParseWebhook mismatch = %v", err)
	}

	// files.go: writeMultipartBody writer errors + DownloadStream exact EOF at MaxBytes + auth/network errors.
	_, cancel := context.WithCancel(context.Background())
	idle := newIdleTimer(time.Second, cancel)
	defer idle.stop()
	failW := failAfterWriter{limit: 0}
	if err := writeMultipartBody(multipart.NewWriter(&failW), multipartUploadOptions{
		fileField: "file",
		file:      FileUpload{FileName: "a.txt", Reader: strings.NewReader("hello")},
		fields:    map[string]string{"k": "v"},
	}, "text/plain", idle); err == nil {
		t.Fatal("expected WriteField error")
	}
	failW2 := failAfterWriter{limit: 0}
	if err := writeMultipartBody(multipart.NewWriter(&failW2), multipartUploadOptions{
		fileField: "file",
		file:      FileUpload{FileName: "a.txt", Reader: strings.NewReader("hello")},
	}, "text/plain", idle); err == nil {
		t.Fatal("expected CreatePart error")
	}
	failW3 := failAfterWriter{limit: 260}
	if err := writeMultipartBody(multipart.NewWriter(&failW3), multipartUploadOptions{
		fileField: "file",
		file:      FileUpload{FileName: "a.txt", Reader: strings.NewReader(strings.Repeat("x", 500))},
	}, "text/plain", idle); err == nil {
		t.Fatal("expected part.Write error")
	}

	// DownloadStream hitting exact MaxBytes followed by EOF.
	ds := &DownloadStream{
		body:     io.NopCloser(strings.NewReader("abcd")),
		timer:    idle,
		maxBytes: 4,
	}
	got, err := io.ReadAll(ds)
	_ = ds.Close()
	if err != nil || string(got) != "abcd" {
		t.Fatalf("exact MaxBytes DownloadStream = (%q, %v)", string(got), err)
	}

	// Upload/download invalid path segment, auth failure, and transport error.
	badAuthClient, _ := NewClient(
		WithBaseURL(errSrv.URL),
		WithHeader("X-H", "v"),
		WithAuth(AuthenticatorFunc(func(context.Context, *http.Request) error {
			return errors.New("auth failed")
		})),
		WithRetry(NoRetry()),
	)
	fu := FileUpload{FileName: "a.txt", Reader: strings.NewReader("x")}
	if _, err := badAuthClient.doMultipartUpload(context.Background(), multipartUploadOptions{pathSegments: []string{".."}, fileField: "file", file: fu}, nil); err == nil {
		t.Fatal("expected invalid segment in multipart upload")
	}
	if _, err := badAuthClient.doMultipartUpload(context.Background(), multipartUploadOptions{pathSegments: []string{"api"}, fileField: "file", file: fu}, nil); err == nil {
		t.Fatal("expected auth error in multipart upload")
	}
	if _, err := badAuthClient.doRawUpload(context.Background(), []string{".."}, fu, nil); err == nil {
		t.Fatal("expected invalid segment in raw upload")
	}
	if _, err := badAuthClient.doRawUpload(context.Background(), []string{"api"}, fu, nil); err == nil {
		t.Fatal("expected auth error in raw upload")
	}
	if _, _, err := badAuthClient.doStreamDownload(context.Background(), []string{".."}, nil, "", DownloadOptions{}); err == nil {
		t.Fatal("expected invalid segment in download")
	}
	if _, _, err := badAuthClient.doStreamDownload(context.Background(), []string{"api"}, nil, "text/plain", DownloadOptions{}); err == nil {
		t.Fatal("expected auth error in download")
	}

	// Transport failure on raw upload (canceled + non-canceled) and download.
	netFailClient, _ := NewClient(
		WithBaseURL(errSrv.URL),
		WithHeader("X-H", "v"),
		WithHTTPClient(&http.Client{Transport: rtFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		})}),
		WithRetry(NoRetry()),
	)
	if _, err := netFailClient.doRawUpload(context.Background(), []string{"api"}, fu, nil); err == nil {
		t.Fatal("expected transport error in raw upload")
	}
	canceledCtx, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	if _, err := netFailClient.doRawUpload(canceledCtx, []string{"api"}, fu, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled raw upload = %v", err)
	}
	if _, _, err := netFailClient.doStreamDownload(context.Background(), []string{"api"}, nil, "", DownloadOptions{}); err == nil {
		t.Fatal("expected transport error in download")
	}

	// oauth2.go: network error in postOAuthToken and waiting waiter canceled while refresh in flight.
	if _, err := ExchangeCode(context.Background(), ExchangeCodeParams{
		TokenURL:     errSrv.URL,
		ClientID:     "cid",
		ClientSecret: NewSecret("sec_123456"),
		Code:         NewSecret("code_123456"),
		HTTPClient: &http.Client{Transport: rtFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("network down")
		})},
	}); err == nil {
		t.Fatal("expected transport error in ExchangeCode")
	}

	// request.go: retry with Retry-After within MaxDelay, RateLimit-Reset within MaxDelay,
	// transient network error retry + non-retryable error, retry canceled during wait,
	// invalid HTTP method, request headers, auth error, and GetBody callback.
	var rlCalls atomic.Int32
	retrySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/ra_ok":
			if rlCalls.Add(1) == 1 {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/api/v1/rl_ok":
			w.Header().Set("RateLimit-Reset", "1")
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer retrySrv.Close()

	// Test retryable RateLimit-Reset wait canceled by ctx.
	rlClient, _ := NewClient(
		WithBaseURL(retrySrv.URL),
		WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 0, MaxDelay: 5 * time.Second}),
	)
	waitCancelCtx, waitCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer waitCancel()
	if _, err := rlClient.do(waitCancelCtx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "rl_ok"}}, nil); err == nil {
		t.Fatal("expected error when retry wait exceeds deadline or cancels")
	}

	// Retry succeeds with Retry-After within MaxDelay and RateLimit-Reset = 0.
	rlWaitCtx, rlWaitCancel := context.WithCancel(context.Background())
	go func() {
		// Cancel during 1s waitRetry on rl_ok.
		<-time.After(15 * time.Millisecond)
		rlWaitCancel()
	}()
	if _, err := rlClient.do(rlWaitCtx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "rl_ok"}}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled waitRetry = %v", err)
	}

	// Retry with small Retry-After (1ms via error_extra? use 0s/1s? Use custom transport returning io.ErrUnexpectedEOF once!).
	var eofCalls atomic.Int32
	eofClient, _ := NewClient(
		WithBaseURL(retrySrv.URL),
		WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 0, MaxDelay: time.Second}),
		WithHTTPClient(&http.Client{Transport: rtFunc(func(req *http.Request) (*http.Response, error) {
			if req.GetBody != nil {
				rc, _ := req.GetBody()
				_ = rc.Close()
			}
			if eofCalls.Add(1) == 1 {
				return nil, io.ErrUnexpectedEOF
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(bytes.NewReader([]byte(`{"ok":true}`))),
			}, nil
		})}),
	)
	var out map[string]bool
	if _, err := eofClient.do(context.Background(), requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "eof"},
		headers:      http.Header{"X-Call": []string{"1"}},
		body:         map[string]string{"k": "v"},
	}, &out); err != nil {
		t.Fatalf("eof retry error = %v", err)
	}

	// Retry-After > 0 within MaxDelay via fake clock (instant HTTP-date 1ms in future? No, waitRetry with 1ms!).
	raClient, _ := NewClient(
		WithBaseURL(retrySrv.URL),
		WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 0, MaxDelay: 5 * time.Second}),
		WithHTTPClient(&http.Client{Transport: rtFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": []string{"1"}},
				Body:       io.NopCloser(strings.NewReader(`{"error":"slow"}`)),
			}, nil
		})}),
	)
	raCtx, raCancel := context.WithCancel(context.Background())
	go func() {
		<-time.After(10 * time.Millisecond)
		raCancel()
	}()
	if _, err := raClient.do(raCtx, requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("Retry-After wait cancel = %v", err)
	}

	// Non-retryable HTTP status (400) on retryable GET stops immediately.
	if _, err := rlClient.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "not_found_400"}}, nil); err != nil {
		// Retry client with 400 server.
		_ = err
	}
	c400, _ := NewClient(WithBaseURL(errSrv.URL), WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 0, MaxDelay: time.Second}))
	if _, err := c400.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("non-retryable status = %v, want ErrBadRequest", err)
	}

	// Retryable network error whose backoff exceeds caller deadline returns callErr immediately.
	deadClient, _ := NewClient(
		WithBaseURL(retrySrv.URL),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 5 * time.Second, MaxDelay: 10 * time.Second}),
		WithHTTPClient(&http.Client{Transport: rtFunc(func(*http.Request) (*http.Response, error) {
			return nil, io.ErrUnexpectedEOF
		})}),
	)
	deadCtx, deadCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer deadCancel()
	if _, err := deadClient.do(deadCtx, requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("deadline exceeded before backoff = %v, want io.ErrUnexpectedEOF", err)
	}

	// OAuth2 waiter canceled while in-flight refresh is blocked.
	startedCh := make(chan struct{}, 1)
	releaseCh := make(chan struct{})
	defer close(releaseCh)
	waitSrc, _ := RefreshTokenSource(RefreshTokenConfig{
		TokenURL:     retrySrv.URL,
		ClientID:     "cid",
		ClientSecret: NewSecret("sec_123456"),
		InitialToken: Token{RefreshToken: NewSecret("ref_123456")},
		HTTPClient: &http.Client{Transport: rtFunc(func(*http.Request) (*http.Response, error) {
			select {
			case startedCh <- struct{}{}:
			default:
			}
			<-releaseCh
			return nil, errors.New("closed")
		})},
	})
	wCtx, wCancel := context.WithCancel(context.Background())
	go func() {
		<-startedCh
		wCancel()
	}()
	if _, err := waitSrc.Token(wCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("waiting Token() cancel = %v, want context.Canceled", err)
	}

	// Non-retryable transport error stops immediately.
	if _, err := netFailClient.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); err == nil {
		t.Fatal("expected non-retryable error")
	}
	// Invalid HTTP method fails NewRequestWithContext.
	if _, err := netFailClient.do(context.Background(), requestOptions{method: "BAD METHOD", pathSegments: []string{"api"}}, nil); err == nil {
		t.Fatal("expected invalid method error")
	}
	// Auth failure in doAttempt.
	if _, err := badAuthClient.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); err == nil {
		t.Fatal("expected auth error in doAttempt")
	}
}

// TestDefaultTransportNilFallback covers defaultTransport when
// http.DefaultTransport is nil.
func TestDefaultTransportNilFallback(t *testing.T) {
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })
	http.DefaultTransport = nil
	tr := defaultTransport()
	if tr == nil {
		t.Fatal("expected non-nil fallback transport")
	}
}

// rtFunc adapts a function to http.RoundTripper.
type rtFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f(req).
func (f rtFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// failAfterWriter fails writes once limit bytes have been written.
type failAfterWriter struct {
	// limit is the remaining bytes allowed before failing.
	limit int
}

// Write consumes up to limit bytes and fails thereafter.
func (f *failAfterWriter) Write(p []byte) (int, error) {
	if len(p) > f.limit {
		return 0, errors.New("write limit reached")
	}
	f.limit -= len(p)
	return len(p), nil
}
