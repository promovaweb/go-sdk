package asaas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// blockingReadCloser blocks Read until Close is called.
type blockingReadCloser struct {
	// closed is closed when Close is invoked to unblock Read.
	closed chan struct{}
}

// Read blocks until Close is invoked, then returns io.ErrClosedPipe.
func (b *blockingReadCloser) Read(_ []byte) (int, error) {
	<-b.closed
	return 0, io.ErrClosedPipe
}

// Close unblocks any pending Read.
func (b *blockingReadCloser) Close() error {
	select {
	case <-b.closed:
	default:
		close(b.closed)
	}
	return nil
}

// TestCreditCardNilHolderConversion verifies that converting a nil card holder
// returns nil without panicking.
func TestCreditCardNilHolderConversion(t *testing.T) {
	t.Parallel()
	if got := toWirePaymentCardHolder(nil); got != nil {
		t.Fatalf("toWirePaymentCardHolder(nil) = %#v, want nil", got)
	}
}

// TestDateAddMonthsNegativeYearBoundary verifies that subtracting months past
// year 1 returns the zero Date.
func TestDateAddMonthsNegativeYearBoundary(t *testing.T) {
	t.Parallel()
	d := Date{year: 1, month: time.January, day: 15}
	if got := d.AddMonths(-13); got.IsValid() {
		t.Fatalf("Date{1,1,15}.AddMonths(-13) = %v, want invalid zero Date", got)
	}
}

// TestErrorRedactionDelimitersAndConflictSentinel verifies API key delimiter
// termination and ErrConflict matching.
func TestErrorRedactionDelimitersAndConflictSentinel(t *testing.T) {
	t.Parallel()

	if !errors.Is(&APIError{StatusCode: http.StatusConflict}, ErrConflict) {
		t.Fatal("expected HTTP 409 APIError to match ErrConflict")
	}
	if errors.Is(&APIError{StatusCode: http.StatusConflict}, errors.New("unrelated")) {
		t.Fatal("expected APIError not to match unrelated error")
	}
	msg := `failed with "$aact_prod_secret1234567890"; retry later`
	redacted := maskAPIKeys(msg)
	if strings.Contains(redacted, "secret1234567890") {
		t.Fatalf("API key leaked before delimiter: %q", redacted)
	}
	if !strings.HasSuffix(redacted, `"; retry later`) {
		t.Fatalf("delimiter suffix altered: %q", redacted)
	}
}

// TestMoneyRejectsSignOnlyText verifies that standalone "+" or "-" is rejected
// as an invalid monetary amount.
func TestMoneyRejectsSignOnlyText(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"+", "-"} {
		if _, err := ParseMoney(raw, BRL); !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("ParseMoney(%q) err = %v, want ErrInvalidAmount", raw, err)
		}
	}
}

// TestAccountDocumentResponsibleInvalidType verifies that malformed JSON or a
// non-string, non-array "type" field returns a JSON unmarshal error.
func TestAccountDocumentResponsibleInvalidType(t *testing.T) {
	t.Parallel()
	var resp AccountDocumentResponsible
	if err := resp.UnmarshalJSON([]byte(`{invalid`)); err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
	if err := json.Unmarshal([]byte(`{"name":"Ana","type":123}`), &resp); err == nil {
		t.Fatal("expected error for numeric responsible type, got nil")
	}
}

