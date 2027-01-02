package resend

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/mail"
)

func TestNewValidation(t *testing.T) {
	if _, err := New(Config{}); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}

	if _, err := New(Config{APIKey: "re_test_123", BaseURL: "://bad-url"}); !errors.Is(err, ErrInvalidBaseURL) {
		t.Fatalf("expected ErrInvalidBaseURL, got %v", err)
	}

	if _, err := New(Config{APIKey: "re_test_123"}, WithBaseURL("ftp://api.resend.com")); !errors.Is(err, ErrInvalidBaseURL) {
		t.Fatalf("expected ErrInvalidBaseURL for unsupported scheme, got %v", err)
	}

	m, err := New(Config{APIKey: "re_test_123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.baseURL != DefaultBaseURL {
		t.Fatalf("expected default baseURL %q, got %q", DefaultBaseURL, m.baseURL)
	}
}

func TestSendSuccessWithAttachmentsHeadersAndIdempotencyKey(t *testing.T) {
	const apiKey = "re_live_secret_key_999"
	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	var (
		gotAuth        string
		gotContentType string
		gotIdemKey     string
		gotPath        string
		gotMethod      string
		gotPayload     sendEmailRequest
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		gotIdemKey = r.Header.Get("Idempotency-Key")

		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Errorf("decode request body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email_abc123"}`))
	}))
	defer srv.Close()

	m, err := New(
		Config{
			APIKey:     apiKey,
			BaseURL:    srv.URL + "/",
			HTTPClient: srv.Client(),
		},
		WithIdempotencyKey("default-idem-key"),
		WithClock(func() time.Time { return fixedNow }),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	rawAttachment := []byte("conteudo-pdf-ficticio")
	res, err := m.Send(context.Background(), mail.Message{
		From:    "Acme <noreply@acme.com>",
		To:      []string{"Ana <ana@acme.com>"},
		CC:      []string{"cc@acme.com"},
		BCC:     []string{"bcc@acme.com"},
		ReplyTo: "suporte@acme.com",
		Subject: "Fatura disponível",
		Text:    "Olá Ana, sua fatura está em anexo.",
		HTML:    "<p>Olá <strong>Ana</strong>, sua fatura está em anexo.</p>",
		Headers: map[string]string{
			"X-Entity-Ref-ID": "inv-42",
			"Idempotency-Key": "msg-idem-42",
		},
		Attachments: []mail.Attachment{
			{
				Filename:    "fatura.pdf",
				ContentType: "application/pdf",
				Content:     rawAttachment,
			},
		},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	if gotMethod != http.MethodPost || gotPath != "/emails" {
		t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
	}
	if gotAuth != "Bearer "+apiKey {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
	if gotContentType != "application/json" {
		t.Fatalf("unexpected Content-Type: %q", gotContentType)
	}
	if gotIdemKey != "msg-idem-42" {
		t.Fatalf("expected message Idempotency-Key %q, got %q", "msg-idem-42", gotIdemKey)
	}
	if _, exists := gotPayload.Headers["Idempotency-Key"]; exists {
		t.Fatalf("Idempotency-Key should not be duplicated inside JSON headers")
	}
	if gotPayload.Headers["X-Entity-Ref-ID"] != "inv-42" {
		t.Fatalf("expected X-Entity-Ref-ID header, got %+v", gotPayload.Headers)
	}
	if gotPayload.From != "Acme <noreply@acme.com>" || gotPayload.ReplyTo != "suporte@acme.com" {
		t.Fatalf("unexpected sender/reply-to: %+v", gotPayload)
	}
	if len(gotPayload.To) != 1 || len(gotPayload.CC) != 1 || len(gotPayload.BCC) != 1 {
		t.Fatalf("unexpected recipients: to=%v cc=%v bcc=%v", gotPayload.To, gotPayload.CC, gotPayload.BCC)
	}
	if len(gotPayload.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(gotPayload.Attachments))
	}
	wantB64 := base64.StdEncoding.EncodeToString(rawAttachment)
	if gotPayload.Attachments[0].Filename != "fatura.pdf" ||
		gotPayload.Attachments[0].ContentType != "application/pdf" ||
		gotPayload.Attachments[0].Content != wantB64 {
		t.Fatalf("unexpected attachment payload: %+v", gotPayload.Attachments[0])
	}
	if res.MessageID != "email_abc123" {
		t.Fatalf("expected MessageID email_abc123, got %q", res.MessageID)
	}
	if !res.AcceptedAt.Equal(fixedNow) {
		t.Fatalf("expected AcceptedAt %v, got %v", fixedNow, res.AcceptedAt)
	}
}

func TestSendIdempotencyKeyPrecedence(t *testing.T) {
	var keys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"ok"}`))
	}))
	defer srv.Close()

	m, err := New(
		Config{APIKey: "re_key", BaseURL: srv.URL, HTTPClient: srv.Client()},
		WithIdempotencyKey("opt-key"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	baseMsg := mail.Message{
		From:    "noreply@acme.com",
		To:      []string{"user@acme.com"},
		Subject: "Teste",
		Text:    "Corpo",
	}

	// 1. Default from WithIdempotencyKey.
	if _, err := m.Send(context.Background(), baseMsg); err != nil {
		t.Fatalf("Send 1: %v", err)
	}

	// 2. Context overrides WithIdempotencyKey.
	ctx := ContextWithIdempotencyKey(context.Background(), "ctx-key")
	if _, err := m.Send(ctx, baseMsg); err != nil {
		t.Fatalf("Send 2: %v", err)
	}

	if len(keys) != 2 || keys[0] != "opt-key" || keys[1] != "ctx-key" {
		t.Fatalf("unexpected idempotency keys: %v", keys)
	}
}

func TestSendValidatesMessageBeforeHTTP(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	m, err := New(Config{APIKey: "re_key", BaseURL: srv.URL, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = m.Send(context.Background(), mail.Message{
		To:      []string{"ana@acme.com"},
		Subject: "Sem remetente",
		Text:    "Olá",
	})
	if !errors.Is(err, mail.ErrMissingFrom) {
		t.Fatalf("expected mail.ErrMissingFrom, got %v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("expected 0 HTTP calls on invalid message, got %d", calls.Load())
	}
}

func TestSendAPIErrorRedactsAPIKey(t *testing.T) {
	const secretKey = "re_super_secret_token_xyz"

	tests := []struct {
		name       string
		statusCode int
		body       string
		wantName   string
	}{
		{
			name:       "4xx json error",
			statusCode: http.StatusUnauthorized,
			body:       `{"statusCode":401,"name":"validation_error","message":"invalid key ` + secretKey + `"}`,
			wantName:   "validation_error",
		},
		{
			name:       "5xx plain text error",
			statusCode: http.StatusInternalServerError,
			body:       "upstream failed for token " + secretKey,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			m, err := New(Config{APIKey: secretKey, BaseURL: srv.URL, HTTPClient: srv.Client()})
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			_, err = m.Send(context.Background(), mail.Message{
				From:    "noreply@acme.com",
				To:      []string{"ana@acme.com"},
				Subject: "Teste erro",
				Text:    "Olá",
			})
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.statusCode {
				t.Fatalf("expected status %d, got %d", tc.statusCode, apiErr.StatusCode)
			}
			if apiErr.Name != tc.wantName {
				t.Fatalf("expected name %q, got %q", tc.wantName, apiErr.Name)
			}
			if strings.Contains(apiErr.Error(), secretKey) ||
				strings.Contains(apiErr.Message, secretKey) ||
				strings.Contains(apiErr.Body, secretKey) {
				t.Fatalf("API key leaked in error: %+v", apiErr)
			}
			if !strings.Contains(apiErr.Error(), redactedToken) {
				t.Fatalf("expected redacted token in error string: %q", apiErr.Error())
			}
		})
	}
}

func TestSendConcurrentRace(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"email_concurrent"}`))
	}))
	defer srv.Close()

	m, err := New(Config{APIKey: "re_concurrent_key", BaseURL: srv.URL, HTTPClient: srv.Client()})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := m.Send(context.Background(), mail.Message{
				From:    "noreply@acme.com",
				To:      []string{"ana@acme.com"},
				Subject: "Concorrência",
				Text:    "Mensagem concorrente",
			})
			if err != nil {
				errs <- err
				return
			}
			if res.MessageID != "email_concurrent" {
				errs <- errors.New("unexpected message id: " + res.MessageID)
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent Send error: %v", err)
	}
	if count.Load() != workers {
		t.Fatalf("expected %d requests, got %d", workers, count.Load())
	}
}
