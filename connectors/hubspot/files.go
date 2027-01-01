package hubspot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// File represents a file stored in HubSpot's File Manager (Files v3 API).
type File struct {
	// ID is the numeric string identifier assigned by HubSpot.
	ID string `json:"id"`
	// Name is the file name without extension.
	Name string `json:"name,omitzero"`
	// Path is the full path of the file in HubSpot's file manager.
	Path string `json:"path,omitzero"`
	// Size is the file size in bytes.
	Size int64 `json:"size,omitzero"`
	// Type is the HubSpot file category (for example, "IMG", "DOCUMENT").
	Type string `json:"type,omitzero"`
	// Extension is the file extension (for example, "pdf", "png").
	Extension string `json:"extension,omitzero"`
	// DefaultHostingURL is the default CDN hosting URL.
	DefaultHostingURL string `json:"defaultHostingUrl,omitzero"`
	// URL is the primary file URL.
	URL string `json:"url,omitzero"`
	// IsUsableInContent reports whether the file can be embedded in CMS/email.
	IsUsableInContent bool `json:"isUsableInContent,omitzero"`
	// AllowsAnonymousAccess reports whether the file is accessible without auth.
	AllowsAnonymousAccess bool `json:"allowsAnonymousAccess,omitzero"`
	// Access is the HubSpot access level ("PUBLIC_INDEXABLE",
	// "PUBLIC_NOT_INDEXABLE", "HIDDEN_INDEXABLE", "HIDDEN_NOT_INDEXABLE",
	// "HIDDEN_PRIVATE", "PRIVATE").
	Access string `json:"access"`
	// ParentFolderID is the ID of the containing folder, if any.
	ParentFolderID string `json:"parentFolderId,omitzero"`
	// Encoding is the detected text encoding, if applicable.
	Encoding string `json:"encoding,omitzero"`
	// FileMD5 is the MD5 digest reported by HubSpot, if available.
	FileMD5 string `json:"fileMd5,omitzero"`
	// SourceGroup identifies the origin group of the file.
	SourceGroup string `json:"sourceGroup,omitzero"`
	// Width is the image width in pixels, if applicable.
	Width int `json:"width,omitzero"`
	// Height is the image height in pixels, if applicable.
	Height int `json:"height,omitzero"`
	// ExpiresAt is the Unix millisecond expiration timestamp, if set.
	ExpiresAt int64 `json:"expiresAt,omitzero"`
	// CreatedAt is when the file was uploaded.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// UpdatedAt is when the file was last updated.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Archived reports whether the file is archived.
	Archived bool `json:"archived"`
	// ArchivedAt is when the file was archived, if applicable.
	ArchivedAt *time.Time `json:"archivedAt,omitzero"`
	// Extra preserves any additional top-level JSON fields returned by HubSpot.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [File] while preserving unknown fields in
// [File.Extra].
func (f *File) UnmarshalJSON(data []byte) error {
	type alias File
	return unmarshalWithExtra(data, (*alias)(f), &f.Extra)
}

// MarshalJSON encodes a [File] including any unknown fields in [File.Extra].
func (f File) MarshalJSON() ([]byte, error) {
	type alias File
	return marshalWithExtra(alias(f), f.Extra)
}

// FileUploadOptions configures HubSpot's JSON-encoded "options" form field
// during a multipart file upload.
type FileUploadOptions struct {
	// Access sets the file visibility ("PRIVATE", "PUBLIC_INDEXABLE",
	// "PUBLIC_NOT_INDEXABLE", "HIDDEN_PRIVATE", etc.).
	Access string `json:"access"`
	// TTL sets an optional time-to-live string (for example, "P3M").
	TTL string `json:"ttl,omitzero"`
	// Overwrite replaces an existing file with the same name when true.
	Overwrite bool `json:"overwrite,omitzero"`
	// DuplicateValidationStrategy controls duplicate detection ("NONE",
	// "REJECT", "RETURN_EXISTING").
	DuplicateValidationStrategy string `json:"duplicateValidationStrategy,omitzero"`
	// DuplicateValidationScope sets the scope for duplicate detection
	// ("EXACT_FOLDER" or "ENTIRE_PORTAL").
	DuplicateValidationScope string `json:"duplicateValidationScope,omitzero"`
}

// UploadFileParams configures a streaming multipart upload to POST
// /files/v3/files. FolderID and FolderPath are mutually exclusive; providing
// both returns a validation error before any request is sent.
//
// The SDK does not close Reader. If ctx is canceled while Reader is blocked,
// Upload returns promptly; callers must not reuse Reader after cancellation.
type UploadFileParams struct {
	// Reader streams the raw file contents without buffering the entire file in
	// memory. Required.
	Reader io.Reader
	// FileName is the file name sent in the multipart form and HubSpot's
	// fileName field. Must not be empty or contain ASCII control characters.
	FileName string
	// ContentType is the optional MIME media type for the file part (validated
	// with mime.ParseMediaType). Defaults to "application/octet-stream".
	ContentType string
	// FolderID places the uploaded file in the specified folder ID. Mutually
	// exclusive with FolderPath.
	FolderID string
	// FolderPath places the uploaded file at the specified folder path. Mutually
	// exclusive with FolderID.
	FolderPath string
	// CharsetHunch optionally hints the character encoding for text files.
	CharsetHunch string
	// Options holds HubSpot's file visibility and duplicate handling settings.
	Options FileUploadOptions
	// IdleTimeout overrides the per-chunk inactivity timeout while streaming
	// the upload body. Defaults to the client's configured timeout.
	IdleTimeout time.Duration
}

// FileSearchParams configures query parameters for GET /files/v3/files/search.
type FileSearchParams struct {
	// Properties lists file properties to include in results.
	Properties []string
	// After is the forward pagination cursor.
	After string
	// Before is the backward pagination cursor.
	Before string
	// Limit is the maximum number of files per page (up to 100).
	Limit int
	// Sort specifies the sort order (for example, "-createdAt").
	Sort []string
	// IDs filters by specific file IDs.
	IDs []string
	// IDGte filters files with ID >= value.
	IDGte string
	// IDLte filters files with ID <= value.
	IDLte string
	// CreatedAt filters by exact creation timestamp.
	CreatedAt string
	// CreatedAtLte filters files created at or before this timestamp.
	CreatedAtLte string
	// CreatedAtGte filters files created at or after this timestamp.
	CreatedAtGte string
	// UpdatedAt filters by exact update timestamp.
	UpdatedAt string
	// UpdatedAtLte filters files updated at or before this timestamp.
	UpdatedAtLte string
	// UpdatedAtGte filters files updated at or after this timestamp.
	UpdatedAtGte string
	// Name filters by file name.
	Name string
	// Path filters by exact file path.
	Path string
	// ParentFolderIDs filters by containing folder IDs.
	ParentFolderIDs []string
	// Size filters by exact file size in bytes.
	Size *int64
	// SizeGte filters files with size >= value.
	SizeGte *int64
	// SizeLte filters files with size <= value.
	SizeLte *int64
	// Height filters images by exact height.
	Height *int
	// HeightGte filters images with height >= value.
	HeightGte *int
	// HeightLte filters images with height <= value.
	HeightLte *int
	// Width filters images by exact width.
	Width *int
	// WidthGte filters images with width >= value.
	WidthGte *int
	// WidthLte filters images with width <= value.
	WidthLte *int
	// Encoding filters by file encoding.
	Encoding string
	// Type filters by HubSpot file type.
	Type string
	// Extension filters by file extension.
	Extension string
	// URL filters by file URL.
	URL string
	// IsUsableInContent filters by content usability.
	IsUsableInContent *bool
	// AllowsAnonymousAccess filters by anonymous access flag.
	AllowsAnonymousAccess *bool
	// FileMD5 filters by MD5 checksum.
	FileMD5 string
	// ExpiresAt filters by exact expiration timestamp.
	ExpiresAt string
	// ExpiresAtGte filters files expiring at or after this timestamp.
	ExpiresAtGte string
	// ExpiresAtLte filters files expiring at or before this timestamp.
	ExpiresAtLte string
}

// toQuery encodes p into URL query parameters.
func (p FileSearchParams) toQuery() url.Values {
	q := ListOptions{Limit: p.Limit, After: p.After}.toQuery()
	setStr := func(k, v string) {
		if v != "" {
			q.Set(k, v)
		}
	}
	setCSV := func(k string, vals []string) {
		if len(vals) > 0 {
			q.Set(k, joinCSV(vals))
		}
	}
	setInt64 := func(k string, v *int64) {
		if v != nil {
			q.Set(k, strconv.FormatInt(*v, 10))
		}
	}
	setInt := func(k string, v *int) {
		if v != nil {
			q.Set(k, strconv.Itoa(*v))
		}
	}
	setBool := func(k string, v *bool) {
		if v != nil {
			q.Set(k, strconv.FormatBool(*v))
		}
	}

	setCSV("properties", p.Properties)
	setStr("before", p.Before)
	setCSV("sort", p.Sort)
	setCSV("ids", p.IDs)
	setStr("idGte", p.IDGte)
	setStr("idLte", p.IDLte)
	setStr("createdAt", p.CreatedAt)
	setStr("createdAtLte", p.CreatedAtLte)
	setStr("createdAtGte", p.CreatedAtGte)
	setStr("updatedAt", p.UpdatedAt)
	setStr("updatedAtLte", p.UpdatedAtLte)
	setStr("updatedAtGte", p.UpdatedAtGte)
	setStr("name", p.Name)
	setStr("path", p.Path)
	setCSV("parentFolderIds", p.ParentFolderIDs)
	setInt64("size", p.Size)
	setInt64("sizeGte", p.SizeGte)
	setInt64("sizeLte", p.SizeLte)
	setInt("height", p.Height)
	setInt("heightGte", p.HeightGte)
	setInt("heightLte", p.HeightLte)
	setInt("width", p.Width)
	setInt("widthGte", p.WidthGte)
	setInt("widthLte", p.WidthLte)
	setStr("encoding", p.Encoding)
	setStr("type", p.Type)
	setStr("extension", p.Extension)
	setStr("url", p.URL)
	setBool("isUsableInContent", p.IsUsableInContent)
	setBool("allowsAnonymousAccess", p.AllowsAnonymousAccess)
	setStr("fileMd5", p.FileMD5)
	setStr("expiresAt", p.ExpiresAt)
	setStr("expiresAtGte", p.ExpiresAtGte)
	setStr("expiresAtLte", p.ExpiresAtLte)
	return q
}

// FileGetParams configures query parameters for GET /files/v3/files/{fileId}.
type FileGetParams struct {
	// Properties lists file properties to include.
	Properties []string
}

// UpdateFileParams carries the mutable metadata fields for PATCH
// /files/v3/files/{fileId}.
type UpdateFileParams struct {
	// Name optionally renames the file.
	Name *string `json:"name,omitzero"`
	// ParentFolderID optionally moves the file to another folder by ID.
	ParentFolderID *string `json:"parentFolderId,omitzero"`
	// ParentFolderPath optionally moves the file to another folder by path.
	ParentFolderPath *string `json:"parentFolderPath,omitzero"`
	// Access optionally changes the file's access level.
	Access *string `json:"access,omitzero"`
	// IsUsableInContent optionally toggles CMS/email usability.
	IsUsableInContent *bool `json:"isUsableInContent,omitzero"`
	// ExpiresAt optionally sets a new ISO-8601 expiration timestamp.
	ExpiresAt *string `json:"expiresAt,omitzero"`
	// ClearExpires clears any existing expiration timestamp when true.
	ClearExpires *bool `json:"clearExpires,omitzero"`
}

// SignedURLParams configures query parameters for generating a temporary
// signed download URL for a private HubSpot file.
type SignedURLParams struct {
	// Size optionally selects an image resize preset ("thumb", "medium",
	// "high", "preview").
	Size string
	// ExpirationSeconds sets how long the signed URL remains valid in seconds.
	ExpirationSeconds int64
	// Upscale allows image upscaling when true.
	Upscale *bool
}

// toQuery encodes p into URL query parameters.
func (p SignedURLParams) toQuery() url.Values {
	q := url.Values{}
	if p.Size != "" {
		q.Set("size", p.Size)
	}
	if p.ExpirationSeconds > 0 {
		q.Set("expirationSeconds", strconv.FormatInt(p.ExpirationSeconds, 10))
	}
	if p.Upscale != nil {
		q.Set("upscale", strconv.FormatBool(*p.Upscale))
	}
	return q
}

// SignedURL represents a temporary pre-signed download URL returned by HubSpot
// Files v3. The signed URL itself is wrapped in [Secret] so it never leaks in
// logs, errors, or formatted output.
type SignedURL struct {
	// URL is the temporary pre-signed download URL wrapped in [Secret].
	URL Secret `json:"url"`
	// ExpiresAt is when the signed URL expires.
	ExpiresAt time.Time `json:"expiresAt,omitzero"`
	// Name is the file name.
	Name string `json:"name"`
	// Extension is the file extension.
	Extension string `json:"extension"`
	// Type is the HubSpot file type.
	Type string `json:"type"`
	// Size is the file size in bytes.
	Size int64 `json:"size"`
	// Height is the image height in pixels, if applicable.
	Height int `json:"height,omitzero"`
	// Width is the image width in pixels, if applicable.
	Width int `json:"width,omitzero"`
}

// FilesService provides HubSpot Files v3 operations.
type FilesService struct {
	// client is the parent HubSpot API client.
	client *Client
}

// Upload streams a file to HubSpot via multipart/form-data without buffering
// the file in memory. FolderID and FolderPath are mutually exclusive. Upload
// uses an activity-renewed idle timeout so large files are not aborted by the
// standard request timeout, and returns promptly if ctx is canceled even when
// params.Reader is blocked. Upload never retries automatically.
func (s *FilesService) Upload(ctx context.Context, params UploadFileParams) (File, *Response, error) {
	if ctx == nil {
		return File{}, nil, errors.New("hubspot: context must not be nil")
	}
	if params.Reader == nil {
		return File{}, nil, errors.New("hubspot: upload file reader must not be nil")
	}
	if err := validateUploadFileName(params.FileName); err != nil {
		return File{}, nil, err
	}
	if params.FolderID != "" && params.FolderPath != "" {
		return File{}, nil, errors.New("hubspot: folderId and folderPath are mutually exclusive")
	}
	mediaType := "application/octet-stream"
	if params.ContentType != "" {
		parsed, err := validateMediaType(params.ContentType)
		if err != nil {
			return File{}, nil, err
		}
		mediaType = parsed
	}

	var optionsJSON []byte
	if params.Options != (FileUploadOptions{}) {
		// FileUploadOptions holds only string and bool fields; json.Marshal cannot fail.
		optionsJSON, _ = json.Marshal(params.Options)
	}

	// baseURL and versions.Files are validated at NewClient construction.
	reqURL, _ := buildRequestURL(s.client.baseURL, filesPath(s.client.versions.Files), nil)

	idleTimeout := params.IdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = s.client.timeout
	}
	streamCtx, cancelStream := context.WithCancel(withNoRedirect(ctx))
	defer cancelStream()

	idle := newIdleWatchdog(idleTimeout, cancelStream)
	defer idle.Stop()

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	boundaryContentType := mw.FormDataContentType()

	// Unblock pr.Read immediately if streamCtx is canceled while params.Reader
	// is blocked, so httpClient.Do returns promptly.
	stopCancelWatch := context.AfterFunc(streamCtx, func() {
		_ = pr.CloseWithError(streamCtx.Err())
	})
	defer stopCancelWatch()

	// Stream multipart parts in a background goroutine.
	go func() {
		writeErr := writeMultipartUpload(mw, params, mediaType, optionsJSON, idle)
		closeErr := mw.Close()
		if writeErr == nil {
			writeErr = closeErr
		}
		_ = pw.CloseWithError(writeErr)
	}()

	// reqURL is validated and method is constant POST; NewRequestWithContext cannot fail.
	req, _ := http.NewRequestWithContext(streamCtx, http.MethodPost, reqURL.String(), pr)
	for k, vals := range s.client.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", s.client.userAgent)
	req.Header.Set("Content-Type", boundaryContentType)

	var authSecrets []string
	if s.client.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := s.client.auth.Authenticate(streamCtx, req); authErr != nil {
			_ = pr.Close()
			return File{}, nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
	}

	started := s.client.now()
	httpResp, err := s.client.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	_ = pr.Close()
	if err != nil {
		s.client.logAttempt(streamCtx, http.MethodPost, reqURL.Path, 0, s.client.now().Sub(started), 1, "")
		if idle.Triggered() && ctx.Err() == nil {
			return File{}, nil, fmt.Errorf("hubspot: upload idle timeout exceeded: %w", context.DeadlineExceeded)
		}
		return File{}, nil, sanitizeURLError(err, authSecrets...)
	}
	defer drainAndClose(httpResp.Body)

	failed := httpResp.StatusCode < 200 || httpResp.StatusCode >= 300
	var body []byte
	var readErr error
	if failed {
		body, _ = io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
	} else {
		body, readErr = readLimitedBody(httpResp.Body, s.client.maxResponseBytes)
	}

	reqID := extractRequestID(httpResp.Header)
	s.client.logAttempt(streamCtx, http.MethodPost, reqURL.Path, httpResp.StatusCode, s.client.now().Sub(started), 1, reqID)

	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  parseRateLimit(httpResp.Header),
	}

	if readErr != nil {
		return File{}, respMeta, fmt.Errorf("%w: %w", ErrWriteResponseUnreadable, readErr)
	}
	if failed {
		var custVals []string
		if params.FileName != "" {
			custVals = append(custVals, params.FileName)
		}
		if params.FolderPath != "" {
			custVals = append(custVals, params.FolderPath)
		}
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, s.client.now(), authSecrets...)
		redactAPIError(apiErr, nil, custVals...)
		apiErr.RateLimit = respMeta.RateLimit
		return File{}, respMeta, apiErr
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return File{}, respMeta, fmt.Errorf("%w: unexpected empty response body", ErrWriteResponseUnreadable)
	}

	var out File
	if err := decodeJSON(bytes.NewReader(body), &out); err != nil {
		return File{}, respMeta, fmt.Errorf("%w: decode response body: %w", ErrWriteResponseUnreadable, err)
	}
	return out, respMeta, nil
}

