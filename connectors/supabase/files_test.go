package supabase

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// blockingReader blocks Read until unblock is closed, used to prove that
// canceling context returns promptly from doMultipart.
type blockingReader struct {
	// unblock releases the blocked Read when closed.
	unblock chan struct{}
}

// Read blocks until unblock is closed and then returns io.EOF.
func (b *blockingReader) Read([]byte) (int, error) {
	<-b.unblock
	return 0, io.EOF
}

// errReader always returns err on Read.
type errReader struct {
	// err is returned by Read.
	err error
}

// Read returns e.err.
func (e errReader) Read([]byte) (int, error) { return 0, e.err }

// TestMultipartSecurityCancelAndIdleTimeout verifies MIME header injection
// rejection, accented/quoted filenames, prompt return on cancel with a blocked
// reader, and idle timeout behavior.
func TestMultipartSecurityCancelAndIdleTimeout(t *testing.T) {
	t.Parallel()

	var (
		mu             sync.Mutex
		gotDisposition string
		gotContentType string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mr, err := r.MultipartReader()
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for {
			part, err := mr.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return
			}
			if part.FormName() == "file" {
				mu.Lock()
				gotDisposition = part.Header.Get("Content-Disposition")
				gotContentType = part.Header.Get("Content-Type")
				mu.Unlock()
			}
			_, _ = io.Copy(io.Discard, part)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"fn_1","slug":"hello","name":"hello","version":1}`))
	}))
	defer srv.Close()

	mgmt, err := NewManagementClient(
		WithBaseURL(srv.URL),
		WithAccessToken(NewSecret("sbp_multipart_tok_123")),
		WithHeader("X-Custom", "yes"),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}

	// Valid deploy with accented and quoted filename.
	res, _, err := mgmt.Functions.Deploy(t.Context(), "abcdefghijklmnopqrst", FunctionDeployBodyMetadata{
		EntrypointPath: "index.ts",
		Name:           new("hello"),
	}, []MultipartFile{
		{
			FieldName:   "file",
			Filename:    `relatório "v1".ts`,
			ContentType: "application/typescript; charset=utf-8",
			Reader:      strings.NewReader("export default () => new Response('ok')"),
		},
	}, &FunctionsDeployParams{Slug: "hello"})
	if err != nil || res.Slug != "hello" {
		t.Fatalf("Deploy = %+v, %v", res, err)
	}
	mu.Lock()
	disp, ct := gotDisposition, gotContentType
	mu.Unlock()
	if !strings.Contains(disp, "filename") || !strings.HasPrefix(ct, "application/typescript") {
		t.Fatalf("unexpected part headers: disp=%q ct=%q", disp, ct)
	}

	// Reject MIME header injection and control chars before opening network.
	badFiles := []MultipartFile{
		{FieldName: "", Filename: "a.ts", Reader: strings.NewReader("x")},
		{FieldName: "f\r\n", Filename: "a.ts", Reader: strings.NewReader("x")},
		{FieldName: "file", Filename: "", Reader: strings.NewReader("x")},
		{FieldName: "file", Filename: "a\r\nb.ts", Reader: strings.NewReader("x")},
		{FieldName: "file", Filename: "a.ts", Reader: nil},
		{FieldName: "file", Filename: "a.ts", ContentType: "text/plain\r\nX-Injected: 1", Reader: strings.NewReader("x")},
		{FieldName: "file", Filename: "a.ts", ContentType: "not a valid/mime/type", Reader: strings.NewReader("x")},
	}
	for i, bf := range badFiles {
		if _, vErr := validateMultipartFile(bf); vErr == nil {
			t.Errorf("case %d: expected validation error for %+v", i, bf)
		}
	}
	if ct, vErr := validateMultipartFile(MultipartFile{FieldName: "file", Filename: "a.bin", Reader: strings.NewReader("x")}); vErr != nil || ct != "application/octet-stream" {
		t.Fatalf("default content type = %q, %v", ct, vErr)
	}

	// Context cancellation with a permanently blocked Reader must return promptly.
	unblock := make(chan struct{})
	defer close(unblock)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, mErr := mgmt.tr.doMultipart(ctx, http.MethodPost, []string{"v1", "projects", "abcdefghijklmnopqrst", "functions", "deploy"}, nil, nil, []MultipartFile{
			{FieldName: "file", Filename: "stuck.ts", Reader: &blockingReader{unblock: unblock}},
		}, nil)
		done <- mErr
	}()
	cancel()
	select {
	case cErr := <-done:
		if cErr == nil {
			t.Fatal("expected error after cancel")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("doMultipart hung after context cancellation with blocked reader")
	}

	// Reader error propagates.
	if _, rErr := mgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1", "projects", "abcdefghijklmnopqrst", "functions", "deploy"}, nil, nil, []MultipartFile{
		{FieldName: "file", Filename: "err.ts", Reader: errReader{err: errors.New("disk error")}},
	}, nil); rErr == nil {
		t.Fatal("expected error from failing reader")
	}

	// Nil context and invalid path segment.
	if _, nErr := mgmt.tr.doMultipart(nil, http.MethodPost, []string{"v1"}, nil, nil, nil, nil); nErr == nil { //nolint:staticcheck // testing nil context guard
		t.Fatal("expected nil context error")
	}
	if _, pErr := mgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{""}, nil, nil, nil, nil); pErr == nil {
		t.Fatal("expected invalid path error")
	}

	// Idle timeout on upload.
	shortMgmt, err := NewManagementClient(
		WithBaseURL(srv.URL),
		WithAccessToken(NewSecret("sbp_short_idle_123")),
		WithTimeout(25*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}
	unblock2 := make(chan struct{})
	defer close(unblock2)
	_, err = shortMgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1", "projects", "abcdefghijklmnopqrst", "functions", "deploy"}, nil, nil, []MultipartFile{
		{FieldName: "file", Filename: "slow.ts", Reader: &blockingReader{unblock: unblock2}},
	}, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded on idle upload, got %v", err)
	}
}

// TestMultipartResponseErrorBranches verifies ErrWriteResponseUnreadable,
// APIError redaction, and auth errors on doMultipart and doStream.
func TestMultipartResponseErrorBranches(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		switch r.URL.Path {
		case "/v1/empty":
			w.WriteHeader(http.StatusNoContent)
		case "/v1/corrupt":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{bad`))
		case "/v1/huge":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(strings.Repeat("a", 200)))
		case "/v1/fail":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"denied for sbp_secret_echo_999"}`))
		case "/v1/slow-stream":
			w.WriteHeader(http.StatusOK)
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
			<-r.Context().Done()
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}
	}))
	defer srv.Close()

	mgmt, err := NewManagementClient(
		WithBaseURL(srv.URL),
		WithAccessToken(NewSecret("sbp_secret_echo_999")),
		WithMaxResponseBytes(64),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
	}

	var out map[string]any
	if _, mErr := mgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1", "empty"}, nil, nil, nil, &out); !errors.Is(mErr, ErrWriteResponseUnreadable) {
		t.Fatalf("empty = %v, want ErrWriteResponseUnreadable", mErr)
	}
	if _, mErr := mgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1", "corrupt"}, nil, nil, nil, &out); !errors.Is(mErr, ErrWriteResponseUnreadable) {
		t.Fatalf("corrupt = %v, want ErrWriteResponseUnreadable", mErr)
	}
	if _, mErr := mgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1", "huge"}, nil, nil, nil, &out); !errors.Is(mErr, ErrWriteResponseUnreadable) {
		t.Fatalf("huge = %v, want ErrWriteResponseUnreadable", mErr)
	}
	if _, mErr := mgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1", "ok"}, nil, nil, nil, nil); mErr != nil {
		t.Fatalf("nil out = %v", mErr)
	}
	_, err = mgmt.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1", "fail"}, nil, nil, nil, &out)
	if !errors.Is(err, ErrForbidden) || strings.Contains(err.Error(), "sbp_secret_echo_999") {
		t.Fatalf("fail = %v, want redacted ErrForbidden", err)
	}

	// Auth failure on doMultipart and doStream.
	badAuth, _ := NewManagementClient(
		WithBaseURL(srv.URL),
		WithAuth(AuthenticatorFunc(func(context.Context, *http.Request) error {
			return errors.New("auth boom")
		})),
	)
	if _, aErr := badAuth.tr.doMultipart(t.Context(), http.MethodPost, []string{"v1", "ok"}, nil, nil, nil, nil); aErr == nil {
		t.Fatal("expected auth error on doMultipart")
	}
	if _, _, aErr := badAuth.tr.doStream(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{"v1", "ok"}}, nil); aErr == nil {
		t.Fatal("expected auth error on doStream")
	}

	// doStream error branches: nil ctx, bad path, bad body, error status, idle timeout.
	if _, _, sErr := mgmt.tr.doStream(nil, requestOptions{method: http.MethodGet, pathSegments: []string{"v1", "ok"}}, nil); sErr == nil { //nolint:staticcheck // testing nil context guard
		t.Fatal("expected nil ctx error on doStream")
	}
	if _, _, sErr := mgmt.tr.doStream(t.Context(), requestOptions{method: http.MethodGet, pathSegments: []string{""}}, nil); sErr == nil {
		t.Fatal("expected invalid path error on doStream")
	}
	if _, _, sErr := mgmt.tr.doStream(t.Context(), requestOptions{method: http.MethodPost, pathSegments: []string{"v1", "ok"}, body: func() {}}, nil); sErr == nil {
		t.Fatal("expected marshal error on doStream")
	}
	_, _, err = mgmt.tr.doStream(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "fail"},
		body:         map[string]string{"a": "b"},
		headers:      http.Header{"X-Test": {"1"}},
	}, nil)
	if !errors.Is(err, ErrForbidden) || strings.Contains(err.Error(), "sbp_secret_echo_999") {
		t.Fatalf("doStream fail = %v, want redacted ErrForbidden", err)
	}

	// doStream idle timeout while reading stalled response.
	shortStream, _ := NewManagementClient(
		WithBaseURL(srv.URL),
		WithAccessToken(NewSecret("sbp_short_stream_123")),
		WithTimeout(30*time.Millisecond),
		WithHeader("X-Static", "1"),
	)
	rc, _, err := shortStream.tr.doStream(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "slow-stream"},
		rawBody:      []byte("hi"),
		contentType:  "text/plain",
	}, nil)
	if err != nil {
		t.Fatalf("doStream slow-stream open: %v", err)
	}
	_, rerr := io.ReadAll(rc)
	_ = rc.Close()
	if !errors.Is(rerr, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded on stalled stream, got %v", rerr)
	}
}
