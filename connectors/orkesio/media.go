package orkesio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// DownloadMediaURL fetches the binary content of a temporary media URL returned
// by [MessagesService.DownloadMedia] (POST /messages/media) into memory. For
// large files (Orkesio supports media up to 500 MB), prefer [Client.DownloadMediaTo].
//
// Temporary media URLs open without authentication; this method never sends
// token, inboxid, admintoken, or Authorization headers (including across
// redirects), allows cross-origin HTTPS redirects (or loopback HTTP in tests),
// and caps the download size at maxBytes (defaulting to the client's
// maxResponseBytes when maxBytes <= 0).
func (c *Client) DownloadMediaURL(ctx context.Context, rawURL string, maxBytes int64) ([]byte, string, error) {
	var buf bytes.Buffer
	_, ct, err := c.DownloadMediaTo(ctx, rawURL, &buf, maxBytes)
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), ct, nil
}

// DownloadMediaTo streams the binary content of a temporary media URL returned
// by [MessagesService.DownloadMedia] directly into dst without buffering the
// entire file in memory.
//
// The client's [WithTimeout] bounds receiving the HTTP response headers and
// serves as an inactivity timeout renewed on every received byte during the
// transfer, allowing large files (up to 500 MB) to complete as long as data
// keeps flowing and ctx remains active. It enforces HTTPS (except loopback in
// tests) across redirects, never sends any authentication headers, and stops
// with [ErrResponseTooLarge] if the body exceeds maxBytes (defaulting to the
// client's maxResponseBytes when maxBytes <= 0).
func (c *Client) DownloadMediaTo(ctx context.Context, rawURL string, dst io.Writer, maxBytes int64) (int64, string, error) {
	if ctx == nil {
		return 0, "", errors.New("orkesio: context must not be nil")
	}
	if dst == nil {
		return 0, "", errors.New("orkesio: destination writer must not be nil")
	}
	u, err := parseMediaDownloadURL(rawURL)
	if err != nil {
		return 0, "", err
	}
	limit := maxBytes
	if limit <= 0 {
		limit = c.maxResponseBytes
	}

	reqCtx, reqCancel := context.WithCancel(ctx)
	defer reqCancel()

	// u was already validated by parseMediaDownloadURL, method is GET, and reqCtx
	// is non-nil, so constructing the request directly avoids an unreachable error.
	req := (&http.Request{
		Method:     http.MethodGet,
		URL:        u,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     http.Header{"User-Agent": {c.userAgent}},
		Host:       u.Host,
	}).WithContext(reqCtx)

	// Media URLs may redirect to an object storage CDN on another host.
	// Allow HTTPS redirects (or loopback HTTP in tests) while stripping all
	// authentication headers on every hop.
	mediaClient := *c.httpClient
	mediaClient.CheckRedirect = checkMediaRedirect

	// Bound receiving headers with c.timeout, without capping total transfer
	// time of large active downloads.
	var connectTimedOut atomic.Bool
	connectTimer := time.AfterFunc(c.timeout, func() {
		connectTimedOut.Store(true)
		reqCancel()
	})

	resp, err := mediaClient.Do(req) //nolint:bodyclose // closed explicitly below
	connectTimer.Stop()
	if err != nil {
		if connectTimedOut.Load() && ctx.Err() == nil {
			return 0, "", fmt.Errorf("orkesio: media download header timeout: %w", context.DeadlineExceeded)
		}
		return 0, "", sanitizeURLError(err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		reqCancel()
		_ = resp.Body.Close()
		return 0, "", fmt.Errorf("orkesio: media download failed with http %d", resp.StatusCode)
	}

	// Renew idle timeout on every received byte and abort promptly if ctx is canceled.
	stopCancel := context.AfterFunc(ctx, func() {
		_ = resp.Body.Close()
	})
	ir := newIdleReader(resp.Body, c.timeout)

	written, copyErr := io.Copy(dst, io.LimitReader(ir, limit+1))
	ir.stop()
	stopCancel()
	reqCancel()
	_ = resp.Body.Close()

	if copyErr != nil {
		if ir.timedOut.Load() && ctx.Err() == nil {
			return written, "", fmt.Errorf("orkesio: media download idle timeout: %w", context.DeadlineExceeded)
		}
		return written, "", fmt.Errorf("orkesio: read media body: %w", copyErr)
	}
	if written > limit {
		return limit, "", ErrResponseTooLarge
	}
	return written, resp.Header.Get("Content-Type"), nil
}

// checkMediaRedirect allows up to maxRedirects redirects to HTTPS destinations
// (or loopback HTTP in tests) and strips any authentication headers on each hop.
func checkMediaRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > maxRedirects {
		return fmt.Errorf("%w: stopped after %d redirects", errRedirectBlocked, maxRedirects)
	}
	scheme := strings.ToLower(req.URL.Scheme)
	if scheme != "https" && (scheme != "http" || !isLoopbackHost(req.URL.Hostname())) {
		return fmt.Errorf("%w: media redirect must use https", errRedirectBlocked)
	}
	if req.URL.User != nil {
		return fmt.Errorf("%w: media redirect must not contain userinfo", errRedirectBlocked)
	}
	req.Header.Del("token")
	req.Header.Del("inboxid")
	req.Header.Del("admintoken")
	req.Header.Del("Authorization")
	return nil
}

// parseMediaDownloadURL validates that rawURL is an HTTPS URL (or HTTP on
// loopback for local tests) without embedded userinfo or fragment.
func parseMediaDownloadURL(rawURL string) (*url.URL, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("orkesio: media URL must not be empty")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, errors.New("orkesio: media URL is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("orkesio: unsupported media URL scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("orkesio: media URL must include a host")
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return nil, errors.New("orkesio: insecure http media URL is only allowed for loopback hosts")
	}
	if u.User != nil {
		return nil, errors.New("orkesio: media URL must not contain userinfo")
	}
	if u.Fragment != "" {
		return nil, errors.New("orkesio: media URL must not contain a fragment")
	}
	return u, nil
}
