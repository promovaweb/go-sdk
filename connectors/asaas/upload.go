package asaas

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// sniffBytes is the maximum number of bytes read to detect a file's MIME type.
const sniffBytes = 512

var (
	// ErrInvalidFieldName is returned when a form field name is empty or
	// contains control characters such as CR, LF, or NUL.
	ErrInvalidFieldName = errors.New("asaas: invalid multipart field name")
	// ErrInvalidFileName is returned when a file name is empty or becomes empty
	// after stripping control characters.
	ErrInvalidFileName = errors.New("asaas: invalid multipart file name")
	// ErrInvalidContentType is returned when an explicit part Content-Type is
	// malformed or contains control characters.
	ErrInvalidContentType = errors.New("asaas: invalid multipart content type")
	// ErrMissingFileSource is returned when an [UploadFile] sets neither Open nor Reader.
	ErrMissingFileSource = errors.New("asaas: file upload requires Open or Reader")
	// ErrAmbiguousFileSource is returned when an [UploadFile] sets both Open and Reader.
	ErrAmbiguousFileSource = errors.New("asaas: file upload cannot set both Open and Reader")
	// ErrSizeMismatch is returned when a file stream yields a different byte
	// count than its declared [UploadFile.Size].
	ErrSizeMismatch = errors.New("asaas: uploaded file size changed during streaming")
)

// uploadField represents a plain text field in a multipart/form-data request.
type uploadField struct {
	// name is the form field name.
	name string
	// value is the form field value.
	value string
}

// UploadFile represents one file part streamed in a multipart/form-data upload.
type UploadFile struct {
	// FieldName is the multipart form field name (defaults to "file" when empty).
	FieldName string
	// FileName is the file name sent in Content-Disposition.
	FileName string
	// ContentType is the MIME type for the part. When empty, up to 512 bytes
	// are sniffed with [http.DetectContentType] without buffering the file.
	ContentType string
	// Size is the exact byte length of the file when known, or a negative value
	// (such as -1) when unknown. When every file has a known non-negative size,
	// the request sets an exact Content-Length.
	Size int64
	// Open opens a fresh stream for the file.
	Open func() (io.ReadCloser, error)
	// Reader is a single-use stream for the file when it cannot be reopened.
	Reader io.Reader
}

// uploadForm groups the text fields and files sent in one multipart/form-data request.
type uploadForm struct {
	// fields are the text fields written before file parts.
	fields []uploadField
	// files are the file parts streamed in order.
	files []UploadFile
}

// UploadFileFromPath constructs an [UploadFile] backed by a local file on disk.
// It validates that path exists and is not a directory, recording its size so
// the upload request can send an exact Content-Length.
func UploadFileFromPath(path string) (UploadFile, error) {
	info, err := os.Stat(path)
	if err != nil {
		return UploadFile{}, fmt.Errorf("asaas: stat upload file: %w", err)
	}
	if info.IsDir() {
		return UploadFile{}, fmt.Errorf("%w: path is a directory", ErrInvalidFileName)
	}
	return UploadFile{
		FieldName: "file",
		FileName:  filepath.Base(path),
		Size:      info.Size(),
		Open: func() (io.ReadCloser, error) {
			return os.Open(path) //nolint:gosec // path is explicitly provided by the caller
		},
	}, nil
}

// UploadFileFromBytes constructs an [UploadFile] backed by a copy of data.
func UploadFileFromBytes(fileName string, data []byte) UploadFile {
	copied := bytes.Clone(data)
	return UploadFile{
		FieldName: "file",
		FileName:  fileName,
		Size:      int64(len(copied)),
		Open: func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(copied)), nil
		},
	}
}

// UploadFileFromReader constructs a single-use [UploadFile] from an arbitrary
// [io.Reader]. Pass size < 0 when the byte length is unknown.
func UploadFileFromReader(fileName string, r io.Reader, size int64) UploadFile {
	return UploadFile{
		FieldName: "file",
		FileName:  fileName,
		Size:      size,
		Reader:    r,
	}
}

// preparedFile holds validated metadata and an optional sniffed prefix for one
// file part.
type preparedFile struct {
	// header is the pre-built MIME header for this part.
	header textproto.MIMEHeader
	// size is the declared size, or < 0 if unknown.
	size int64
	// open reopens the file when repeatable.
	open func() (io.ReadCloser, error)
	// reader is the single-use reader when not repeatable.
	reader io.Reader
	// prefix holds up to 512 bytes already read from reader for sniffing.
	prefix []byte
}

