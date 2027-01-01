package slack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Limits and defaults for Slack file transfer helpers.
const (
	// DefaultDownloadIdleTimeout is the default inactivity timeout applied by
	// [Client.DownloadTo] when connecting, waiting for response headers, and
	// reading bytes from the download URL.
	DefaultDownloadIdleTimeout = 30 * time.Second
	// maxAltTextRunes is the Slack files.getUploadURLExternal alt_txt ceiling.
	maxAltTextRunes = 1000
	// maxUploadChannels is the maximum destinations accepted by
	// SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD.
	maxUploadChannels = 100
)

// seekTempFile rewinds a temporary spool file to offset 0; overridable in tests.
var seekTempFile = func(f *os.File) error {
	_, err := f.Seek(0, io.SeekStart)
	return err
}

// createTempFile creates a temporary spool file; overridable in tests.
var createTempFile = func() (*os.File, error) {
	return os.CreateTemp("", "slack-upload-*")
}

// UploadStreamRequest configures [Client.UploadStream].
type UploadStreamRequest struct {
	// Filename is the file name displayed in Slack (required).
	Filename string
	// Body supplies the file bytes to upload in a stream (required).
	Body io.Reader
	// ContentLength is the optional byte length of Body. When positive and the
	// actual stream size differs, UploadStream fails before calling Slack.
	ContentLength int64
	// Title is the optional display title of the file in Slack.
	Title string
	// SnippetType is the optional Slack syntax type for a text snippet.
	SnippetType string
	// AltText is an optional screen-reader image description (at most 1000 runes).
	AltText string
	// Channels lists up to 100 destination channel or user IDs. When empty, the
	// uploaded file remains private to the authenticated user.
	Channels []string
	// ThreadTS optionally shares the uploaded file as a reply in a thread;
	// requires at least one entry in Channels.
	ThreadTS string
	// InitialComment is an optional message introducing the shared file,
	// preserved verbatim without TrimSpace.
	InitialComment string
	// AllowBroadcastMentions must be true when InitialComment contains
	// <!channel>, <!here>, <!everyone>, or <!subteam^ID>.
	AllowBroadcastMentions bool
}

// UploadStreamResult reports the uploaded file metadata from
// [Client.UploadStream]. Temporary upload URLs are never stored or formatted.
type UploadStreamResult struct {
	// FileID is the Slack file ID assigned to the upload.
	FileID string
	// Title is the display title of the uploaded file.
	Title string
	// Channels lists the destination channels requested for sharing.
	Channels []string
	// LogIDs records the Composio log identifier of every tool call executed.
	LogIDs []string
	// Raw preserves the raw JSON payload of the last tool call.
	Raw json.RawMessage
	// Raws preserves the raw JSON payload of every tool call executed.
	Raws []json.RawMessage
}

// String formats r without exposing raw payloads or temporary upload URLs.
func (r UploadStreamResult) String() string {
	return fmt.Sprintf("UploadStreamResult{FileID:%q, Title:%q, Channels:%q}", r.FileID, r.Title, r.Channels)
}

// GoString formats r safely for %#v without exposing raw payloads.
func (r UploadStreamResult) GoString() string {
	return r.String()
}

