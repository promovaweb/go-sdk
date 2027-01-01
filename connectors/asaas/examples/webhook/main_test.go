package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestWebhookHandler verifies that the webhook example accepts valid
// asaas-access-token requests and rejects invalid tokens with 401.
func TestWebhookHandler(t *testing.T) {
	t.Parallel()

	secret := asaas.NewSecret("whsec_example_token_32_characters_long")
	verifier, err := asaas.NewWebhookVerifier(secret)
	if err != nil {
		t.Fatalf("NewWebhookVerifier: %v", err)
	}
	h := newWebhookHandler(verifier)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/asaas", strings.NewReader(`{"id":"evt_1","event":"PAYMENT_RECEIVED"}`))
	req.Header.Set(asaas.WebhookTokenHeader, secret.Reveal())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid webhook status = %d, want 200", rec.Code)
	}

	badReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/asaas", strings.NewReader(`{"id":"evt_1","event":"PAYMENT_RECEIVED"}`))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want 401", badRec.Code)
	}

	invalidJSONReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/asaas", strings.NewReader(`{not-json`))
	invalidJSONReq.Header.Set(asaas.WebhookTokenHeader, secret.Reveal())
	invalidJSONRec := httptest.NewRecorder()
	h.ServeHTTP(invalidJSONRec, invalidJSONReq)
	if invalidJSONRec.Code != http.StatusBadRequest {
		t.Fatalf("invalid JSON status = %d, want 400", invalidJSONRec.Code)
	}

	smallVerifier, err := asaas.NewWebhookVerifier(secret, asaas.WithWebhookMaxBodyBytes(16))
	if err != nil {
		t.Fatalf("NewWebhookVerifier small: %v", err)
	}
	largeReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhooks/asaas", strings.NewReader(`{"id":"evt_1","event":"PAYMENT_RECEIVED"}`))
	largeReq.Header.Set(asaas.WebhookTokenHeader, secret.Reveal())
	largeRec := httptest.NewRecorder()
	newWebhookHandler(smallVerifier).ServeHTTP(largeRec, largeReq)
	if largeRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body status = %d, want 413", largeRec.Code)
	}
}

// TestRunWebhookServer exercises run with missing token, listen error, and
// clean startup without mutating global state.
func TestRunWebhookServer(t *testing.T) {
	t.Parallel()

	// Missing webhook token.
	if err := run("", func(_ string, _ http.Handler) error { return nil }); err == nil {
		t.Fatal("expected error for empty webhook token, got nil")
	}

	// Valid token, listen error.
	listenBoom := errors.New("address already in use")
	err := run("whsec_example_token_32_characters_long", func(addr string, handler http.Handler) error {
		if addr != ":8080" || handler == nil {
			t.Fatalf("unexpected listen args: addr=%q handler=%v", addr, handler)
		}
		return listenBoom
	})
	if !errors.Is(err, listenBoom) {
		t.Fatalf("run listen err = %v, want %v", err, listenBoom)
	}

	// Valid token, clean startup.
	if err := run("whsec_example_token_32_characters_long", func(_ string, _ http.Handler) error { return nil }); err != nil {
		t.Fatalf("run clean err = %v, want nil", err)
	}
}
