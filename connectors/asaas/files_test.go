package asaas

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestUploadValidationAndEdgeCases verifies upload input validation, control
// character stripping, size mismatch detection, and cancellation.
func TestUploadValidationAndEdgeCases(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	if _, err := UploadFileFromPath(t.TempDir()); !errors.Is(err, ErrInvalidFileName) {
		t.Fatalf("dir path err = %v, want ErrInvalidFileName", err)
	}
	if _, err := UploadFileFromPath(filepath.Join(t.TempDir(), "missing.pdf")); err == nil {
		t.Fatal("expected error for missing file")
	}

	if _, err := newUploadRequest(ctx, http.MethodPost, "https://example.com", uploadForm{
		fields: []uploadField{{name: "bad\r\nfield", value: "v"}},
	}); !errors.Is(err, ErrInvalidFieldName) {
		t.Fatalf("bad field name err = %v, want ErrInvalidFieldName", err)
	}

	if _, err := newUploadRequest(ctx, http.MethodPost, "https://example.com", uploadForm{
		files: []UploadFile{{FileName: "a.txt"}},
	}); !errors.Is(err, ErrMissingFileSource) {
		t.Fatalf("missing source err = %v, want ErrMissingFileSource", err)
	}

	if _, err := newUploadRequest(ctx, http.MethodPost, "https://example.com", uploadForm{
		files: []UploadFile{{
			FileName: "a.txt",
			Open:     func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("x")), nil },
			Reader:   strings.NewReader("x"),
		}},
	}); !errors.Is(err, ErrAmbiguousFileSource) {
		t.Fatalf("ambiguous source err = %v, want ErrAmbiguousFileSource", err)
	}

	if _, err := newUploadRequest(ctx, http.MethodPost, "https://example.com", uploadForm{
		files: []UploadFile{{
			FileName: "\r\n",
			Reader:   strings.NewReader("x"),
		}},
	}); !errors.Is(err, ErrInvalidFileName) {
		t.Fatalf("empty cleaned filename err = %v, want ErrInvalidFileName", err)
	}

	if _, err := newUploadRequest(ctx, http.MethodPost, "https://example.com", uploadForm{
		files: []UploadFile{{
			FileName:    "a.txt",
			ContentType: "text/plain\r\nX-Inject: 1",
			Reader:      strings.NewReader("x"),
		}},
	}); !errors.Is(err, ErrInvalidContentType) {
		t.Fatalf("control content-type err = %v, want ErrInvalidContentType", err)
	}

	// Size mismatch when declared Size differs from actual stream length.
	req, err := newUploadRequest(ctx, http.MethodPost, "https://example.com", uploadForm{
		files: []UploadFile{{
			FileName:    "short.bin",
			ContentType: "application/octet-stream",
			Size:        100,
			Reader:      strings.NewReader("tiny"),
		}},
	})
	if err != nil {
		t.Fatalf("newUploadRequest: %v", err)
	}
	if _, readErr := io.ReadAll(req.Body); !errors.Is(readErr, ErrSizeMismatch) {
		t.Fatalf("size mismatch err = %v, want ErrSizeMismatch", readErr)
	}
	_ = req.Body.Close()
}

// TestDownloadHeaderAndTruncation verifies FilenameFromHeader, truncated
// response detection, and canceled context handling.
func TestDownloadHeaderAndTruncation(t *testing.T) {
	t.Parallel()

	h := http.Header{"Content-Disposition": []string{`attachment; filename="relatorio.pdf"`}}
	name, err := FilenameFromHeader(h)
	if err != nil || name != "relatorio.pdf" {
		t.Fatalf("FilenameFromHeader = (%q, %v)", name, err)
	}

	badH := http.Header{"Content-Disposition": []string{`attachment; filename="../etc/passwd"`}}
	if _, badErr := FilenameFromHeader(badH); !errors.Is(badErr, ErrUnsafeFilename) {
		t.Fatalf("unsafe header err = %v, want ErrUnsafeFilename", badErr)
	}

	// Truncated response: Content-Length says 100 but body has 5 bytes.
	resp := &http.Response{
		StatusCode:    http.StatusOK,
		Header:        http.Header{"Content-Type": []string{"application/pdf"}},
		ContentLength: 100,
		Body:          io.NopCloser(strings.NewReader("short")),
	}
	var dst bytes.Buffer
	if _, streamErr := streamDownload(context.Background(), resp, &dst, DownloadOptions{}, nil); !errors.Is(streamErr, ErrTruncatedResponse) {
		t.Fatalf("truncated err = %v, want ErrTruncatedResponse", streamErr)
	}

	// Canceled context fails before reading.
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	resp2 := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader("data")),
	}
	if _, cancelErr := streamDownload(cancelCtx, resp2, &dst, DownloadOptions{}, nil); !errors.Is(cancelErr, context.Canceled) {
		t.Fatalf("canceled err = %v, want context.Canceled", cancelErr)
	}

	// Nil guards and empty path validation.
	if _, nilErr := streamDownload(context.Background(), nil, &dst, DownloadOptions{}, nil); nilErr == nil {
		t.Fatal("expected error for nil response")
	}
	if _, nilErr := streamDownload(context.Background(), &http.Response{StatusCode: http.StatusOK}, nil, DownloadOptions{}, nil); nilErr == nil {
		t.Fatal("expected error for nil writer")
	}
	if _, nilErr := saveDownloadToFile(context.Background(), nil, "a.pdf", DownloadOptions{}, nil); nilErr == nil {
		t.Fatal("expected error for nil response in saveDownloadToFile")
	}
	if _, emptyErr := saveDownloadToFile(context.Background(), &http.Response{StatusCode: http.StatusOK}, " ", DownloadOptions{}, nil); emptyErr == nil {
		t.Fatal("expected error for empty destPath")
	}
	// Content-Length exceeding limit rejected before reading.
	bigResp := &http.Response{
		StatusCode:    http.StatusOK,
		Header:        http.Header{},
		ContentLength: 500,
		Body:          io.NopCloser(strings.NewReader("x")),
	}
	if _, bigErr := saveDownloadToFile(context.Background(), bigResp, filepath.Join(t.TempDir(), "big.pdf"), DownloadOptions{MaxBytes: 100}, nil); !errors.Is(bigErr, ErrFileTooLarge) {
		t.Fatalf("big content-length err = %v, want ErrFileTooLarge", bigErr)
	}
	// Empty header and malformed Content-Disposition.
	if emptyName, emptyErr := FilenameFromHeader(nil); emptyErr != nil || emptyName != "" {
		t.Fatalf("nil header = (%q, %v)", emptyName, emptyErr)
	}
	if _, malErr := FilenameFromHeader(http.Header{"Content-Disposition": []string{"invalid; ; ="}}); !errors.Is(malErr, ErrUnsafeFilename) {
		t.Fatalf("malformed header err = %v, want ErrUnsafeFilename", malErr)
	}
}