// UploadStream uploads a file in streaming fashion using Slack's two-step
// external upload flow: SLACK_RESERVE_FILE_UPLOAD -> direct HTTP POST ->
// SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD.
//
// The temporary upload URL returned by Slack is treated as a secret and never
// appears in returned errors, String(), or GoString(). Broadcast and user-group
// mentions in InitialComment are refused with [ErrBroadcastMentionNotAllowed]
// unless AllowBroadcastMentions is true. Write steps are never retried
// automatically.
func (c *Client) UploadStream(ctx context.Context, req UploadStreamRequest) (UploadStreamResult, error) {
	filename := strings.TrimSpace(req.Filename)
	if filename == "" {
		return UploadStreamResult{}, errors.New("slack: filename is required")
	}
	if req.Body == nil {
		return UploadStreamResult{}, errors.New("slack: body is required")
	}
	if req.ContentLength < 0 {
		return UploadStreamResult{}, errors.New("slack: content_length must not be negative")
	}
	altText := strings.TrimSpace(req.AltText)
	if len([]rune(altText)) > maxAltTextRunes {
		return UploadStreamResult{}, errors.New("slack: alt_text exceeds 1000 characters")
	}
	if !req.AllowBroadcastMentions && containsBroadcastMention(req.InitialComment) {
		return UploadStreamResult{}, ErrBroadcastMentionNotAllowed
	}

	channels, err := validateUploadChannels(req.Channels)
	if err != nil {
		return UploadStreamResult{}, err
	}
	threadTS := strings.TrimSpace(req.ThreadTS)
	if threadTS != "" {
		if len(channels) == 0 {
			return UploadStreamResult{}, errors.New("slack: thread_ts requires at least one channel")
		}
		if tsErr := validateSlackTS(threadTS); tsErr != nil {
			return UploadStreamResult{}, tsErr
		}
	}

	reader, size, cleanup, prepErr := prepareUploadReader(req.Body, req.ContentLength)
	if prepErr != nil {
		return UploadStreamResult{}, prepErr
	}
	defer cleanup()

	title := strings.TrimSpace(req.Title)
	out := UploadStreamResult{
		Title:    title,
		Channels: channels,
	}

	reserveRes, _, reserveErr := c.ReserveFileUpload(ctx, ReserveFileUploadParams{
		Filename:    filename,
		Length:      size,
		AltTxt:      altText,
		SnippetType: strings.TrimSpace(req.SnippetType),
	})
	if reserveRes.LogID != "" {
		out.LogIDs = append(out.LogIDs, reserveRes.LogID)
	}
	if len(reserveRes.Data) > 0 {
		out.Raw = reserveRes.Data
		out.Raws = append(out.Raws, reserveRes.Data)
	}
	if reserveErr != nil {
		return out, reserveErr
	}

	reserveObj := unwrapNestedObject(reserveRes.Data, "data", "response_data")
	if reserveObj == nil {
		return out, fmt.Errorf("%w: reserve upload returned non-object payload", ErrUnrecognizedResponse)
	}
	fileID := firstString(reserveObj, "file_id", "id")
	uploadURL := strings.TrimSpace(firstString(reserveObj, "upload_url", "url"))
	if fileID == "" || uploadURL == "" {
		return out, fmt.Errorf("%w: reserve upload response missing file_id or upload_url", ErrUnrecognizedResponse)
	}
	out.FileID = fileID

	if urlErr := validateTransferURL(uploadURL, true); urlErr != nil {
		return out, urlErr
	}

	if postErr := c.postUploadBytes(ctx, uploadURL, reader, size); postErr != nil {
		return out, postErr
	}

	fileEntry := map[string]string{"id": fileID}
	if title != "" {
		fileEntry["title"] = title
	}
	rawFileEntry, _ := json.Marshal(fileEntry)

	completeParams := CompleteExternalFileUploadParams{
		Files:          []json.RawMessage{rawFileEntry},
		ThreadTs:       threadTS,
		InitialComment: req.InitialComment,
	}
	if len(channels) == 1 {
		completeParams.ChannelID = channels[0]
	} else if len(channels) > 1 {
		completeParams.Channels = strings.Join(channels, ",")
	}

	completeRes, _, completeErr := c.CompleteExternalFileUpload(ctx, completeParams)
	if completeRes.LogID != "" {
		out.LogIDs = append(out.LogIDs, completeRes.LogID)
	}
	if len(completeRes.Data) > 0 {
		out.Raw = completeRes.Data
		out.Raws = append(out.Raws, completeRes.Data)
	}
	if completeErr != nil {
		return out, fmt.Errorf("slack: complete file upload (file_id=%s; check Slack before retrying): %w", fileID, completeErr)
	}

	completeObj := unwrapNestedObject(completeRes.Data, "data", "response_data")
	if completeObj == nil {
		return out, fmt.Errorf("%w: file_id=%s", ErrUploadResultUncertain, fileID)
	}
	if completedID := extractCompletedFileID(completeObj); completedID != "" {
		out.FileID = completedID
	} else if !parseBoolField(completeObj["ok"]) {
		return out, fmt.Errorf("%w: file_id=%s", ErrUploadResultUncertain, fileID)
	}
	return out, nil
}