// writeMultipartUpload writes the multipart fields and streams the file part
// while resetting idle on every chunk written.
func writeMultipartUpload(mw *multipart.Writer, params UploadFileParams, mediaType string, optionsJSON []byte, idle *idleWatchdog) error {
	if params.FolderID != "" {
		if err := mw.WriteField("folderId", params.FolderID); err != nil {
			return err
		}
	}
	if params.FolderPath != "" {
		if err := mw.WriteField("folderPath", params.FolderPath); err != nil {
			return err
		}
	}
	if params.FileName != "" {
		if err := mw.WriteField("fileName", params.FileName); err != nil {
			return err
		}
	}
	if params.CharsetHunch != "" {
		if err := mw.WriteField("charsetHunch", params.CharsetHunch); err != nil {
			return err
		}
	}
	if len(optionsJSON) > 0 {
		if err := mw.WriteField("options", string(optionsJSON)); err != nil {
			return err
		}
	}

	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", multipart.FileContentDisposition("file", params.FileName))
	partHeader.Set("Content-Type", mediaType)
	part, err := mw.CreatePart(partHeader)
	if err != nil {
		return err
	}
	_, err = io.Copy(&idleWriter{w: part, idle: idle}, params.Reader)
	return err
}

// validateUploadFileName rejects empty file names and any ASCII control
// character (including CR and LF) to prevent multipart header injection.
func validateUploadFileName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("hubspot: upload file name must not be empty")
	}
	for i := 0; i < len(name); i++ {
		if name[i] < 0x20 || name[i] == 0x7f {
			return errors.New("hubspot: upload file name must not contain control characters")
		}
	}
	return nil
}

