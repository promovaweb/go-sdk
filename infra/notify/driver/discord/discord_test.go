package notifydiscord

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func TestNewValidationAndDefaults(t *testing.T) {
	t.Parallel()

	if _, err := New(Config{}); !errors.Is(err, ErrMissingWebhookURL) {
		t.Fatalf("expected ErrMissingWebhookURL, got %v", err)
	}

	if _, err := New(Config{WebhookURL: "ftp://invalid-scheme/webhooks/1/secret"}); !errors.Is(err, ErrInvalidWebhookURL) {
		t.Fatalf("expected ErrInvalidWebhookURL, got %v", err)
	}

	ch, err := New(Config{WebhookURL: "https://discord.com/api/webhooks/123456/secret-token"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch.Name() != "discord" {
		t.Fatalf("expected default name %q, got %q", "discord", ch.Name())
	}
	if ch.client.Timeout != 15*time.Second {
		t.Fatalf("expected default timeout 15s, got %v", ch.client.Timeout)
	}
}

func TestSendEmbedBySeverity(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		severity  notify.Severity
		wantColor int
	}{
		{name: "info", severity: notify.SeverityInfo, wantColor: colorInfo},
		{name: "success", severity: notify.SeveritySuccess, wantColor: colorSuccess},
		{name: "warning", severity: notify.SeverityWarning, wantColor: colorWarning},
		{name: "error", severity: notify.SeverityError, wantColor: colorError},
	}

	fixedTime := time.Date(2026, 6, 15, 14, 30, 0, 0, time.UTC)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				gotMethod      string
				gotContentType string
				gotPayload     webhookPayload
			)

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotContentType = r.Header.Get("Content-Type")
				if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
					t.Errorf("decode payload: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer srv.Close()

			ch, err := New(Config{
				WebhookURL: srv.URL + "/api/webhooks/999/secret-token",
				Username:   "GoSDK Bot",
				AvatarURL:  "https://example.com/avatar.png",
				HTTPClient: srv.Client(),
			})
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			err = ch.Send(context.Background(), notify.Recipient{ID: "usr_1"}, notify.Notification{
				Subject:   "Deploy " + tc.name,
				Body:      "Detalhes do evento " + tc.name,
				Severity:  tc.severity,
				CreatedAt: fixedTime,
				Metadata: map[string]string{
					"service": "billing",
					"env":     "prod",
				},
			})
			if err != nil {
				t.Fatalf("Send: %v", err)
			}

			if gotMethod != http.MethodPost {
				t.Fatalf("expected POST, got %s", gotMethod)
			}
			if gotContentType != "application/json" {
				t.Fatalf("expected application/json, got %q", gotContentType)
			}
			if gotPayload.Username != "GoSDK Bot" {
				t.Fatalf("expected username %q, got %q", "GoSDK Bot", gotPayload.Username)
			}
			if gotPayload.AvatarURL != "https://example.com/avatar.png" {
				t.Fatalf("expected avatar_url, got %q", gotPayload.AvatarURL)
			}
			if len(gotPayload.Embeds) != 1 {
				t.Fatalf("expected 1 embed, got %d", len(gotPayload.Embeds))
			}

			emb := gotPayload.Embeds[0]
			if emb.Title != "Deploy "+tc.name {
				t.Fatalf("unexpected title: %q", emb.Title)
			}
			if emb.Description != "Detalhes do evento "+tc.name {
				t.Fatalf("unexpected description: %q", emb.Description)
			}
			if emb.Color != tc.wantColor {
				t.Fatalf("expected color %#x, got %#x", tc.wantColor, emb.Color)
			}
			if emb.Timestamp != fixedTime.Format(time.RFC3339) {
				t.Fatalf("expected timestamp %q, got %q", fixedTime.Format(time.RFC3339), emb.Timestamp)
			}
			if len(emb.Fields) != 2 {
				t.Fatalf("expected 2 fields, got %d", len(emb.Fields))
			}
			if emb.Fields[0].Name != "env" || emb.Fields[0].Value != "prod" {
				t.Fatalf("unexpected first field: %+v", emb.Fields[0])
			}
			if emb.Fields[1].Name != "service" || emb.Fields[1].Value != "billing" {
				t.Fatalf("unexpected second field: %+v", emb.Fields[1])
			}
		})
	}
}

