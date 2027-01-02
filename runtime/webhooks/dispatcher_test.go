package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestDispatcherEndToEndWithReceiver(t *testing.T) {
	secret := "whsec_e2e_secret"
	var received Event

	srv := httptest.NewServer(NewHandler(ReceiverConfig{
		Secret: secret,
	}, func(_ context.Context, ev Event) error {
		received = ev
		return nil
	}))
	defer srv.Close()

	d := NewDispatcher(
		WithHTTPClient(srv.Client()),
		WithMaxAttempts(3),
		WithInitialBackoff(time.Millisecond),
	)

	ev := Event{
		ID:      "evt_e2e_1",
		Type:    "order.created",
		Payload: json.RawMessage(`{"order_id":"ord_9"}`),
	}
	res, err := d.Send(context.Background(), Target{
		URL:    srv.URL,
		Secret: secret,
	}, ev)
	if err != nil {
		t.Fatalf("expected delivery success, got %v", err)
	}
	if res.StatusCode != http.StatusOK || res.Attempts != 1 {
		t.Fatalf("unexpected delivery result: %+v", res)
	}
	if received.ID != ev.ID || received.Type != ev.Type || string(received.Payload) != string(ev.Payload) {
		t.Fatalf("received event mismatch: %+v", received)
	}
}

func TestDispatcherRetryUntilSuccess(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		switch n {
		case 1:
			w.WriteHeader(http.StatusInternalServerError)
		case 2:
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte("ok"))
		}
	}))
	defer srv.Close()

	d := NewDispatcher(
		WithHTTPClient(srv.Client()),
		WithMaxAttempts(4),
		WithInitialBackoff(time.Millisecond),
		WithMaxBackoff(5*time.Millisecond),
	)

	res, err := d.Send(context.Background(), Target{
		URL:    srv.URL,
		Secret: "whsec_retry",
	}, Event{
		ID:      "evt_retry_1",
		Payload: json.RawMessage(`{"retry":true}`),
	})
	if err != nil {
		t.Fatalf("expected eventual success, got %v", err)
	}
	if res.Attempts != 3 || res.StatusCode != http.StatusAccepted || string(res.ResponseBody) != "ok" {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestDispatcherNoRetryOn400(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad payload"))
	}))
	defer srv.Close()

	d := NewDispatcher(
		WithHTTPClient(srv.Client()),
		WithMaxAttempts(5),
		WithInitialBackoff(time.Millisecond),
	)

	res, err := d.Send(context.Background(), Target{
		URL:    srv.URL,
		Secret: "whsec_400",
	}, Event{
		ID:      "evt_400",
		Payload: json.RawMessage(`{}`),
	})
	if !errors.Is(err, ErrDeliveryFailed) {
		t.Fatalf("expected ErrDeliveryFailed, got %v", err)
	}
	if res.Attempts != 1 || attempts.Load() != 1 || res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected single attempt with 400, got res=%+v attempts=%d", res, attempts.Load())
	}
}

func TestDispatcherValidationErrors(t *testing.T) {
	d := NewDispatcher()

	if _, err := d.Send(context.Background(), Target{Secret: "s"}, Event{ID: "1"}); !errors.Is(err, ErrInvalidTarget) {
		t.Fatalf("expected ErrInvalidTarget, got %v", err)
	}
	if _, err := d.Send(context.Background(), Target{URL: "http://example.invalid"}, Event{ID: "1"}); !errors.Is(err, ErrEmptySecret) {
		t.Fatalf("expected ErrEmptySecret, got %v", err)
	}
}
