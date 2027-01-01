package asaas

import (
	"errors"
	"io"
	"net/http"
	"sync"
)

// concurrencyTransport wraps an [http.RoundTripper] and limits how many HTTP
// GET requests may be in flight at the same time. Non-GET requests pass
// through immediately without consuming a GET concurrency slot. A slot is
// acquired before sending (respecting [http.Request.Context]) and released
// when the underlying call fails, panics, or when the response body is closed.
// Because retry sleeps happen after the previous response body is closed,
// waiting between retry attempts never holds a concurrency slot.
type concurrencyTransport struct {
	// base is the underlying transport that performs actual HTTP round trips.
	base http.RoundTripper
	// sem is a buffered channel whose capacity equals the GET concurrency limit.
	sem chan struct{}
}

// newConcurrencyTransport constructs a [concurrencyTransport] with the given
// maximum number of simultaneous GET requests. If base is nil, a clone of
// [http.DefaultTransport] is used.
func newConcurrencyTransport(base http.RoundTripper, limit int) (*concurrencyTransport, error) {
	if limit <= 0 {
		return nil, errors.New("asaas: max concurrent GETs must be positive")
	}
	if base == nil {
		base = defaultTransport()
	}
	return &concurrencyTransport{
		base: base,
		sem:  make(chan struct{}, limit),
	}, nil
}

// CloseIdleConnections forwards idle connection cleanup to the wrapped
// transport when it implements that method.
func (t *concurrencyTransport) CloseIdleConnections() {
	type idleCloser interface {
		// CloseIdleConnections closes any idle keep-alive connections.
		CloseIdleConnections()
	}
	if c, ok := t.base.(idleCloser); ok {
		c.CloseIdleConnections()
	}
}

// RoundTrip acquires a concurrency slot for GET requests respecting
// req.Context(), delegates to the wrapped transport, and keeps the slot held
// until the response body is closed. Non-GET requests bypass the semaphore.
func (t *concurrencyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil {
		return nil, errors.New("asaas: request must not be nil")
	}
	if req.Method != http.MethodGet {
		return t.base.RoundTrip(req)
	}

	ctx := req.Context()
	// Check cancellation before select so an already-canceled context never
	// acquires a slot even when capacity is available.
	if err := ctx.Err(); err != nil {
		closeRequestBody(req)
		return nil, err
	}
	select {
	case <-ctx.Done():
		closeRequestBody(req)
		return nil, ctx.Err()
	case t.sem <- struct{}{}:
	}

	handoff := false
	defer func() {
		if !handoff {
			<-t.sem
		}
	}()

	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Body == nil {
		return resp, nil
	}

	resp.Body = &releaseReadCloser{
		ReadCloser: resp.Body,
		release:    t.release,
	}
	handoff = true
	return resp, nil
}

// closeRequestBody closes req.Body when non-nil so callers can rely on the
// [http.RoundTripper] contract even when the underlying transport is skipped.
func closeRequestBody(req *http.Request) {
	if req != nil && req.Body != nil {
		_ = req.Body.Close()
	}
}

// release frees a single concurrency slot.
func (t *concurrencyTransport) release() {
	<-t.sem
}

// releaseReadCloser wraps a response body and releases its concurrency slot
// once when closed.
type releaseReadCloser struct {
	// ReadCloser is the underlying HTTP response body.
	io.ReadCloser
	// once ensures release runs at most once even if Close is called repeatedly.
	once sync.Once
	// release frees the concurrency slot owned by this response.
	release func()
}

// Close closes the underlying body and releases the concurrency slot exactly
// once, even if Close returns an error or panics.
func (r *releaseReadCloser) Close() error {
	defer r.once.Do(r.release)
	return r.ReadCloser.Close()
}
