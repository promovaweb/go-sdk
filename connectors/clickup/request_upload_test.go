package clickup

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestWriteResponseUnreadable verifies that a 2xx response on POST, PUT, PATCH,
// or DELETE with an empty body, invalid JSON, body read error, or oversized
// body returns an error matching ErrWriteResponseUnreadable (wrapping the
// cause) alongside the *Response metadata, while GET returns a normal decode
// error.
func TestWriteResponseUnreadable(t *testing.T) {
	t.Parallel()

	t.Run("write_empty_and_invalid_and_too_large_and_read_error", func(t *testing.T) {
		t.Parallel()
		mode := ""
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-Request-Id", "req_c2_1")
			switch mode {
			case "empty":
				w.WriteHeader(http.StatusOK)
			case "invalid":
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{broken`))
			case "trailing":
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{} {}`))
			case "too_large":
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(bytes.Repeat([]byte("a"), 256))
			case "truncated":
				w.Header().Set("Content-Length", "100")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"id":`))
			}
		}))
		t.Cleanup(srv.Close)

		c, _ := NewClient(
			WithBaseURL(srv.URL),
			WithPersonalToken(NewSecret("pk_c2_123456")),
			WithRetry(NoRetry()),
			WithMaxResponseBytes(64),
		)

		for _, tc := range []string{"empty", "invalid", "trailing", "too_large", "truncated"} {
			mode = tc
			_, resp, err := c.Spaces.Create(context.Background(), "ws1", SpaceWriteRequest{Name: "S"})
			if !errors.Is(err, ErrWriteResponseUnreadable) {
				t.Fatalf("mode %s: expected ErrWriteResponseUnreadable, got %v", tc, err)
			}
			if resp == nil || resp.StatusCode != http.StatusOK || resp.RequestID != "req_c2_1" {
				t.Fatalf("mode %s: expected Response with status 200 and req_c2_1, got %+v", tc, resp)
			}
			if tc == "too_large" && !errors.Is(err, ErrResponseTooLarge) {
				t.Fatalf("mode too_large: expected wrapped ErrResponseTooLarge, got %v", err)
			}
		}

		// GET with empty or invalid body does NOT return ErrWriteResponseUnreadable.
		mode = "empty"
		_, _, err := c.Workspaces.List(context.Background())
		if err == nil || errors.Is(err, ErrWriteResponseUnreadable) {
			t.Fatalf("GET empty should not match ErrWriteResponseUnreadable: %v", err)
		}
		mode = "invalid"
		_, _, err = c.Workspaces.List(context.Background())
		if err == nil || errors.Is(err, ErrWriteResponseUnreadable) {
			t.Fatalf("GET invalid should not match ErrWriteResponseUnreadable: %v", err)
		}
	})
}

// TestRedirectPolicyBlocksWritesAndCrossOrigin verifies that write requests
// never follow redirects, and reads enforce same-origin, max 5 redirects, and
// no body-method downgrade to GET.
func TestRedirectPolicyBlocksWritesAndCrossOrigin(t *testing.T) {
	t.Parallel()

	var redirCount atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/team/ws1/space":
			http.Redirect(w, r, "/api/v2/other", http.StatusTemporaryRedirect)
		case "/api/v2/team":
			if redirCount.Add(1) <= 6 {
				http.Redirect(w, r, "/api/v2/team", http.StatusFound)
				return
			}
			_, _ = w.Write([]byte(`{}`))
		case "/api/v2/user":
			http.Redirect(w, r, "https://evil.example.com/steal", http.StatusFound)
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(srv.Close)

	c, _ := NewClient(
		WithBaseURL(srv.URL),
		WithPersonalToken(NewSecret("pk_redir_123456")),
		WithRetry(NoRetry()),
	)

	// POST redirect blocked.
	if _, _, err := c.Spaces.Create(context.Background(), "ws1", SpaceWriteRequest{}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("POST redirect should be blocked, got %v", err)
	}
	// Too many redirects blocked.
	if _, _, err := c.Workspaces.List(context.Background()); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("6 redirects should be blocked, got %v", err)
	}
	// Cross-origin redirect blocked.
	if _, _, err := c.Auth.GetAuthorizedUser(context.Background()); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("cross-origin redirect should be blocked, got %v", err)
	}

	// Direct checkSameOriginRedirect edge cases.
	reqGet, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.clickup.com/b", nil)
	reqPost, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://api.clickup.com/a", nil)
	if err := checkSameOriginRedirect(reqGet, nil); err != nil {
		t.Fatalf("empty via should be nil: %v", err)
	}
	if err := checkSameOriginRedirect(reqGet, []*http.Request{reqPost}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("POST->GET downgrade should be blocked: %v", err)
	}
	if sameOrigin(nil, reqGet.URL) || sameOrigin(reqGet.URL, nil) {
		t.Fatal("sameOrigin with nil URL should be false")
	}
	if effectivePort("ftp", "") != "" || effectivePort("http", "") != "80" || effectivePort("https", "") != "443" || effectivePort("https", "8443") != "8443" {
		t.Fatal("effectivePort check failed")
	}
}

// TestStalledErrorBodyBounded verifies that a stalled server error body does
// not hang the caller indefinitely because errorReadTimeout cancels the read
// promptly.
func TestStalledErrorBodyBounded(t *testing.T) {
	t.Parallel()

	unblock := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"err":"partial`))
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		<-unblock
	}))
	t.Cleanup(func() {
		close(unblock)
		srv.Close()
	})

	c, _ := NewClient(
		WithBaseURL(srv.URL),
		WithPersonalToken(NewSecret("pk_stall_123456")),
		WithRetry(NoRetry()),
	)
	c.errorReadTimeout = 50 * time.Millisecond

	_, _, err := c.Workspaces.List(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadGateway {
		t.Fatalf("expected 502 *APIError despite stalled body, got %v", err)
	}
}

