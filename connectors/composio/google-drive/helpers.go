package drive

import (
	"bytes"
	"context"
	"crypto/md5" //nolint:gosec // Composio Files.RequestUpload requires an MD5 checksum.
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// DefaultDownloadIdleTimeout is the default inactivity timeout applied by
// [Client.DownloadTo] when connecting, waiting for headers, and streaming a
// file from a signed URL.
const DefaultDownloadIdleTimeout = 30 * time.Second

// MaxSimpleUploadBytes is the 5 MiB ceiling for GOOGLEDRIVE_UPLOAD_FILE.
// [Client.UploadStream] automatically switches to GOOGLEDRIVE_RESUMABLE_UPLOAD
// when the known payload size exceeds this threshold.
const MaxSimpleUploadBytes int64 = 5 * 1024 * 1024

// ErrPublicShareRequiresOptIn is returned by [Client.Share] when Type is
// "anyone" and AllowPublic is false.
var ErrPublicShareRequiresOptIn = errors.New("drive: public sharing (type=anyone) requires AllowPublic=true")

// ErrOwnershipTransferRequiresOptIn is returned by [Client.Share] when Role is
// "owner" and AllowOwnershipTransfer is false.
var ErrOwnershipTransferRequiresOptIn = errors.New("drive: ownership transfer (role=owner) requires AllowOwnershipTransfer=true")

// ErrIncompleteDownload is returned by [Client.DownloadTo] when the upstream
// stream ends with fewer bytes than declared in Content-Length.
var ErrIncompleteDownload = errors.New("drive: incomplete download: received fewer bytes than expected")

// ErrMissingResultField is returned by high-level helpers when a tool execution
// succeeds without returning an essential identifier or payload field.
var ErrMissingResultField = errors.New("drive: tool response missing essential field")

// ErrUnrecognizedResponse is returned by high-level helpers when a tool
// execution returns a payload whose structure is not recognized by this SDK.
// The returned result still preserves LogID and Raw.
var ErrUnrecognizedResponse = errors.New("drive: unrecognized tool response")

// seekTempFile rewinds a temporary spool file to offset 0. It is a package
// variable so tests can exercise seek failures deterministically.
var seekTempFile = func(f *os.File) error {
	_, err := f.Seek(0, io.SeekStart)
	return err
}

// UploadStreamRequest configures [Client.UploadStream].
type UploadStreamRequest struct {
	// Name is the desired filename in Google Drive (required).
	Name string
	// MIMEType is the file MIME type, such as "application/pdf" (required).
	MIMEType string
	// Body supplies the file bytes to upload in a stream (required).
	Body io.Reader
	// ContentLength is the optional byte length of Body. When positive and the
	// actual stream size differs, UploadStream fails before uploading.
	ContentLength int64
	// MD5 is the optional hex-encoded MD5 digest of Body. When omitted (or when
	// ContentLength is omitted) and Body does not implement [io.ReadSeeker],
	// UploadStream spools Body to a temporary file on disk (removed on return)
	// so the file is never buffered entirely in memory.
	MD5 string
	// FolderID is the optional destination Google Drive folder ID.
	FolderID string
	// Resumable forces GOOGLEDRIVE_RESUMABLE_UPLOAD instead of
	// GOOGLEDRIVE_UPLOAD_FILE. Payloads larger than [MaxSimpleUploadBytes]
	// automatically use resumable upload even when Resumable is false.
	Resumable bool
}

// UploadStreamResult reports the uploaded file metadata returned by
// [Client.UploadStream].
type UploadStreamResult struct {
	// FileID is the created Google Drive file ID.
	FileID string
	// Name is the file name reported by Google Drive (falls back to request Name).
	Name string
	// MIMEType is the MIME type reported by Google Drive (falls back to request MIMEType).
	MIMEType string
	// WebViewLink is the Google Drive web link when present in the response.
	WebViewLink string
	// S3Key is the Composio storage key assigned to the uploaded file.
	S3Key string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}

// uploadedFileRef is the Composio file_to_upload descriptor sent to Drive upload
// tools after [composio.FilesService.RequestUpload] and PutPresigned.
type uploadedFileRef struct {
	// Name is the original filename.
	Name string `json:"name"`
	// MIMEType is the file MIME type.
	MIMEType string `json:"mimetype"`
	// S3Key is the Composio storage key.
	S3Key string `json:"s3key"`
}

// UploadStream uploads Body to Composio storage without holding the entire file
// in memory and then creates the file in Google Drive via
// GOOGLEDRIVE_UPLOAD_FILE (or GOOGLEDRIVE_RESUMABLE_UPLOAD when Resumable is
// true or the payload size exceeds [MaxSimpleUploadBytes]).
//
// This write operation is never retried automatically.
func (c *Client) UploadStream(ctx context.Context, req UploadStreamRequest) (UploadStreamResult, error) {
	var out UploadStreamResult
	name := strings.TrimSpace(req.Name)
	mimeType := strings.TrimSpace(req.MIMEType)
	if name == "" {
		return out, errors.New("drive: upload name is required")
	}
	if mimeType == "" {
		return out, errors.New("drive: upload MIME type is required")
	}
	if req.Body == nil {
		return out, errors.New("drive: upload body reader is required")
	}
	if req.ContentLength < 0 {
		return out, errors.New("drive: upload content length must not be negative")
	}

	uploadReader, md5Hex, contentLen, cleanup, err := prepareUploadStream(req.Body, strings.TrimSpace(req.MD5), req.ContentLength)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		return out, err
	}

	useResumable := req.Resumable || contentLen > MaxSimpleUploadBytes
	toolSlug := SlugUploadFile
	if useResumable {
		toolSlug = SlugResumableUpload
	}

	upReq, _, err := c.composio.Files.RequestUpload(ctx, composio.FileUploadRequest{
		Filename:    name,
		MD5:         md5Hex,
		Mimetype:    mimeType,
		ToolSlug:    toolSlug,
		ToolkitSlug: "googledrive",
	})
	if err != nil {
		return out, fmt.Errorf("drive: request file upload: %w", err)
	}
	if strings.TrimSpace(upReq.Key) == "" {
		return out, fmt.Errorf("%w: upload key", ErrMissingResultField)
	}
	out.S3Key = upReq.Key

	presignedURL := strings.TrimSpace(upReq.NewPresignedURLAlt)
	if presignedURL == "" {
		presignedURL = strings.TrimSpace(upReq.NewPresignedURL)
	}
	if presignedURL == "" {
		return out, fmt.Errorf("%w: presigned upload url", ErrMissingResultField)
	}

	_, err = c.composio.Files.PutPresigned(ctx, presignedURL, uploadReader, &composio.PutPresignedOptions{
		ContentType:   mimeType,
		ContentLength: contentLen,
	})
	if err != nil {
		return out, fmt.Errorf("drive: stream file bytes: %w", err)
	}

	fileRefBytes := mustMarshalFileRef(uploadedFileRef{
		Name:     name,
		MIMEType: mimeType,
		S3Key:    upReq.Key,
	})

	var toolRes ToolResult
	if useResumable {
		toolRes, _, err = c.ResumableUpload(ctx, ResumableUploadParams{
			FileToUpload:     fileRefBytes,
			FolderToUploadTo: strings.TrimSpace(req.FolderID),
		})
	} else {
		toolRes, _, err = c.UploadFile(ctx, UploadFileParams{
			FileToUpload:     fileRefBytes,
			FolderToUploadTo: strings.TrimSpace(req.FolderID),
		})
	}
	out.LogID = toolRes.LogID
	out.Raw = toolRes.Data
	if err != nil {
		return out, err
	}

	fileObj := unwrapNestedObject(toolRes.Data, "file", "data", "response_data")
	out.FileID = firstString(fileObj, "id", "file_id", "fileId")
	out.Name = firstString(fileObj, "name", "title")
	if out.Name == "" {
		out.Name = name
	}
	out.MIMEType = firstString(fileObj, "mimeType", "mime_type")
	if out.MIMEType == "" {
		out.MIMEType = mimeType
	}
	out.WebViewLink = firstString(fileObj, "webViewLink", "web_view_link")

	if out.FileID == "" {
		return out, fmt.Errorf("%w: file id (the file may already exist in Google Drive; check before retrying)", ErrMissingResultField)
	}
	return out, nil
}