// TestWebhookParseRequestNilBody verifies that nil requests, nil bodies, and
// unreadable bodies are rejected cleanly.
func TestWebhookParseRequestNilBody(t *testing.T) {
	t.Parallel()
	secret := NewSecret("whsec_nil_body_test_token_123456")
	verifier, err := NewWebhookVerifier(secret)
	if err != nil {
		t.Fatalf("NewWebhookVerifier: %v", err)
	}
	if _, _, err := verifier.ParseRequest(nil); !errors.Is(err, ErrInvalidWebhookToken) {
		t.Fatalf("ParseRequest(nil) err = %v, want ErrInvalidWebhookToken", err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/asaas", nil)
	req.Body = nil
	req.Header.Set(WebhookTokenHeader, secret.Reveal())
	if _, _, err := verifier.ParseRequest(req); err == nil {
		t.Fatal("expected error for nil webhook request body, got nil")
	}

	readBoom := errors.New("broken body stream")
	req2 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/asaas", nil)
	req2.Body = io.NopCloser(errReader{err: readBoom})
	req2.Header.Set(WebhookTokenHeader, secret.Reveal())
	if _, _, err := verifier.ParseRequest(req2); !errors.Is(err, readBoom) {
		t.Fatalf("unreadable body err = %v, want %v", err, readBoom)
	}
}

// TestPaymentBookSaveStreamErrors verifies that Installments.SavePaymentBook
// and Subscriptions.SavePaymentBook propagate stream request errors.
func TestPaymentBookSaveStreamErrors(t *testing.T) {
	t.Parallel()

	client, err := NewClient(
		WithBaseURL("http://127.0.0.1:1"),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_test_key_for_stream_errors"))),
		WithEnvironment(Sandbox),
		WithApplicationName("asaas-test/1.0"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	dest := filepath.Join(t.TempDir(), "book.pdf")
	if _, _, err := client.Installments.SavePaymentBook(canceled, "inst_1", InstallmentPaymentBookOptions{}, dest); err == nil {
		t.Fatal("expected Installments.SavePaymentBook error on canceled context")
	}
	if _, _, err := client.Subscriptions.SavePaymentBook(canceled, "sub_1", SubscriptionPaymentBookOptions{}, dest); err == nil {
		t.Fatal("expected Subscriptions.SavePaymentBook error on canceled context")
	}
}

// TestRetryStopsWhenNetworkBackoffExceedsDeadline verifies that a retryable
// network failure returns immediately when the next backoff would exceed the
// caller's context deadline.
func TestRetryStopsWhenNetworkBackoffExceedsDeadline(t *testing.T) {
	t.Parallel()

	netErr := errors.New("connection reset by peer")
	rt := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return nil, netErr
	})
	client, err := NewClient(
		WithBaseURL("https://api.example.com"),
		WithAuth(APIKeyAuth(NewSecret("$aact_prod_retry_deadline_test_key"))),
		WithHTTPClient(&http.Client{Transport: rt}),
		WithRetry(RetryPolicy{
			MaxAttempts: 3,
			MinDelay:    10 * time.Second,
			MaxDelay:    10 * time.Second,
		}),
		WithApplicationName("asaas-test/1.0"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	_, _, err = client.Customers.Get(ctx, "cus_123")
	if !errors.Is(err, netErr) {
		t.Fatalf("err = %v, want wrapped %v", err, netErr)
	}
}

// TestDefaultTransportFallbackWhenNonStandard verifies that defaultTransport
// returns a fresh *http.Transport when http.DefaultTransport is replaced by a
// custom RoundTripper.
func TestDefaultTransportFallbackWhenNonStandard(t *testing.T) {
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })

	http.DefaultTransport = roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return nil, errors.New("unused")
	})
	tr := defaultTransport()
	if _, ok := tr.(*http.Transport); !ok {
		t.Fatalf("defaultTransport() = %T, want *http.Transport", tr)
	}
}

// TestBRLPayloadValidationContainers verifies recursive BRL currency checks
// across invalid reflect values, slices, and maps.
func TestBRLPayloadValidationContainers(t *testing.T) {
	t.Parallel()

	if err := validateBRLValue(reflect.Value{}); err != nil {
		t.Fatalf("validateBRLValue(zero) = %v, want nil", err)
	}
	usd, err := ParseMoney("10.00", Currency("USD"))
	if err != nil {
		t.Fatalf("ParseMoney USD: %v", err)
	}
	if err := validateBRLPayload([]Money{usd}); !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("slice err = %v, want ErrCurrencyMismatch", err)
	}
	if err := validateBRLPayload(map[string]Money{"amount": usd}); !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("map err = %v, want ErrCurrencyMismatch", err)
	}
}

