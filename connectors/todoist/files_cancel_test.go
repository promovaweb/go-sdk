package todoist

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

// stalledAfterFirstChunkReader delivers initial bytes once and then blocks on
// subsequent Read calls until release is closed (simulating a stalled caller
// stream that stops producing data mid-upload).
type stalledAfterFirstChunkReader struct {
	// initial is the payload delivered on the first Read call.
	initial []byte
	// sent records whether initial has already been delivered.
	sent bool
	// release unblocks the stalled Read on test cleanup so background goroutines exit cleanly.
	release chan struct{}
	// once ensures release is closed at most once.
	once sync.Once
}

// Read returns initial on the first call, then blocks until release is closed.
func (r *stalledAfterFirstChunkReader) Read(p []byte) (int, error) {
	if !r.sent {
		r.sent = true
		n := copy(p, r.initial)
		return n, nil
	}
	<-r.release
	return 0, io.EOF
}

// closeRelease unblocks any blocked Read call so tests never leak goroutines.
func (r *stalledAfterFirstChunkReader) closeRelease() {
	r.once.Do(func() { close(r.release) })
}

// newBodyStartedServer returns a local HTTP server URL that signals bodyStarted
// as soon as it reads at least one byte from the incoming request body.
func newBodyStartedServer(t *testing.T) (string, <-chan struct{}) {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	bodyStarted := make(chan struct{})
	var once sync.Once
	srv := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			buf := make([]byte, 64)
			for {
				n, rerr := r.Body.Read(buf)
				if n > 0 {
					once.Do(func() { close(bodyStarted) })
				}
				if rerr != nil {
					return
				}
			}
		}),
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return "http://" + ln.Addr().String(), bodyStarted
}

// TestMultipartUploadCancelAfterBodyStarted proves that a multipart upload
// returns promptly when ctx is canceled after the server has already received
// the beginning of the request body and the caller's Reader remains blocked.
func TestMultipartUploadCancelAfterBodyStarted(t *testing.T) {
	baseURL, bodyStarted := newBodyStartedServer(t)

	client, err := NewClient(
		WithToken(NewSecret("tok_test")),
		WithBaseURL(baseURL),
		WithHTTPClient(&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}),
		WithIdleTimeout(30*time.Second),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	reader := &stalledAfterFirstChunkReader{
		initial: make([]byte, 8192),
		release: make(chan struct{}),
	}
	defer reader.closeRelease()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, _, uploadErr := client.Uploads.Upload(ctx, UploadParams{
			File: FileUpload{
				FileName:    "report.bin",
				ContentType: "application/octet-stream",
				Reader:      reader,
			},
		})
		done <- uploadErr
	}()

	select {
	case <-bodyStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("server never received the beginning of the multipart body")
	}

	cancel()

	select {
	case uploadErr := <-done:
		if !errors.Is(uploadErr, context.Canceled) {
			t.Fatalf("expected context.Canceled, got: %v", uploadErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("multipart upload deadlocked after ctx cancel with stalled reader")
	}
}

// TestMultipartUploadIdleTimeoutAfterBodyStarted proves that a multipart upload
// returns promptly when the idle timeout expires after the server has received
// the beginning of the request body and the caller's Reader remains blocked.
func TestMultipartUploadIdleTimeoutAfterBodyStarted(t *testing.T) {
	baseURL, bodyStarted := newBodyStartedServer(t)

	client, err := NewClient(
		WithToken(NewSecret("tok_test")),
		WithBaseURL(baseURL),
		WithHTTPClient(&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}),
		WithIdleTimeout(25*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	reader := &stalledAfterFirstChunkReader{
		initial: make([]byte, 8192),
		release: make(chan struct{}),
	}
	defer reader.closeRelease()

	done := make(chan error, 1)
	go func() {
		_, _, uploadErr := client.Uploads.Upload(context.Background(), UploadParams{
			File: FileUpload{
				FileName:    "idle.bin",
				ContentType: "application/octet-stream",
				Reader:      reader,
			},
		})
		done <- uploadErr
	}()

	select {
	case <-bodyStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("server never received the beginning of the multipart body")
	}

	select {
	case uploadErr := <-done:
		if uploadErr == nil {
			t.Fatal("expected error when idle timeout expires on stalled multipart upload")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("multipart upload deadlocked after idle timeout with stalled reader")
	}
}

// TestRawUploadCancelAfterBodyStarted proves that Uploads.UploadRaw returns
// promptly when ctx is canceled after the server has already received the
// beginning of the request body and the caller's Reader remains blocked.
func TestRawUploadCancelAfterBodyStarted(t *testing.T) {
	baseURL, bodyStarted := newBodyStartedServer(t)

	client, err := NewClient(
		WithToken(NewSecret("tok_test")),
		WithBaseURL(baseURL),
		WithHTTPClient(&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}),
		WithIdleTimeout(30*time.Second),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	reader := &stalledAfterFirstChunkReader{
		initial: make([]byte, 8192),
		release: make(chan struct{}),
	}
	defer reader.closeRelease()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, _, uploadErr := client.Uploads.UploadRaw(ctx, FileUpload{
			FileName:    "raw.bin",
			ContentType: "application/octet-stream",
			Reader:      reader,
		})
		done <- uploadErr
	}()

	select {
	case <-bodyStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("server never received the beginning of the raw body")
	}

	cancel()

	select {
	case uploadErr := <-done:
		if !errors.Is(uploadErr, context.Canceled) {
			t.Fatalf("expected context.Canceled, got: %v", uploadErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("raw upload deadlocked after ctx cancel with stalled reader")
	}
}

// TestRawUploadIdleTimeoutAfterBodyStarted proves that Uploads.UploadRaw
// returns promptly when the idle timeout expires after the server has received
// the beginning of the request body and the caller's Reader remains blocked.
func TestRawUploadIdleTimeoutAfterBodyStarted(t *testing.T) {
	baseURL, bodyStarted := newBodyStartedServer(t)

	client, err := NewClient(
		WithToken(NewSecret("tok_test")),
		WithBaseURL(baseURL),
		WithHTTPClient(&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}),
		WithIdleTimeout(25*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	reader := &stalledAfterFirstChunkReader{
		initial: make([]byte, 8192),
		release: make(chan struct{}),
	}
	defer reader.closeRelease()

	done := make(chan error, 1)
	go func() {
		_, _, uploadErr := client.Uploads.UploadRaw(context.Background(), FileUpload{
			FileName:    "raw-idle.bin",
			ContentType: "application/octet-stream",
			Reader:      reader,
		})
		done <- uploadErr
	}()

	select {
	case <-bodyStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("server never received the beginning of the raw body")
	}

	select {
	case uploadErr := <-done:
		if uploadErr == nil {
			t.Fatal("expected error when idle timeout expires on stalled raw upload")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("raw upload deadlocked after idle timeout with stalled reader")
	}
}