// prepareUploadStream ensures a valid MD5 hex digest and exact byte length
// without buffering the full payload in memory.
func prepareUploadStream(body io.Reader, md5Hex string, declaredLen int64) (io.Reader, string, int64, func(), error) {
	if rs, ok := body.(io.ReadSeeker); ok {
		startPos, err := rs.Seek(0, io.SeekCurrent)
		if err == nil {
			if md5Hex != "" {
				endPos, endErr := rs.Seek(0, io.SeekEnd)
				if endErr != nil {
					return nil, "", 0, nil, fmt.Errorf("drive: measure upload stream: %w", endErr)
				}
				if _, seekErr := rs.Seek(startPos, io.SeekStart); seekErr != nil {
					return nil, "", 0, nil, fmt.Errorf("drive: rewind upload stream: %w", seekErr)
				}
				actualLen := endPos - startPos
				if declaredLen > 0 && actualLen != declaredLen {
					return nil, "", 0, nil, fmt.Errorf("drive: content length mismatch: declared %d bytes, got %d", declaredLen, actualLen)
				}
				return rs, md5Hex, actualLen, nil, nil
			}
			h := md5.New() //nolint:gosec // Composio Files.RequestUpload requires an MD5 checksum.
			n, copyErr := io.Copy(h, rs)
			if copyErr != nil {
				return nil, "", 0, nil, fmt.Errorf("drive: hash upload stream: %w", copyErr)
			}
			if _, seekErr := rs.Seek(startPos, io.SeekStart); seekErr != nil {
				return nil, "", 0, nil, fmt.Errorf("drive: rewind upload stream: %w", seekErr)
			}
			if declaredLen > 0 && n != declaredLen {
				return nil, "", 0, nil, fmt.Errorf("drive: content length mismatch: declared %d bytes, got %d", declaredLen, n)
			}
			return rs, hex.EncodeToString(h.Sum(nil)), n, nil, nil
		}
	}

	if md5Hex != "" && declaredLen > 0 {
		return body, md5Hex, declaredLen, nil, nil
	}

	tmp, err := os.CreateTemp("", "drive-upload-*")
	if err != nil {
		return nil, "", 0, nil, fmt.Errorf("drive: create temporary upload file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	var dst io.Writer = tmp
	var h io.Writer
	var md5Hash interface{ Sum([]byte) []byte }
	if md5Hex == "" {
		hasher := md5.New() //nolint:gosec // Composio Files.RequestUpload requires an MD5 checksum.
		h = hasher
		md5Hash = hasher
		dst = io.MultiWriter(tmp, h)
	}

	n, err := io.Copy(dst, body)
	if err != nil {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("drive: spool upload stream: %w", err)
	}
	if declaredLen > 0 && n != declaredLen {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("drive: content length mismatch: declared %d bytes, got %d", declaredLen, n)
	}
	if err := seekTempFile(tmp); err != nil {
		cleanup()
		return nil, "", 0, nil, fmt.Errorf("drive: rewind spooled upload file: %w", err)
	}
	if md5Hex == "" {
		md5Hex = hex.EncodeToString(md5Hash.Sum(nil))
	}
	return tmp, md5Hex, n, cleanup, nil
}

// mustMarshalFileRef encodes an uploadedFileRef struct to JSON.
// Encoding a struct of plain strings cannot fail.
func mustMarshalFileRef(ref uploadedFileRef) json.RawMessage {
	b, _ := json.Marshal(ref)
	return b
}

// DownloadRequest configures [Client.Download] and [Client.DownloadTo].
type DownloadRequest struct {
	// FileID is the Google Drive file ID to download or export (required).
	FileID string
	// ExportMIMEType exports a native Google Workspace document via
	// GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE when non-empty. When empty,
	// GOOGLEDRIVE_DOWNLOAD_FILE is used.
	ExportMIMEType string
	// IdleTimeout bounds inactivity while [Client.DownloadTo] connects, waits
	// for headers, and reads from a signed download URL. Defaults to
	// [DefaultDownloadIdleTimeout].
	IdleTimeout time.Duration
}

// DownloadResult holds the download metadata returned by [Client.Download] or
// [Client.DownloadTo]. Signed URLs are never included in [DownloadResult.String].
type DownloadResult struct {
	// FileID is the requested Google Drive file ID.
	FileID string
	// Name is the filename reported by the tool when available.
	Name string
	// MIMEType is the file or export MIME type when available.
	MIMEType string
	// DownloadURL is the signed URL returned by Composio for streaming download.
	// It is omitted from [DownloadResult.String] and never appears in errors.
	DownloadURL string
	// Content holds inline file bytes when returned directly by the tool.
	Content []byte
	// BytesWritten is the number of bytes written by [Client.DownloadTo].
	BytesWritten int64
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by the tool.
	Raw json.RawMessage
}

// String returns a log-safe summary of r without exposing any signed URL or
// file content.
func (r DownloadResult) String() string {
	return fmt.Sprintf("DownloadResult{FileID:%q Name:%q MIMEType:%q HasDownloadURL:%t BytesWritten:%d LogID:%q}",
		r.FileID, r.Name, r.MIMEType, r.DownloadURL != "", r.BytesWritten, r.LogID)
}

// Download retrieves the download reference or inline content for a Google
// Drive file. When req.ExportMIMEType is non-empty, it calls
// GOOGLEDRIVE_EXPORT_GOOGLE_WORKSPACE_FILE; otherwise it calls
// GOOGLEDRIVE_DOWNLOAD_FILE.
//
// Inline content is preserved verbatim without trimming leading or trailing
// whitespace. When the response explicitly indicates base64 encoding, Download
// decodes it; otherwise the raw string bytes are returned as-is. An empty
// content string with the content key present represents a valid 0-byte file.
func (c *Client) Download(ctx context.Context, req DownloadRequest) (DownloadResult, error) {
	fileID := strings.TrimSpace(req.FileID)
	if fileID == "" {
		return DownloadResult{}, errors.New("drive: file id is required")
	}

	var (
		toolRes ToolResult
		err     error
	)
	exportMIME := strings.TrimSpace(req.ExportMIMEType)
	if exportMIME != "" {
		toolRes, _, err = c.ExportWorkspaceFile(ctx, ExportWorkspaceFileParams{
			FileID:   fileID,
			MIMEType: exportMIME,
		})
	} else {
		toolRes, _, err = c.DownloadFile(ctx, DownloadFileParams{
			FileID: fileID,
		})
	}
	out := DownloadResult{
		FileID: fileID,
		LogID:  toolRes.LogID,
		Raw:    toolRes.Data,
	}
	if err != nil {
		return out, err
	}

	root := unwrapNestedObject(toolRes.Data, "data", "response_data")
	if root == nil {
		return out, fmt.Errorf("%w: expected JSON object", ErrUnrecognizedResponse)
	}

	out.Name = firstString(root, "name", "file_name", "fileName")
	out.MIMEType = firstString(root, "mimeType", "mime_type", "mimetype")
	if out.MIMEType == "" && exportMIME != "" {
		out.MIMEType = exportMIME
	}

	var (
		rawContent string
		hasContent bool
		isBase64   = indicatesBase64(root)
	)

	// Extract signed download URL or inline content with tolerance for both
	// object and string forms of downloaded_file_content, preserving whitespace.
	if dlc, ok := root["downloaded_file_content"]; ok {
		dlcObj := parseObject(dlc)
		if dlcObj != nil {
			out.DownloadURL = firstString(dlcObj, "s3url", "url", "download_url", "downloadUrl")
			if out.Name == "" {
				out.Name = firstString(dlcObj, "name", "file_name")
			}
			if out.MIMEType == "" {
				out.MIMEType = firstString(dlcObj, "mimetype", "mime_type", "mimeType")
			}
			if indicatesBase64(dlcObj) {
				isBase64 = true
			}
			if s, found := firstRawString(dlcObj, "content", "text", "data"); found {
				rawContent = s
				hasContent = true
			}
		} else if s, found := parseRawString(dlc); found {
			if isHTTPURL(s) {
				out.DownloadURL = strings.TrimSpace(s)
			} else {
				rawContent = s
				hasContent = true
			}
		}
	}
	if out.DownloadURL == "" {
		out.DownloadURL = firstString(root, "s3url", "download_url", "downloadUrl", "url")
	}
	if !hasContent {
		if s, found := firstRawString(root, "content", "exported_content", "text"); found {
			rawContent = s
			hasContent = true
		}
	}

	if hasContent {
		if isBase64 {
			decoded, decErr := decodeBase64Content(rawContent)
			if decErr != nil {
				return out, fmt.Errorf("drive: decode base64 download content: %w", decErr)
			}
			out.Content = decoded
		} else {
			out.Content = []byte(rawContent)
		}
	}

	if out.DownloadURL == "" && !hasContent {
		return out, fmt.Errorf("%w: missing download url or content", ErrUnrecognizedResponse)
	}
	return out, nil
}

// DownloadTo downloads a Google Drive file and streams its bytes into w.
//
// When Composio returns a signed URL, DownloadTo requires https (allowing http
// only for local loopback test hosts), sends no Composio API keys or custom
// headers, refuses HTTP redirects, enforces an inactivity timeout covering
// connection, response headers, and network reads (excluding time spent writing
// to w), returns [ErrIncompleteDownload] on truncated bodies, returns
// [io.ErrShortWrite] on short destination writes, and never exposes the signed
// URL in errors.
func (c *Client) DownloadTo(ctx context.Context, req DownloadRequest, w io.Writer) (DownloadResult, error) {
	if ctx == nil {
		return DownloadResult{}, errors.New("drive: context must not be nil")
	}
	if w == nil {
		return DownloadResult{}, errors.New("drive: destination writer must not be nil")
	}
	res, err := c.Download(ctx, req)
	if err != nil {
		return res, err
	}

	if res.DownloadURL == "" {
		n, writeErr := w.Write(res.Content)
		res.BytesWritten = int64(n)
		if writeErr != nil {
			return res, fmt.Errorf("drive: write downloaded content: %w", writeErr)
		}
		if n != len(res.Content) {
			return res, io.ErrShortWrite
		}
		return res, nil
	}

	idleTimeout := req.IdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = DefaultDownloadIdleTimeout
	}

	written, err := streamSignedDownload(ctx, res.DownloadURL, w, idleTimeout)
	res.BytesWritten = written
	if err != nil {
		return res, err
	}
	return res, nil
}

// validateSignedDownloadURL validates rawURL using the same rules as
// composio-sdk-go: https only, with http permitted solely for loopback hosts.
func validateSignedDownloadURL(rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return nil, errors.New("drive: invalid signed download url")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, errors.New("drive: signed download url must use https")
	}
	host := parsed.Hostname()
	if scheme == "http" && !isLoopbackHost(host) {
		return nil, errors.New("drive: insecure http download url is only allowed for loopback hosts")
	}
	if parsed.User != nil {
		return nil, errors.New("drive: signed download url must not contain userinfo")
	}
	if parsed.Fragment != "" || strings.Contains(rawURL, "#") {
		return nil, errors.New("drive: signed download url must not contain a fragment")
	}
	parsed.Scheme = scheme
	return parsed, nil
}

