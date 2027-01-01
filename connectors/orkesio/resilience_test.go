package orkesio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// newProofClient starts a test HTTP server and returns a Client configured
// against it with controlled short timeout.
func newProofClient(t *testing.T, timeout time.Duration, h http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(func() {
		s.CloseClientConnections()
		s.Close()
	})
	c, err := NewClient(
		WithBaseURL(s.URL),
		WithToken(NewSecret("tok")),
		WithInboxID("inb"),
		WithTimeout(timeout),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatal(err)
	}
	return c, s
}

// TestS2ProofO1MidEventDropDiscardsAndReconnects verifies O1: a stream drop
// mid-event without a trailing blank line discards the partial event and
// reconnects cleanly when Reconnect is true.
func TestS2ProofO1MidEventDropDiscardsAndReconnects(t *testing.T) {
	t.Parallel()
	var n atomic.Int32
	c, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		if n.Add(1) == 1 {
			_, _ = fmt.Fprint(w, "id: evt_1\ndata: {\"id\":\"evt_1\",\"type\":\"message.rece")
			return
		}
		_, _ = fmt.Fprint(w, "id: evt_2\ndata: {\"id\":\"evt_2\",\"type\":\"message.received\"}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	for ev, err := range c.Events.Stream(ctx, StreamOptions{
		Reconnect:         true,
		MinReconnectDelay: time.Millisecond,
		MaxReconnectDelay: 5 * time.Millisecond,
	}) {
		if err != nil {
			t.Fatalf("mid-event drop killed stream: %v", err)
		}
		if ev.Event.ID == "evt_2" {
			if !ev.Reconnected {
				t.Fatal("expected Reconnected=true after mid-event drop")
			}
			cancel()
			return
		}
	}
	t.Fatal("did not receive evt_2 after reconnect")
}

// TestS2ProofO2InvalidEventContinuesStream verifies O2: a complete event with
// invalid JSON yields *EventDecodeError (without raw payload) and continues
// delivering subsequent valid events while caller keeps ranging.
func TestS2ProofO2InvalidEventContinuesStream(t *testing.T) {
	t.Parallel()
	c, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "id: bad_1\ndata: {\"secret_payload\": broken\n\n")
		_, _ = fmt.Fprint(w, "id: good_2\ndata: {\"id\":\"good_2\",\"type\":\"message.received\"}\n\n")
	})

	var sawDecodeErr bool
	var sawGood bool
	for ev, err := range c.Events.Stream(context.Background(), StreamOptions{}) {
		if err != nil {
			if errors.Is(err, ErrInvalidEvent) {
				if strings.Contains(err.Error(), "secret_payload") {
					t.Fatalf("EventDecodeError leaked raw payload: %v", err)
				}
				sawDecodeErr = true
				continue
			}
			if errors.Is(err, ErrStreamClosed) {
				break
			}
			t.Fatalf("unexpected error: %v", err)
		}
		if ev.Event.ID == "good_2" {
			sawGood = true
		}
	}
	if !sawDecodeErr || !sawGood {
		t.Fatalf("sawDecodeErr=%v sawGood=%v, want both true", sawDecodeErr, sawGood)
	}
}

// TestS2ProofO3SilentConnectionTimesOut verifies O3: both a server that hangs
// before sending headers and a server that sends headers then goes silent
// terminate promptly via connect timeout and IdleTimeout without hanging.
func TestS2ProofO3SilentConnectionTimesOut(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"no_headers", "no_ping"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			c, _ := newProofClient(t, 40*time.Millisecond, func(w http.ResponseWriter, r *http.Request) {
				if mode == "no_ping" {
					w.Header().Set("Content-Type", "text/event-stream")
					w.WriteHeader(http.StatusOK)
					w.(http.Flusher).Flush()
				}
				<-r.Context().Done()
			})

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			var lastErr error
			for _, err := range c.Events.Stream(ctx, StreamOptions{IdleTimeout: 40 * time.Millisecond}) {
				lastErr = err
			}
			if ctx.Err() != nil {
				t.Fatalf("stream hung until caller context expired: %v", ctx.Err())
			}
			if mode == "no_headers" && !errors.Is(lastErr, context.DeadlineExceeded) {
				t.Fatalf("no_headers err = %v, want DeadlineExceeded", lastErr)
			}
			if mode == "no_ping" && !errors.Is(lastErr, ErrStreamIdleTimeout) {
				t.Fatalf("no_ping err = %v, want ErrStreamIdleTimeout", lastErr)
			}
		})
	}
}

