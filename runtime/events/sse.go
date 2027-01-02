package events

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

const defaultKeepAlive = 15 * time.Second

// SSEOption configures an SSEHandler.
type SSEOption func(*sseConfig)

type sseConfig struct {
	keepAlive          time.Duration
	bufferSize         int
	retry              time.Duration
	unauthorizedStatus int
}

// WithKeepAlive sets the interval between ": keepalive" SSE comments.
// A non-positive duration disables keepalive frames.
func WithKeepAlive(d time.Duration) SSEOption {
	return func(c *sseConfig) {
		c.keepAlive = d
	}
}

// WithSSEBufferSize sets the buffer size of the underlying bus subscription.
func WithSSEBufferSize(size int) SSEOption {
	return func(c *sseConfig) {
		if size > 0 {
			c.bufferSize = size
		}
	}
}

// WithRetry configures the SSE "retry:" reconnection hint sent upon connection.
func WithRetry(d time.Duration) SSEOption {
	return func(c *sseConfig) {
		if d > 0 {
			c.retry = d
		}
	}
}

// WithUnauthorizedStatus sets the HTTP status code returned when the request
// context does not carry a valid tenant (defaults to 403 Forbidden).
func WithUnauthorizedStatus(code int) SSEOption {
	return func(c *sseConfig) {
		if code == http.StatusUnauthorized || code == http.StatusForbidden {
			c.unauthorizedStatus = code
		}
	}
}

// SSEHandler returns an http.Handler that streams tenant-scoped events matching
// pattern using Server-Sent Events (text/event-stream).
//
// It is fail-closed: requests without a valid tenant in r.Context() receive
// 403 Forbidden (or 401 Unauthorized when configured via WithUnauthorizedStatus).
// Clients may send the Last-Event-ID header to replay missed events from the
// tenant's ring buffer.
func SSEHandler(bus *Bus, pattern string, opts ...SSEOption) http.Handler {
	cfg := sseConfig{
		keepAlive:          defaultKeepAlive,
		unauthorizedStatus: http.StatusForbidden,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := tenant.Require(r.Context()); err != nil {
			http.Error(w, http.StatusText(cfg.unauthorizedStatus), cfg.unauthorizedStatus)
			return
		}

		if bus == nil {
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
			return
		}

		subOpts := []SubscribeOption{}
		if cfg.bufferSize > 0 {
			subOpts = append(subOpts, WithBufferSize(cfg.bufferSize))
		}
		if lastID := r.Header.Get("Last-Event-ID"); lastID != "" {
			subOpts = append(subOpts, WithLastEventID(lastID))
		}

		sub, err := bus.Subscribe(r.Context(), pattern, subOpts...)
		if err != nil {
			switch err {
			case ErrInvalidPattern:
				http.Error(w, err.Error(), http.StatusBadRequest)
			case ErrBusClosed:
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
			default:
				http.Error(w, http.StatusText(cfg.unauthorizedStatus), cfg.unauthorizedStatus)
			}
			return
		}
		defer sub.Close()

		flusher, _ := w.(http.Flusher)

		h := w.Header()
		h.Set("Content-Type", "text/event-stream")
		h.Set("Cache-Control", "no-cache")
		h.Set("Connection", "keep-alive")
		h.Set("X-Accel-Buffering", "no")
		w.WriteHeader(http.StatusOK)

		if cfg.retry > 0 {
			_, _ = fmt.Fprintf(w, "retry: %d\n\n", cfg.retry.Milliseconds())
		}
		if flusher != nil {
			flusher.Flush()
		}

		var keepAliveCh <-chan time.Time
		if cfg.keepAlive > 0 {
			ticker := time.NewTicker(cfg.keepAlive)
			defer ticker.Stop()
			keepAliveCh = ticker.C
		}

		for {
			select {
			case <-r.Context().Done():
				return
			case ev, ok := <-sub.Events():
				if !ok {
					return
				}
				if err := writeSSEEvent(w, ev); err != nil {
					return
				}
				if flusher != nil {
					flusher.Flush()
				}
			case <-keepAliveCh:
				if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
					return
				}
				if flusher != nil {
					flusher.Flush()
				}
			}
		}
	})
}

func writeSSEEvent(w http.ResponseWriter, ev Event) error {
	data, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	eventName := ev.Type
	if eventName == "" {
		eventName = ev.Topic
	}
	_, err = fmt.Fprintf(w, "id: %s\nevent: %s\ndata: %s\n\n", ev.ID, eventName, data)
	return err
}