// TestMultipartResponseValidationAndLimits verifies doMultipart error paths
// for invalid upload forms, oversized responses, and missing resource IDs.
func TestMultipartResponseValidationAndLimits(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/oversized":
			_, _ = w.Write([]byte(`{"data":"` + strings.Repeat("a", 2048) + `"}`))
		case "/missing-id":
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	client, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyAuth(NewSecret("$aact_hmlg_multipart_test_key_12345"))),
		WithEnvironment(Sandbox),
		WithMaxResponseBytes(128),
		WithApplicationName("asaas-test/1.0"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Invalid upload form (missing file source).
	_, err = client.doMultipart(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"oversized"},
	}, uploadForm{
		files: []UploadFile{{FileName: "empty.txt"}},
	}, nil)
	if !errors.Is(err, ErrMissingFileSource) {
		t.Fatalf("invalid form err = %v, want ErrMissingFileSource", err)
	}

	// Oversized 2xx response body.
	validForm := func() uploadForm {
		return uploadForm{
			files: []UploadFile{{
				FieldName:   "file",
				FileName:    "doc.txt",
				ContentType: "text/plain",
				Size:        5,
				Reader:      strings.NewReader("hello"),
			}},
		}
	}
	var out map[string]any
	_, err = client.doMultipart(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"oversized"},
	}, validForm(), &out)
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("oversized err = %v, want ErrResponseTooLarge", err)
	}

	// 2xx response missing required resource ID.
	var customer Customer
	_, err = client.doMultipart(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"missing-id"},
	}, validForm(), &customer)
	var decErr *ResponseDecodeError
	if !errors.As(err, &decErr) {
		t.Fatalf("missing id err = %v, want *ResponseDecodeError", err)
	}
}

