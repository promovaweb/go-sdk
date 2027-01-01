package brevo_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/brevo"
)

// TestMultipartUploadCancelAfterBodyStart verifies that canceling ctx AFTER
// the server has already received the start of the multipart body returns
// promptly even when the caller's io.Reader is permanently stalled.
func TestMultipartUploadCancelAfterBodyStart(t *testing.T) {
	t.Parallel()

	bodyStarted := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 1)
		_, _ = r.Body.Read(buf)
		close(bodyStarted)
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer srv.Close()
	defer srv.CloseClientConnections()

	c, err := brevo.NewClient(
		brevo.WithAPIKey(brevo.NewSecret("test-key")),
		brevo.WithBaseURL(srv.URL),
		brevo.WithTimeout(30*time.Second),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		_, _, uploadErr := c.Files.Upload(ctx, brevo.UploadFile{
			Filename: "stalled-after-start.bin",
			Body:     pr,
		}, "", 0, "")
		done <- uploadErr
	}()

	// Wait until the server has actually read the start of the multipart body
	// (headers + boundary) so net/http's writeLoop is actively blocked on io.Pipe.
	select {
	case <-bodyStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("server never received the start of the multipart body")
	}

	cancel()

	select {
	case uploadErr := <-done:
		if uploadErr == nil {
			t.Fatal("expected cancellation error after body start")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("multipart upload hung after context cancellation once body started")
	}
}

// TestMultipartUploadIdleTimeoutAfterBodyStart verifies that the inactivity
// timeout unblocks doMultipart promptly after the server has received the
// beginning of the multipart body and the caller's io.Reader stops delivering
// bytes.
func TestMultipartUploadIdleTimeoutAfterBodyStart(t *testing.T) {
	t.Parallel()

	bodyStarted := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 1)
		_, _ = r.Body.Read(buf)
		close(bodyStarted)
		_, _ = io.Copy(io.Discard, r.Body)
	}))
	defer srv.Close()
	defer srv.CloseClientConnections()

	c, err := brevo.NewClient(
		brevo.WithAPIKey(brevo.NewSecret("test-key")),
		brevo.WithBaseURL(srv.URL),
		brevo.WithTimeout(50*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()

	done := make(chan error, 1)
	go func() {
		_, _, uploadErr := c.Files.Upload(t.Context(), brevo.UploadFile{
			Filename: "idle-after-start.bin",
			Body:     pr,
		}, "", 0, "")
		done <- uploadErr
	}()

	select {
	case <-bodyStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("server never received the start of the multipart body")
	}

	select {
	case uploadErr := <-done:
		if uploadErr == nil {
			t.Fatal("expected idle timeout error after body start")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("multipart upload hung after idle timeout once body started")
	}
}