// TestS2ProofO4CleanCloseReturnsErrStreamClosed verifies O4: when Reconnect is
// false and the server closes the stream, ErrStreamClosed is yielded.
func TestS2ProofO4CleanCloseReturnsErrStreamClosed(t *testing.T) {
	t.Parallel()
	c, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
	})

	var lastErr error
	for _, err := range c.Events.Stream(context.Background(), StreamOptions{}) {
		lastErr = err
	}
	if !errors.Is(lastErr, ErrStreamClosed) {
		t.Fatalf("closed stream err = %v, want ErrStreamClosed", lastErr)
	}
}

// TestS2ProofO5RejectsHTMLContentType verifies O5: a 200 text/html response on
// GET /events is rejected definitively with ErrUnexpectedContentType.
func TestS2ProofO5RejectsHTMLContentType(t *testing.T) {
	t.Parallel()
	c, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, "<html>login</html>")
	})

	var lastErr error
	for _, err := range c.Events.Stream(context.Background(), StreamOptions{Reconnect: true}) {
		lastErr = err
	}
	if !errors.Is(lastErr, ErrUnexpectedContentType) {
		t.Fatalf("HTML response err = %v, want ErrUnexpectedContentType", lastErr)
	}
}

// TestS2ProofO6RetryAfterExceedsMaxDelayAndEventSizeLimit verifies O6:
// Retry-After > MaxDelay stops with *APIError, SSE retry: hints are respected,
// and oversized multi-line data events yield ErrEventTooLarge without stopping.
func TestS2ProofO6RetryAfterExceedsMaxDelayAndEventSizeLimit(t *testing.T) {
	t.Parallel()

	// 1. Retry-After > MaxDelay returns APIError immediately instead of retrying early.
	c1, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = fmt.Fprint(w, `{"error":"rate_limited","message":"wait 60s"}`)
	})
	var gotErr error
	for _, err := range c1.Events.Stream(context.Background(), StreamOptions{
		Reconnect:         true,
		MinReconnectDelay: time.Millisecond,
		MaxReconnectDelay: 5 * time.Millisecond,
	}) {
		gotErr = err
	}
	if !errors.Is(gotErr, ErrRateLimited) {
		t.Fatalf("Retry-After > MaxDelay err = %v, want ErrRateLimited", gotErr)
	}

	// 2. Oversized multi-line event yields ErrEventTooLarge and continues.
	c2, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "retry: 5\n")
		_, _ = fmt.Fprint(w, "data: "+strings.Repeat("a", 80)+"\ndata: "+strings.Repeat("b", 80)+"\n\n")
		_, _ = fmt.Fprint(w, "id: ok_1\ndata: {\"id\":\"ok_1\",\"type\":\"inbox.status\"}\n\n")
	})
	var sawTooLarge, sawOK bool
	for ev, err := range c2.Events.Stream(context.Background(), StreamOptions{MaxEventBytes: 100}) {
		if errors.Is(err, ErrEventTooLarge) {
			sawTooLarge = true
			continue
		}
		if errors.Is(err, ErrStreamClosed) {
			break
		}
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ev.Event.ID == "ok_1" {
			sawOK = true
		}
	}
	if !sawTooLarge || !sawOK {
		t.Fatalf("sawTooLarge=%v sawOK=%v, want both true", sawTooLarge, sawOK)
	}
}

// TestS2ProofC2AcceptedWriteUnreadableResponse verifies C2: a 2xx POST/PUT/PATCH
// with truncated JSON, empty body, or oversized body returns
// *WriteResponseError matching ErrWriteResponseUnreadable alongside *Response.
func TestS2ProofC2AcceptedWriteUnreadableResponse(t *testing.T) {
	t.Parallel()
	c, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "req_write_1")
		switch r.URL.Path {
		case "/messages":
			_, _ = fmt.Fprint(w, `{"id":`)
		case "/inbox":
			w.WriteHeader(http.StatusOK)
		case "/webhooks":
			_, _ = fmt.Fprint(w, strings.Repeat("x", 2048))
		}
	})
	c.maxResponseBytes = 512

	// Truncated JSON on POST /messages.
	_, resp, err := c.Messages.Send(context.Background(), SendMessageParams{To: "5511999990001", Type: "text", Text: "x"})
	if !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("truncated POST err = %v, want ErrWriteResponseUnreadable", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK || resp.RequestID != "req_write_1" {
		t.Fatalf("expected Response metadata with error, got %+v", resp)
	}
	var wre *WriteResponseError
	if !errors.As(err, &wre) || wre.Unwrap() == nil || !strings.Contains(wre.Error(), "req_write_1") {
		t.Fatalf("unexpected WriteResponseError: %v", err)
	}

	// Empty 200 body on PATCH /inbox.
	_, _, err = c.Inbox.Update(context.Background(), InboxUpdateParams{Name: new("x")})
	if !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("empty PATCH err = %v, want ErrWriteResponseUnreadable", err)
	}

	// Oversized 200 body on POST /webhooks wraps both ErrWriteResponseUnreadable and ErrResponseTooLarge.
	_, _, err = c.Webhooks.Create(context.Background(), WebhookCreateParams{URL: "https://example.com/h"})
	if !errors.Is(err, ErrWriteResponseUnreadable) || !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("oversized POST err = %v, want WriteResponseUnreadable + ErrResponseTooLarge", err)
	}
}

