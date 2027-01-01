package asaas

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DefaultDownloadMaxBytes is the default download size ceiling (50 MiB) when
// [DownloadOptions.MaxBytes] is zero or negative.
const DefaultDownloadMaxBytes int64 = 50 << 20

var (
	// ErrFileTooLarge is returned when the server declares or sends more bytes
	// than [DownloadOptions.MaxBytes].
	ErrFileTooLarge = errors.New("asaas: downloaded file exceeds max size")
	// ErrTruncatedResponse is returned when the stream ends before delivering
	// the byte count declared by Content-Length.
	ErrTruncatedResponse = errors.New("asaas: downloaded response was truncated")
	// ErrUnsafeFilename is returned when a filename from Content-Disposition
	// or a fallback starts with a dot, contains path traversal, separators,
	// control characters, or matches a Windows reserved device name.
	ErrUnsafeFilename = errors.New("asaas: unsafe download filename")
	// ErrFileExists is returned when a target file already exists and overwrite
	// is disabled.
	ErrFileExists = errors.New("asaas: destination file already exists")
	// ErrNoContent is returned when the server responds with HTTP 204 No
	// Content instead of a file body.
	ErrNoContent = errors.New("asaas: server returned 204 no content instead of a file")
	// ErrUnexpectedPartialContent is returned when the server responds with
	// HTTP 206 Partial Content without an explicit range request.
	ErrUnexpectedPartialContent = errors.New("asaas: server returned unexpected 206 partial content")
)

// DownloadOptions configures size limits and overwrite behavior for streaming
// binary downloads such as installment payment books.
type DownloadOptions struct {
	// MaxBytes is the maximum number of bytes accepted from the response body.
	// When zero or negative, [DefaultDownloadMaxBytes] (50 MiB) is used.
	MaxBytes int64
	// Overwrite allows replacing an existing destination file. When false (the
	// default), saving to an existing path returns [ErrFileExists] without
	// modifying the existing file.
	Overwrite bool
}

// maxBytes returns the effective byte limit.
func (o DownloadOptions) maxBytes() int64 {
	if o.MaxBytes <= 0 {
		return DefaultDownloadMaxBytes
	}
	return o.MaxBytes
}

// DownloadMetadata describes a completed streaming file download.
type DownloadMetadata struct {
	// BytesWritten is the exact number of bytes written to the destination.
	BytesWritten int64
	// ContentType is the response Content-Type header value.
	ContentType string
	// Filename is the validated filename parsed from Content-Disposition, or
	// empty when the header is absent or unsafe.
	Filename string
}