// isLoopbackHost reports whether host is localhost or a loopback IP address.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// streamSignedDownload streams bytes from rawURL into w without sending any
// Composio credentials or leaking rawURL in returned errors.
func streamSignedDownload(ctx context.Context, rawURL string, w io.Writer, idleTimeout time.Duration) (int64, error) {
	parsed, err := validateSignedDownloadURL(rawURL)
	if err != nil {
		return 0, err
	}

	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var idleExpired bool
	var idleMu sync.Mutex
	timer := time.AfterFunc(idleTimeout, func() {
		idleMu.Lock()
		idleExpired = true
		idleMu.Unlock()
		cancel()
	})
	defer timer.Stop()

	httpReq, _ := http.NewRequestWithContext(reqCtx, http.MethodGet, parsed.String(), http.NoBody)

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		idleMu.Lock()
		expired := idleExpired
		idleMu.Unlock()
		if expired {
			return 0, fmt.Errorf("drive: download idle timeout exceeded: %w", context.DeadlineExceeded)
		}
		return 0, sanitizeDownloadError(ctx, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return 0, fmt.Errorf("drive: signed download refused redirect (status %d)", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("drive: signed download failed with status %d", resp.StatusCode)
	}

	timer.Reset(idleTimeout)
	return copyStreamWithIdleTimeout(ctx, timer, &idleMu, &idleExpired, resp.Body, resp.ContentLength, w, idleTimeout)
}

// copyStreamWithIdleTimeout copies r to w while renewing an inactivity timer
// on every network read (pausing it during destination writes) and verifying
// Content-Length when known.
func copyStreamWithIdleTimeout(ctx context.Context, timer *time.Timer, idleMu *sync.Mutex, idleExpired *bool, r io.Reader, contentLength int64, w io.Writer, idleTimeout time.Duration) (int64, error) {
	buf := make([]byte, 32*1024)
	var written int64
	for {
		n, readErr := r.Read(buf)
		if n > 0 {
			// Pause idle timer while the destination writes so slow local
			// sinks never trigger a network inactivity timeout.
			timer.Stop()
			nw, writeErr := w.Write(buf[:n])
			written += int64(nw)
			if writeErr != nil {
				return written, fmt.Errorf("drive: write download stream: %w", writeErr)
			}
			if nw < n {
				return written, io.ErrShortWrite
			}
			timer.Reset(idleTimeout)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			idleMu.Lock()
			expired := *idleExpired
			idleMu.Unlock()
			if expired {
				return written, fmt.Errorf("drive: download idle timeout exceeded: %w", context.DeadlineExceeded)
			}
			if errors.Is(readErr, io.ErrUnexpectedEOF) {
				return written, fmt.Errorf("%w: got %d of %d bytes", ErrIncompleteDownload, written, contentLength)
			}
			return written, sanitizeDownloadError(ctx, readErr)
		}
	}

	if contentLength >= 0 && written < contentLength {
		return written, fmt.Errorf("%w: got %d of %d bytes", ErrIncompleteDownload, written, contentLength)
	}
	return written, nil
}

// sanitizeDownloadError strips signed URLs from transport errors while
// preserving context cancellation and deadline errors.
func sanitizeDownloadError(ctx context.Context, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return fmt.Errorf("drive: download canceled: %w", context.Canceled)
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("drive: download deadline exceeded: %w", context.DeadlineExceeded)
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		return fmt.Errorf("drive: download stream failed: %w", urlErr.Err)
	}
	return errors.New("drive: download stream failed")
}