// TestS2ProofO8MediaStreamingAndRedirects verifies O8: DownloadMediaTo streams
// to an io.Writer, follows HTTPS/loopback redirects without leaking auth
// headers, and rejects insecure non-loopback HTTP redirects.
func TestS2ProofO8MediaStreamingAndRedirects(t *testing.T) {
	t.Parallel()
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("token") != "" || r.Header.Get("inboxid") != "" || r.Header.Get("admintoken") != "" {
			t.Errorf("credentials leaked to media CDN: %v", r.Header)
		}
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = fmt.Fprint(w, "streamed-video-payload")
	}))
	defer cdn.Close()

	c, orig := newProofClient(t, time.Second, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/media-redir" {
			http.Redirect(w, r, cdn.URL+"/file.mp4", http.StatusFound)
			return
		}
		http.Redirect(w, r, "http://insecure.example.com/file.mp4", http.StatusFound)
	})

	var dst bytes.Buffer
	n, ct, err := c.DownloadMediaTo(context.Background(), orig.URL+"/media-redir", &dst, 1024)
	if err != nil {
		t.Fatalf("DownloadMediaTo redirect: %v", err)
	}
	if n != int64(len("streamed-video-payload")) || ct != "video/mp4" || dst.String() != "streamed-video-payload" {
		t.Fatalf("got n=%d ct=%q body=%q", n, ct, dst.String())
	}

	if _, _, err := c.DownloadMediaTo(context.Background(), orig.URL+"/bad-redir", &dst, 1024); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("insecure redirect = %v, want errRedirectBlocked", err)
	}
	if _, _, err := c.DownloadMediaTo(context.Background(), orig.URL+"/media-redir", nil, 1024); err == nil {
		t.Fatal("nil writer succeeded, want error")
	}
}

// TestS2ProofO9ValuesAndPaymentValidation verifies O9: leading zeros in
// DecimalAmount are rejected, null leaves existing Millies and DecimalAmount
// values untouched, and SendPayment rules are enforced locally.
func TestS2ProofO9ValuesAndPaymentValidation(t *testing.T) {
	t.Parallel()

	// Leading zeros rejected per RFC 8259 JSON number grammar.
	for _, bad := range []string{"007.5", "00", "01", "00.5"} {
		if _, err := ParseDecimalAmount(bad); err == nil {
			t.Fatalf("ParseDecimalAmount(%q) succeeded, want error", bad)
		}
	}
	if _, err := ParseDecimalAmount("0.5"); err != nil {
		t.Fatalf("ParseDecimalAmount(0.5): %v", err)
	}

	// null preserves existing value per encoding/json convention.
	m := Millies(5)
	if err := json.Unmarshal([]byte("null"), &m); err != nil || m != 5 {
		t.Fatalf("null into Millies(5) = (%d, %v), want (5, nil)", m, err)
	}
	d := DecimalAmount("12.34")
	if err := json.Unmarshal([]byte("null"), &d); err != nil || d != "12.34" {
		t.Fatalf("null into DecimalAmount(12.34) = (%q, %v), want (12.34, nil)", d, err)
	}

	// SendPayment validation rules.
	zeroAmt, _ := ParseDecimalAmount("0")
	if err := (&SendPayment{Amount: &zeroAmt, PixKey: "k"}).validate(); err == nil {
		t.Fatal("zero payment amount succeeded, want error")
	}
	if err := (&SendPayment{PixKey: "k", Title: "forbidden without amount"}).validate(); err == nil {
		t.Fatal("copy-key-only pix with title succeeded, want error")
	}
	if err := (&SendPayment{}).validate(); err == nil {
		t.Fatal("empty SendPayment succeeded, want error")
	}
	if err := (&SendPayment{PixKey: "chave@example.com"}).validate(); err != nil {
		t.Fatalf("valid copy-key-only pix failed: %v", err)
	}
}