// TestSaveDownloadToFileOverwriteAndLinkFallback verifies that
// saveDownloadToFile returns ErrFileExists when Overwrite is false, replaces
// when Overwrite is true, and falls back to O_CREATE|O_EXCL copy when hard
// links are unsupported without leaving partial files on error.
func TestSaveDownloadToFileOverwriteAndLinkFallback(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	dest := filepath.Join(dir, "book.pdf")
	if err := os.WriteFile(dest, []byte("original-content"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	resp1 := &http.Response{
		StatusCode:    http.StatusOK,
		Header:        http.Header{"Content-Type": []string{"application/pdf"}},
		ContentLength: int64(len("%PDF-1.4 new")),
		Body:          io.NopCloser(strings.NewReader("%PDF-1.4 new")),
	}
	if _, err := saveDownloadToFile(context.Background(), resp1, dest, DownloadOptions{}, nil); !errors.Is(err, ErrFileExists) {
		t.Fatalf("saveDownloadToFile with Overwrite=false: got %v, want ErrFileExists", err)
	}
	if got, _ := os.ReadFile(dest); string(got) != "original-content" {
		t.Fatalf("existing file was overwritten: got %q, want %q", got, "original-content")
	}

	resp2 := &http.Response{
		StatusCode:    http.StatusOK,
		Header:        http.Header{"Content-Type": []string{"application/pdf"}},
		ContentLength: int64(len("%PDF-1.4 new")),
		Body:          io.NopCloser(strings.NewReader("%PDF-1.4 new")),
	}
	if _, err := saveDownloadToFile(context.Background(), resp2, dest, DownloadOptions{Overwrite: true}, nil); err != nil {
		t.Fatalf("saveDownloadToFile with Overwrite=true: %v", err)
	}
	if got, _ := os.ReadFile(dest); string(got) != "%PDF-1.4 new" {
		t.Fatalf("file after Overwrite=true = %q, want %q", got, "%PDF-1.4 new")
	}

	// Fallback when hard links are unsupported (e.g. FAT/exFAT/network FS).
	unsupportedLink := func(_, _ string) error { return errors.ErrUnsupported }

	tmp1 := filepath.Join(dir, "src1.tmp")
	if err := os.WriteFile(tmp1, []byte("fallback-payload"), 0o600); err != nil {
		t.Fatalf("WriteFile tmp1: %v", err)
	}
	fallbackDest := filepath.Join(dir, "fallback.pdf")
	if err := commitExclusiveFile(context.Background(), tmp1, fallbackDest, unsupportedLink); err != nil {
		t.Fatalf("commitExclusiveFile fallback: %v", err)
	}
	if got, err := os.ReadFile(fallbackDest); err != nil || string(got) != "fallback-payload" {
		t.Fatalf("fallback file = (%q, %v), want fallback-payload", got, err)
	}

	// Fallback against an existing file must return ErrFileExists without clobbering.
	if err := commitExclusiveFile(context.Background(), tmp1, fallbackDest, unsupportedLink); !errors.Is(err, ErrFileExists) {
		t.Fatalf("commitExclusiveFile fallback existing: got %v, want ErrFileExists", err)
	}

	// Fallback with canceled context must fail and leave no partial destination file.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	canceledDest := filepath.Join(dir, "canceled.pdf")
	if err := commitExclusiveFile(canceledCtx, tmp1, canceledDest, unsupportedLink); !errors.Is(err, context.Canceled) {
		t.Fatalf("commitExclusiveFile canceled: got %v, want context.Canceled", err)
	}
	if _, statErr := os.Stat(canceledDest); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("canceled destination file should not exist, stat err = %v", statErr)
	}
}