// SearchRequest configures [Client.Search].
type SearchRequest struct {
	// Query filters files using Google Drive query syntax or plain text.
	Query string
	// FolderID limits the search to a single folder ID.
	FolderID string
	// PageSize limits the number of files returned per page.
	PageSize int64
	// PageToken continues a previous paginated search.
	PageToken string
	// OrderBy specifies comma-separated sort keys (for example, "modifiedTime desc").
	OrderBy string
	// Corpora selects collections to search ("user", "drive", "domain", "allDrives").
	Corpora string
	// DriveID restricts the search to a specific shared drive.
	DriveID string
	// IncludeSharedDrives includes shared drive items when true.
	IncludeSharedDrives *bool
}

// FileItem represents one Google Drive file or folder returned by [Client.Search].
type FileItem struct {
	// ID is the Google Drive file or folder ID.
	ID string
	// Name is the file or folder display name.
	Name string
	// MIMEType is the Google Drive MIME type.
	MIMEType string
	// Parents lists the parent folder IDs when present.
	Parents []string
	// WebViewLink is the browser link to the item when present.
	WebViewLink string
	// ModifiedTime is the RFC 3339 modification timestamp when present.
	ModifiedTime string
	// Size is the file size in bytes when present.
	Size string
	// Trashed reports whether the item is in the trash.
	Trashed bool
}