// runBounded executes fn in a goroutine and fails the test if it does not
// finish within 3 seconds, preventing hanging streams from stalling go test.
func runBounded(t *testing.T, name string, fn func()) {
	t.Helper()
	const limit = 3 * time.Second
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("%s: did not finish within %v (hung)", name, limit)
	}
}

// TestS3ProofBreakOpenSSE verifies S3.1: breaking out of Events.Stream while
// the server keeps the SSE connection open cancels the request and returns
// immediately instead of hanging in drainAndClose.
func TestS3ProofBreakOpenSSE(t *testing.T) {
	t.Parallel()
	c, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"id\":\"a\",\"type\":\"x\"}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	runBounded(t, "break on open SSE", func() {
		var gotID string
		for ev, err := range c.Events.Stream(context.Background(), StreamOptions{}) {
			if err != nil {
				t.Errorf("unexpected error before break: %v", err)
				return
			}
			gotID = ev.Event.ID
			break
		}
		if gotID != "a" {
			t.Errorf("got event ID %q, want %q", gotID, "a")
		}
	})
}

// TestS3ProofError500StalledBody verifies S3.2: a 500 error on GET /events
// whose body stalls mid-stream stops within WithTimeout instead of hanging.
func TestS3ProofError500StalledBody(t *testing.T) {
	t.Parallel()
	c, _ := newProofClient(t, 60*time.Millisecond, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = fmt.Fprint(w, "{")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	runBounded(t, "500 with stalled body", func() {
		var lastErr error
		for _, err := range c.Events.Stream(context.Background(), StreamOptions{}) {
			lastErr = err
		}
		if lastErr == nil {
			t.Errorf("expected error for 500 with stalled body, got nil")
		}
	})
}

// TestS3ProofHTMLStalledBody verifies S3.2: a 200 text/html response on
// GET /events whose body stalls immediately fails with ErrUnexpectedContentType
// without draining the stalled body.
func TestS3ProofHTMLStalledBody(t *testing.T) {
	t.Parallel()
	c, _ := newProofClient(t, time.Second, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, "x")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	runBounded(t, "HTML with stalled body", func() {
		var lastErr error
		for _, err := range c.Events.Stream(context.Background(), StreamOptions{}) {
			lastErr = err
		}
		if !errors.Is(lastErr, ErrUnexpectedContentType) {
			t.Errorf("HTML stalled body err = %v, want ErrUnexpectedContentType", lastErr)
		}
	})
}

// TestS3ProofMediaActiveAndStalledTimeout verifies S3.3: DownloadMediaTo
// applies WithTimeout as an inactivity timeout renewed on every received chunk
// (so active transfers exceeding WithTimeout succeed), while a stalled media
// transfer fails promptly with context.DeadlineExceeded.
func TestS3ProofMediaActiveAndStalledTimeout(t *testing.T) {
	t.Parallel()

	t.Run("active_stream_exceeds_timeout", func(t *testing.T) {
		t.Parallel()
		c, srv := newProofClient(t, 80*time.Millisecond, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/octet-stream")
			for range 8 {
				if r.Context().Err() != nil {
					return
				}
				_, _ = fmt.Fprint(w, "abcdefghij")
				w.(http.Flusher).Flush()
				select {
				case <-r.Context().Done():
					return
				case <-time.After(25 * time.Millisecond):
				}
			}
		})
		runBounded(t, "active media transfer exceeding WithTimeout", func() {
			var b bytes.Buffer
			n, ct, err := c.DownloadMediaTo(context.Background(), srv.URL, &b, 1<<30)
			if err != nil {
				t.Errorf("active media download failed: %v", err)
				return
			}
			if n != 80 || ct != "application/octet-stream" || b.Len() != 80 {
				t.Errorf("got n=%d ct=%q len=%d, want 80, application/octet-stream, 80", n, ct, b.Len())
			}
		})
	})

	t.Run("stalled_body_times_out", func(t *testing.T) {
		t.Parallel()
		c, srv := newProofClient(t, 60*time.Millisecond, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = fmt.Fprint(w, "partial")
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		})
		runBounded(t, "stalled media body", func() {
			var b bytes.Buffer
			_, _, err := c.DownloadMediaTo(context.Background(), srv.URL, &b, 1<<30)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("stalled media body err = %v, want DeadlineExceeded", err)
			}
		})
	})

	t.Run("stalled_headers_times_out", func(t *testing.T) {
		t.Parallel()
		c, srv := newProofClient(t, 60*time.Millisecond, func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		})
		runBounded(t, "stalled media headers", func() {
			var b bytes.Buffer
			_, _, err := c.DownloadMediaTo(context.Background(), srv.URL, &b, 1<<30)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("stalled media headers err = %v, want DeadlineExceeded", err)
			}
		})
	})
}
