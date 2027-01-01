package orkesio

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Default SSE stream configuration values.
const (
	// DefaultSSEIdleTimeout is the default inactivity timeout for GET /events.
	// Orkesio emits a ": ping" comment every 30 seconds, so 90 seconds gives
	// three full ping intervals before declaring the connection stale.
	DefaultSSEIdleTimeout = 90 * time.Second
	// defaultSSEReconnectMin is the initial backoff delay before reconnecting.
	defaultSSEReconnectMin = 500 * time.Millisecond
	// defaultSSEReconnectMax is the maximum backoff delay between reconnects.
	defaultSSEReconnectMax = 10 * time.Second
	// defaultSSEHealthyDuration is the minimum connection uptime without events
	// before resetting the reconnect backoff counter.
	defaultSSEHealthyDuration = 5 * time.Second
	// defaultSSEDedupSize is the number of recent event IDs tracked for deduplication.
	defaultSSEDedupSize = 1024
	// defaultMaxSSEEventBytes caps the total buffered size of a single SSE event
	// across all data: lines (4 MiB).
	defaultMaxSSEEventBytes = 4 << 20
)

// Sentinel errors returned by [EventsService.Stream].
var (
	// ErrStreamClosed is yielded when the server closes the SSE stream and
	// [StreamOptions.Reconnect] is false.
	ErrStreamClosed = errors.New("orkesio: sse stream closed by server")
	// ErrStreamIdleTimeout is yielded when no bytes (not even ": ping") arrive
	// within [StreamOptions.IdleTimeout] and [StreamOptions.Reconnect] is false.
	ErrStreamIdleTimeout = errors.New("orkesio: sse stream idle timeout")
	// ErrUnexpectedContentType is yielded when GET /events returns a 2xx
	// response whose Content-Type is not text/event-stream.
	ErrUnexpectedContentType = errors.New("orkesio: unexpected sse content-type")
	// ErrInvalidEvent matches [*EventDecodeError] when a complete SSE event
	// contains invalid JSON.
	ErrInvalidEvent = errors.New("orkesio: invalid sse event payload")
	// ErrEventTooLarge is yielded when a single SSE event exceeds
	// [StreamOptions.MaxEventBytes].
	ErrEventTooLarge = errors.New("orkesio: sse event exceeds maximum size")
)

// EventDecodeError reports that a complete SSE event could not be decoded as
// JSON. Its Error string never includes raw payload content. Callers may
// continue ranging over [EventsService.Stream] after receiving this error.
type EventDecodeError struct {
	// EventID is the SSE id: header of the malformed event, if any.
	EventID string
	// Err is the underlying JSON decoding error.
	Err error
}

// Error implements the error interface without exposing raw event data.
func (e *EventDecodeError) Error() string {
	if e.EventID != "" {
		return fmt.Sprintf("orkesio: invalid sse event payload (id=%s)", sanitizeErrorText(e.EventID))
	}
	return ErrInvalidEvent.Error()
}

// Unwrap exposes the underlying decode error.
func (e *EventDecodeError) Unwrap() error {
	return e.Err
}

// Is allows matching [*EventDecodeError] with [ErrInvalidEvent].
func (e *EventDecodeError) Is(target error) bool {
	return target == ErrInvalidEvent
}

// EventsService provides real-time event streaming over Server-Sent Events
// (GET /events).
type EventsService struct {
	// client is the parent HTTP client.
	client *Client
}

// StreamOptions configures [EventsService.Stream].
type StreamOptions struct {
	// Events filters the stream to specific event types (comma-separated on the
	// wire). Empty subscribes to the default server event set.
	Events []EventType
	// Exclude suppresses matching event categories (for example, "sent_by_api",
	// "groups", "not_groups"). Avoid "out" unless you also want to suppress
	// message.status, message.failed, and group.receipts.
	Exclude []string
	// Reconnect enables automatic reconnection after transient disconnects or
	// idle timeouts. Because Orkesio does not replay missed events on reconnect,
	// the first event delivered after a reconnection has
	// [StreamEvent.Reconnected] set to true.
	Reconnect bool
	// IdleTimeout caps silence between received bytes (including ": ping"
	// comments). Zero defaults to [DefaultSSEIdleTimeout] (90s).
	IdleTimeout time.Duration
	// MinReconnectDelay overrides the initial reconnection backoff delay.
	MinReconnectDelay time.Duration
	// MaxReconnectDelay overrides the maximum reconnection backoff delay.
	MaxReconnectDelay time.Duration
	// MinHealthyDuration overrides how long a connection must stay open without
	// events before resetting the reconnect backoff counter.
	MinHealthyDuration time.Duration
	// DedupWindow overrides the number of recent event IDs kept for deduplication.
	// Zero uses the default window (1024).
	DedupWindow int
	// MaxEventBytes caps the total buffered byte size of a single SSE event
	// across all data: lines. Zero defaults to 4 MiB.
	MaxEventBytes int
}

