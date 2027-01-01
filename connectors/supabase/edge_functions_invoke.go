package supabase

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// InvokeOptions configures a single Edge Function invocation via
// [FunctionsClient].
type InvokeOptions struct {
	// Method is the HTTP method used to invoke the function. Defaults to POST.
	Method string
	// Path is an optional sub-path appended after /functions/v1/{slug} (for
	// example, "v2/orders/42"). Each segment is validated and URL-escaped
	// individually; empty middle segments ("//"), ".", and ".." are rejected.
	Path string
	// Query holds optional query string parameters appended to the function URL.
	Query url.Values
	// Headers holds optional per-invocation HTTP headers. Authorization and apikey
	// cannot be overridden here; configure them on [NewFunctionsClient].
	Headers http.Header
	// Body is an optional Go value marshaled as JSON when RawBody and StreamBody
	// are not set.
	Body any
	// RawBody is an optional pre-encoded request payload (text or binary).
	RawBody []byte
	// StreamBody is an optional streaming request body used by
	// [FunctionsClient.InvokeStream].
	StreamBody io.Reader
	// ContentType sets the Content-Type header when RawBody or StreamBody is set.
	ContentType string
	// Download configures per-call streaming limits for [FunctionsClient.InvokeStream].
	Download *DownloadOptions
}

// parseInvokePath validates and splits an optional Edge Function sub-path into
// individual segments. A single leading slash is accepted and stripped; empty
// middle/trailing segments, ".", and ".." are rejected before any request is sent.
func parseInvokePath(raw string) ([]string, error) {
	trimmed := strings.TrimPrefix(raw, "/")
	if trimmed == "" {
		return nil, nil
	}
	parts := strings.Split(trimmed, "/")
	for _, seg := range parts {
		if err := validatePathSegment(seg); err != nil {
			return nil, errors.New("supabase: invoke path contains invalid segment")
		}
	}
	return parts, nil
}

// buildInvokeRequest validates slug and opts and produces a [requestOptions]
// for an Edge Function call. All Edge Function invocations are marked
// side-effecting so they are never retried automatically and never follow
// redirects.
func buildInvokeRequest(slug string, opts *InvokeOptions, accept string) (requestOptions, error) {
	if err := validatePathSegment(slug); err != nil || strings.ContainsAny(slug, "/\\") {
		return requestOptions{}, errors.New("supabase: function slug must not be empty or contain slashes or path traversal")
	}
	method := http.MethodPost
	var ro requestOptions
	segments := []string{"functions", "v1", slug}
	if opts != nil {
		if strings.TrimSpace(opts.Method) != "" {
			if !isValidHeaderName(opts.Method) {
				return requestOptions{}, errors.New("supabase: invalid invoke HTTP method")
			}
			method = strings.ToUpper(strings.TrimSpace(opts.Method))
		}
		if opts.Path != "" {
			extraSegs, err := parseInvokePath(opts.Path)
			if err != nil {
				return requestOptions{}, err
			}
			segments = append(segments, extraSegs...)
		}
		if len(opts.Headers) > 0 {
			h := make(http.Header, len(opts.Headers))
			for k, vals := range opts.Headers {
				if !isValidHeaderName(k) {
					return requestOptions{}, errors.New("supabase: invalid invoke header name")
				}
				switch strings.ToLower(k) {
				case "authorization", "apikey", "host", "content-length":
					return requestOptions{}, errors.New("supabase: restricted invoke header cannot be set")
				}
				for _, v := range vals {
					if !isValidHeaderValue(v) {
						return requestOptions{}, errors.New("supabase: invalid invoke header value")
					}
					h.Add(k, v)
				}
			}
			ro.headers = h
		}
		ro.query = opts.Query
		ro.body = opts.Body
		ro.rawBody = opts.RawBody
		ro.streamBody = opts.StreamBody
		ro.contentType = opts.ContentType
	}
	ro.method = method
	ro.pathSegments = segments
	ro.accept = accept
	ro.sideEffecting = true
	return ro, nil
}

// InvokeJSON invokes the Edge Function at /functions/v1/{slug} and decodes the
// JSON response into out (if out is non-nil).
//
// Invocations are never retried automatically because Edge Functions execute
// arbitrary server-side logic.
func (f *FunctionsClient) InvokeJSON(ctx context.Context, slug string, opts *InvokeOptions, out any) (*Response, error) {
	ro, err := buildInvokeRequest(slug, opts, "application/json")
	if err != nil {
		return nil, err
	}
	return f.tr.do(ctx, ro, out)
}

// InvokeText invokes the Edge Function at /functions/v1/{slug} and returns the
// response body as text.
//
// Invocations are never retried automatically.
func (f *FunctionsClient) InvokeText(ctx context.Context, slug string, opts *InvokeOptions) (string, *Response, error) {
	ro, err := buildInvokeRequest(slug, opts, "text/plain")
	if err != nil {
		return "", nil, err
	}
	return f.tr.doText(ctx, ro)
}

// InvokeBytes invokes the Edge Function at /functions/v1/{slug} and returns
// the raw response body bytes.
//
// Invocations are never retried automatically.
func (f *FunctionsClient) InvokeBytes(ctx context.Context, slug string, opts *InvokeOptions) ([]byte, *Response, error) {
	ro, err := buildInvokeRequest(slug, opts, "*/*")
	if err != nil {
		return nil, nil, err
	}
	return f.tr.doBytes(ctx, ro)
}

// InvokeStream invokes the Edge Function at /functions/v1/{slug} and returns
// the response body as an [io.ReadCloser] protected by an inactivity timeout
// and optional per-call [DownloadOptions.MaxBytes] limit. Callers must close
// the returned stream.
//
// Invocations are never retried automatically.
func (f *FunctionsClient) InvokeStream(ctx context.Context, slug string, opts *InvokeOptions) (io.ReadCloser, *Response, error) {
	ro, err := buildInvokeRequest(slug, opts, "*/*")
	if err != nil {
		return nil, nil, err
	}
	var dl *DownloadOptions
	if opts != nil {
		dl = opts.Download
	}
	return f.tr.doStream(ctx, ro, dl)
}