// validateUploadChannels checks channel limits and trims each destination ID.
func validateUploadChannels(channels []string) ([]string, error) {
	if len(channels) > maxUploadChannels {
		return nil, errors.New("slack: channels supports at most 100 destinations")
	}
	if len(channels) == 0 {
		return nil, nil
	}
	clean := make([]string, 0, len(channels))
	for _, ch := range channels {
		trimmed := strings.TrimSpace(ch)
		if trimmed == "" {
			return nil, errors.New("slack: channels must not contain empty values")
		}
		clean = append(clean, trimmed)
	}
	return clean, nil
}

// prepareUploadReader determines the exact byte size of body (rewinding an
// io.ReadSeeker or spooling to a temporary file removed safely after closing).
func prepareUploadReader(body io.Reader, declaredLength int64) (io.Reader, int64, func(), error) {
	noop := func() {}
	if rs, ok := body.(io.ReadSeeker); ok {
		cur, err := rs.Seek(0, io.SeekCurrent)
		if err == nil {
			end, endErr := rs.Seek(0, io.SeekEnd)
			if endErr == nil {
				if _, backErr := rs.Seek(cur, io.SeekStart); backErr != nil {
					return nil, 0, noop, fmt.Errorf("slack: rewind upload reader: %w", backErr)
				}
				size := end - cur
				if size <= 0 {
					return nil, 0, noop, errors.New("slack: upload body must not be empty")
				}
				if declaredLength > 0 && size != declaredLength {
					return nil, 0, noop, fmt.Errorf("slack: upload content_length (%d) does not match actual body size (%d)", declaredLength, size)
				}
				return rs, size, noop, nil
			}
		}
	}

	tmp, err := createTempFile()
	if err != nil {
		return nil, 0, noop, fmt.Errorf("slack: create upload spool file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}

	size, copyErr := io.Copy(tmp, body)
	if copyErr != nil {
		cleanup()
		return nil, 0, noop, fmt.Errorf("slack: spool upload body: %w", copyErr)
	}
	if size <= 0 {
		cleanup()
		return nil, 0, noop, errors.New("slack: upload body must not be empty")
	}
	if declaredLength > 0 && size != declaredLength {
		cleanup()
		return nil, 0, noop, fmt.Errorf("slack: upload content_length (%d) does not match actual body size (%d)", declaredLength, size)
	}
	if seekErr := seekTempFile(tmp); seekErr != nil {
		cleanup()
		return nil, 0, noop, fmt.Errorf("slack: rewind upload spool file: %w", seekErr)
	}
	return tmp, size, cleanup, nil
}

// postUploadBytes streams body to Slack's reserved upload URL in a single
// attempt, ensuring the secret upload URL never leaks into returned errors.
func (c *Client) postUploadBytes(ctx context.Context, uploadURL string, body io.Reader, size int64) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, body)
	if err != nil {
		return errors.New("slack: build upload request failed")
	}
	httpReq.ContentLength = size
	httpReq.Header.Set("Content-Type", "application/octet-stream")

	resp, doErr := c.httpTransferClient().Do(httpReq)
	if doErr != nil {
		return sanitizeSecretURLError(doErr, "slack: upload file bytes failed")
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("slack: upload file bytes failed with HTTP %d", resp.StatusCode)
	}
	return nil
}

// sanitizeSecretURLError strips any URL from *url.Error so secret upload URLs
// never appear in error strings while preserving unwrap chains like
// context.Canceled or context.DeadlineExceeded.
func sanitizeSecretURLError(err error, prefix string) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		return fmt.Errorf("%s: %w", prefix, urlErr.Err)
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