// StreamEvent wraps an [Event] yielded by [EventsService.Stream] along with
// stream lifecycle metadata.
type StreamEvent struct {
	// Event is the decoded Orkesio event envelope.
	Event Event
	// Reconnected is true on the first event received after a stream
	// reconnection, warning the caller that events emitted while disconnected
	// were not replayed and should be reconciled with GET /messages.
	Reconnected bool
}

// Stream opens a Server-Sent Events connection to GET /events and yields each
// decoded [StreamEvent] through an [iter.Seq2] iterator.
//
// Authentication is always sent in HTTP headers ("token" and "inboxid"), never
// in the URL query string. Comment lines starting with ":" (such as
// ": connected" and ": ping") are ignored and renew the idle timeout. Repeated
// event IDs are deduplicated in an O(1) circular buffer.
//
// When ctx is canceled, Stream stops cleanly without yielding an error. When
// the server closes the connection and Reconnect is false, Stream yields
// [ErrStreamClosed]. Complete events with invalid JSON yield
// [*EventDecodeError] (matching [ErrInvalidEvent]) and reading continues as
// long as the caller keeps ranging. Partial events truncated before a blank
// line are discarded per the SSE specification.
func (s *EventsService) Stream(ctx context.Context, opts StreamOptions) iter.Seq2[StreamEvent, error] {
	return func(yield func(StreamEvent, error) bool) {
		if ctx == nil {
			yield(StreamEvent{}, errors.New("orkesio: context must not be nil"))
			return
		}

		q := url.Values{}
		if len(opts.Events) > 0 {
			parts := make([]string, 0, len(opts.Events))
			for _, ev := range opts.Events {
				if trimmed := strings.TrimSpace(string(ev)); trimmed != "" {
					parts = append(parts, trimmed)
				}
			}
			if len(parts) > 0 {
				q.Set("events", strings.Join(parts, ","))
			}
		}
		if len(opts.Exclude) > 0 {
			parts := make([]string, 0, len(opts.Exclude))
			for _, ex := range opts.Exclude {
				if trimmed := strings.TrimSpace(ex); trimmed != "" {
					parts = append(parts, trimmed)
				}
			}
			if len(parts) > 0 {
				q.Set("exclude", strings.Join(parts, ","))
			}
		}

		// "events" is a constant valid segment, so buildRequestURL cannot fail.
		reqURL, _ := buildRequestURL(s.client.baseURL, []string{"events"}, q)

		dedupSize := opts.DedupWindow
		if dedupSize <= 0 {
			dedupSize = defaultSSEDedupSize
		}
		dedup := newEventDedup(dedupSize)

		idleTimeout := opts.IdleTimeout
		if idleTimeout <= 0 {
			idleTimeout = DefaultSSEIdleTimeout
		}
		healthyDuration := opts.MinHealthyDuration
		if healthyDuration <= 0 {
			healthyDuration = defaultSSEHealthyDuration
		}
		maxEventBytes := opts.MaxEventBytes
		if maxEventBytes <= 0 {
			maxEventBytes = defaultMaxSSEEventBytes
		}

		policy := RetryPolicy{
			MaxAttempts: 1,
			MinDelay:    opts.MinReconnectDelay,
			MaxDelay:    opts.MaxReconnectDelay,
		}
		if policy.MinDelay <= 0 {
			policy.MinDelay = defaultSSEReconnectMin
		}
		if policy.MaxDelay <= 0 {
			policy.MaxDelay = defaultSSEReconnectMax
		}
		if policy.MaxDelay < policy.MinDelay {
			policy.MaxDelay = policy.MinDelay
		}

		connectedOnce := false
		pendingReconnectFlag := false
		attempt := 0
		var serverRetryDelay time.Duration

		for {
			if ctx.Err() != nil {
				return
			}

			reqCtx, reqCancel := context.WithCancel(ctx)
			req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL.String(), nil)
			if err != nil {
				reqCancel()
				yield(StreamEvent{}, fmt.Errorf("orkesio: build sse request: %w", err))
				return
			}
			for k, vals := range s.client.headers {
				for _, v := range vals {
					req.Header.Add(k, v)
				}
			}
			req.Header.Set("Accept", "text/event-stream")
			req.Header.Set("Cache-Control", "no-cache")
			req.Header.Set("User-Agent", s.client.userAgent)

			if authErr := s.client.applyAuth(authInbox, req); authErr != nil {
				reqCancel()
				yield(StreamEvent{}, &authError{err: authErr})
				return
			}

			// Enforce connect/header timeout using client timeout without capping
			// the lifetime of the open stream once headers arrive.
			var connectTimedOut atomic.Bool
			connectTimer := time.AfterFunc(s.client.timeout, func() {
				connectTimedOut.Store(true)
				reqCancel()
			})

			resp, err := s.client.httpClient.Do(req) //nolint:bodyclose // closed below
			connectTimer.Stop()
			if err != nil {
				reqCancel()
				if ctx.Err() != nil {
					return
				}
				if connectTimedOut.Load() {
					err = context.DeadlineExceeded
				}
				if !opts.Reconnect || !isRetryableError(ctx, err) {
					yield(StreamEvent{}, sanitizeURLError(err))
					return
				}
				attempt++
				if connectedOnce {
					pendingReconnectFlag = true
				}
				if waitRetry(ctx, sseReconnectWait(policy, serverRetryDelay, attempt)) != nil {
					return
				}
				continue
			}

			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				// Bound reading the error body with client timeout so a stalled
				// error response never hangs the stream.
				errTimer := time.AfterFunc(s.client.timeout, reqCancel)
				body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
				errTimer.Stop()
				reqCancel()
				_ = resp.Body.Close()
				reqID := extractRequestID(resp.Header)
				apiErr := parseAPIError(resp.StatusCode, resp.Header, body, reqID, s.client.now(), s.client.secretsForAuth(authInbox)...)
				if !opts.Reconnect || !isRetryableStatus(resp.StatusCode) {
					yield(StreamEvent{}, apiErr)
					return
				}
				// Respect server Retry-After: if it exceeds MaxDelay, return the
				// error instead of insisting sooner than the server requested.
				var wait time.Duration
				if apiErr.RetryAfter > 0 {
					if apiErr.RetryAfter > policy.MaxDelay {
						yield(StreamEvent{}, apiErr)
						return
					}
					wait = apiErr.RetryAfter
				} else {
					attempt++
					wait = sseReconnectWait(policy, serverRetryDelay, attempt)
				}
				if connectedOnce {
					pendingReconnectFlag = true
				}
				if waitRetry(ctx, wait) != nil {
					return
				}
				continue
			}

			if !isEventStreamContentType(resp.Header.Get("Content-Type")) {
				// Cancel immediately and close without draining a potentially
				// stalled HTML or non-SSE body.
				reqCancel()
				_ = resp.Body.Close()
				yield(StreamEvent{}, fmt.Errorf("%w: got %q", ErrUnexpectedContentType, sanitizeErrorText(resp.Header.Get("Content-Type"))))
				return
			}

			connectedOnce = true
			connectedAt := s.client.now()

			// Close response body immediately when ctx is canceled or idle expires,
			// leaving zero leaked goroutines.
			stopCancel := context.AfterFunc(ctx, func() {
				_ = resp.Body.Close()
			})
			ir := newIdleReader(resp.Body, idleTimeout)

			stopped, gotEvent, retryHint, readErr := readSSEStream(ir, dedup, maxEventBytes, &pendingReconnectFlag, yield)
			ir.stop()
			stopCancel()
			// Never drain a live SSE stream: cancel the request and close the
			// body immediately so breaking out of range returns without hanging.
			reqCancel()
			_ = resp.Body.Close()

			if retryHint > 0 {
				serverRetryDelay = clampDuration(retryHint, policy.MinDelay, policy.MaxDelay)
			}

			if stopped || ctx.Err() != nil {
				return
			}

			// Reset backoff only after a healthy connection (received at least one
			// event or stayed open long enough).
			if gotEvent || s.client.now().Sub(connectedAt) >= healthyDuration {
				attempt = 0
			}

			if !opts.Reconnect {
				if ir.timedOut.Load() {
					yield(StreamEvent{}, ErrStreamIdleTimeout)
					return
				}
				if readErr != nil && !errors.Is(readErr, io.EOF) {
					yield(StreamEvent{}, readErr)
					return
				}
				yield(StreamEvent{}, ErrStreamClosed)
				return
			}

			pendingReconnectFlag = true
			attempt++
			if waitRetry(ctx, sseReconnectWait(policy, serverRetryDelay, attempt)) != nil {
				return
			}
		}
	}
}