// SearchResult holds the parsed files and pagination cursor from [Client.Search].
type SearchResult struct {
	// Files lists the recognized items from the search response.
	Files []FileItem
	// NextPageToken is the cursor for fetching the next page, if any.
	NextPageToken string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by GOOGLEDRIVE_FIND_FILE.
	Raw json.RawMessage
}

// Search searches Google Drive files and folders via GOOGLEDRIVE_FIND_FILE and
// decodes recognized file fields while preserving the raw JSON response.
//
// If the response shape is unrecognized or a list entry cannot be decoded as a
// JSON object, Search returns [ErrUnrecognizedResponse] along with LogID and
// Raw.
func (c *Client) Search(ctx context.Context, req SearchRequest) (SearchResult, error) {
	params := FindFileParams{
		Q:                         strings.TrimSpace(req.Query),
		FolderID:                  strings.TrimSpace(req.FolderID),
		PageToken:                 strings.TrimSpace(req.PageToken),
		OrderBy:                   strings.TrimSpace(req.OrderBy),
		Corpora:                   strings.TrimSpace(req.Corpora),
		DriveID:                   strings.TrimSpace(req.DriveID),
		IncludeItemsFromAllDrives: req.IncludeSharedDrives,
		SupportsAllDrives:         req.IncludeSharedDrives,
	}
	if req.PageSize > 0 {
		ps := req.PageSize
		params.PageSize = &ps
	}

	toolRes, _, err := c.FindFile(ctx, params)
	out := SearchResult{
		LogID: toolRes.LogID,
		Raw:   toolRes.Data,
	}
	if err != nil {
		return out, err
	}

	root := unwrapNestedObject(toolRes.Data, "data", "response_data")
	if root == nil {
		return out, fmt.Errorf("%w: expected JSON object", ErrUnrecognizedResponse)
	}

	out.NextPageToken = firstString(root, "nextPageToken", "next_page_token")
	rawFiles, hasFiles := root["files"]
	if !hasFiles {
		if _, hasNext := root["nextPageToken"]; hasNext {
			return out, nil
		}
		if _, hasNextSnake := root["next_page_token"]; hasNextSnake {
			return out, nil
		}
		return out, fmt.Errorf("%w: missing files field", ErrUnrecognizedResponse)
	}

	trimmedFiles := bytes.TrimSpace(rawFiles)
	if bytes.Equal(trimmedFiles, []byte("null")) {
		return out, nil
	}

	var items []json.RawMessage
	if unmarshalErr := json.Unmarshal(trimmedFiles, &items); unmarshalErr != nil {
		return out, fmt.Errorf("%w: files is not an array", ErrUnrecognizedResponse)
	}

	out.Files = make([]FileItem, 0, len(items))
	for i, rawItem := range items {
		obj := parseObject(rawItem)
		if obj == nil {
			return out, fmt.Errorf("%w: files[%d] is not a JSON object", ErrUnrecognizedResponse, i)
		}
		out.Files = append(out.Files, FileItem{
			ID:           firstString(obj, "id"),
			Name:         firstString(obj, "name", "title"),
			MIMEType:     firstString(obj, "mimeType", "mime_type"),
			Parents:      parseStringSlice(obj["parents"]),
			WebViewLink:  firstString(obj, "webViewLink", "web_view_link"),
			ModifiedTime: firstString(obj, "modifiedTime", "modified_time"),
			Size:         firstString(obj, "size"),
			Trashed:      parseBool(obj["trashed"]),
		})
	}
	return out, nil
}