// validateMediaType validates a MIME Content-Type string using
// mime.ParseMediaType and rejects ASCII control characters.
func validateMediaType(ct string) (string, error) {
	for i := 0; i < len(ct); i++ {
		if ct[i] < 0x20 || ct[i] == 0x7f {
			return "", errors.New("hubspot: upload content type must not contain control characters")
		}
	}
	mediaType, params, err := mime.ParseMediaType(ct)
	if err != nil || mediaType == "" {
		return "", errors.New("hubspot: invalid upload content type")
	}
	return mime.FormatMediaType(mediaType, params), nil
}

// idleWatchdog cancels a streaming operation when no bytes are transferred for
// timeout duration.
type idleWatchdog struct {
	// timeout is the inactivity duration before triggering cancel.
	timeout time.Duration
	// cancel aborts the in-flight upload context.
	cancel context.CancelFunc
	// mu guards timer, stopped, and triggered.
	mu sync.Mutex
	// timer fires when the stream stays idle for timeout.
	timer *time.Timer
	// stopped prevents Touch from restarting the timer after Stop.
	stopped bool
	// triggered records whether the idle timer caused cancellation.
	triggered bool
}

// newIdleWatchdog starts an [idleWatchdog] with duration d.
func newIdleWatchdog(d time.Duration, cancel context.CancelFunc) *idleWatchdog {
	w := &idleWatchdog{timeout: d, cancel: cancel}
	w.timer = time.AfterFunc(d, w.fire)
	return w
}