// isEventStreamContentType reports whether rawHeader has media type
// "text/event-stream" (allowing parameters such as charset=utf-8).
func isEventStreamContentType(rawHeader string) bool {
	mediaType, _, err := mime.ParseMediaType(rawHeader)
	return err == nil && strings.EqualFold(mediaType, "text/event-stream")
}

// sseReconnectWait returns the wait duration before reconnecting, honoring any
// clamped server retry: hint on the first retry after a healthy connection.
func sseReconnectWait(policy RetryPolicy, serverRetry time.Duration, attempt int) time.Duration {
	if attempt <= 1 && serverRetry > 0 {
		return serverRetry
	}
	return policy.backoffDelay(attempt)
}

// clampDuration clamps d into [minD, maxD].
func clampDuration(d, minD, maxD time.Duration) time.Duration {
	if d < minD {
		return minD
	}
	if d > maxD {
		return maxD
	}
	return d
}

// idleReader wraps an [io.ReadCloser] and closes it if no bytes are read
// within timeout. Every successful read (including SSE comments) resets the
// timer.
type idleReader struct {
	// rc is the underlying response body.
	rc io.ReadCloser
	// timeout is the maximum allowed silence between reads.
	timeout time.Duration
	// timedOut is set to true if the idle timer fires.
	timedOut atomic.Bool
	// mu guards timer and closed.
	mu sync.Mutex
	// timer closes rc when idle timeout elapses.
	timer *time.Timer
	// closed prevents resetting the timer after stop.
	closed bool
}