// extractCompletedFileID finds the first file ID in a
// SLACK_COMPLETE_EXTERNAL_FILE_UPLOAD response.
func extractCompletedFileID(obj map[string]json.RawMessage) string {
	if rawFiles, ok := obj["files"]; ok {
		var files []json.RawMessage
		if json.Unmarshal(rawFiles, &files) == nil {
			for _, item := range files {
				if fObj := parseObject(item); fObj != nil {
					if id := firstString(fObj, "id", "file_id"); id != "" {
						return id
					}
				}
			}
		}
	}
	return firstString(obj, "file_id", "id")
}

// DownloadFileRequest configures [Client.DownloadTo].
type DownloadFileRequest struct {
	// FileID is the Slack file ID to download (required, e.g. "F123ABCDEF0").
	FileID string
	// AllowPublicURL must be explicitly set to true, acknowledging that
	// SLACK_DOWNLOAD_SLACK_FILE converts the file to a publicly accessible URL.
	// Call [Client.RevokeFilePublicSharing] afterwards to revoke public access.
	AllowPublicURL bool
}

// DownloadFileResult reports the downloaded file metadata from
// [Client.DownloadTo]. Public URLs are omitted from String() and GoString().
type DownloadFileResult struct {
	// FileID is the downloaded Slack file ID.
	FileID string
	// Filename is the file name reported by Slack when present.
	Filename string
	// Mimetype is the file MIME type reported by Slack when present.
	Mimetype string
	// BytesWritten is the exact number of bytes written to dst.
	BytesWritten int64
	// LogID is the Composio execution log identifier.
	LogID string
	// Raw preserves the raw JSON payload returned by SLACK_DOWNLOAD_SLACK_FILE.
	Raw json.RawMessage
}

// String formats r without exposing public URLs or raw payloads.
func (r DownloadFileResult) String() string {
	return fmt.Sprintf("DownloadFileResult{FileID:%q, Filename:%q, BytesWritten:%d, LogID:%q}",
		r.FileID, r.Filename, r.BytesWritten, r.LogID)
}

// GoString formats r safely for %#v without exposing public URLs.
func (r DownloadFileResult) GoString() string {
	return r.String()
}

// DownloadTo downloads a Slack file via SLACK_DOWNLOAD_SLACK_FILE and streams
// its bytes into dst.
//
// Because SLACK_DOWNLOAD_SLACK_FILE exposes the file through a publicly
// accessible URL, AllowPublicURL must be explicitly set to true; otherwise
// DownloadTo fails with [ErrPublicExposureRequired] before calling Slack.
// Call [Client.RevokeFilePublicSharing] afterwards to revoke public access.
func (c *Client) DownloadTo(ctx context.Context, req DownloadFileRequest, dst io.Writer) (DownloadFileResult, error) {
	fileID := strings.TrimSpace(req.FileID)
	if fileID == "" {
		return DownloadFileResult{}, errors.New("slack: file_id is required")
	}
	if dst == nil {
		return DownloadFileResult{}, errors.New("slack: destination writer must not be nil")
	}
	if !req.AllowPublicURL {
		return DownloadFileResult{}, ErrPublicExposureRequired
	}

	toolRes, _, err := c.DownloadFile(ctx, DownloadFileParams{
		File: fileID,
	})
	out := DownloadFileResult{
		FileID: fileID,
		LogID:  toolRes.LogID,
		Raw:    toolRes.Data,
	}
	if err != nil {
		return out, err
	}

	root := unwrapNestedObject(toolRes.Data, "data", "response_data")
	if root == nil {
		return out, fmt.Errorf("%w: download response is not a JSON object", ErrUnrecognizedResponse)
	}
	fileObj := parseObject(root["file"])

	downloadURL := strings.TrimSpace(firstString(root, "s3url", "file_url", "download_url", "url", "permalink_public"))
	if downloadURL == "" && fileObj != nil {
		downloadURL = strings.TrimSpace(firstString(fileObj, "s3url", "file_url", "download_url", "url", "permalink_public"))
	}
	if downloadURL == "" {
		return out, fmt.Errorf("%w: download response missing file URL", ErrUnrecognizedResponse)
	}
	out.Filename = firstString(root, "filename", "name")
	if out.Filename == "" && fileObj != nil {
		out.Filename = firstString(fileObj, "filename", "name")
	}
	out.Mimetype = firstString(root, "mimetype", "mime_type")
	if out.Mimetype == "" && fileObj != nil {
		out.Mimetype = firstString(fileObj, "mimetype", "mime_type")
	}

	if urlErr := validateTransferURL(downloadURL, false); urlErr != nil {
		return out, urlErr
	}

	written, dlErr := c.streamDownloadURL(ctx, downloadURL, dst)
	out.BytesWritten = written
	if dlErr != nil {
		return out, dlErr
	}
	return out, nil
}