// newUploadRequest builds a streaming multipart/form-data [*http.Request].
func newUploadRequest(ctx context.Context, method, rawURL string, form uploadForm) (*http.Request, error) {
	if ctx == nil {
		return nil, errors.New("asaas: context must not be nil")
	}
	if strings.TrimSpace(method) == "" {
		return nil, errors.New("asaas: upload method must not be empty")
	}

	fields := make([]uploadField, len(form.fields))
	for i, f := range form.fields {
		if !isSafeTokenField(f.name) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidFieldName, f.name)
		}
		fields[i] = f
	}

	prepared := make([]preparedFile, len(form.files))
	allRepeatable := true
	allSized := true

	for i, f := range form.files {
		pf, err := prepareUploadFile(f)
		if err != nil {
			return nil, err
		}
		if pf.open == nil {
			allRepeatable = false
		}
		if pf.size < 0 {
			allSized = false
		}
		prepared[i] = pf
	}

	boundary := multipart.NewWriter(io.Discard).Boundary()
	contentLength := int64(-1)
	if allSized {
		n, err := computeUploadContentLength(boundary, fields, prepared)
		if err != nil {
			return nil, err
		}
		contentLength = n
	}

	body := newMultipartBody(ctx, boundary, fields, prepared)
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		_ = body.Close()
		return nil, fmt.Errorf("asaas: build upload request: %w", err)
	}
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	req.ContentLength = contentLength

	if allRepeatable {
		req.GetBody = func() (io.ReadCloser, error) {
			return newMultipartBody(ctx, boundary, fields, prepared), nil
		}
	} else {
		req.GetBody = nil
	}

	return req, nil
}

// prepareUploadFile validates f, detects its Content-Type when omitted without
// buffering more than 512 bytes, and builds its safe MIME part headers.
func prepareUploadFile(f UploadFile) (preparedFile, error) {
	fieldName := f.FieldName
	if fieldName == "" {
		fieldName = "file"
	}
	if !isSafeTokenField(fieldName) {
		return preparedFile{}, fmt.Errorf("%w: %q", ErrInvalidFieldName, fieldName)
	}
	if f.Open == nil && f.Reader == nil {
		return preparedFile{}, ErrMissingFileSource
	}
	if f.Open != nil && f.Reader != nil {
		return preparedFile{}, ErrAmbiguousFileSource
	}

	cleanName := stripControlChars(f.FileName)
	if cleanName == "" {
		return preparedFile{}, ErrInvalidFileName
	}

	contentType := strings.TrimSpace(f.ContentType)
	var prefix []byte
	if contentType != "" {
		if containsControlChars(contentType) {
			return preparedFile{}, fmt.Errorf("%w: contains control characters", ErrInvalidContentType)
		}
		if _, _, err := mime.ParseMediaType(contentType); err != nil {
			return preparedFile{}, fmt.Errorf("%w: %s", ErrInvalidContentType, err.Error())
		}
	} else {
		var err error
		if f.Open != nil {
			contentType, err = detectFromOpener(f.Open)
		} else {
			contentType, prefix, err = detectFromReader(f.Reader)
		}
		if err != nil {
			return preparedFile{}, err
		}
	}

	hdr := make(textproto.MIMEHeader)
	hdr.Set("Content-Disposition", formatContentDisposition(fieldName, cleanName))
	hdr.Set("Content-Type", contentType)

	return preparedFile{
		header: hdr,
		size:   f.Size,
		open:   f.Open,
		reader: f.Reader,
		prefix: prefix,
	}, nil
}

// detectFromOpener opens the file, reads at most 512 bytes to detect its MIME
// type, and closes the handle immediately.
func detectFromOpener(open func() (io.ReadCloser, error)) (string, error) {
	rc, err := open()
	if err != nil {
		return "", fmt.Errorf("asaas: open upload file: %w", err)
	}
	defer func() { _ = rc.Close() }()

	buf, err := readUpTo(rc, sniffBytes)
	if err != nil {
		return "", fmt.Errorf("asaas: sniff upload file: %w", err)
	}
	if len(buf) == 0 {
		return "application/octet-stream", nil
	}
	return http.DetectContentType(buf), nil
}

// detectFromReader reads at most 512 bytes from r to detect its MIME type and
// returns those bytes so they can be replayed ahead of the remaining stream.
func detectFromReader(r io.Reader) (string, []byte, error) {
	buf, err := readUpTo(r, sniffBytes)
	if err != nil {
		return "", nil, fmt.Errorf("asaas: sniff upload stream: %w", err)
	}
	if len(buf) == 0 {
		return "application/octet-stream", nil, nil
	}
	return http.DetectContentType(buf), buf, nil
}