// streamDownload copies a 2xx HTTP response body into dst without buffering
// the file in memory, enforcing opts.maxBytes() and checking Content-Length.
func streamDownload(ctx context.Context, resp *http.Response, dst io.Writer, opts DownloadOptions, now func() time.Time) (DownloadMetadata, error) {
	if resp == nil {
		return DownloadMetadata{}, errors.New("asaas: response must not be nil")
	}
	shouldDrain := false
	defer func() {
		if shouldDrain {
			drainAndClose(resp.Body)
			return
		}
		if resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	if ctx == nil {
		return DownloadMetadata{}, errors.New("asaas: context must not be nil")
	}
	if dst == nil {
		return DownloadMetadata{}, errors.New("asaas: destination writer must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return DownloadMetadata{}, err
	}
	if statusErr := checkDownloadStatus(resp, now); statusErr != nil {
		return DownloadMetadata{}, statusErr
	}

	limit := opts.maxBytes()
	if resp.ContentLength > limit {
		return DownloadMetadata{}, fmt.Errorf("%w: content-length %d exceeds limit %d", ErrFileTooLarge, resp.ContentLength, limit)
	}

	written, err := copyBounded(ctx, dst, resp.Body, limit, resp.ContentLength)
	if err != nil {
		return DownloadMetadata{}, err
	}
	shouldDrain = true

	safeName, _ := FilenameFromHeader(resp.Header)
	return DownloadMetadata{
		BytesWritten: written,
		ContentType:  resp.Header.Get("Content-Type"),
		Filename:     safeName,
	}, nil
}

// saveDownloadToFile downloads a 2xx HTTP response into destPath atomically via
// a 0600 temporary file in the same directory.
func saveDownloadToFile(ctx context.Context, resp *http.Response, destPath string, opts DownloadOptions, now func() time.Time) (DownloadMetadata, error) {
	return saveDownloadToFileWithFS(ctx, resp, destPath, opts, now, defaultDownloadFS())
}

// saveDownloadToFileWithFS implements saveDownloadToFile using fs for
// filesystem operations so tests can inject errors without mutating globals.
func saveDownloadToFileWithFS(ctx context.Context, resp *http.Response, destPath string, opts DownloadOptions, now func() time.Time, fs downloadFS) (DownloadMetadata, error) {
	if resp == nil {
		return DownloadMetadata{}, errors.New("asaas: response must not be nil")
	}
	shouldDrain := false
	defer func() {
		if shouldDrain {
			drainAndClose(resp.Body)
			return
		}
		if resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	if ctx == nil {
		return DownloadMetadata{}, errors.New("asaas: context must not be nil")
	}
	if strings.TrimSpace(destPath) == "" {
		return DownloadMetadata{}, errors.New("asaas: destination path must not be empty")
	}
	if err := ctx.Err(); err != nil {
		return DownloadMetadata{}, err
	}
	if statusErr := checkDownloadStatus(resp, now); statusErr != nil {
		return DownloadMetadata{}, statusErr
	}

	limit := opts.maxBytes()
	if resp.ContentLength > limit {
		return DownloadMetadata{}, fmt.Errorf("%w: content-length %d exceeds limit %d", ErrFileTooLarge, resp.ContentLength, limit)
	}
	if !opts.Overwrite {
		if _, statErr := fs.stat(destPath); statErr == nil {
			return DownloadMetadata{}, fmt.Errorf("%w: %s", ErrFileExists, destPath)
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return DownloadMetadata{}, fmt.Errorf("asaas: stat destination file: %w", statErr)
		}
	}

	dir := filepath.Dir(destPath)
	tmp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return DownloadMetadata{}, fmt.Errorf("asaas: create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	written, err := copyBounded(ctx, tmp, resp.Body, limit, resp.ContentLength)
	if err != nil {
		return DownloadMetadata{}, err
	}
	if err := fs.close(tmp); err != nil {
		return DownloadMetadata{}, fmt.Errorf("asaas: close temp file: %w", err)
	}
	if !opts.Overwrite {
		if err := commitExclusiveFileWithFS(ctx, tmpPath, destPath, os.Link, fs); err != nil {
			return DownloadMetadata{}, err
		}
		_ = os.Remove(tmpPath)
	} else {
		if err := os.Rename(tmpPath, destPath); err != nil {
			return DownloadMetadata{}, fmt.Errorf("asaas: rename temp file: %w", err)
		}
	}
	committed = true
	shouldDrain = true

	safeName, _ := FilenameFromHeader(resp.Header)
	return DownloadMetadata{
		BytesWritten: written,
		ContentType:  resp.Header.Get("Content-Type"),
		Filename:     safeName,
	}, nil
}

// commitExclusiveFile publishes tmpPath at destPath without overwriting an
// existing file. It tries linkFn (typically [os.Link]) first for atomic
// non-clobbering creation; when hard links are unsupported by the filesystem,
// it falls back to creating destPath with O_CREATE|O_EXCL and copying from
// tmpPath, removing destPath on any error or context cancellation so no
// partial file is ever left behind.
func commitExclusiveFile(ctx context.Context, tmpPath, destPath string, linkFn func(oldname, newname string) error) error {
	return commitExclusiveFileWithFS(ctx, tmpPath, destPath, linkFn, defaultDownloadFS())
}

// commitExclusiveFileWithFS implements commitExclusiveFile using fs for
// filesystem operations so tests can inject errors without mutating globals.
func commitExclusiveFileWithFS(ctx context.Context, tmpPath, destPath string, linkFn func(oldname, newname string) error, fs downloadFS) error {
	linkErr := linkFn(tmpPath, destPath)
	if linkErr == nil {
		return nil
	}
	if errors.Is(linkErr, os.ErrExist) {
		return fmt.Errorf("%w: %s", ErrFileExists, destPath)
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	src, err := os.Open(tmpPath) //nolint:gosec // tmpPath was created by os.CreateTemp in the destination directory
	if err != nil {
		return fmt.Errorf("asaas: open temp file for copy: %w", err)
	}
	defer func() { _ = src.Close() }()

	dst, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // destPath is explicitly provided by the caller
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrFileExists, destPath)
		}
		return fmt.Errorf("asaas: create destination file: %w", err)
	}

	ok := false
	defer func() {
		if !ok {
			_ = dst.Close()
			_ = os.Remove(destPath)
		}
	}()

	if err := fs.copy(ctx, dst, src); err != nil {
		return err
	}
	if err := fs.close(dst); err != nil {
		return fmt.Errorf("asaas: close destination file: %w", err)
	}
	ok = true
	return nil
}

// downloadFS groups filesystem hooks so download helpers can be tested
// deterministically in parallel without mutating package-level globals.
type downloadFS struct {
	// stat checks destination file existence before writing.
	stat func(string) (os.FileInfo, error)
	// close closes a created temporary or destination file.
	close func(io.Closer) error
	// copy copies bytes from the temporary file into the destination file.
	copy func(context.Context, io.Writer, io.Reader) error
}

// defaultDownloadFS returns the production filesystem hooks backed by os.
func defaultDownloadFS() downloadFS {
	return downloadFS{
		stat:  os.Stat,
		close: func(c io.Closer) error { return c.Close() },
		copy:  copyFileContents,
	}
}

// copyFileContents copies bytes from src to dst until io.EOF, honoring ctx
// cancellation and rejecting short writes.
func copyFileContents(ctx context.Context, dst io.Writer, src io.Reader) error {
	buf := make([]byte, 32<<10)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, readErr := src.Read(buf)
		if n > 0 {
			nw, writeErr := dst.Write(buf[:n])
			if writeErr != nil {
				return fmt.Errorf("asaas: write destination file: %w", writeErr)
			}
			if nw != n {
				return io.ErrShortWrite
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("asaas: read temp file: %w", readErr)
		}
	}
}

// FilenameFromHeader parses the filename parameter (including RFC 5987
// filename*) from a Content-Disposition header and validates it with
// [ValidateFilename].
func FilenameFromHeader(h http.Header) (string, error) {
	if h == nil {
		return "", nil
	}
	raw := strings.TrimSpace(h.Get("Content-Disposition"))
	if raw == "" {
		return "", nil
	}
	_, params, err := mime.ParseMediaType(raw)
	if err != nil {
		return "", fmt.Errorf("%w: malformed content-disposition", ErrUnsafeFilename)
	}
	name, ok := params["filename"]
	if !ok {
		return "", nil
	}
	return ValidateFilename(name)
}

// ValidateFilename verifies that name is a single, safe base filename with no
// leading dot, path traversal, directory separators, drive letters, control
// characters, trailing dots or spaces, or Windows reserved device names.
func ValidateFilename(name string) (string, error) {
	if name == "" || strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("%w: empty filename", ErrUnsafeFilename)
	}
	if strings.HasPrefix(name, ".") {
		return "", fmt.Errorf("%w: hidden filename starting with dot %q", ErrUnsafeFilename, name)
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return "", fmt.Errorf("%w: trailing dot or space in %q", ErrUnsafeFilename, name)
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c < 0x20 || c == 0x7f {
			return "", fmt.Errorf("%w: control character in filename", ErrUnsafeFilename)
		}
		if c == '/' || c == '\\' || c == ':' {
			return "", fmt.Errorf("%w: path separator or colon in %q", ErrUnsafeFilename, name)
		}
	}
	if isWindowsReservedName(name) {
		return "", fmt.Errorf("%w: reserved device name %q", ErrUnsafeFilename, name)
	}
	return name, nil
}

// isWindowsReservedName reports whether the stem of name before the first dot
// matches a Windows reserved device name (case-insensitive).
func isWindowsReservedName(name string) bool {
	stem, _, _ := strings.Cut(name, ".")
	stem = strings.TrimRight(stem, " ")
	switch strings.ToUpper(stem) {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"COM\u00b9", "COM\u00b2", "COM\u00b3",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9",
		"LPT\u00b9", "LPT\u00b2", "LPT\u00b3":
		return true
	default:
		return false
	}
}

// copyBounded copies from src into dst up to limit bytes without writing past
// limit, returning [ErrFileTooLarge] or [ErrTruncatedResponse] when violated.
func copyBounded(ctx context.Context, dst io.Writer, src io.Reader, limit, expectedLen int64) (int64, error) {
	if src == nil {
		if expectedLen > 0 {
			return 0, fmt.Errorf("%w: empty body, expected %d bytes", ErrTruncatedResponse, expectedLen)
		}
		return 0, nil
	}

	buf := make([]byte, 32<<10)
	var written int64
	for {
		if err := ctx.Err(); err != nil {
			return written, err
		}
		n, readErr := src.Read(buf)
		if n > 0 {
			if written+int64(n) > limit {
				return written, fmt.Errorf("%w: exceeded limit of %d bytes", ErrFileTooLarge, limit)
			}
			nw, writeErr := dst.Write(buf[:n])
			written += int64(nw)
			if writeErr != nil {
				return written, fmt.Errorf("asaas: write downloaded file: %w", writeErr)
			}
			if nw != n {
				return written, io.ErrShortWrite
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return written, ctxErr
			}
			if errors.Is(readErr, io.ErrUnexpectedEOF) {
				return written, fmt.Errorf("%w: %w", ErrTruncatedResponse, readErr)
			}
			return written, fmt.Errorf("asaas: read downloaded file: %w", readErr)
		}
	}

	if expectedLen >= 0 && written != expectedLen {
		return written, fmt.Errorf("%w: got %d bytes, expected %d", ErrTruncatedResponse, written, expectedLen)
	}
	return written, nil
}

// checkDownloadStatus rejects 204 No Content, 206 Partial Content, and non-2xx
// responses using the SDK's [parseAPIError].
func checkDownloadStatus(resp *http.Response, now func() time.Time) error {
	if resp.StatusCode == http.StatusNoContent {
		return ErrNoContent
	}
	if resp.StatusCode == http.StatusPartialContent {
		return ErrUnexpectedPartialContent
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	var body []byte
	if resp.Body != nil {
		body, _ = io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	}
	t := time.Now()
	if now != nil {
		t = now()
	}
	var secrets []string
	if resp.Request != nil {
		secrets = extractAuthSecrets(resp.Request, nil)
	}
	return parseAPIError(resp.StatusCode, resp.Header, body, extractRequestID(resp.Header), t, secrets...)
}
