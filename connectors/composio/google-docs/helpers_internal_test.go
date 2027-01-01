package docs

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// errReader is an io.Reader that always returns err.
type errReader struct {
	// err is the fixed error returned by Read.
	err error
}

// Read always returns 0 and r.err.
func (r errReader) Read([]byte) (int, error) {
	return 0, r.err
}

// TestCopyStreamWithLimitsIncompleteEOF verifies copyStreamWithLimits returns
// ErrIncompleteDownload on short EOF and wraps other read errors safely.
func TestCopyStreamWithLimitsIncompleteEOF(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	var expired bool
	timer := time.NewTimer(time.Second)
	defer timer.Stop()

	var dst bytes.Buffer
	written, err := copyStreamWithLimits(
		context.Background(),
		timer,
		&mu,
		&expired,
		strings.NewReader("short"),
		100,
		&dst,
		time.Second,
		MaxPDFExportBytes,
	)
	if !errors.Is(err, ErrIncompleteDownload) || written != 5 {
		t.Fatalf("written=%d err=%v, want 5 and ErrIncompleteDownload", written, err)
	}

	if _, err := copyStreamWithLimits(
		context.Background(),
		timer,
		&mu,
		&expired,
		errReader{err: io.ErrClosedPipe},
		-1,
		&dst,
		time.Second,
		MaxPDFExportBytes,
	); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("read err = %v, want io.ErrClosedPipe", err)
	}
}

// TestSanitizeDownloadErrorFallback verifies sanitizeDownloadError wraps
// non-url.Error failures without panicking.
func TestSanitizeDownloadErrorFallback(t *testing.T) {
	t.Parallel()

	err := sanitizeDownloadError(context.Background(), io.ErrClosedPipe)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("err = %v, want io.ErrClosedPipe", err)
	}
}