// newIdleReader constructs an [idleReader] armed with timeout.
func newIdleReader(rc io.ReadCloser, timeout time.Duration) *idleReader {
	ir := &idleReader{rc: rc, timeout: timeout}
	ir.timer = time.AfterFunc(timeout, func() {
		ir.timedOut.Store(true)
		_ = rc.Close()
	})
	return ir
}

// Read delegates to the underlying reader and resets the idle timer whenever
// bytes are received.
func (ir *idleReader) Read(p []byte) (int, error) {
	n, err := ir.rc.Read(p)
	if n > 0 {
		ir.mu.Lock()
		if !ir.closed {
			ir.timer.Reset(ir.timeout)
		}
		ir.mu.Unlock()
	}
	return n, err
}

// stop disarms the idle timer.
func (ir *idleReader) stop() {
	ir.mu.Lock()
	ir.closed = true
	ir.timer.Stop()
	ir.mu.Unlock()
}

// readSSEStream parses Server-Sent Events from r until EOF, read error, or
// yield returning false. Comment lines starting with ":" are ignored. Partial
// events not terminated by a blank line at EOF are discarded per the SSE
// specification. Complete events with invalid JSON or exceeding maxEventBytes
// yield an error and reading continues while yield returns true.
func readSSEStream(
	r io.Reader,
	dedup *eventDedup,
	maxEventBytes int,
	pendingReconnect *bool,
	yield func(StreamEvent, error) bool,
) (stopped bool, gotEvent bool, retryHint time.Duration, readErr error) {
	br := bufio.NewReaderSize(r, 64<<10)

	var eventID string
	var dataBuf bytes.Buffer
	var hasData bool
	var oversized bool

	resetEvent := func() {
		eventID = ""
		dataBuf.Reset()
		hasData = false
		oversized = false
	}

	dispatch := func() bool {
		if oversized {
			resetEvent()
			return !yield(StreamEvent{}, ErrEventTooLarge)
		}
		if !hasData {
			resetEvent()
			return false
		}
		payload := append([]byte(nil), dataBuf.Bytes()...)
		id := eventID
		resetEvent()

		var ev Event
		if err := decodeJSON(bytes.NewReader(payload), &ev); err != nil {
			return !yield(StreamEvent{}, &EventDecodeError{EventID: id, Err: err})
		}
		if ev.ID == "" {
			ev.ID = id
		}
		if ev.ID != "" && dedup.seen(ev.ID) {
			return false
		}

		reconnected := *pendingReconnect
		*pendingReconnect = false
		gotEvent = true
		if ev.ID != "" {
			dedup.add(ev.ID)
		}
		return !yield(StreamEvent{Event: ev, Reconnected: reconnected}, nil)
	}

	for {
		line, err := readSSELine(br, maxEventBytes)
		if errors.Is(err, ErrEventTooLarge) {
			oversized = true
			continue
		}
		if err != nil {
			// Discard any partial event buffered before EOF/error per SSE spec.
			resetEvent()
			if errors.Is(err, io.EOF) {
				return false, gotEvent, retryHint, io.EOF
			}
			return false, gotEvent, retryHint, fmt.Errorf("orkesio: read sse stream: %w", err)
		}

		if line == "" {
			if dispatch() {
				return true, gotEvent, retryHint, nil
			}
			continue
		}
		// Ignore SSE comments such as ": connected" and ": ping".
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, val, hasColon := strings.Cut(line, ":")
		if hasColon && strings.HasPrefix(val, " ") {
			val = val[1:]
		}
		switch field {
		case "id":
			eventID = val
		case "retry":
			if ms, parseErr := strconv.ParseInt(strings.TrimSpace(val), 10, 64); parseErr == nil && ms >= 0 {
				retryHint = time.Duration(ms) * time.Millisecond
			}
		case "data":
			if oversized {
				continue
			}
			extra := len(val)
			if hasData {
				extra++
			}
			if dataBuf.Len()+extra > maxEventBytes {
				oversized = true
				dataBuf.Reset()
				continue
			}
			if hasData {
				dataBuf.WriteByte('\n')
			}
			dataBuf.WriteString(val)
			hasData = true
		}
	}
}