// MakeFolderRequest configures [Client.MakeFolder].
type MakeFolderRequest struct {
	// Name is the new folder name (required).
	Name string
	// ParentID is the optional parent folder ID.
	ParentID string
}

// MakeFolderResult holds the created folder metadata from [Client.MakeFolder].
type MakeFolderResult struct {
	// FolderID is the created Google Drive folder ID.
	FolderID string
	// Name is the folder name reported by Google Drive.
	Name string
	// WebViewLink is the browser link to the folder when available.
	WebViewLink string
	// Parents lists parent folder IDs when available.
	Parents []string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by GOOGLEDRIVE_CREATE_FOLDER.
	Raw json.RawMessage
}

// MakeFolder creates a Google Drive folder via GOOGLEDRIVE_CREATE_FOLDER and
// returns its ID and metadata.
//
// This write operation is never retried automatically.
func (c *Client) MakeFolder(ctx context.Context, req MakeFolderRequest) (MakeFolderResult, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return MakeFolderResult{}, errors.New("drive: folder name is required")
	}

	toolRes, _, err := c.CreateFolder(ctx, CreateFolderParams{
		Name:     name,
		ParentID: strings.TrimSpace(req.ParentID),
	})
	out := MakeFolderResult{
		LogID: toolRes.LogID,
		Raw:   toolRes.Data,
	}
	if err != nil {
		return out, err
	}

	obj := unwrapNestedObject(toolRes.Data, "folder", "data", "response_data")
	out.FolderID = firstString(obj, "id", "folder_id", "folderId")
	out.Name = firstString(obj, "name", "title")
	if out.Name == "" {
		out.Name = name
	}
	out.WebViewLink = firstString(obj, "webViewLink", "web_view_link")
	out.Parents = parseStringSlice(obj["parents"])

	if out.FolderID == "" {
		return out, fmt.Errorf("%w: folder id (the folder may already exist in Google Drive; check before retrying)", ErrMissingResultField)
	}
	return out, nil
}