// fire marks the watchdog triggered and cancels the upload unless already stopped.
func (w *idleWatchdog) fire() {
	w.mu.Lock()
	if w.stopped {
		w.mu.Unlock()
		return
	}
	w.triggered = true
	w.mu.Unlock()
	w.cancel()
}

// Touch resets the idle countdown whenever bytes are transferred.
func (w *idleWatchdog) Touch() {
	w.mu.Lock()
	if !w.stopped && !w.triggered {
		w.timer.Reset(w.timeout)
	}
	w.mu.Unlock()
}

// Stop disarms the idle timer.
func (w *idleWatchdog) Stop() {
	w.mu.Lock()
	w.stopped = true
	w.timer.Stop()
	w.mu.Unlock()
}

// Triggered reports whether the idle timeout fired.
func (w *idleWatchdog) Triggered() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.triggered
}

// idleWriter resets an [idleWatchdog] after each write chunk.
type idleWriter struct {
	// w is the underlying writer.
	w io.Writer
	// idle is the watchdog refreshed on every write.
	idle *idleWatchdog
}

// Write forwards p to w and refreshes the idle watchdog.
func (iw *idleWriter) Write(p []byte) (int, error) {
	n, err := iw.w.Write(p)
	if n > 0 {
		iw.idle.Touch()
	}
	return n, err
}

