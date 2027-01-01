package chatwoot_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// TestMultipartUploadAndStreamDownload verifies streaming uploads, downloads,
// filename validation, no-retry guarantees, cancellation, and early-response
// goroutine cleanup.
func TestMultipartUploadAndStreamDownload(t *testing.T) {
	srv := chatwoottest.NewServer(t)
	client, err := srv.Client()
	if err != nil {
		t.Fatalf("srv.Client: %v", err)
	}
	ctx := context.Background()

	// Stream message attachment upload.
	msg, resp, err := client.Messages.CreateWithAttachments(ctx, 1, 100, chatwoot.MessageCreate{
		Content:     "See attached",
		MessageType: chatwoot.MessageTypeOutgoing,
		Private:     true,
		ContentType: "text",
		EchoID:      "echo-1",
	}, []chatwoot.Attachment{
		{
			Filename:    "note.txt",
			ContentType: "text/plain",
			Reader:      strings.NewReader("hello attachment"),
		},
	})
	if err != nil || resp.StatusCode != http.StatusOK || msg.ID != 501 || len(msg.Attachments) != 1 {
		t.Fatalf("CreateWithAttachments: msg=%+v resp=%+v err=%v", msg, resp, err)
	}

	// Stream profile avatar upload.
	prof, resp, err := client.Profile.UpdateAvatar(ctx, chatwoot.Attachment{
		Filename: "avatar.png",
		Reader:   bytes.NewReader([]byte{0x89, 'P', 'N', 'G'}),
	}, map[string]string{"name": "Agent"})
	if err != nil || resp.StatusCode != http.StatusOK || prof.ID != 1 {
		t.Fatalf("UpdateAvatar: prof=%+v resp=%+v err=%v", prof, resp, err)
	}

	// Invalid attachment inputs (including control chars in filename or ContentType)
	// fail locally without calling server.
	before := len(srv.Requests())
	for _, badName := range []string{"", "   ", "bad\nname.txt", "bad\rname.txt", "a\r\nb.txt", "bad\x00.txt", "bad\t.txt"} {
		if _, _, err = client.Messages.CreateWithAttachments(ctx, 1, 100, chatwoot.MessageCreate{}, []chatwoot.Attachment{{Filename: badName, Reader: strings.NewReader("x")}}); err == nil {
			t.Fatalf("expected error for invalid filename %q", badName)
		}
		if _, _, err = client.Profile.UpdateAvatar(ctx, chatwoot.Attachment{Filename: badName, Reader: strings.NewReader("x")}, nil); err == nil {
			t.Fatalf("expected error for invalid avatar filename %q", badName)
		}
	}
	for _, badCT := range []string{"text/plain\r\nX-Injetado: 1", "text/plain\nEvil: 1", "not a valid / mime / type", "text/plain\x00"} {
		if _, _, err = client.Messages.CreateWithAttachments(ctx, 1, 100, chatwoot.MessageCreate{}, []chatwoot.Attachment{{Filename: "ok.txt", ContentType: badCT, Reader: strings.NewReader("x")}}); err == nil {
			t.Fatalf("expected error for invalid ContentType %q", badCT)
		}
	}
	if _, _, err = client.Messages.CreateWithAttachments(ctx, 1, 100, chatwoot.MessageCreate{}, []chatwoot.Attachment{{Filename: "a.txt", Reader: nil}}); err == nil {
		t.Fatal("expected error for nil reader")
	}
	if len(srv.Requests()) != before {
		t.Fatalf("invalid attachment inputs triggered %d HTTP requests", len(srv.Requests())-before)
	}

	// Multipart writes NEVER retry even on 503/429 with DefaultRetryPolicy.
	srv.NextError(http.StatusServiceUnavailable, "unavailable")
	before = len(srv.Requests())
	if _, _, err = client.Messages.CreateWithAttachments(ctx, 1, 100, chatwoot.MessageCreate{Content: "hi"}, []chatwoot.Attachment{{Filename: "a.txt", Reader: strings.NewReader("x")}}); !errors.Is(err, chatwoot.ErrServer) {
		t.Fatalf("want ErrServer, got %v", err)
	}
	if got := len(srv.Requests()) - before; got != 1 {
		t.Fatalf("CreateWithAttachments retried %d times; expected 1 attempt", got)
	}

	srv.NextRateLimit(1)
	before = len(srv.Requests())
	if _, _, err = client.Profile.UpdateAvatar(ctx, chatwoot.Attachment{Filename: "a.png", Reader: strings.NewReader("x")}, nil); !errors.Is(err, chatwoot.ErrRateLimited) {
		t.Fatalf("want ErrRateLimited, got %v", err)
	}
	if got := len(srv.Requests()) - before; got != 1 {
		t.Fatalf("UpdateAvatar retried %d times; expected 1 attempt", got)
	}

	// Stream CSV report download.
	var csvBuf bytes.Buffer
	resp, err = client.Reports.DownloadConversationsSummary(ctx, 1, chatwoot.ReportQueryOptions{}, &csvBuf)
	if err != nil || resp.StatusCode != http.StatusOK || !strings.Contains(csvBuf.String(), "metric,value") {
		t.Fatalf("DownloadConversationsSummary: buf=%q resp=%+v err=%v", csvBuf.String(), resp, err)
	}

	// Failed CSV download writes nothing to dst.
	srv.NextError(http.StatusNotFound, "report unavailable")
	var errBuf bytes.Buffer
	if _, err = client.Reports.DownloadConversationsSummary(ctx, 1, chatwoot.ReportQueryOptions{}, &errBuf); !errors.Is(err, chatwoot.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if errBuf.Len() != 0 {
		t.Fatalf("expected 0 bytes written on failed download, got %d", errBuf.Len())
	}

	// Download exceeding maxResponseBytes returns ErrResponseTooLarge.
	tinyClient, err := srv.Client(chatwoot.WithMaxResponseBytes(4))
	if err != nil {
		t.Fatalf("srv.Client: %v", err)
	}
	var tinyBuf bytes.Buffer
	if _, err = tinyClient.Reports.DownloadConversationsSummary(ctx, 1, chatwoot.ReportQueryOptions{}, &tinyBuf); !errors.Is(err, chatwoot.ErrResponseTooLarge) {
		t.Fatalf("want ErrResponseTooLarge, got %v", err)
	}
	// Per-call DownloadOptions.MaxBytes overrides client maxResponseBytes.
	var capBuf bytes.Buffer
	if _, err = client.Reports.DownloadConversationsSummary(ctx, 1, chatwoot.ReportQueryOptions{}, &capBuf, chatwoot.DownloadOptions{MaxBytes: 4}); !errors.Is(err, chatwoot.ErrResponseTooLarge) {
		t.Fatalf("want ErrResponseTooLarge from per-call DownloadOptions.MaxBytes, got %v", err)
	}
	if _, err = client.Reports.DownloadConversationsSummary(ctx, 1, chatwoot.ReportQueryOptions{}, nil); err == nil {
		t.Fatal("expected error for nil download writer")
	}
}

// TestMultipartAccentedQuotedFilenameAndStalledReaderCancel reproduces the S3
// proof cases: accented/quoted filenames use RFC 7578 escaping via
// multipart.FileContentDisposition, ContentType header injection is rejected,
// and canceling a stalled Reader returns control promptly.
func TestMultipartAccentedQuotedFilenameAndStalledReaderCancel(t *testing.T) {
	var rawBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		rawBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	defer srv.Close()

	client, err := chatwoot.NewClient(
		chatwoot.WithBaseURL(srv.URL),
		chatwoot.WithBearerToken(chatwoot.NewSecret("tok")),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Accented filename with embedded quotes succeeds and escapes safely.
	_, _, err = client.Messages.CreateWithAttachments(context.Background(), 1, 2, chatwoot.MessageCreate{Content: "x"}, []chatwoot.Attachment{
		{
			Filename:    `orçamento "a".pdf`,
			ContentType: "application/pdf",
			Reader:      strings.NewReader("pdf-bytes"),
		},
	})
	if err != nil {
		t.Fatalf("accented/quoted filename failed: %v", err)
	}
	if !strings.Contains(rawBody, `filename="orçamento \"a\".pdf"`) {
		t.Fatalf("unexpected Content-Disposition in body:\n%s", rawBody)
	}

	// Stalled Reader: canceling ctx must return control promptly without hanging.
	pr, pw := io.Pipe()
	defer func() {
		_ = pr.Close()
		_ = pw.Close()
	}()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, _, callErr := client.Messages.CreateWithAttachments(ctx, 1, 2, chatwoot.MessageCreate{}, []chatwoot.Attachment{
			{Filename: "stalled.bin", Reader: pr},
		})
		done <- callErr
	}()
	cancel()
	select {
	case callErr := <-done:
		if callErr == nil {
			t.Fatal("expected error when canceling stalled reader")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stalled reader did not return control after context cancellation")
	}
}

// TestMultipartEarlyServerResponseNoGoroutineLeak verifies that when the server
// responds immediately without draining the multipart upload stream,
// CreateWithAttachments returns cleanly and the streaming goroutine exits
// without hanging.
func TestMultipartEarlyServerResponseNoGoroutineLeak(t *testing.T) {
	var hits atomic.Int32
	earlySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		_, _ = w.Write([]byte(`{"error":"file too large"}`))
	}))
	defer earlySrv.Close()

	client, err := chatwoot.NewClient(
		chatwoot.WithBaseURL(earlySrv.URL),
		chatwoot.WithBearerToken(chatwoot.NewSecret("tok")),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Infinite reader simulates a large streamed upload; doMultipart must close
	// the pipe and let the writer goroutine exit once the server responds early.
	infinite := io.LimitReader(infiniteZeroReader{}, 64<<20)
	_, _, err = client.Messages.CreateWithAttachments(context.Background(), 1, 100, chatwoot.MessageCreate{Content: "big"}, []chatwoot.Attachment{
		{Filename: "big.bin", Reader: infinite},
	})
	if err == nil {
		t.Fatal("expected error from early 413 response")
	}
	if hits.Load() != 1 {
		t.Fatalf("want 1 attempt, got %d", hits.Load())
	}

	// Canceled context stops upload immediately.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err = client.Messages.CreateWithAttachments(cctx, 1, 100, chatwoot.MessageCreate{Content: "canceled"}, []chatwoot.Attachment{
		{Filename: "a.bin", Reader: strings.NewReader("data")},
	}); err == nil {
		t.Fatal("expected error on canceled context")
	}
}

