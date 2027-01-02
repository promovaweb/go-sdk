package mailersend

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

	if _, err := New(Config{APIKey: "mlsn.test_123", BaseURL: "://bad-url"}); !errors.Is(err, ErrInvalidBaseURL) {
		t.Fatalf("expected ErrInvalidBaseURL, got %v", err)
	}

	if _, err := New(Config{APIKey: "mlsn.test_123"}, WithBaseURL("ftp://api.mailersend.com")); !errors.Is(err, ErrInvalidBaseURL) {
		t.Fatalf("expected ErrInvalidBaseURL for unsupported scheme, got %v", err)
	}

	if _, err := New(Config{APIKey: "mlsn.test_123", DefaultFrom: "not-an-email"}); !errors.Is(err, ErrInvalidDefaultFrom) {
		t.Fatalf("expected ErrInvalidDefaultFrom, got %v", err)
	}

	if _, err := New(Config{APIKey: "mlsn.test_123"}, WithDefaultFrom("bad\r\n@acme.com")); !errors.Is(err, ErrInvalidDefaultFrom) {
		t.Fatalf("expected ErrInvalidDefaultFrom for CRLF, got %v", err)
	}

	m, err := New(Config{APIKey: "mlsn.test_123", DefaultFrom: "Acme <noreply@acme.com>"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.baseURL != DefaultBaseURL {
		t.Fatalf("expected default baseURL %q, got %q", DefaultBaseURL, m.baseURL)
	}
	if m.defaultFrom != "Acme <noreply@acme.com>" {
		t.Fatalf("unexpected defaultFrom: %q", m.defaultFrom)
	}
}

func TestSendSuccessWithAttachmentsCCBCCReplyToHeadersAndTags(t *testing.T) {
	const apiKey = "mlsn.live_secret_token_999"
	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	var (
		gotAuth        string
		gotContentType string
		gotPath        string
		gotMethod      string
		gotPayload     sendEmailRequest
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")

		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Errorf("decode request body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.Header().Set("X-Message-Id", "ms_msg_202_abc123")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	m, err := New(
		Config{
			APIKey:  apiKey,
			BaseURL: srv.URL + "/",
		},
		WithHTTPClient(srv.Client()),
		WithClock(func() time.Time { return fixedNow }),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	rawAttachment := []byte("conteudo-pdf-ficticio")
	res, err := m.Send(context.Background(), mail.Message{
		From:    "Acme <noreply@acme.com>",
		To:      []string{"Ana <ana@acme.com>"},
		CC:      []string{"Carlos <cc@acme.com>"},
		BCC:     []string{"bcc@acme.com"},
		ReplyTo: "Suporte <suporte@acme.com>",
		Subject: "Fatura disponível",
		Text:    "Olá Ana, sua fatura está em anexo.",
		HTML:    "<p>Olá <strong>Ana</strong>, sua fatura está em anexo.</p>",
		Headers: map[string]string{
			"X-Entity-Ref-ID": "inv-42",
			TagsHeader:        "faturamento, vip",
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

	if gotMethod != http.MethodPost || gotPath != "/v1/email" {
		t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
	}
	if gotAuth != "Bearer "+apiKey {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
	if gotContentType != "application/json" {
		t.Fatalf("unexpected Content-Type: %q", gotContentType)
	}
	if gotPayload.From.Email != "noreply@acme.com" || gotPayload.From.Name != "Acme" {
		t.Fatalf("unexpected from: %+v", gotPayload.From)
	}
	if len(gotPayload.To) != 1 || gotPayload.To[0].Email != "ana@acme.com" || gotPayload.To[0].Name != "Ana" {
		t.Fatalf("unexpected to: %+v", gotPayload.To)
	}
	if len(gotPayload.CC) != 1 || gotPayload.CC[0].Email != "cc@acme.com" || gotPayload.CC[0].Name != "Carlos" {
		t.Fatalf("unexpected cc: %+v", gotPayload.CC)
	}
	if len(gotPayload.BCC) != 1 || gotPayload.BCC[0].Email != "bcc@acme.com" {
		t.Fatalf("unexpected bcc: %+v", gotPayload.BCC)
	}
	if gotPayload.ReplyTo == nil || gotPayload.ReplyTo.Email != "suporte@acme.com" || gotPayload.ReplyTo.Name != "Suporte" {
		t.Fatalf("unexpected reply_to: %+v", gotPayload.ReplyTo)
	}
	if gotPayload.Subject != "Fatura disponível" || gotPayload.Text == "" || gotPayload.HTML == "" {
		t.Fatalf("unexpected subject/body: %+v", gotPayload)
	}
	if len(gotPayload.Tags) != 2 || gotPayload.Tags[0] != "faturamento" || gotPayload.Tags[1] != "vip" {
		t.Fatalf("unexpected tags: %+v", gotPayload.Tags)
	}
	if len(gotPayload.Headers) != 1 || gotPayload.Headers[0].Name != "X-Entity-Ref-ID" || gotPayload.Headers[0].Value != "inv-42" {
		t.Fatalf("unexpected headers: %+v", gotPayload.Headers)
	}
	if len(gotPayload.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(gotPayload.Attachments))
	}
	wantB64 := base64.StdEncoding.EncodeToString(rawAttachment)
	if gotPayload.Attachments[0].Filename != "fatura.pdf" ||
		gotPayload.Attachments[0].Content != wantB64 ||
		gotPayload.Attachments[0].Disposition != "attachment" {
		t.Fatalf("unexpected attachment payload: %+v", gotPayload.Attachments[0])
	}
	if res.MessageID != "ms_msg_202_abc123" {
		t.Fatalf("expected MessageID ms_msg_202_abc123, got %q", res.MessageID)
	}
	if !res.AcceptedAt.Equal(fixedNow) {
		t.Fatalf("expected AcceptedAt %v, got %v", fixedNow, res.AcceptedAt)
	}
}

func TestSendUsesDefaultFrom(t *testing.T) {
	var gotFrom addressPayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload sendEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotFrom = payload.From
		w.Header().Set("X-Message-Id", "ms_default_from")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	m, err := New(Config{
		APIKey:      "mlsn.key",
		BaseURL:     srv.URL,
		DefaultFrom: "Sistema <sistema@acme.com>",
		HTTPClient:  srv.Client(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	res, err := m.Send(context.Background(), mail.Message{
		To:      []string{"ana@acme.com"},
		Subject: "Com DefaultFrom",
		Text:    "Olá",
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if gotFrom.Email != "sistema@acme.com" || gotFrom.Name != "Sistema" {
		t.Fatalf("unexpected from: %+v", gotFrom)
	}
	if res.MessageID != "ms_default_from" {
		t.Fatalf("unexpected MessageID: %q", res.MessageID)
	}
}

func TestSendValidatesMessageBeforeHTTP(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	m, err := New(Config{APIKey: "mlsn.key", BaseURL: srv.URL, HTTPClient: srv.Client()})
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
	const secretKey = "mlsn.super_secret_token_xyz"

	tests := []struct {
		name       string
		statusCode int
		body       string
	}{
		{
			name:       "4xx json error",
			statusCode: http.StatusUnprocessableEntity,
			body:       `{"message":"The given data was invalid for token ` + secretKey + `"}`,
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
		w.Header().Set("X-Message-Id", "ms_concurrent")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	m, err := New(Config{APIKey: "mlsn.concurrent_key", BaseURL: srv.URL, HTTPClient: srv.Client()})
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
			if res.MessageID != "ms_concurrent" {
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