// readSSELine reads a single '\n'-terminated line from br with a hard byte cap
// of maxBytes. A line ending at EOF without '\n' returns io.EOF so truncated
// trailing fragments are never dispatched as complete events.
func readSSELine(br *bufio.Reader, maxBytes int) (string, error) {
	var buf bytes.Buffer
	exceeded := false
	for {
		frag, err := br.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			if !exceeded {
				if buf.Len()+len(frag) > maxBytes {
					exceeded = true
					buf.Reset()
				} else {
					buf.Write(frag)
				}
			}
			continue
		}
		if err != nil {
			// Including io.EOF without '\n': discard partial line per SSE spec.
			return "", err
		}
		if exceeded || buf.Len()+len(frag) > maxBytes {
			return "", ErrEventTooLarge
		}
		buf.Write(frag)
		line := strings.TrimSuffix(buf.String(), "\n")
		return strings.TrimSuffix(line, "\r"), nil
	}
}

// eventDedup is a bounded O(1) circular ring buffer used to ignore repeated
// SSE event IDs without shifting slices.
type eventDedup struct {
	// ring stores retained IDs in circular order.
	ring []string
	// next is the write index in ring.
	next int
	// count is the number of active IDs in ring.
	count int
	// set provides O(1) membership lookup.
	set map[string]struct{}
}

// newEventDedup constructs an [eventDedup] retaining up to limit IDs.
func newEventDedup(limit int) *eventDedup {
	return &eventDedup{
		ring: make([]string, limit),
		set:  make(map[string]struct{}, limit),
	}
}

// seen reports whether id is currently in the deduplication window.
func (d *eventDedup) seen(id string) bool {
	_, ok := d.set[id]
	return ok
}

// add records id in the circular buffer, evicting the oldest entry in O(1)
// when full.
func (d *eventDedup) add(id string) {
	if _, ok := d.set[id]; ok {
		return
	}
	if d.count == len(d.ring) {
		delete(d.set, d.ring[d.next])
	} else {
		d.count++
	}
	d.ring[d.next] = id
	d.next = (d.next + 1) % len(d.ring)
	d.set[id] = struct{}{}
}