// readUpTo reads up to max bytes from r, stopping cleanly on io.EOF.
func readUpTo(r io.Reader, max int) ([]byte, error) {
	buf := make([]byte, max)
	total := 0
	for total < max {
		n, err := r.Read(buf[total:])
		total += n
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return buf[:total], nil
}

// computeUploadContentLength returns the exact byte length of the multipart
// stream when every file has a known non-negative size.
func computeUploadContentLength(boundary string, fields []uploadField, files []preparedFile) (int64, error) {
	var overhead bytes.Buffer
	mw := multipart.NewWriter(&overhead)
	// boundary comes from multipart.NewWriter and bytes.Buffer.Write never fails.
	_ = mw.SetBoundary(boundary)
	for _, f := range fields {
		_ = mw.WriteField(f.name, f.value)
	}
	for _, pf := range files {
		_, _ = mw.CreatePart(pf.header)
	}
	_ = mw.Close()

	total := int64(overhead.Len())
	for _, pf := range files {
		if pf.size > math.MaxInt64-total {
			return -1, errors.New("asaas: multipart content length overflows int64")
		}
		total += pf.size
	}
	return total, nil
}

// formatContentDisposition formats a safe Content-Disposition header for a
// multipart file part.
func formatContentDisposition(fieldName, fileName string) string {
	escapedField := escapeQuoted(fieldName)
	if isPrintableASCII(fileName) {
		return fmt.Sprintf(`form-data; name="%s"; filename="%s"`, escapedField, escapeQuoted(fileName))
	}
	asciiFallback := toASCIIFallback(fileName)
	return fmt.Sprintf(
		`form-data; name="%s"; filename="%s"; filename*=UTF-8''%s`,
		escapedField,
		escapeQuoted(asciiFallback),
		encodeRFC5987(fileName),
	)
}

// escapeQuoted escapes backslashes and double quotes for a quoted-string value.
func escapeQuoted(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' || s[i] == '"' {
			b.WriteByte('\\')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// isPrintableASCII reports whether every byte in s is in 0x20..0x7e.
func isPrintableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

// toASCIIFallback replaces non-ASCII bytes with '_' so the fallback filename
// parameter contains only printable ASCII.
func toASCIIFallback(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 0x20 && r <= 0x7e {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

// encodeRFC5987 percent-encodes s according to RFC 5987 attr-char rules.
func encodeRFC5987(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(s) * 2)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isAttrChar(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0x0f])
	}
	return b.String()
}

// isAttrChar reports whether c is allowed unencoded in an RFC 5987 attr-value.
func isAttrChar(c byte) bool {
	if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
		return true
	}
	switch c {
	case '!', '#', '$', '&', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	default:
		return false
	}
}

// isSafeTokenField reports whether name is non-empty and free of control bytes.
func isSafeTokenField(name string) bool {
	return name != "" && !containsControlChars(name)
}

