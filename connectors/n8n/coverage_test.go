package n8n

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// failWriter fails on the N-th Write call (1-based) to deterministically test
// multipart write error handling.
type failWriter struct {
	// failOn is the 1-based write call index that triggers an error.
	failOn int
	// calls tracks how many Write calls have occurred.
	calls int
}

// Write returns an error once calls reaches failOn.
func (w *failWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.calls >= w.failOn {
		return 0, errors.New("write failed")
	}
	return len(p), nil
}

// TestRemainingEdgeBranchesForFullCoverage deterministically exercises edge
// cases in packages, stream, wire, retry, request, data tables, and webhooks.
func TestRemainingEdgeBranchesForFullCoverage(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 1. DataTableRowsMutationResult invalid JSON
	var mut DataTableRowsMutationResult
	if err := mut.UnmarshalJSON([]byte(`"not-bool"`)); err == nil {
		t.Fatal("expected error on invalid DataTableRowsMutationResult")
	}

	// 2. RetryPolicy validation and isRetryableError with ErrWriteResponseUnreadable
	for _, p := range []RetryPolicy{
		{MaxAttempts: 2, MinDelay: -1},
		{MaxAttempts: 2, MaxDelay: -1},
		{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second},
	} {
		if err := p.validate(); err == nil {
			t.Fatalf("expected error for %+v", p)
		}
	}
	if isRetryableError(ctx, ErrWriteResponseUnreadable) {
		t.Fatal("ErrWriteResponseUnreadable must not be retryable")
	}

	// 3. doAPI with nil CallOption & POST 307 same-origin redirect (covers req.GetBody)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/tags":
			http.Redirect(w, r, "/api/v1/tags/final", http.StatusTemporaryRedirect)
		case "/api/v1/tags/final":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"t1","name":"ok"}`))
		case "/api/v1/n8n-packages/export":
			w.Header().Set("Content-Type", "application/gzip")
			_, _ = w.Write([]byte(strings.Repeat("x", 128)))
		case "/api/v1/n8n-packages/import":
			_, _ = io.Copy(io.Discard, r.Body)
			w.Header().Set("Content-Type", "application/json")
			if r.Header.Get("X-Mode") == "huge" {
				_, _ = w.Write([]byte(strings.Repeat("a", 128)))
				return
			}
			_, _ = w.Write([]byte(`{invalid-json`))
		case "/webhook/raw-default":
			_, _ = w.Write([]byte(r.Header.Get("Content-Type")))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithHeader("X-Default", "1"),
		WithMaxResponseBytes(32),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, _, callErr := c.Tags.Create(ctx, Tag{Name: "x"}, nil); callErr == nil {
		t.Fatal("expected error for nil CallOption in doAPI")
	}
	if _, _, callErr := c.Tags.Create(ctx, Tag{Name: "x"}); !errors.Is(callErr, errRedirectBlocked) {
		t.Fatalf("POST 307 redirect err = %v, want errRedirectBlocked", callErr)
	}

	// 4. Packages Export & Import edge cases: response too large, bad JSON, auth error, Do error
	if _, _, expErr := c.Packages.Export(ctx, PackageExportRequest{}, PackageExportOptions{}); !errors.Is(expErr, ErrWriteResponseUnreadable) {
		t.Fatalf("Export too large err = %v, want ErrWriteResponseUnreadable", expErr)
	}
	if _, _, impErr := c.Packages.Import(ctx, PackageImportRequest{Package: strings.NewReader("gz")}); !errors.Is(impErr, ErrWriteResponseUnreadable) {
		t.Fatalf("Import bad JSON err = %v, want ErrWriteResponseUnreadable", impErr)
	}
	cHuge, _ := NewClient(WithBaseURL(srv.URL), WithHeader("X-Mode", "huge"), WithMaxResponseBytes(32), WithRetry(NoRetry()))
	if _, _, impErr := cHuge.Packages.Import(ctx, PackageImportRequest{Package: strings.NewReader("gz")}); !errors.Is(impErr, ErrWriteResponseUnreadable) {
		t.Fatalf("Import too large err = %v, want ErrWriteResponseUnreadable", impErr)
	}

	badAuthClient, _ := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(AuthenticatorFunc(func(context.Context, *http.Request) error {
			return errors.New("auth failed")
		})),
	)
	if _, _, authErr := badAuthClient.Packages.Export(ctx, PackageExportRequest{}, PackageExportOptions{}); authErr == nil {
		t.Fatal("expected auth error on Export")
	}
	if _, _, authErr := badAuthClient.Packages.Import(ctx, PackageImportRequest{Package: strings.NewReader("gz")}); authErr == nil {
		t.Fatal("expected auth error on Import")
	}

	// Transport failure on Export, Import, and Webhooks
	failClient, _ := NewClient(
		WithBaseURL("https://n8n.example.com"),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		})}),
		WithRetry(NoRetry()),
	)
	if _, _, txErr := failClient.Packages.Export(ctx, PackageExportRequest{}, PackageExportOptions{}); txErr == nil {
		t.Fatal("expected transport error on Export")
	}
	if _, _, txErr := failClient.Packages.Import(ctx, PackageImportRequest{Package: strings.NewReader("gz")}); txErr == nil {
		t.Fatal("expected transport error on Import")
	}
	if _, txErr := failClient.Webhooks.Call(ctx, "p", WebhookRequest{}); txErr == nil {
		t.Fatal("expected transport error on Webhooks.Call")
	}

	// 5. Webhook RawBody with default Content-Type
	if r, callErr := c.Webhooks.Call(ctx, "raw-default", WebhookRequest{RawBody: []byte("abc")}); callErr != nil || r.Text() != "application/octet-stream" {
		t.Fatalf("raw-default = (%+v, %v)", r, callErr)
	}

	// 6. idleReader & writeMultipartBody edge branches
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	irCanceled := &idleReader{r: strings.NewReader("x"), ctx: canceledCtx, idleTimeout: time.Second}
	if _, readErr := irCanceled.Read(make([]byte, 4)); !errors.Is(readErr, context.Canceled) {
		t.Fatalf("idleReader canceled = %v", readErr)
	}
	irNoTimeout := &idleReader{r: strings.NewReader("hi"), ctx: ctx, idleTimeout: 0}
	buf := make([]byte, 2)
	if n, readErr := irNoTimeout.Read(buf); readErr != nil || n != 2 {
		t.Fatalf("idleReader no timeout = (%d, %v)", n, readErr)
	}
	unblock := make(chan struct{})
	defer close(unblock)
	var cancelCalled bool
	irCtxDuringRead := &idleReader{
		r:           &blockingReader{unblock: unblock},
		ctx:         ctx,
		idleTimeout: 10 * time.Millisecond,
		onCancel:    func(error) { cancelCalled = true },
	}
	if _, readErr := irCtxDuringRead.Read(make([]byte, 1)); !errors.Is(readErr, ErrStreamIdleTimeout) || !cancelCalled {
		t.Fatalf("idleReader timeout = (%v, cancelCalled=%v)", readErr, cancelCalled)
	}
	// Context canceled mid-read
	ctx2, cancel2 := context.WithCancel(ctx)
	var cancelCalled2 bool
	irMidCancel := &idleReader{
		r:           &blockingReader{unblock: unblock},
		ctx:         ctx2,
		idleTimeout: 5 * time.Second,
		onCancel:    func(error) { cancelCalled2 = true },
	}
	go func() { cancel2() }()
	if _, readErr := irMidCancel.Read(make([]byte, 1)); !errors.Is(readErr, context.Canceled) || !cancelCalled2 {
		t.Fatalf("idleReader mid-cancel = (%v, cancelCalled2=%v)", readErr, cancelCalled2)
	}

	// writeMultipartBody deterministic error paths (WriteField, CreatePart, io.Copy)
	if mpErr := writeMultipartBody(ctx, multipart.NewWriter(&failWriter{failOn: 1}), map[string]string{"k": "v"}, nil, nil, time.Second, nil); mpErr == nil {
		t.Fatal("expected WriteField error")
	}
	if mpErr := writeMultipartBody(ctx, multipart.NewWriter(&failWriter{failOn: 1}), nil, []MultipartFile{{FieldName: "f", FileName: "a.bin", Reader: strings.NewReader("x")}}, []string{"application/octet-stream"}, time.Second, nil); mpErr == nil {
		t.Fatal("expected CreatePart error")
	}
	if mpErr := writeMultipartBody(ctx, multipart.NewWriter(&bytes.Buffer{}), nil, []MultipartFile{{FieldName: "f", FileName: "a.bin", Reader: errReader{}}}, []string{"application/octet-stream"}, time.Second, nil); mpErr == nil {
		t.Fatal("expected io.Copy error")
	}

	// 7. wire.go edge branches (recursive type, uint, float, map/slice/ptr/zero, PII in nested map/struct)
	type recNode struct {
		Next *recNode `json:"next,omitempty"`
		Sec  Secret   `json:"sec,omitzero"`
	}
	type wireEdge struct {
		U      uint           `json:"u,omitempty"`
		F      float64        `json:"f,omitempty"`
		B      bool           `json:"b,omitempty"`
		Sec    Secret         `json:"sec,omitzero"`
		NilMap map[string]any `json:"nilMap,omitempty"`
		NilSlc []Secret       `json:"nilSlc,omitempty"`
		Arr    [1]int         `json:"arr,omitempty"`
		Empty  string         `json:"empty,omitempty"`
		Rec    *recNode       `json:"rec,omitempty"`
	}
	if _, _, encErr := encodeRequestBody(wireEdge{Rec: &recNode{Sec: NewSecret("rec_secret_123")}}); encErr != nil {
		t.Fatalf("encodeRequestBody(wireEdge): %v", encErr)
	}
	// Non-secret struct (no any/interface) exercises collectPersonalData fully
	type plainNoAny struct {
		When    time.Time         `json:"when"`
		Email   *string           `json:"email"`
		NilMail *string           `json:"nilMail"`
		Items   []string          `json:"items"`
		Meta    map[string]string `json:"meta"`
		Ignore  string            `json:"-"`
		NoTag   string
		priv    string
	}
	em := "pii@example.com"
	_, secs, err := encodeRequestBody(plainNoAny{
		When:   time.Now(),
		Email:  &em,
		Items:  []string{"a"},
		Meta:   map[string]string{"firstName": "Maria", "other": "v"},
		Ignore: "ignored",
		NoTag:  "x",
		priv:   "x",
	})
	if _, _, encErr := encodeRequestBody(plainNoAny{Email: nil}); encErr != nil {
		t.Fatalf("encodeRequestBody(plainNoAny nil email): %v", encErr)
	}
	if err != nil || len(secs) != 2 {
		t.Fatalf("encodeRequestBody(plainNoAny) = (%v, %v)", secs, err)
	}
	// Struct with Secret + omitzero non-zeroer + array of Secret + no json tag
	type secExtra struct {
		Sec   Secret `json:"sec,omitzero"`
		Label string `json:"label,omitzero"`
		NoTag string
		Arr   [1]Secret `json:"arr"`
	}
	if _, _, encErr := encodeRequestBody(secExtra{Sec: NewSecret("s123456"), Arr: [1]Secret{NewSecret("s789012")}}); encErr != nil {
		t.Fatalf("encodeRequestBody(secExtra): %v", encErr)
	}
	// Direct helper checks for reflect invalid/nil/interface edge cases
	var s []string
	if prepareWireValue(reflect.Value{}, &s) != nil {
		t.Fatal("invalid reflect.Value must return nil")
	}
	collectPersonalData(reflect.Value{}, &s)
	var nilAny any
	collectPersonalData(reflect.ValueOf(&nilAny).Elem(), &s)
	var nilMap map[string]Secret
	if prepareWireValue(reflect.ValueOf(nilMap), &s) != nil {
		t.Fatal("nil map must return nil")
	}
	var nilSlc []Secret
	if prepareWireValue(reflect.ValueOf(nilSlc), &s) != nil {
		t.Fatal("nil slice must return nil")
	}
	if !isEmptyForJSON(reflect.ValueOf(uint(0))) || !isEmptyForJSON(reflect.ValueOf(float64(0))) || isEmptyForJSON(reflect.ValueOf(struct{}{})) {
		t.Fatal("isEmptyForJSON edge checks failed")
	}
}

// errReader always returns an error on Read.
type errReader struct{}

// Read always fails.
func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}