// streamDownloadURL downloads rawURL into dst while enforcing the client's
// inactivity timeout across connect, header wait, and each read (without
// counting slow writes into dst).
func (c *Client) streamDownloadURL(ctx context.Context, rawURL string, dst io.Writer) (int64, error) {
	idleTimeout := c.downloadIdleTimeout
	if idleTimeout <= 0 {
		idleTimeout = DefaultDownloadIdleTimeout
	}

	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		mu       sync.Mutex
		timedOut bool
		timer    = time.AfterFunc(idleTimeout, func() {
			mu.Lock()
			timedOut = true
			mu.Unlock()
			cancel()
		})
	)
	stopTimer := func() {
		timer.Stop()
	}
	resetTimer := func() {
		timer.Reset(idleTimeout)
	}
	defer stopTimer()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, errors.New("slack: build download request failed")
	}

	resp, doErr := c.httpTransferClient().Do(httpReq)
	stopTimer()
	if doErr != nil {
		mu.Lock()
		wasTimeout := timedOut
		mu.Unlock()
		if wasTimeout {
			return 0, fmt.Errorf("slack: download timed out after %s of inactivity", idleTimeout)
		}
		return 0, sanitizeSecretURLError(doErr, "slack: download file failed")
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return 0, fmt.Errorf("slack: download file failed with HTTP %d", resp.StatusCode)
	}

	buf := make([]byte, 32*1024)
	var written int64
	for {
		resetTimer()
		n, readErr := resp.Body.Read(buf)
		stopTimer()

		if n > 0 {
			wn, writeErr := dst.Write(buf[:n])
			written += int64(wn)
			if writeErr != nil {
				return written, writeErr
			}
			if wn != n {
				return written, io.ErrShortWrite
			}
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			mu.Lock()
			wasTimeout := timedOut
			mu.Unlock()
			if wasTimeout {
				return written, fmt.Errorf("slack: download timed out after %s of inactivity", idleTimeout)
			}
			return written, readErr
		}
	}

	if resp.ContentLength >= 0 && written < resp.ContentLength {
		return written, fmt.Errorf("%w: got %d of %d bytes", ErrIncompleteDownload, written, resp.ContentLength)
	}
	return written, nil
}

// validateTransferURL enforces https URLs, allowing http only for loopback
// test addresses. When redact is true, the URL is never included in errors.
func validateTransferURL(rawURL string, redact bool) error {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return errors.New("slack: invalid transfer URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "https" {
		return nil
	}
	if scheme == "http" && isLoopbackHost(parsed.Hostname()) {
		return nil
	}
	if redact {
		return errors.New("slack: upload URL must use https")
	}
	return fmt.Errorf("slack: transfer URL must use https (got scheme %q)", scheme)
}

// isLoopbackHost reports whether host is localhost or a loopback IP address.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// httpTransferClient returns the HTTP client used for direct file transfers.
func (c *Client) httpTransferClient() *http.Client {
	if c.transferClient != nil {
		return c.transferClient
	}
	return http.DefaultClient
}