// ShareRequest configures [Client.Share].
type ShareRequest struct {
	// FileID is the Google Drive file or shared drive ID (required).
	FileID string
	// Type is the grantee type: "user", "group", "domain", or "anyone" (required).
	Type string
	// Role is the granted role: "reader", "commenter", "writer", "organizer",
	// "fileOrganizer", or "owner" (required).
	Role string
	// EmailAddress is required when Type is "user" or "group".
	EmailAddress string
	// Domain is required when Type is "domain".
	Domain string
	// AllowPublic must be explicitly set to true when Type is "anyone".
	AllowPublic bool
	// AllowOwnershipTransfer must be explicitly set to true when Role is "owner".
	AllowOwnershipTransfer bool
	// SendNotificationEmail controls whether Google Drive sends an email notice.
	SendNotificationEmail *bool
	// EmailMessage is an optional custom plain-text notification message,
	// passed verbatim without trimming.
	EmailMessage string
	// SupportsAllDrives enables shared drive support when true.
	SupportsAllDrives *bool
}

// ShareResult holds the created permission metadata from [Client.Share].
type ShareResult struct {
	// PermissionID is the created Google Drive permission ID.
	PermissionID string
	// Type is the permission grantee type.
	Type string
	// Role is the granted permission role.
	Role string
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the original JSON data returned by GOOGLEDRIVE_CREATE_PERMISSION.
	Raw json.RawMessage
}

