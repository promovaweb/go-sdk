package orkesio

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// TestEventsStreamCommentsDedupAndReconnect verifies SSE comments, deduplication, and reconnection.
func TestEventsStreamCommentsDedupAndReconnect(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/events" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		// Must send token and inboxid in headers, never in query string.
		if r.Header.Get("token") != "tok-sse" || r.Header.Get("inboxid") != "inb-sse" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Query().Has("token") {
			t.Errorf("token leaked into query string: %s", r.URL.RawQuery)
		}
		n := calls.Add(1)
		switch n {
		case 1:
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, ": connected\n\n")
			_, _ = io.WriteString(w, ": ping\n\n")
			_, _ = io.WriteString(w, "id: evt_1\ndata: {\"id\":\"evt_1\",\"type\":\"message.received\",\"created_at\":\"2027-01-01T00:00:00Z\",\"inbox\":{\"id\":\"inb-sse\"},\"data\":{}}\n\n")
			// Duplicate event ID must be deduplicated.
			_, _ = io.WriteString(w, "id: evt_1\ndata: {\"id\":\"evt_1\",\"type\":\"message.received\",\"created_at\":\"2027-01-01T00:00:00Z\",\"inbox\":{\"id\":\"inb-sse\"},\"data\":{}}\n\n")
		case 2:
			// Transient 503 with Retry-After triggers reconnect.
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"error":"disconnected","message":"reconnecting"}`)
		default:
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "id: evt_2\ndata: {\"type\":\"message.status\",\"created_at\":\"2027-01-01T00:01:00Z\",\"inbox\":{\"id\":\"inb-sse\"},\"data\":{}}\n\n")
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithToken(NewSecret("tok-sse")),
		WithInboxID("inb-sse"),
		WithHeader("X-Stream", "1"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var got []StreamEvent
	for ev, err := range c.Events.Stream(ctx, StreamOptions{
		Events:            []EventType{EventMessageReceived, EventMessageStatus},
		Exclude:           []string{"sent_by_api"},
		Reconnect:         true,
		MinReconnectDelay: time.Millisecond,
		MaxReconnectDelay: 5 * time.Millisecond,
		DedupWindow:       2,
	}) {
		if err != nil {
			t.Fatalf("Stream error: %v", err)
		}
		got = append(got, ev)
		if len(got) == 2 {
			break
		}
	}

	if len(got) != 2 {
		t.Fatalf("got %d events, want 2", len(got))
	}
	if got[0].Event.ID != "evt_1" || got[0].Reconnected {
		t.Fatalf("first event = %+v, want evt_1 Reconnected=false", got[0])
	}
	if got[1].Event.ID != "evt_2" || !got[1].Reconnected {
		t.Fatalf("second event = %+v, want evt_2 Reconnected=true", got[1])
	}
}

// TestEventsStreamErrorsAndEviction verifies SSE error paths and dedup window eviction.
func TestEventsStreamErrorsAndEviction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("events") {
		case "bad.json":
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "data: {bad json\n\n")
		case "trailing":
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "data: {\"id\":\"evt_trail\",\"type\":\"inbox.status\",\"created_at\":\"2027-01-01T00:00:00Z\",\"inbox\":{\"id\":\"inb\"},\"data\":{}}")
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":"unauthorized","message":"bad token"}`)
		}
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithToken(NewSecret("tok")), WithInboxID("inb"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Nil context error.
	for _, err := range c.Events.Stream(nil, StreamOptions{}) { //nolint:staticcheck // testing nil context guard
		if err == nil {
			t.Fatal("nil ctx yielded nil error")
		}
	}

	// Missing inboxid fails locally before HTTP.
	cNoInbox, _ := NewClient(WithBaseURL(srv.URL), WithToken(NewSecret("tok")))
	for _, err := range cNoInbox.Events.Stream(context.Background(), StreamOptions{}) {
		if !errors.Is(err, ErrMissingInboxID) {
			t.Fatalf("missing inboxid = %v, want ErrMissingInboxID", err)
		}
	}

	// Non-retryable 401 stops immediately.
	for _, err := range c.Events.Stream(context.Background(), StreamOptions{Reconnect: true}) {
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("401 = %v, want ErrUnauthorized", err)
		}
	}

	// Bad JSON in SSE data returns *EventDecodeError matching ErrInvalidEvent.
	for _, err := range c.Events.Stream(context.Background(), StreamOptions{Events: []EventType{"bad.json"}}) {
		if errors.Is(err, ErrInvalidEvent) {
			break
		}
		t.Fatalf("bad json err = %v, want ErrInvalidEvent", err)
	}

	// Trailing partial event without final blank line is discarded per SSE spec,
	// yielding ErrStreamClosed on clean EOF when Reconnect is false.
	count := 0
	var closedErr error
	for _, err := range c.Events.Stream(context.Background(), StreamOptions{Events: []EventType{"trailing"}}) {
		if err != nil {
			closedErr = err
			break
		}
		count++
	}
	if count != 0 || !errors.Is(closedErr, ErrStreamClosed) {
		t.Fatalf("trailing count=%d err=%v, want 0 and ErrStreamClosed", count, closedErr)
	}

	// Verify eventDedup O(1) circular buffer eviction.
	d := newEventDedup(2)
	d.add("a")
	d.add("b")
	if !d.seen("a") || !d.seen("b") {
		t.Fatal("expected a and b in dedup")
	}
	d.add("a") // duplicate add is a no-op
	d.add("c") // evicts "a"
	if d.seen("a") || !d.seen("b") || !d.seen("c") {
		t.Fatal("unexpected circular eviction state")
	}
}