// containsControlChars reports whether s contains any ASCII control byte
// (0x00..0x1f or 0x7f), including CR, LF, and NUL.
func containsControlChars(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// stripControlChars removes all ASCII control bytes (0x00..0x1f and 0x7f) from s.
func stripControlChars(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// onceCloser wraps an [io.Closer] so Close runs at most once safely across
// concurrent callers.
type onceCloser struct {
	// closer is the underlying io.Closer.
	closer io.Closer
	// once guarantees closer.Close runs at most once.
	once sync.Once
}

// Close closes the underlying closer at most once.
func (o *onceCloser) Close() {
	if o == nil || o.closer == nil {
		return
	}
	o.once.Do(func() {
		_ = o.closer.Close()
	})
}

// multipartBody streams a multipart payload on demand through an [io.Pipe].
type multipartBody struct {
	// ctx controls cancellation of the streaming producer.
	ctx context.Context
	// boundary is the fixed multipart boundary matching the Content-Type header.
	boundary string
	// fields are the plain text fields to write.
	fields []uploadField
	// files are the prepared file parts to stream.
	files []preparedFile

	// pr is the read end consumed by the HTTP transport.
	pr *io.PipeReader
	// pw is the write end fed by the producer goroutine.
	pw *io.PipeWriter

	// mu coordinates lazy start, Close, and activeCloser without races.
	mu sync.Mutex
	// started reports whether the producer goroutine was launched.
	started bool
	// closed reports whether Close has been called.
	closed bool
	// activeCloser tracks the currently streaming file source when it implements io.Closer.
	activeCloser *onceCloser
}

// newMultipartBody prepares a lazy streaming multipart body.
func newMultipartBody(ctx context.Context, boundary string, fields []uploadField, files []preparedFile) *multipartBody {
	pr, pw := io.Pipe()
	return &multipartBody{
		ctx:      ctx,
		boundary: boundary,
		fields:   fields,
		files:    files,
		pr:       pr,
		pw:       pw,
	}
}

// Read starts the producer goroutine on the first call and reads streamed
// multipart bytes from the pipe.
func (b *multipartBody) Read(p []byte) (int, error) {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return 0, io.ErrClosedPipe
	}
	if !b.started {
		b.started = true
		go b.produce()
	}
	b.mu.Unlock()
	return b.pr.Read(p)
}

// Close closes the pipe reader and any active closable file source so the
// producer unblocks promptly.
func (b *multipartBody) Close() error {
	b.mu.Lock()
	b.closed = true
	active := b.activeCloser
	b.activeCloser = nil
	b.mu.Unlock()

	active.Close()
	return b.pr.Close()
}

// setActiveCloser registers oc as the active closable source unless the body
// is already closed or canceled.
func (b *multipartBody) setActiveCloser(oc *onceCloser) bool {
	b.mu.Lock()
	if b.closed || b.ctx.Err() != nil {
		b.mu.Unlock()
		oc.Close()
		return false
	}
	b.activeCloser = oc
	b.mu.Unlock()
	return true
}

// finishActiveCloser clears oc from activeCloser and closes it when closeNow is true.
func (b *multipartBody) finishActiveCloser(oc *onceCloser, closeNow bool) {
	b.mu.Lock()
	if b.activeCloser == oc {
		b.activeCloser = nil
	}
	b.mu.Unlock()
	if closeNow {
		oc.Close()
	}
}

// abortActiveCloser detaches and closes any currently active closable source.
func (b *multipartBody) abortActiveCloser() {
	b.mu.Lock()
	active := b.activeCloser
	b.activeCloser = nil
	b.mu.Unlock()
	active.Close()
}

// produce writes all fields and file streams into pw.
func (b *multipartBody) produce() {
	stopCancel := context.AfterFunc(b.ctx, func() {
		_ = b.pw.CloseWithError(b.ctx.Err())
		b.abortActiveCloser()
	})
	defer stopCancel()

	if err := b.ctx.Err(); err != nil {
		_ = b.pw.CloseWithError(err)
		return
	}

	mw := multipart.NewWriter(b.pw)
	// b.boundary was generated by multipart.NewWriter, so SetBoundary cannot fail.
	_ = mw.SetBoundary(b.boundary)

	for _, f := range b.fields {
		if err := mw.WriteField(f.name, f.value); err != nil {
			_ = b.pw.CloseWithError(err)
			return
		}
	}

	for _, pf := range b.files {
		if err := b.writeFilePart(mw, pf); err != nil {
			_ = b.pw.CloseWithError(err)
			return
		}
	}

	if err := mw.Close(); err != nil {
		_ = b.pw.CloseWithError(err)
		return
	}
	_ = b.pw.Close()
}

// writeFilePart streams a single file part into mw.
func (b *multipartBody) writeFilePart(mw *multipart.Writer, pf preparedFile) error {
	part, err := mw.CreatePart(pf.header)
	if err != nil {
		return err
	}

	var src io.Reader
	var oc *onceCloser
	owned := false
	if pf.open != nil {
		rc, openErr := pf.open()
		if openErr != nil {
			return fmt.Errorf("asaas: open upload file: %w", openErr)
		}
		src = rc
		oc = &onceCloser{closer: rc}
		owned = true
	} else {
		if c, ok := pf.reader.(io.Closer); ok {
			oc = &onceCloser{closer: c}
		}
		if len(pf.prefix) > 0 {
			src = io.MultiReader(bytes.NewReader(pf.prefix), pf.reader)
		} else {
			src = pf.reader
		}
	}
	if oc != nil {
		if !b.setActiveCloser(oc) {
			if ctxErr := b.ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return io.ErrClosedPipe
		}
		defer b.finishActiveCloser(oc, owned)
	}

	if pf.size >= 0 {
		written, copyErr := io.Copy(part, io.LimitReader(src, pf.size+1))
		if copyErr != nil {
			return copyErr
		}
		if written != pf.size {
			return fmt.Errorf("%w: declared %d bytes, streamed %d", ErrSizeMismatch, pf.size, written)
		}
		return nil
	}

	_, copyErr := io.Copy(part, src)
	return copyErr
}