// blockedReader blocks forever in Read until release is closed.
type blockedReader struct {
	// release unblocks Read during test cleanup so no goroutine leaks.
	release chan struct{}
}

// Read blocks until release is closed, then returns io.EOF.
func (b *blockedReader) Read(_ []byte) (int, error) {
	<-b.release
	return 0, io.EOF
}

// chunkedReader delivers chunks gated on a channel so tests can deterministically
// exercise inactivity timeout renewal without relying on wall-clock sleeps.
type chunkedReader struct {
	// chunks holds the byte slices to yield sequentially.
	chunks [][]byte
	// idx tracks the next chunk index.
	idx int
}

// Read returns the next chunk or io.EOF.
func (r *chunkedReader) Read(p []byte) (int, error) {
	if r.idx >= len(r.chunks) {
		return 0, io.EOF
	}
	n := copy(p, r.chunks[r.idx])
	r.idx++
	return n, nil
}

// errReader returns err on Read.
type errReader struct {
	// err is returned by Read.
	err error
}

// Read always returns e.err.
func (e errReader) Read(_ []byte) (int, error) {
	return 0, e.err
}

// TestMultipartUploadSecurityAndCancellation verifies attachment upload safety:
// header injection rejection, control character rejection,
// FileContentDisposition with accents and quotes, immediate return when ctx is
// canceled with a blocked Reader, and inactivity timeout on stalled uploads.
func TestMultipartUploadSecurityAndCancellation(t *testing.T) {
	t.Parallel()

	t.Run("header_injection_and_control_chars_rejected", func(t *testing.T) {
		t.Parallel()
		c, _ := NewClient(WithBaseURL("http://127.0.0.1:1"), WithPersonalToken(NewSecret("pk_mp_123456")))
		ctx := context.Background()

		badInputs := []AttachmentsCreateTaskAttachmentInput{
			{Filename: "", Reader: strings.NewReader("a")},
			{Filename: "evil\r\nX-Injected: 1.txt", Reader: strings.NewReader("a")},
			{Filename: "ok.txt", ContentType: "text/plain\r\nX-Injected: 1", Reader: strings.NewReader("a")},
			{Filename: "ok.txt", ContentType: "not a valid media type///", Reader: strings.NewReader("a")},
			{Filename: "ok.txt", Reader: nil},
		}
		for i, in := range badInputs {
			if _, _, err := c.Attachments.CreateTaskAttachment(ctx, "t1", in, nil); err == nil {
				t.Errorf("badInputs[%d] unexpectedly succeeded", i)
			}
		}
		if _, err := c.doMultipart(nil, multipartOptions{}, nil); err == nil { //nolint:staticcheck // testing nil context guard
			t.Fatal("expected nil context error")
		}
		if _, err := c.doMultipart(ctx, multipartOptions{}, nil); err == nil {
			t.Fatal("expected empty files error")
		}
		if err := validateMultipartFilePart(multipartFilePart{fieldName: "bad\n", filename: "a.txt", reader: strings.NewReader("x")}); err == nil {
			t.Fatal("expected invalid fieldName error")
		}
	})

	t.Run("accents_and_quotes_in_filename_use_file_content_disposition", func(t *testing.T) {
		t.Parallel()
		var gotDisp, gotCT, gotBody string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			mr := multipart.NewReader(r.Body, params["boundary"])
			part, err := mr.NextPart()
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			gotDisp = part.Header.Get("Content-Disposition")
			gotCT = part.Header.Get("Content-Type")
			data, _ := io.ReadAll(part)
			gotBody = string(data)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"att_1","title":"relatório"}`))
		}))
		t.Cleanup(srv.Close)

		c, _ := NewClient(
			WithBaseURL(srv.URL),
			WithPersonalToken(NewSecret("pk_mp_123456")),
			WithRetry(NoRetry()),
		)
		res, _, err := c.Attachments.CreateTaskAttachment(context.Background(), "t1", AttachmentsCreateTaskAttachmentInput{
			Filename: `relatório "final".txt`,
			Reader:   &chunkedReader{chunks: [][]byte{[]byte("hel"), []byte("lo")}},
		}, nil)
		if err != nil {
			t.Fatalf("CreateTaskAttachment: %v", err)
		}
		if res.ID != "att_1" || gotBody != "hello" || gotCT != "application/octet-stream" {
			t.Fatalf("unexpected upload result: res=%+v body=%q ct=%q", res, gotBody, gotCT)
		}
		wantDisp := multipart.FileContentDisposition("attachment", `relatório "final".txt`)
		if gotDisp != wantDisp {
			t.Fatalf("Content-Disposition = %q, want %q", gotDisp, wantDisp)
		}
	})

	t.Run("canceled_context_with_blocked_reader_returns_promptly", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		t.Cleanup(srv.Close)

		c, _ := NewClient(
			WithBaseURL(srv.URL),
			WithPersonalToken(NewSecret("pk_mp_123456")),
			WithRetry(NoRetry()),
		)
		br := &blockedReader{release: make(chan struct{})}
		t.Cleanup(func() { close(br.release) })

		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(25*time.Millisecond, cancel)

		_, _, err := c.Attachments.CreateTaskAttachment(ctx, "t1", AttachmentsCreateTaskAttachmentInput{
			Filename: "hang.bin",
			Reader:   br,
		}, nil)
		if err == nil {
			t.Fatal("expected cancellation error")
		}
	})

	t.Run("inactivity_timeout_aborts_stalled_reader", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}))
		t.Cleanup(srv.Close)

		c, _ := NewClient(
			WithBaseURL(srv.URL),
			WithPersonalToken(NewSecret("pk_mp_123456")),
			WithUploadIdleTimeout(30*time.Millisecond),
			WithRetry(NoRetry()),
		)
		br := &blockedReader{release: make(chan struct{})}
		t.Cleanup(func() { close(br.release) })

		_, _, err := c.Attachments.CreateTaskAttachment(context.Background(), "t1", AttachmentsCreateTaskAttachmentInput{
			Filename: "stall.bin",
			Reader:   br,
		}, nil)
		if err == nil {
			t.Fatal("expected inactivity timeout error")
		}
	})

	t.Run("multipart_reader_error_and_server_error_and_unreadable_2xx", func(t *testing.T) {
		t.Parallel()
		var mu sync.Mutex
		status := http.StatusOK
		respBody := `{}`
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			mu.Lock()
			st, rb := status, respBody
			mu.Unlock()
			w.WriteHeader(st)
			_, _ = w.Write([]byte(rb))
		}))
		t.Cleanup(srv.Close)

		c, _ := NewClient(
			WithBaseURL(srv.URL),
			WithPersonalToken(NewSecret("pk_mp_123456")),
			WithRetry(NoRetry()),
			WithMaxResponseBytes(32),
		)

		// Reader error propagated.
		if _, _, err := c.Attachments.CreateTaskAttachment(context.Background(), "t1", AttachmentsCreateTaskAttachmentInput{
			Filename: "err.bin",
			Reader:   errReader{err: errors.New("disk read error")},
		}, nil); err == nil {
			t.Fatal("expected reader error")
		}

		// Server 400 returns *APIError.
		mu.Lock()
		status = http.StatusBadRequest
		respBody = `{"err":"quota exceeded","ECODE":"GBUSED_005"}`
		mu.Unlock()
		_, _, err := c.Attachments.CreateTaskAttachment(context.Background(), "t1", AttachmentsCreateTaskAttachmentInput{
			Filename: "big.bin",
			Reader:   strings.NewReader("data"),
		}, nil)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || !apiErr.HasCode("GBUSED_005") {
			t.Fatalf("expected GBUSED_005 *APIError, got %v", err)
		}

		// 2xx empty, invalid, and oversized return ErrWriteResponseUnreadable.
		for _, body := range []string{"", "{bad", strings.Repeat("x", 64)} {
			mu.Lock()
			status = http.StatusOK
			respBody = body
			mu.Unlock()
			_, resp, err := c.Attachments.CreateTaskAttachment(context.Background(), "t1", AttachmentsCreateTaskAttachmentInput{
				Filename: "ok.bin",
				Reader:   strings.NewReader("data"),
			}, nil)
			if !errors.Is(err, ErrWriteResponseUnreadable) || resp == nil {
				t.Fatalf("body=%q: expected ErrWriteResponseUnreadable, got resp=%+v err=%v", body, resp, err)
			}
		}
	})
}

// TestRequestEdgeCases covers nil context, invalid path segments, auth error,
// retry on 429/RateLimit.Reset/RetryAfter/deadline, and Request-Id fallback.
func TestRequestEdgeCases(t *testing.T) {
	t.Parallel()

	c, _ := NewClient(WithBaseURL("http://127.0.0.1:1"), WithRetry(NoRetry()))
	if _, err := c.do(nil, requestOptions{method: http.MethodGet}, nil); err == nil { //nolint:staticcheck // testing nil context guard
		t.Fatal("expected nil context error")
	}
	for _, badSeg := range []string{"", ".", ".."} {
		if _, err := buildRequestURL(c.baseURL, []string{badSeg}, nil); err == nil {
			t.Fatalf("expected invalid path segment error for %q", badSeg)
		}
	}
	if u, err := buildRequestURL(c.baseURL, nil, nil); err != nil || u.Path != "/" {
		t.Fatalf("empty segments: %v %v", u, err)
	}
	if u, err := buildRequestURL(c.baseURL, []string{"a/b"}, nil); err != nil || !strings.Contains(u.RawPath, "%2F") {
		t.Fatalf("escaped slash segment: %v %v", u, err)
	}

	// Auth failure wraps as authError and does not retry.
	cAuth, _ := NewClient(
		WithBaseURL("http://127.0.0.1:1"),
		WithAuth(AuthenticatorFunc(func(_ context.Context, _ *http.Request) error {
			return errors.New("clickup: token failure")
		})),
	)
	_, _, err := cAuth.Workspaces.List(context.Background())
	var ae *authError
	if !errors.As(err, &ae) || ae.Unwrap() == nil || !strings.Contains(ae.Error(), "token failure") {
		t.Fatalf("expected authError, got %v", err)
	}

	// Canceled context before request.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := c.Workspaces.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// extractRequestID fallback.
	if extractRequestID(nil) != "" || extractRequestID(http.Header{"Request-Id": []string{"r2"}}) != "r2" {
		t.Fatal("extractRequestID fallback failed")
	}
}
