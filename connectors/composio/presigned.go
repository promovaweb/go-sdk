package composio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"
)

// PutPresignedOptions configures [Client.PutPresigned] (and
// [FilesService.PutPresigned]).
type PutPresignedOptions struct {
	// ContentType is the MIME media type sent in the Content-Type header (for
	// example, "application/pdf" or "image/jpeg"). It is validated with
	// [mime.ParseMediaType] and must not contain control characters.
	ContentType string
	// ContentLength is the exact byte length of the upload body when known
	// (positive value). Zero or negative sends a chunked streaming upload.
	ContentLength int64
	// IdleTimeout overrides the client's idle timeout for this streaming upload.
	// The deadline resets on every chunk read from the body.
	IdleTimeout time.Duration
}

// PutPresigned streams body via HTTP PUT to a presigned upload URL (such as an
// S3 URL returned by [FilesService.RequestUpload] or an external provider upload URL).
//
// Security and reliability guarantees:
//   - No Composio API keys (x-api-key, x-org-api-key, x-user-api-key), custom
//     client headers, or Authorization headers are ever sent to presignedURL.
//   - The presigned URL never appears in returned errors or debug logs.
//   - Redirects are disabled and the request is never retried automatically.
//   - An inactivity timeout (renewed on each read chunk) bounds stalled
//     streams without cutting off large active uploads.
//   - Canceling ctx returns promptly even if body blocks on Read; callers must
//     not reuse body after cancellation, and closing body (if it implements
//     io.Closer) remains the caller's responsibility.
func (c *Client) PutPresigned(ctx context.Context, presignedURL string, body io.Reader, opts *PutPresignedOptions) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("composio: context must not be nil")
	}
	if body == nil {
		return nil, errors.New("composio: upload body must not be nil")
	}
	u, err := parseAndValidatePresignedURL(presignedURL)
	if err != nil {
		return nil, err
	}

	var contentType string
	var contentLength int64
	idleTimeout := c.idleTimeout
	if opts != nil {
		if opts.ContentType != "" {
			if mtErr := validateMediaType(opts.ContentType); mtErr != nil {
				return nil, mtErr
			}
			contentType = opts.ContentType
		}
		if opts.ContentLength > 0 {
			contentLength = opts.ContentLength
		}
		if opts.IdleTimeout > 0 {
			idleTimeout = opts.IdleTimeout
		}
	}

	reqCtx, cancel := context.WithCancel(withNoRedirect(ctx))
	defer cancel()

	// Pipe the caller's reader through a goroutine so cancellation returns
	// promptly even if body.Read blocks indefinitely, while renewing an idle
	// timer on every chunk.
	pr, pw := io.Pipe()
	stopCancel := context.AfterFunc(reqCtx, func() {
		_ = pw.CloseWithError(reqCtx.Err())
	})
	defer stopCancel()
	copyDone := make(chan struct{})
	var idleExpired bool
	var idleMu sync.Mutex

	timer := time.AfterFunc(idleTimeout, func() {
		idleMu.Lock()
		idleExpired = true
		idleMu.Unlock()
		cancel()
		_ = pw.CloseWithError(context.DeadlineExceeded)
	})
	defer timer.Stop()

	go func() {
		defer close(copyDone)
		buf := make([]byte, 32*1024)
		for {
			n, rerr := body.Read(buf)
			if n > 0 {
				timer.Reset(idleTimeout)
				if _, werr := pw.Write(buf[:n]); werr != nil {
					return
				}
			}
			if rerr != nil {
				if errors.Is(rerr, io.EOF) {
					_ = pw.Close()
				} else {
					_ = pw.CloseWithError(rerr)
				}
				return
			}
		}
	}()

	// u was validated by parseAndValidatePresignedURL and http.MethodPut is constant.
	req, _ := http.NewRequestWithContext(reqCtx, http.MethodPut, u.String(), pr)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if contentLength > 0 {
		req.ContentLength = contentLength
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		_ = pr.Close()
		cancel()
		c.logPresignedAttempt(ctx, 0, c.now().Sub(started))
		idleMu.Lock()
		timedOut := idleExpired
		idleMu.Unlock()
		if timedOut {
			return nil, fmt.Errorf("composio: presigned upload idle timeout: %w", context.DeadlineExceeded)
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("composio: presigned upload canceled: %w", ctxErr)
		}
		return nil, sanitizePresignedError(err, presignedURL)
	}
	defer drainAndClose(httpResp.Body)
	_ = pr.Close()

	duration := c.now().Sub(started)
	c.logPresignedAttempt(ctx, httpResp.StatusCode, duration)

	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  extractRequestID(httpResp.Header),
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, errBody, respMeta.RequestID, c.now(), presignedURL, u.RawQuery)
		return respMeta, apiErr
	}
	return respMeta, nil
}

// validateMediaType validates a MIME content type string with
// [mime.ParseMediaType] and rejects control characters that could inject HTTP
// headers.
func validateMediaType(ct string) error {
	if !isValidHeaderValue(ct) {
		return errors.New("composio: invalid content type: control characters are not allowed")
	}
	if _, _, err := mime.ParseMediaType(ct); err != nil {
		return fmt.Errorf("composio: invalid content type: %w", err)
	}
	return nil
}

// sanitizePresignedError removes the presigned URL from transport errors so
// signed query tokens never leak into logs or error strings.
func sanitizePresignedError(err error, presignedURL string) error {
	if errors.Is(err, errRedirectBlocked) {
		return fmt.Errorf("composio: presigned upload failed: %w", errRedirectBlocked)
	}
	replacer := buildSecretReplacer([]string{presignedURL})
	msg := err.Error()
	if replacer != nil {
		msg = replacer.Replace(msg)
	}
	// Strip any URL scheme/host prefix left by net/http url.Error.
	if idx := strings.Index(msg, "http://"); idx >= 0 {
		msg = msg[:idx] + "[REDACTED]"
	} else if idx := strings.Index(msg, "https://"); idx >= 0 {
		msg = msg[:idx] + "[REDACTED]"
	}
	return fmt.Errorf("composio: presigned upload failed: %s", sanitizeErrorText(msg))
}

// logPresignedAttempt logs a Debug summary of a presigned upload without
// logging the presigned URL, host, path, or query parameters.
func (c *Client) logPresignedAttempt(ctx context.Context, status int, duration time.Duration) {
	if c.logger == nil {
		return
	}
	c.logger.LogAttrs(ctx, slog.LevelDebug, "composio presigned upload",
		slog.String("method", http.MethodPut),
		slog.Int("status", status),
		slog.Duration("duration", duration),
	)
}