// Search searches files in HubSpot's File Manager and returns a single page.
func (s *FilesService) Search(ctx context.Context, params FileSearchParams) (Page[File], *Response, error) {
	var custVals []string
	for _, v := range []string{params.Name, params.Path, params.URL} {
		if v != "" {
			custVals = append(custVals, v)
		}
	}
	var out Page[File]
	resp, err := s.client.do(ctx, requestOptions{
		method:         http.MethodGet,
		pathSegments:   filesPath(s.client.versions.Files, "search"),
		query:          params.toQuery(),
		customerValues: custVals,
	}, &out)
	if err != nil {
		return Page[File]{}, resp, err
	}
	return out, resp, nil
}

// SearchAll returns an [iter.Seq2] iterator over all files matching params.
func (s *FilesService) SearchAll(ctx context.Context, params FileSearchParams) iter.Seq2[File, error] {
	base := params
	return paginate(ctx, ListOptions{Limit: params.Limit, After: params.After}, func(ctx context.Context, opts ListOptions) (Page[File], error) {
		p := base
		p.Limit = opts.Limit
		p.After = opts.After
		page, _, err := s.Search(ctx, p)
		return page, err
	})
}

// Get retrieves metadata for a single file by ID.
func (s *FilesService) Get(ctx context.Context, id string, params FileGetParams) (File, *Response, error) {
	q := url.Values{}
	if len(params.Properties) > 0 {
		q.Set("properties", joinCSV(params.Properties))
	}
	var out File
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: filesPath(s.client.versions.Files, id),
		query:        q,
	}, &out)
	if err != nil {
		return File{}, resp, err
	}
	return out, resp, nil
}