// Share grants access to a Google Drive file or folder via
// GOOGLEDRIVE_CREATE_PERMISSION.
//
// Public sharing (Type="anyone") is refused unless AllowPublic is true
// ([ErrPublicShareRequiresOptIn]). Ownership transfer (Role="owner") is refused
// unless AllowOwnershipTransfer is true ([ErrOwnershipTransferRequiresOptIn]).
// This write operation is never retried automatically.
func (c *Client) Share(ctx context.Context, req ShareRequest) (ShareResult, error) {
	fileID := strings.TrimSpace(req.FileID)
	permType := strings.TrimSpace(req.Type)
	role := strings.TrimSpace(req.Role)
	if fileID == "" {
		return ShareResult{}, errors.New("drive: file id is required")
	}
	if permType == "" {
		return ShareResult{}, errors.New("drive: permission type is required")
	}
	if role == "" {
		return ShareResult{}, errors.New("drive: permission role is required")
	}

	switch permType {
	case "user", "group":
		if strings.TrimSpace(req.EmailAddress) == "" {
			return ShareResult{}, errors.New("drive: email address is required for user or group permissions")
		}
	case "domain":
		if strings.TrimSpace(req.Domain) == "" {
			return ShareResult{}, errors.New("drive: domain is required for domain permissions")
		}
	case "anyone":
		if !req.AllowPublic {
			return ShareResult{}, ErrPublicShareRequiresOptIn
		}
	default:
		return ShareResult{}, errors.New("drive: invalid permission type")
	}

	var transferOwnership *bool
	if role == "owner" {
		if !req.AllowOwnershipTransfer {
			return ShareResult{}, ErrOwnershipTransferRequiresOptIn
		}
		t := true
		transferOwnership = &t
	}

	toolRes, _, err := c.CreatePermission(ctx, CreatePermissionParams{
		FileID:                fileID,
		Type:                  permType,
		Role:                  role,
		EmailAddress:          strings.TrimSpace(req.EmailAddress),
		Domain:                strings.TrimSpace(req.Domain),
		TransferOwnership:     transferOwnership,
		SendNotificationEmail: req.SendNotificationEmail,
		EmailMessage:          req.EmailMessage,
		SupportsAllDrives:     req.SupportsAllDrives,
	})
	out := ShareResult{
		LogID: toolRes.LogID,
		Raw:   toolRes.Data,
	}
	if err != nil {
		return out, err
	}

	obj := unwrapNestedObject(toolRes.Data, "permission", "data", "response_data")
	out.PermissionID = firstString(obj, "id", "permission_id", "permissionId")
	out.Type = firstString(obj, "type")
	if out.Type == "" {
		out.Type = permType
	}
	out.Role = firstString(obj, "role")
	if out.Role == "" {
		out.Role = role
	}
	if out.PermissionID == "" {
		return out, fmt.Errorf("%w: permission id", ErrMissingResultField)
	}
	return out, nil
}

// unwrapNestedObject decodes raw as a JSON object and, if any listed wrapper
// key contains a nested JSON object, returns that inner object while falling
// back to the top-level object.
func unwrapNestedObject(raw json.RawMessage, keys ...string) map[string]json.RawMessage {
	obj := parseObject(unwrapToolData(raw))
	if obj == nil {
		return nil
	}
	for _, k := range keys {
		if v, ok := obj[k]; ok {
			if inner := parseObject(unwrapToolData(v)); inner != nil {
				return inner
			}
		}
	}
	return obj
}

// parseObject decodes raw into a JSON object map, returning nil if raw is not a
// JSON object.
func parseObject(raw json.RawMessage) map[string]json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &m); err != nil {
		return nil
	}
	return m
}

// firstString returns the first non-empty trimmed scalar string value among
// keys in obj. Used for identifiers, options, and URLs.
func firstString(obj map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		if raw, ok := obj[k]; ok {
			if s := parseString(raw); s != "" {
				return s
			}
		}
	}
	return ""
}

// firstRawString returns the first JSON string value among keys in obj without
// trimming whitespace, preserving empty strings when the key is present.
func firstRawString(obj map[string]json.RawMessage, keys ...string) (string, bool) {
	for _, k := range keys {
		if raw, ok := obj[k]; ok {
			if s, okStr := parseRawString(raw); okStr {
				return s, true
			}
		}
	}
	return "", false
}

// parseRawString decodes a JSON string verbatim without trimming whitespace.
func parseRawString(raw json.RawMessage) (string, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return "", false
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return "", false
	}
	return s, true
}

// indicatesBase64 reports whether obj explicitly marks its content as base64.
func indicatesBase64(obj map[string]json.RawMessage) bool {
	if enc := firstString(obj, "encoding", "content_encoding", "contentEncoding"); strings.EqualFold(enc, "base64") {
		return true
	}
	return parseBool(obj["is_base64"]) || parseBool(obj["isBase64"])
}

// decodeBase64Content decodes standard base64 with or without padding.
func decodeBase64Content(s string) ([]byte, error) {
	cleaned := strings.TrimSpace(s)
	if b, err := base64.StdEncoding.DecodeString(cleaned); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(cleaned)
}

// parseString decodes a JSON string or numeric scalar into a trimmed string.
func parseString(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return strings.TrimSpace(s)
	}
	var n json.Number
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&n); err == nil {
		if _, parseErr := strconv.ParseFloat(n.String(), 64); parseErr == nil {
			return n.String()
		}
	}
	return ""
}

// parseStringSlice decodes a JSON array of strings, ignoring non-string items.
func parseStringSlice(raw json.RawMessage) []string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil
	}
	var items []string
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil
	}
	return items
}

// parseBool decodes a JSON boolean token.
func parseBool(raw json.RawMessage) bool {
	var b bool
	if err := json.Unmarshal(bytes.TrimSpace(raw), &b); err == nil {
		return b
	}
	return false
}

// isHTTPURL reports whether s starts with http:// or https://.
func isHTTPURL(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	return strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://")
}
