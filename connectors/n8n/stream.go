package n8n

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"strings"
	"sync"
	"time"
)

// defaultStreamIdleTimeout is the default inactivity timeout for streaming
// uploads and downloads when no explicit idle timeout is configured.
const defaultStreamIdleTimeout = 30 * time.Second

// ErrStreamIdleTimeout is returned when a streaming upload or download makes no
// progress for longer than the configured inactivity timeout.
var ErrStreamIdleTimeout = errors.New("n8n: stream inactivity timeout exceeded")

// MultipartFile represents a binary file streamed as a multipart/form-data
// field. Callers remain responsible for closing Reader if it implements
// [io.Closer]; after the call is canceled, Reader must not be reused.
type MultipartFile struct {
	// FieldName is the multipart form field name (for example, "package" or "file").
	FieldName string
	// FileName is the filename sent in Content-Disposition. Control characters
	// are rejected.
	FileName string
	// ContentType is the optional MIME media type (default "application/octet-stream").
	// Validated with [mime.ParseMediaType]; control characters and CR/LF are rejected.
	ContentType string
	// Reader streams the file bytes. Must be non-nil.
	Reader io.Reader
}

// validate checks that f has valid field name, filename, content type, and
// non-nil Reader, returning the normalized Content-Type.
func (f MultipartFile) validate() (string, error) {
	if f.Reader == nil {
		return "", errors.New("n8n: multipart file reader must not be nil")
	}
	if strings.TrimSpace(f.FieldName) == "" || hasControlChars(f.FieldName) {
		return "", errors.New("n8n: invalid multipart field name")
	}
	if strings.TrimSpace(f.FileName) == "" || hasControlChars(f.FileName) {
		return "", errors.New("n8n: invalid multipart filename")
	}
	ct := strings.TrimSpace(f.ContentType)
	if ct == "" {
		return "application/octet-stream", nil
	}
	if hasControlChars(ct) {
		return "", errors.New("n8n: invalid multipart content type")
	}
	if _, _, err := mime.ParseMediaType(ct); err != nil {
		return "", fmt.Errorf("n8n: invalid multipart content type: %w", err)
	}
	return ct, nil
}

// hasControlChars reports whether s contains any ASCII control byte (< 0x20 or
// 0x7f), preventing header injection in multipart headers.
func hasControlChars(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// idleReader wraps an [io.Reader] with a per-read inactivity timeout and
// context cancellation. Each successful read resets the inactivity timer so
// large transfers that keep making progress are never cut off mid-stream.
type idleReader struct {
	// r is the underlying reader.
	r io.Reader
	// ctx is the caller context.
	ctx context.Context
	// idleTimeout is the maximum time allowed between reads.
	idleTimeout time.Duration
	// onCancel, when non-nil, is called if the context or idle timer fires.
	onCancel func(error)
}

// Read reads from the underlying reader, failing with ctx.Err() or
// [ErrStreamIdleTimeout] if no bytes arrive within idleTimeout.
func (ir *idleReader) Read(p []byte) (int, error) {
	if err := ir.ctx.Err(); err != nil {
		return 0, err
	}
	if ir.idleTimeout <= 0 {
		return ir.r.Read(p)
	}
	type readResult struct {
		n   int
		err error
	}
	ch := make(chan readResult, 1)
	go func() {
		n, err := ir.r.Read(p)
		ch <- readResult{n: n, err: err}
	}()
	timer := time.NewTimer(ir.idleTimeout)
	defer timer.Stop()
	select {
	case res := <-ch:
		return res.n, res.err
	case <-ir.ctx.Done():
		if ir.onCancel != nil {
			ir.onCancel(ir.ctx.Err())
		}
		return 0, ir.ctx.Err()
	case <-timer.C:
		if ir.onCancel != nil {
			ir.onCancel(ErrStreamIdleTimeout)
		}
		return 0, ErrStreamIdleTimeout
	}
}

// buildMultipartStream creates a streaming multipart/form-data body reader and
// returns the Content-Type header, the body [io.ReadCloser], and a cleanup
// function. If ctx is canceled while an attachment Reader is blocked, the pipe
// closes immediately so the HTTP request returns without hanging.
func buildMultipartStream(
	ctx context.Context,
	fields map[string]string,
	files []MultipartFile,
	idleTimeout time.Duration,
) (string, io.ReadCloser, error) {
	validatedTypes := make([]string, len(files))
	for i, f := range files {
		ct, err := f.validate()
		if err != nil {
			return "", nil, err
		}
		validatedTypes[i] = ct
	}
	for k := range fields {
		if strings.TrimSpace(k) == "" || hasControlChars(k) {
			return "", nil, fmt.Errorf("n8n: invalid multipart form field name %q", k)
		}
	}

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	contentType := mw.FormDataContentType()

	var closeOnce sync.Once
	closePipeWithErr := func(err error) {
		closeOnce.Do(func() {
			_ = pw.CloseWithError(err)
		})
	}

	go func() {
		// Watch context cancellation so a blocked Reader never stalls the request.
		stopWatch := context.AfterFunc(ctx, func() {
			closePipeWithErr(ctx.Err())
		})
		defer stopWatch()

		if err := writeMultipartBody(ctx, mw, fields, files, validatedTypes, idleTimeout, closePipeWithErr); err != nil {
			closePipeWithErr(err)
			return
		}
		closeOnce.Do(func() {
			_ = pw.Close()
		})
	}()

	return contentType, pr, nil
}

// writeMultipartBody writes text fields and streamed file parts into mw,
// closing it on completion.
func writeMultipartBody(
	ctx context.Context,
	mw *multipart.Writer,
	fields map[string]string,
	files []MultipartFile,
	validatedTypes []string,
	idleTimeout time.Duration,
	onCancel func(error),
) error {
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			return err
		}
	}
	for i, f := range files {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", multipart.FileContentDisposition(f.FieldName, f.FileName))
		h.Set("Content-Type", validatedTypes[i])
		part, err := mw.CreatePart(h)
		if err != nil {
			return err
		}
		src := &idleReader{
			r:           f.Reader,
			ctx:         ctx,
			idleTimeout: idleTimeout,
			onCancel:    onCancel,
		}
		if _, err := io.Copy(part, src); err != nil {
			return err
		}
	}
	return mw.Close()
}
