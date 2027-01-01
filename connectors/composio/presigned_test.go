package composio

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// blockingReader blocks on Read until unblock is closed, simulating a stalled
// file upload source.
type blockingReader struct {
	// unblock releases the blocked Read call during test cleanup.
	unblock chan struct{}
}

// Read blocks until unblock is closed.
func (r *blockingReader) Read([]byte) (int, error) {
	<-r.unblock
	return 0, io.EOF
}

// errReader always returns err on Read.
type errReader struct {
	// err is the error returned on Read.
	err error
}

// Read returns r.err.
func (r *errReader) Read([]byte) (int, error) {
	return 0, r.err
}

// TestPutPresignedSecurityAndStreaming verifies that [Client.PutPresigned]:
//   - sends zero Composio API keys or custom client headers,
//   - never exposes the presigned URL in errors or debug logs,
//   - rejects header injection in Content-Type and invalid presigned URLs,
//   - enforces idle timeout on stalled readers, and
//   - returns promptly when ctx is canceled even if the reader blocks forever.
func TestPutPresignedSecurityAndStreaming(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(HeaderAPIKey) != "" ||
			r.Header.Get(HeaderOrgAPIKey) != "" ||
			r.Header.Get(HeaderUserAPIKey) != "" ||
			r.Header.Get("X-Client-Header") != "" ||
			r.Header.Get("Authorization") != "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"forbidden auth header on presigned url"}`))
			return
		}
		if r.URL.Path == "/fail" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"signature expired for ` + r.URL.RawQuery + `"}`))
			return
		}
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/ok", http.StatusFound)
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAPIKey(NewSecret("ak_secret_must_not_send")),
		WithOrgAPIKey(NewSecret("ok_secret_must_not_send")),
		WithUserAPIKey(NewSecret("uk_secret_must_not_send")),
		WithHeader("X-Client-Header", "should-not-leak"),
		WithLogger(logger),
		WithIdleTimeout(5*time.Second),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	// 1. Successful presigned upload: no API keys sent, presigned URL absent from debug logs.
	const sigToken = "X-Amz-Signature=presigned_secret_sig_987654"
	presignedOK := srv.URL + "/upload/file.pdf?" + sigToken
	resp, err := c.Files.PutPresigned(t.Context(), presignedOK, bytes.NewReader([]byte("hello-pdf")), &PutPresignedOptions{
		ContentType:   "application/pdf",
		ContentLength: 9,
	})
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("PutPresigned(ok) = %+v, %v", resp, err)
	}
	if strings.Contains(logBuf.String(), sigToken) || strings.Contains(logBuf.String(), "/upload/file.pdf") {
		t.Fatalf("debug log leaked presigned URL: %s", logBuf.String())
	}

	// 2. Non-2xx response from S3 redacts presigned URL and query signature.
	presignedFail := srv.URL + "/fail?" + sigToken
	_, err = c.PutPresigned(t.Context(), presignedFail, bytes.NewReader([]byte("x")), nil)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("PutPresigned(fail) = %v, want ErrForbidden", err)
	}
	if strings.Contains(err.Error(), sigToken) || strings.Contains(err.Error(), "presigned_secret_sig_987654") {
		t.Fatalf("error leaked presigned signature: %v", err)
	}

	// 3. Redirect on presigned PUT is blocked.
	_, err = c.PutPresigned(t.Context(), srv.URL+"/redirect?"+sigToken, bytes.NewReader([]byte("x")), nil)
	if !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("PutPresigned(redirect) = %v, want errRedirectBlocked", err)
	}

	// 4. Context cancellation returns promptly even when reader blocks forever.
	br := &blockingReader{unblock: make(chan struct{})}
	defer close(br.unblock)
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		time.Sleep(15 * time.Millisecond)
		cancel()
	}()
	_, err = c.PutPresigned(ctx, presignedOK, br, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PutPresigned(canceled) = %v, want context.Canceled", err)
	}

	// 5. Idle timeout triggers when reader stalls past IdleTimeout.
	br2 := &blockingReader{unblock: make(chan struct{})}
	defer close(br2.unblock)
	_, err = c.PutPresigned(t.Context(), presignedOK, br2, &PutPresignedOptions{
		IdleTimeout: 20 * time.Millisecond,
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("PutPresigned(idle timeout) = %v, want context.DeadlineExceeded", err)
	}

	// 6. Reader error propagates without leaking presigned URL.
	_, err = c.PutPresigned(t.Context(), presignedOK, &errReader{err: errors.New("disk read failed")}, nil)
	if err == nil || strings.Contains(err.Error(), sigToken) {
		t.Fatalf("PutPresigned(reader err) = %v, want error without presigned URL", err)
	}
}

// TestPutPresignedValidation covers invalid inputs and header injection checks.
func TestPutPresignedValidation(t *testing.T) {
	t.Parallel()

	c, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	var nilCtx context.Context
	if _, err := c.PutPresigned(nilCtx, "https://s3.example.com/obj", strings.NewReader("a"), nil); err == nil {
		t.Fatal("expected error for nil context")
	}
	if _, err := c.PutPresigned(t.Context(), "https://s3.example.com/obj", nil, nil); err == nil {
		t.Fatal("expected error for nil body")
	}

	badURLs := []string{
		"",
		"https://[::1",
		"ftp://s3.example.com/obj",
		"https:///obj",
		"http://s3.example.com/obj",
		"https://user:pass@s3.example.com/obj",
		"https://s3.example.com/obj#frag",
	}
	for _, u := range badURLs {
		if _, err := c.PutPresigned(t.Context(), u, strings.NewReader("a"), nil); err == nil {
			t.Fatalf("PutPresigned(%q) = nil, want error", u)
		}
	}

	badTypes := []string{
		"image/jpeg\r\nX-Injected: yes",
		"not a valid media type///",
	}
	for _, ct := range badTypes {
		if _, err := c.PutPresigned(t.Context(), "https://s3.example.com/obj", strings.NewReader("a"), &PutPresignedOptions{ContentType: ct}); err == nil {
			t.Fatalf("PutPresigned(ContentType=%q) = nil, want error", ct)
		}
	}

	// Sanitizer strips both http:// and https:// URLs.
	if s := sanitizePresignedError(errors.New("Put https://bucket.s3.amazonaws.com/k?sig=123: EOF"), "https://bucket.s3.amazonaws.com/k?sig=123"); strings.Contains(s.Error(), "sig=123") || strings.Contains(s.Error(), "https://") {
		t.Fatalf("sanitizePresignedError(https) leaked URL: %v", s)
	}
	if s := sanitizePresignedError(errors.New("Put http://127.0.0.1/k?sig=123: EOF"), ""); strings.Contains(s.Error(), "http://") {
		t.Fatalf("sanitizePresignedError(http) leaked URL: %v", s)
	}
}