// Update updates mutable metadata for a file. Update never retries
// automatically.
func (s *FilesService) Update(ctx context.Context, id string, params UpdateFileParams) (File, *Response, error) {
	if params.ParentFolderID != nil && params.ParentFolderPath != nil && *params.ParentFolderID != "" && *params.ParentFolderPath != "" {
		return File{}, nil, errors.New("hubspot: parentFolderId and parentFolderPath are mutually exclusive")
	}
	var out File
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: filesPath(s.client.versions.Files, id),
		body:         params,
	}, &out)
	if err != nil {
		return File{}, resp, err
	}
	return out, resp, nil
}

// Delete deletes a file from HubSpot's File Manager. Destructive operation:
// Delete never retries automatically.
func (s *FilesService) Delete(ctx context.Context, id string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: filesPath(s.client.versions.Files, id),
	}, nil)
}

// GetSignedURL generates a temporary signed download URL for a private file.
// The returned [SignedURL.URL] is wrapped in [Secret] so it never appears in
// logs, errors, or formatted output.
func (s *FilesService) GetSignedURL(ctx context.Context, id string, params SignedURLParams) (SignedURL, *Response, error) {
	var out SignedURL
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: filesPath(s.client.versions.Files, id, "signed-url"),
		query:        params.toQuery(),
	}, &out)
	if err != nil {
		return SignedURL{}, resp, err
	}
	return out, resp, nil
}