// TestJSONErrorParsingEdgeShapes verifies tolerant parsing of unusual error
// payloads, trailing malformed tokens, and item count caps.
func TestJSONErrorParsingEdgeShapes(t *testing.T) {
	t.Parallel()

	if err := decodeJSON(strings.NewReader(`{"id":"1"} {"id":"2"}`), &map[string]any{}); err == nil {
		t.Fatal("expected trailing JSON value error, got nil")
	}
	if err := decodeJSON(strings.NewReader(`{"id":"1"} {broken`), &map[string]any{}); err == nil {
		t.Fatal("expected trailing malformed JSON error, got nil")
	}
	if s := parseJSONString(json.RawMessage(`"unterminated`)); s != "" {
		t.Fatalf("parseJSONString(unterminated) = %q, want empty", s)
	}

	// Non-object, non-string "error" field is ignored gracefully.
	apiErr := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"error":123}`), "req_1", time.Now())
	if apiErr.Code != "" {
		t.Fatalf("numeric error field produced Code=%q", apiErr.Code)
	}

	// Array with non-object entry and empty object entry yields no items.
	if items := parseErrorItems(json.RawMessage(`[123, {}]`)); items != nil {
		t.Fatalf("parseErrorItems([123, {}]) = %#v, want nil", items)
	}

	// Map with empty array yields no items.
	if items := parseErrorItems(json.RawMessage(`{"field":[]}`)); items != nil {
		t.Fatalf("parseErrorItems(empty map array) = %#v, want nil", items)
	}

	// Map with more than maxErrorItems keys caps output at maxErrorItems.
	var manyKeys strings.Builder
	manyKeys.WriteByte('{')
	for i := range maxErrorItems + 5 {
		if i > 0 {
			manyKeys.WriteByte(',')
		}
		fmt.Fprintf(&manyKeys, `"k%03d":"err"`, i)
	}
	manyKeys.WriteByte('}')
	if items := parseErrorItems(json.RawMessage(manyKeys.String())); len(items) != maxErrorItems {
		t.Fatalf("many-keys items = %d, want %d", len(items), maxErrorItems)
	}

	// Single field with more than maxErrorItems array entries caps output.
	var manyVals strings.Builder
	manyVals.WriteString(`{"field":[`)
	for i := range maxErrorItems + 5 {
		if i > 0 {
			manyVals.WriteByte(',')
		}
		fmt.Fprintf(&manyVals, `"err %d"`, i)
	}
	manyVals.WriteString(`]}`)
	if items := parseErrorItems(json.RawMessage(manyVals.String())); len(items) != maxErrorItems {
		t.Fatalf("many-vals items = %d, want %d", len(items), maxErrorItems)
	}
}

// TestDownloadFileErrorPaths exercises saveDownloadToFile, commitExclusiveFile,
// copyFileContents, and copyBounded failure modes deterministically across OSes.
func TestDownloadFileErrorPaths(t *testing.T) {
	t.Parallel()

	newResp := func(body io.ReadCloser) *http.Response {
		return &http.Response{
			StatusCode:    http.StatusOK,
			Header:        make(http.Header),
			Body:          body,
			ContentLength: -1,
		}
	}

	// Canceled context before download starts.
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	dir := t.TempDir()
	resp1 := newResp(io.NopCloser(strings.NewReader("x")))
	defer func() { _ = resp1.Body.Close() }()
	_, err := saveDownloadToFile(canceled, resp1, filepath.Join(dir, "a.pdf"), DownloadOptions{}, time.Now)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled ctx err = %v, want context.Canceled", err)
	}

	// Stat error other than os.ErrNotExist.
	statBoom := errors.New("stat failure")
	statFailFS := defaultDownloadFS()
	statFailFS.stat = func(_ string) (os.FileInfo, error) { return nil, statBoom }
	resp2 := newResp(io.NopCloser(strings.NewReader("x")))
	defer func() { _ = resp2.Body.Close() }()
	_, err = saveDownloadToFileWithFS(t.Context(), resp2, filepath.Join(dir, "b.pdf"), DownloadOptions{}, time.Now, statFailFS)
	if !errors.Is(err, statBoom) {
		t.Fatalf("stat error = %v, want %v", err, statBoom)
	}

	// copyBounded fails during stream (cleans up temp file).
	readBoom := errors.New("stream broken")
	resp3 := newResp(io.NopCloser(errReader{err: readBoom}))
	defer func() { _ = resp3.Body.Close() }()
	_, err = saveDownloadToFile(t.Context(), resp3, filepath.Join(dir, "c.pdf"), DownloadOptions{}, time.Now)
	if !errors.Is(err, readBoom) {
		t.Fatalf("copyBounded error = %v, want %v", err, readBoom)
	}

	// Temp file close error.
	closeBoom := errors.New("close failed")
	closeFailFS := defaultDownloadFS()
	closeFailFS.close = func(c io.Closer) error {
		_ = c.Close()
		return closeBoom
	}
	resp4 := newResp(io.NopCloser(strings.NewReader("pdf")))
	defer func() { _ = resp4.Body.Close() }()
	_, err = saveDownloadToFileWithFS(t.Context(), resp4, filepath.Join(dir, "d.pdf"), DownloadOptions{}, time.Now, closeFailFS)
	if !errors.Is(err, closeBoom) {
		t.Fatalf("temp close error = %v, want %v", err, closeBoom)
	}

	// Exclusive commit fails when dest is created after stat.
	raceDest := filepath.Join(dir, "race.pdf")
	raceFS := defaultDownloadFS()
	raceFS.stat = func(_ string) (os.FileInfo, error) { return nil, os.ErrNotExist }
	if werr := os.WriteFile(raceDest, []byte("existing"), 0o600); werr != nil {
		t.Fatalf("WriteFile: %v", werr)
	}
	resp5 := newResp(io.NopCloser(strings.NewReader("pdf")))
	defer func() { _ = resp5.Body.Close() }()
	_, err = saveDownloadToFileWithFS(t.Context(), resp5, raceDest, DownloadOptions{}, time.Now, raceFS)
	if !errors.Is(err, ErrFileExists) {
		t.Fatalf("exclusive race err = %v, want ErrFileExists", err)
	}

	// Overwrite rename fails when destination is a non-empty directory.
	nonEmptyDir := filepath.Join(dir, "nonempty")
	if merr := os.Mkdir(nonEmptyDir, 0o700); merr != nil {
		t.Fatalf("Mkdir: %v", merr)
	}
	if werr := os.WriteFile(filepath.Join(nonEmptyDir, "keep"), []byte("1"), 0o600); werr != nil {
		t.Fatalf("WriteFile: %v", werr)
	}
	resp6 := newResp(io.NopCloser(strings.NewReader("pdf")))
	defer func() { _ = resp6.Body.Close() }()
	_, err = saveDownloadToFile(t.Context(), resp6, nonEmptyDir, DownloadOptions{Overwrite: true}, time.Now)
	if err == nil {
		t.Fatal("expected rename error into non-empty directory, got nil")
	}

	// commitExclusiveFile: context canceled when linkFn fails.
	ctx2, cancel2 := context.WithCancel(t.Context())
	err = commitExclusiveFile(ctx2, filepath.Join(dir, "tmp"), filepath.Join(dir, "dst"), func(_, _ string) error {
		cancel2()
		return errors.New("hard links unsupported")
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("commitExclusiveFile canceled err = %v, want context.Canceled", err)
	}

	// commitExclusiveFile: missing temp file on fallback copy.
	err = commitExclusiveFile(t.Context(), filepath.Join(dir, "does-not-exist"), filepath.Join(dir, "dst2"), func(_, _ string) error {
		return errors.New("hard links unsupported")
	})
	if err == nil {
		t.Fatal("expected open temp file error, got nil")
	}

	// commitExclusiveFile: destination already exists on O_CREATE|O_EXCL fallback.
	tmpFile := filepath.Join(dir, "src.tmp")
	if werr := os.WriteFile(tmpFile, []byte("hello"), 0o600); werr != nil {
		t.Fatalf("WriteFile tmp: %v", werr)
	}
	existingDest := filepath.Join(dir, "exists.pdf")
	if werr := os.WriteFile(existingDest, []byte("old"), 0o600); werr != nil {
		t.Fatalf("WriteFile existing: %v", werr)
	}
	err = commitExclusiveFile(t.Context(), tmpFile, existingDest, func(_, _ string) error {
		return errors.New("hard links unsupported")
	})
	if !errors.Is(err, ErrFileExists) {
		t.Fatalf("fallback O_EXCL err = %v, want ErrFileExists", err)
	}

	// commitExclusiveFile: OpenFile fails with non-ErrExist error (missing dir).
	err = commitExclusiveFile(t.Context(), tmpFile, filepath.Join(dir, "missing-dir", "out.pdf"), func(_, _ string) error {
		return errors.New("hard links unsupported")
	})
	if err == nil || errors.Is(err, ErrFileExists) {
		t.Fatalf("missing dir OpenFile err = %v, want non-ErrFileExists error", err)
	}

	// commitExclusiveFile: copy error removes partial destination file.
	copyFailBoom := errors.New("copy interrupted")
	copyFailFS := defaultDownloadFS()
	copyFailFS.copy = func(_ context.Context, _ io.Writer, _ io.Reader) error { return copyFailBoom }
	err = commitExclusiveFileWithFS(t.Context(), tmpFile, filepath.Join(dir, "copyfail.pdf"), func(_, _ string) error {
		return errors.New("hard links unsupported")
	}, copyFailFS)
	if !errors.Is(err, copyFailBoom) {
		t.Fatalf("fallback copy err = %v, want %v", err, copyFailBoom)
	}

	// commitExclusiveFile: destination close error cleans up partial file.
	closeDest := filepath.Join(dir, "closefail.pdf")
	err = commitExclusiveFileWithFS(t.Context(), tmpFile, closeDest, func(_, _ string) error {
		return errors.New("hard links unsupported")
	}, closeFailFS)
	if !errors.Is(err, closeBoom) {
		t.Fatalf("fallback close err = %v, want %v", err, closeBoom)
	}

	// copyFileContents error modes.
	if cerr := copyFileContents(canceled, io.Discard, strings.NewReader("abc")); !errors.Is(cerr, context.Canceled) {
		t.Fatalf("copyFileContents canceled = %v, want context.Canceled", cerr)
	}
	writeBoom := errors.New("disk full")
	if cerr := copyFileContents(t.Context(), errWriter{err: writeBoom}, strings.NewReader("abc")); !errors.Is(cerr, writeBoom) {
		t.Fatalf("copyFileContents write err = %v, want %v", cerr, writeBoom)
	}
	if cerr := copyFileContents(t.Context(), shortWriter{}, strings.NewReader("abc")); !errors.Is(cerr, io.ErrShortWrite) {
		t.Fatalf("copyFileContents short write = %v, want io.ErrShortWrite", cerr)
	}
	if cerr := copyFileContents(t.Context(), io.Discard, errReader{err: readBoom}); !errors.Is(cerr, readBoom) {
		t.Fatalf("copyFileContents read err = %v, want %v", cerr, readBoom)
	}

	// copyBounded short write and context-canceled read error.
	if _, cerr := copyBounded(t.Context(), shortWriter{}, strings.NewReader("abc"), 100, -1); !errors.Is(cerr, io.ErrShortWrite) {
		t.Fatalf("copyBounded short write = %v, want io.ErrShortWrite", cerr)
	}
	ctxReadCancel, cancelRead := context.WithCancel(t.Context())
	cancelingReader := readerFunc(func(_ []byte) (int, error) {
		cancelRead()
		return 0, errors.New("read aborted")
	})
	if _, cerr := copyBounded(ctxReadCancel, io.Discard, cancelingReader, 100, -1); !errors.Is(cerr, context.Canceled) {
		t.Fatalf("copyBounded canceled read = %v, want context.Canceled", cerr)
	}
}

// readerFunc adapts a function to io.Reader for deterministic read tests.
type readerFunc func([]byte) (int, error)

// Read invokes f(p).
func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

// TestUploadStreamingErrorPaths exercises multipart upload construction,
// GetBody repeatability, MIME detection failures, and pipe cancellation paths.
func TestUploadStreamingErrorPaths(t *testing.T) {
	t.Parallel()

	// Content length overflow.
	_, err := newUploadRequest(t.Context(), http.MethodPost, "https://api.example.com/upload", uploadForm{
		files: []UploadFile{{
			FieldName:   "file",
			FileName:    "huge.bin",
			ContentType: "application/octet-stream",
			Size:        math.MaxInt64,
			Reader:      bytes.NewReader(nil),
		}},
	})
	if err == nil {
		t.Fatal("expected int64 overflow error, got nil")
	}

	// Invalid HTTP method fails http.NewRequestWithContext.
	_, err = newUploadRequest(t.Context(), "BAD METHOD", "https://api.example.com/upload", uploadForm{
		files: []UploadFile{{
			FieldName:   "file",
			FileName:    "doc.txt",
			ContentType: "text/plain",
			Reader:      strings.NewReader("hi"),
		}},
	})
	if err == nil {
		t.Fatal("expected invalid method error, got nil")
	}

	// Repeatable upload populates GetBody and produces a fresh stream.
	req, err := newUploadRequest(t.Context(), http.MethodPost, "https://api.example.com/upload", uploadForm{
		files: []UploadFile{{
			FieldName:   "file",
			FileName:    "doc.txt",
			ContentType: "text/plain",
			Size:        2,
			Open: func() (io.ReadCloser, error) {
				return io.NopCloser(strings.NewReader("hi")), nil
			},
		}},
	})
	if err != nil {
		t.Fatalf("newUploadRequest: %v", err)
	}
	_ = req.Body.Close()
	body2, err := req.GetBody()
	if err != nil {
		t.Fatalf("GetBody: %v", err)
	}
	data, err := io.ReadAll(body2)
	_ = body2.Close()
	if err != nil || !strings.Contains(string(data), "hi") {
		t.Fatalf("GetBody stream err=%v data=%q", err, string(data))
	}

	// MIME detection failure when ContentType is omitted.
	openBoom := errors.New("cannot open file")
	_, err = prepareUploadFile(UploadFile{
		FieldName: "file",
		FileName:  "doc.bin",
		Open:      func() (io.ReadCloser, error) { return nil, openBoom },
	})
	if !errors.Is(err, openBoom) {
		t.Fatalf("detectFromOpener err = %v, want %v", err, openBoom)
	}

	// multipartBody.Read after Close returns io.ErrClosedPipe.
	closedBody := newMultipartBody(t.Context(), "bound123", nil, nil)
	_ = closedBody.Close()
	if _, rerr := closedBody.Read(make([]byte, 8)); !errors.Is(rerr, io.ErrClosedPipe) {
		t.Fatalf("Read after Close = %v, want io.ErrClosedPipe", rerr)
	}

	// multipartBody.produce with already-canceled context.
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	canceledBody := newMultipartBody(canceled, "bound123", nil, nil)
	if _, rerr := io.ReadAll(canceledBody); !errors.Is(rerr, context.Canceled) {
		t.Fatalf("canceled produce err = %v, want context.Canceled", rerr)
	}
	_ = canceledBody.Close()

	// Closing pipe during WriteField, CreatePart, and mw.Close.
	bigFieldBody := newMultipartBody(t.Context(), "bound123", []uploadField{
		{name: "f", value: strings.Repeat("x", 64<<10)},
	}, nil)
	buf := make([]byte, 16)
	_, _ = bigFieldBody.Read(buf)
	_ = bigFieldBody.Close()

	// CreatePart failure when pipe is closed right after field is read.
	pfText, err := prepareUploadFile(UploadFile{
		FieldName:   "file",
		FileName:    "doc.txt",
		ContentType: "text/plain",
		Reader:      strings.NewReader("payload"),
	})
	if err != nil {
		t.Fatalf("prepareUploadFile: %v", err)
	}
	partCloseBody := newMultipartBody(t.Context(), "bound123", []uploadField{
		{name: "a", value: "1"},
	}, []preparedFile{pfText})
	_, _ = partCloseBody.Read(make([]byte, 1))
	_ = partCloseBody.Close()

	// mw.Close failure when pipe is closed after file payload is read.
	closeBoundaryBody := newMultipartBody(t.Context(), "bound123", nil, []preparedFile{{
		header: pfText.header,
		size:   -1,
		reader: strings.NewReader("payload"),
	}})
	for {
		tmp := make([]byte, 8)
		n, rerr := closeBoundaryBody.Read(tmp)
		if n > 0 && strings.Contains(string(tmp[:n]), "load") {
			_ = closeBoundaryBody.Close()
			break
		}
		if rerr != nil {
			break
		}
	}

	// writeFilePart returns CreatePart error when writer fails.
	mwFail := multipart.NewWriter(errWriter{err: errors.New("broken writer")})
	if perr := newMultipartBody(t.Context(), "bound123", nil, nil).writeFilePart(mwFail, pfText); perr == nil {
		t.Fatal("expected CreatePart error from failing multipart writer")
	}

	// pf.open() error inside writeFilePart (ContentType explicit so prepare succeeds).
	pfOpenErr, err := prepareUploadFile(UploadFile{
		FieldName:   "file",
		FileName:    "doc.txt",
		ContentType: "text/plain",
		Open:        func() (io.ReadCloser, error) { return nil, openBoom },
	})
	if err != nil {
		t.Fatalf("prepareUploadFile openErr: %v", err)
	}
	openErrBody := newMultipartBody(t.Context(), "bound123", nil, []preparedFile{pfOpenErr})
	if _, rerr := io.ReadAll(openErrBody); !errors.Is(rerr, openBoom) {
		t.Fatalf("writeFilePart open err = %v, want %v", rerr, openBoom)
	}

	// setActiveCloser returns false when context is canceled during Open.
	ctxCancelOpen, cancelOpen := context.WithCancel(t.Context())
	pfCancelOpen, err := prepareUploadFile(UploadFile{
		FieldName:   "file",
		FileName:    "doc.txt",
		ContentType: "text/plain",
		Open: func() (io.ReadCloser, error) {
			cancelOpen()
			return io.NopCloser(strings.NewReader("x")), nil
		},
	})
	if err != nil {
		t.Fatalf("prepareUploadFile cancelOpen: %v", err)
	}
	cancelOpenBody := newMultipartBody(ctxCancelOpen, "bound123", nil, []preparedFile{pfCancelOpen})
	if _, rerr := io.ReadAll(cancelOpenBody); !errors.Is(rerr, context.Canceled) {
		t.Fatalf("setActiveCloser canceled err = %v, want context.Canceled", rerr)
	}

	// setActiveCloser returns false when body is closed before Open returns.
	var bodyToClose *multipartBody
	pfCloseOpen, err := prepareUploadFile(UploadFile{
		FieldName:   "file",
		FileName:    "doc.txt",
		ContentType: "text/plain",
		Open: func() (io.ReadCloser, error) {
			_ = bodyToClose.Close()
			return io.NopCloser(strings.NewReader("x")), nil
		},
	})
	if err != nil {
		t.Fatalf("prepareUploadFile closeOpen: %v", err)
	}
	bodyToClose = newMultipartBody(t.Context(), "bound123", nil, []preparedFile{pfCloseOpen})
	_, _ = io.ReadAll(bodyToClose)

	// Sized file reader returning an error during io.Copy.
	copyBoom := errors.New("read failed mid-upload")
	pfCopyErr, err := prepareUploadFile(UploadFile{
		FieldName:   "file",
		FileName:    "doc.txt",
		ContentType: "text/plain",
		Size:        10,
		Reader:      errReader{err: copyBoom},
	})
	if err != nil {
		t.Fatalf("prepareUploadFile copyErr: %v", err)
	}
	copyErrBody := newMultipartBody(t.Context(), "bound123", nil, []preparedFile{pfCopyErr})
	if _, rerr := io.ReadAll(copyErrBody); !errors.Is(rerr, copyBoom) {
		t.Fatalf("sized copy err = %v, want %v", rerr, copyBoom)
	}

	// Active closer aborted when context is canceled mid-stream.
	ctxAbort, cancelAbort := context.WithCancel(t.Context())
	blocker := &blockingReadCloser{closed: make(chan struct{})}
	started := make(chan struct{})
	pfBlock, err := prepareUploadFile(UploadFile{
		FieldName:   "file",
		FileName:    "doc.txt",
		ContentType: "text/plain",
		Open: func() (io.ReadCloser, error) {
			close(started)
			return blocker, nil
		},
	})
	if err != nil {
		t.Fatalf("prepareUploadFile block: %v", err)
	}
	abortBody := newMultipartBody(ctxAbort, "bound123", nil, []preparedFile{pfBlock})
	doneRead := make(chan error, 1)
	go func() {
		_, rerr := io.ReadAll(abortBody)
		doneRead <- rerr
	}()
	<-started
	cancelAbort()
	if rerr := <-doneRead; rerr == nil {
		t.Fatal("expected error after mid-stream cancel, got nil")
	}
}