// infiniteZeroReader streams zero bytes without allocating large buffers.
type infiniteZeroReader struct{}

// Read fills p with zero bytes.
func (infiniteZeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// TestStreamingIdleTimeoutAndProgress verifies that streaming uploads and
// downloads renew their inactivity timeout on transferred bytes and abort
// promptly when the stream stalls.
func TestStreamingIdleTimeoutAndProgress(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/reports/conversations_summary"):
			flusher, ok := w.(http.Flusher)
			if !ok {
				http.Error(w, "no flusher", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/csv")
			w.WriteHeader(http.StatusOK)
			if r.URL.Query().Get("type") == "stall" {
				_, _ = w.Write([]byte("h\n"))
				flusher.Flush()
				<-r.Context().Done()
				return
			}
			for i := 0; i < 4; i++ {
				_, _ = w.Write([]byte("row\n"))
				flusher.Flush()
				timer := time.NewTimer(45 * time.Millisecond)
				select {
				case <-timer.C:
				case <-r.Context().Done():
					timer.Stop()
					return
				}
			}
		default:
			_, _ = io.Copy(io.Discard, r.Body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":1}`))
		}
	}))
	defer srv.Close()

	// 1. Active slow download (4 * 45ms = 180ms) must succeed under a 120ms idle timeout.
	activeClient, err := chatwoot.NewClient(
		chatwoot.WithBaseURL(srv.URL),
		chatwoot.WithBearerToken(chatwoot.NewSecret("tok")),
		chatwoot.WithTimeout(120*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	var dst bytes.Buffer
	if _, err = activeClient.Reports.DownloadConversationsSummary(context.Background(), 1, chatwoot.ReportQueryOptions{Type: "account"}, &dst); err != nil {
		t.Fatalf("active slow download should not hit idle timeout: %v", err)
	}
	if dst.String() != "row\nrow\nrow\nrow\n" {
		t.Fatalf("unexpected downloaded content: %q", dst.String())
	}

	// 2. Stalled download must fail promptly when idle timeout fires.
	stallClient, err := chatwoot.NewClient(
		chatwoot.WithBaseURL(srv.URL),
		chatwoot.WithBearerToken(chatwoot.NewSecret("tok")),
		chatwoot.WithTimeout(30*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	dst.Reset()
	if _, err = stallClient.Reports.DownloadConversationsSummary(context.Background(), 1, chatwoot.ReportQueryOptions{Type: "stall"}, &dst); err == nil {
		t.Fatal("expected idle timeout error on stalled download")
	}

	// 3. Stalled upload reader must fail promptly when idle timeout fires.
	pr, pw := io.Pipe()
	defer func() { _ = pw.Close() }()
	if _, _, err = stallClient.Messages.CreateWithAttachments(context.Background(), 1, 100, chatwoot.MessageCreate{Content: "stall"}, []chatwoot.Attachment{
		{Filename: "stall.bin", Reader: pr},
	}); err == nil {
		t.Fatal("expected idle timeout error on stalled upload")
	}
}
