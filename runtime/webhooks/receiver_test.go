package webhooks

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func signedRequest(t *testing.T, secret, id, evType string, ts time.Time, body []byte) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/webhooks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(HeaderID, id)
	req.Header.Set(HeaderTimestamp, strconv.FormatInt(ts.Unix(), 10))
	req.Header.Set(HeaderSignature, Sign(secret, id, ts, body))
	if evType != "" {
		req.Header.Set(HeaderEventType, evType)
	}
	return req
}

func TestHandlerEndToEndAndDeduplication(t *testing.T) {
	secret := "whsec_handler_1"
	deduper := NewMemoryDeduper()

	var calls int
	var gotEvent Event

	h := NewHandler(ReceiverConfig{
		Secret:  secret,
		Deduper: deduper,
	}, func(_ context.Context, ev Event) error {
		calls++
		gotEvent = ev
		return nil
	})

	payload := []byte(`{"invoice_id":"inv_42"}`)
	ts := time.Now().UTC().Truncate(time.Second)

	// First delivery -> processed (200 OK, calls == 1)
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, signedRequest(t, secret, "evt_100", "invoice.paid", ts, payload))
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec1.Code, rec1.Body.String())
	}
	if calls != 1 {
		t.Fatalf("expected 1 handler call, got %d", calls)
	}
	if gotEvent.ID != "evt_100" || gotEvent.Type != "invoice.paid" || string(gotEvent.Payload) != string(payload) {
		t.Fatalf("unexpected event: %+v", gotEvent)
	}

	// Duplicate delivery -> idempotent 200 OK, handler NOT invoked again.
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, signedRequest(t, secret, "evt_100", "invoice.paid", ts, payload))
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected idempotent 200, got %d", rec2.Code)
	}
	if calls != 1 {
		t.Fatalf("expected handler still called once, got %d", calls)
	}
}

func TestHandlerErrors(t *testing.T) {
	secret := "whsec_handler_err"

	t.Run("method not allowed", func(t *testing.T) {
		h := NewHandler(ReceiverConfig{Secret: secret}, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/webhooks", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405, got %d", rec.Code)
		}
	})

	t.Run("missing headers", func(t *testing.T) {
		h := NewHandler(ReceiverConfig{Secret: secret}, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(`{}`)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("max body bytes exceeded", func(t *testing.T) {
		h := NewHandler(ReceiverConfig{
			Secret:       secret,
			MaxBodyBytes: 16,
		}, nil)
		bigBody := []byte(`{"data":"this payload is definitely larger than 16 bytes"}`)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, signedRequest(t, secret, "evt_big", "", time.Now().UTC(), bigBody))
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("expected 413, got %d", rec.Code)
		}
	})

	t.Run("invalid signature", func(t *testing.T) {
		h := NewHandler(ReceiverConfig{Secret: secret}, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, signedRequest(t, "wrong_secret", "evt_bad_sig", "", time.Now().UTC(), []byte(`{}`)))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("expired timestamp", func(t *testing.T) {
		h := NewHandler(ReceiverConfig{Secret: secret, Tolerance: time.Minute}, nil)
		rec := httptest.NewRecorder()
		oldTS := time.Now().UTC().Add(-10 * time.Minute)
		h.ServeHTTP(rec, signedRequest(t, secret, "evt_old", "", oldTS, []byte(`{}`)))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("handler callback error", func(t *testing.T) {
		h := NewHandler(ReceiverConfig{Secret: secret}, func(context.Context, Event) error {
			return errors.New("db down")
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, signedRequest(t, secret, "evt_fail", "", time.Now().UTC(), []byte(`{}`)))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
	})
}
