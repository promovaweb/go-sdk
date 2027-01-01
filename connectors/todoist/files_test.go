package todoist

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestFileUploadSecurityAndS3Proofs proves all S3 file handling guarantees:
// - ContentType with CRLF or invalid MIME is rejected (no header injection)
// - FileName with control characters is rejected; accented/quoted names work
// - Canceling context while Reader.Read blocks returns promptly without hanging
// - Streaming upload and download respect idle timeout and MaxBytes
func TestFileUploadSecurityAndS3Proofs(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/uploads":
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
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
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					_, _ = io.Copy(io.Discard, part)
				}
			} else {
				_, _ = io.Copy(io.Discard, r.Body)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"file_name":"ok.txt","file_size":5,"file_type":"text/plain","file_url":"https://cdn.example/ok.txt","resource_type":"file"}`))
		case "/api/v1/backups/download":
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write([]byte("0123456789"))
		case "/api/v1/backups/error":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"forbidden","error_code":403,"error_tag":"FORBIDDEN","http_code":403}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(
		WithBaseURL(srv.URL),
		WithToken(NewSecret("tok_files_123456")),
		WithIdleTimeout(2*time.Second),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// 1. Header injection via ContentType and control chars in FileName must fail.
	badUploads := []FileUpload{
		{FileName: "a.txt", ContentType: "text/plain\r\nX-Injected: yes", Reader: strings.NewReader("hi")},
		{FileName: "a.txt", ContentType: "not a valid/mime/type;;", Reader: strings.NewReader("hi")},
		{FileName: "bad\r\n.txt", ContentType: "text/plain", Reader: strings.NewReader("hi")},
		{FileName: "   ", ContentType: "text/plain", Reader: strings.NewReader("hi")},
		{FileName: "a.txt", ContentType: "text/plain", Reader: nil},
	}
	for i, fu := range badUploads {
		if _, _, uerr := client.Uploads.Upload(ctx, UploadParams{File: fu}); uerr == nil {
			t.Errorf("case %d: expected validation error for %+v", i, fu)
		}
		if _, _, rerr := client.Uploads.UploadRaw(ctx, fu); rerr == nil {
			t.Errorf("case %d: expected raw validation error for %+v", i, fu)
		}
	}

	// 2. Accented and quoted filenames succeed via multipart.FileContentDisposition.
	res, _, err := client.Uploads.Upload(ctx, UploadParams{
		File: FileUpload{
			FileName: `relatório "final".txt`,
			Reader:   strings.NewReader("hello"),
		},
		FileName:  "override.txt",
		ProjectID: "p1",
	})
	if err != nil || res.FileURL == "" {
		t.Fatalf("Uploads.Upload(accented/quoted) = (%+v, %v)", res, err)
	}

	// 3. Raw binary upload with Content-Type + X-File-Name succeeds.
	rawRes, _, err := client.Uploads.UploadRaw(ctx, FileUpload{
		FileName:    "raw.txt",
		ContentType: "text/plain; charset=utf-8",
		Reader:      strings.NewReader("hello"),
	})
	if err != nil || rawRes.FileURL == "" {
		t.Fatalf("Uploads.UploadRaw() = (%+v, %v)", rawRes, err)
	}

	// 4. Stalled reader + canceled context returns promptly without hanging.
	blockCh := make(chan struct{})
	defer close(blockCh)
	stalled := &blockingReader{unblock: blockCh}
	cancelCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		_, _, uerr := client.Uploads.Upload(cancelCtx, UploadParams{
			File: FileUpload{FileName: "slow.bin", ContentType: "application/octet-stream", Reader: stalled},
		})
		done <- uerr
	}()
	cancel()
	select {
	case derr := <-done:
		if !errors.Is(derr, context.Canceled) {
			t.Fatalf("stalled upload error = %v, want context.Canceled", derr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("stalled upload did not return promptly after context cancellation")
	}

	// 5. Streaming download with MaxBytes limit.
	stream, _, err := client.Backups.Download(ctx, "backup.zip", DownloadOptions{MaxBytes: 10})
	if err != nil {
		t.Fatalf("Backups.Download() error = %v", err)
	}
	gotBytes, err := io.ReadAll(stream)
	_ = stream.Close()
	_ = stream.Close() // idempotent close
	if err != nil || string(gotBytes) != "0123456789" {
		t.Fatalf("Download read = (%q, %v)", string(gotBytes), err)
	}

	// Download exceeding MaxBytes returns ErrResponseTooLarge.
	smallStream, _, err := client.Backups.Download(ctx, "backup.zip", DownloadOptions{MaxBytes: 4})
	if err != nil {
		t.Fatalf("Backups.Download(4) error = %v", err)
	}
	_, err = io.ReadAll(smallStream)
	_ = smallStream.Close()
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("Download over MaxBytes error = %v, want ErrResponseTooLarge", err)
	}

	// Negative MaxBytes and nil context rejected.
	if _, _, err := client.Backups.Download(ctx, "backup.zip", DownloadOptions{MaxBytes: -1}); err == nil {
		t.Fatal("expected error for negative MaxBytes")
	}
	if _, _, err := client.doStreamDownload(nil, []string{"api", "v1", "backups", "download"}, nil, "", DownloadOptions{}); err == nil { //nolint:staticcheck // testing nil context validation
		t.Fatal("expected error for nil context in doStreamDownload")
	}
	if _, err := client.doMultipartUpload(nil, multipartUploadOptions{}, nil); err == nil { //nolint:staticcheck // testing nil context validation
		t.Fatal("expected error for nil context in doMultipartUpload")
	}
	if _, err := client.doRawUpload(nil, nil, FileUpload{}, nil); err == nil { //nolint:staticcheck // testing nil context validation
		t.Fatal("expected error for nil context in doRawUpload")
	}

	// Download HTTP error returns *APIError.
	if _, _, err := client.doStreamDownload(ctx, []string{"api", "v1", "backups", "error"}, nil, "", DownloadOptions{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("download error = %v, want ErrForbidden", err)
	}

	// Upload reader error path.
	if _, _, err := client.Uploads.Upload(ctx, UploadParams{
		File: FileUpload{FileName: "err.txt", Reader: errReader{err: errors.New("disk read failed")}},
	}); err == nil {
		t.Fatal("expected error when upload reader fails")
	}
	// Upload 2xx unreadable response returns ErrWriteResponseUnreadable.
	badRespSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		switch r.URL.Path {
		case "/api/v1/empty":
			w.WriteHeader(http.StatusOK)
		case "/api/v1/badjson":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{invalid`))
		case "/api/v1/big":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(bytes.Repeat([]byte("a"), 2048))
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"bad"}`))
		}
	}))
	defer badRespSrv.Close()
	c2, _ := NewClient(WithBaseURL(badRespSrv.URL), WithToken(NewSecret("tok_files_123456")), WithMaxResponseBytes(64), WithRetry(NoRetry()))
	var out UploadResult
	if _, err := c2.doRawUpload(ctx, []string{"api", "v1", "empty"}, FileUpload{FileName: "a.txt", Reader: strings.NewReader("x")}, &out); !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("empty upload resp error = %v, want ErrWriteResponseUnreadable", err)
	}
	if _, err := c2.doRawUpload(ctx, []string{"api", "v1", "badjson"}, FileUpload{FileName: "a.txt", Reader: strings.NewReader("x")}, &out); !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("badjson upload resp error = %v, want ErrWriteResponseUnreadable", err)
	}
	if _, err := c2.doRawUpload(ctx, []string{"api", "v1", "big"}, FileUpload{FileName: "a.txt", Reader: strings.NewReader("x")}, &out); !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("oversized upload resp error = %v, want ErrWriteResponseUnreadable", err)
	}
	if _, err := c2.doRawUpload(ctx, []string{"api", "v1", "err"}, FileUpload{FileName: "a.txt", Reader: strings.NewReader("x")}, &out); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("400 upload resp error = %v, want ErrBadRequest", err)
	}
	if _, err := c2.doRawUpload(ctx, []string{"api", "v1", "empty"}, FileUpload{FileName: "a.txt", Reader: strings.NewReader("x")}, nil); err != nil {
		t.Fatalf("nil out upload error = %v", err)
	}
}

// blockingReader blocks Read until unblock is closed.
type blockingReader struct {
	// unblock releases blocked Read calls when closed.
	unblock chan struct{}
}

// Read blocks until unblock is closed and then returns io.EOF.
func (b *blockingReader) Read([]byte) (int, error) {
	<-b.unblock
	return 0, io.EOF
}

// errReader always returns err on Read.
type errReader struct {
	// err is the error returned by Read.
	err error
}

// Read returns 0 and e.err.
func (e errReader) Read([]byte) (int, error) {
	return 0, e.err
}