func TestWebhookURLRedactionOnHTTPError(t *testing.T) {
	t.Parallel()

	const secretToken = "super-secret-discord-webhook-token-xyz"

	for _, status := range []int{http.StatusUnauthorized, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			defer srv.Close()

			webhookURL := srv.URL + "/api/webhooks/123456789/" + secretToken
			ch, err := New(Config{
				WebhookURL: webhookURL,
				HTTPClient: srv.Client(),
			})
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			err = ch.Send(context.Background(), notify.Recipient{ID: "usr_1"}, notify.Notification{
				Subject:  "Falha critica",
				Body:     "Erro ao processar fila",
				Severity: notify.SeverityError,
			})
			if err == nil {
				t.Fatalf("expected error for HTTP %d, got nil", status)
			}
			if !errors.Is(err, ErrHTTPStatus) {
				t.Fatalf("expected ErrHTTPStatus, got %v", err)
			}
			if strings.Contains(err.Error(), secretToken) {
				t.Fatalf("error leaked webhook token: %q", err.Error())
			}
			if !strings.Contains(err.Error(), redactedToken) {
				t.Fatalf("expected redacted marker in error, got %q", err.Error())
			}
		})
	}
}

func TestWebhookURLRedactionOnTransportError(t *testing.T) {
	t.Parallel()

	const secretToken = "transport-secret-token-987"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := srv.URL + "/api/webhooks/55555/" + secretToken
	srv.Close()

	ch, err := New(Config{
		WebhookURL: closedURL,
		Timeout:    2 * time.Second,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = ch.Send(context.Background(), notify.Recipient{ID: "usr_1"}, notify.Notification{
		Subject: "Teste",
		Body:    "Servidor fechado",
	})
	if err == nil {
		t.Fatal("expected transport error, got nil")
	}
	if strings.Contains(err.Error(), secretToken) {
		t.Fatalf("transport error leaked webhook token: %q", err.Error())
	}
}

func TestRouterIntegration(t *testing.T) {
	t.Parallel()

	var received atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	ch, err := New(Config{
		WebhookURL: srv.URL + "/api/webhooks/100/token-abc",
		Name:       "discord-ops",
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	router, err := notify.NewRouter(ch)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	report, err := router.Dispatch(
		context.Background(),
		notify.Recipient{ID: "usr_42", TenantID: "acme"},
		notify.Notification{
			Subject:  "Alerta de latencia",
			Body:     "p99 acima de 500ms",
			Severity: notify.SeverityWarning,
			Channels: []string{"discord-ops"},
		},
	)
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if report.Succeeded() != 1 || report.Failed() != 0 {
		t.Fatalf("unexpected report: succeeded=%d failed=%d", report.Succeeded(), report.Failed())
	}
	if received.Load() != 1 {
		t.Fatalf("expected 1 webhook call, got %d", received.Load())
	}
}

func TestConcurrentSend(t *testing.T) {
	t.Parallel()

	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	ch, err := New(Config{
		WebhookURL: srv.URL + "/api/webhooks/777/concurrent-token",
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := range workers {
		go func(id int) {
			defer wg.Done()
			err := ch.Send(context.Background(), notify.Recipient{ID: "usr"}, notify.Notification{
				Subject:  "Evento concorrente",
				Body:     "Execucao em paralelo",
				Severity: notify.SeverityInfo,
				Metadata: map[string]string{"worker": string(rune('a' + (id % 26)))},
			})
			if err != nil {
				t.Errorf("worker %d failed: %v", id, err)
			}
		}(i)
	}

	wg.Wait()
	if got := count.Load(); got != workers {
		t.Fatalf("expected %d requests, got %d", workers, got)
	}
}
