package notifygooglechat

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

func TestNewValidation(t *testing.T) {
	t.Parallel()

	if _, err := New(Config{}); !errors.Is(err, ErrMissingWebhookURL) {
		t.Fatalf("expected ErrMissingWebhookURL, got %v", err)
	}

	_, err := New(Config{WebhookURL: "ftp://chat.googleapis.com/v1/spaces/AAA/messages?key=SECRET_KEY_123&token=SECRET_TOKEN_456"})
	if !errors.Is(err, ErrInvalidWebhookURL) {
		t.Fatalf("expected ErrInvalidWebhookURL, got %v", err)
	}
	if strings.Contains(err.Error(), "SECRET_KEY_123") || strings.Contains(err.Error(), "SECRET_TOKEN_456") {
		t.Fatalf("error leaked webhook secrets: %v", err)
	}

	ch, err := New(DefaultConfig("https://chat.googleapis.com/v1/spaces/AAA/messages?key=k&token=t"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch.Name() != "googlechat" {
		t.Fatalf("expected default name googlechat, got %q", ch.Name())
	}
}

func TestSendCardsV2(t *testing.T) {
	t.Parallel()

	var received chatPayload
	var contentType string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode payload: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"name":"spaces/AAA/messages/1"}`))
	}))
	defer srv.Close()

	cfg := DefaultConfig(srv.URL + "/v1/spaces/AAA/messages?key=MY_KEY&token=MY_TOKEN")
	ch, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = ch.Send(
		context.Background(),
		notify.Recipient{ID: "usr_01", Name: "Ana Silva"},
		notify.Notification{
			ID:       "ntf_42",
			Category: "billing",
			Subject:  "Fatura paga",
			Body:     "Pagamento confirmado com sucesso.",
			Severity: notify.SeveritySuccess,
			Metadata: map[string]string{
				"invoice_id": "INV-1042",
				"amount":     "R$ 299,00",
			},
		},
	)
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	if !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("unexpected content-type: %q", contentType)
	}
	if received.Text != "" {
		t.Fatalf("expected empty text in Cards v2 mode, got %q", received.Text)
	}
	if len(received.CardsV2) != 1 {
		t.Fatalf("expected 1 card, got %d", len(received.CardsV2))
	}

	card := received.CardsV2[0]
	if card.CardID != "ntf_42" {
		t.Fatalf("expected cardId ntf_42, got %q", card.CardID)
	}
	if card.Card.Header == nil || card.Card.Header.Title != "Fatura paga" {
		t.Fatalf("unexpected header: %+v", card.Card.Header)
	}
	if !strings.Contains(card.Card.Header.Subtitle, "SUCCESS") || !strings.Contains(card.Card.Header.Subtitle, "billing") {
		t.Fatalf("unexpected subtitle: %q", card.Card.Header.Subtitle)
	}
	if len(card.Card.Sections) != 1 || len(card.Card.Sections[0].Widgets) != 3 {
		t.Fatalf("expected 1 section with 3 widgets, got %+v", card.Card.Sections)
	}

	widgets := card.Card.Sections[0].Widgets
	if widgets[0].TextParagraph == nil || widgets[0].TextParagraph.Text != "Pagamento confirmado com sucesso." {
		t.Fatalf("unexpected body widget: %+v", widgets[0])
	}
	// Metadata keys are sorted alphabetically: amount, invoice_id
	if widgets[1].DecoratedText == nil || widgets[1].DecoratedText.TopLabel != "amount" || widgets[1].DecoratedText.Text != "R$ 299,00" {
		t.Fatalf("unexpected first metadata widget: %+v", widgets[1])
	}
	if widgets[2].DecoratedText == nil || widgets[2].DecoratedText.TopLabel != "invoice_id" || widgets[2].DecoratedText.Text != "INV-1042" {
		t.Fatalf("unexpected second metadata widget: %+v", widgets[2])
	}
}

func TestSendPlainTextAndThreadKey(t *testing.T) {
	t.Parallel()

	var received chatPayload
	var gotThreadKeyQuery string
	var gotReplyOption string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotThreadKeyQuery = r.URL.Query().Get("threadKey")
		gotReplyOption = r.URL.Query().Get("messageReplyOption")
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode payload: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ch, err := New(Config{
		WebhookURL: srv.URL + "/v1/spaces/AAA/messages?key=K1&token=T1",
		UseCards:   false,
		ThreadKey:  "deploy-prod",
		Name:       "ops-chat",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = ch.Send(
		context.Background(),
		notify.Recipient{Name: "Equipe SRE"},
		notify.Notification{
			Subject:  "Deploy concluído",
			Body:     "Versão v1.2.3 publicada.",
			Severity: notify.SeverityInfo,
		},
	)
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	if len(received.CardsV2) != 0 {
		t.Fatalf("expected no cards in plain text mode, got %d", len(received.CardsV2))
	}
	if !strings.Contains(received.Text, "[INFO] *Deploy concluído*") || !strings.Contains(received.Text, "Versão v1.2.3 publicada.") {
		t.Fatalf("unexpected plain text: %q", received.Text)
	}
	if received.Thread == nil || received.Thread.ThreadKey != "deploy-prod" {
		t.Fatalf("expected threadKey deploy-prod in payload, got %+v", received.Thread)
	}
	if gotThreadKeyQuery != "deploy-prod" {
		t.Fatalf("expected threadKey query param deploy-prod, got %q", gotThreadKeyQuery)
	}
	if gotReplyOption != "REPLY_MESSAGE_FALLBACK_TO_NEW_THREAD" {
		t.Fatalf("unexpected messageReplyOption: %q", gotReplyOption)
	}
}

func TestWebhookURLRedactionOnHTTPErrors(t *testing.T) {
	t.Parallel()

	secretKey := "AIzaSySUPER_SECRET_KEY_999"
	secretToken := "TOK_SUPER_SECRET_VALUE_888"

	for _, status := range []int{http.StatusUnauthorized, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte("denied for key=" + secretKey + " token=" + secretToken))
			}))
			defer srv.Close()

			ch, err := New(DefaultConfig(srv.URL + "/v1/spaces/AAA/messages?key=" + secretKey + "&token=" + secretToken))
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			err = ch.Send(context.Background(), notify.Recipient{}, notify.Notification{
				Subject: "Alerta",
				Body:    "Falha crítica",
			})
			if !errors.Is(err, ErrUnexpectedStatus) {
				t.Fatalf("expected ErrUnexpectedStatus, got %v", err)
			}
			msg := err.Error()
			if strings.Contains(msg, secretKey) || strings.Contains(msg, secretToken) {
				t.Fatalf("error leaked webhook secrets: %s", msg)
			}
			if !strings.Contains(msg, "REDACTED") {
				t.Fatalf("expected REDACTED marker in error: %s", msg)
			}
		})
	}
}

func TestRouterIntegrationAndConcurrency(t *testing.T) {
	t.Parallel()

	var count atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ch, err := New(Config{
		WebhookURL: srv.URL + "/v1/spaces/AAA/messages?key=K&token=T",
		UseCards:   true,
		Timeout:    5 * time.Second,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	router, err := notify.NewRouter(ch)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)

	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			report, dispatchErr := router.Dispatch(
				context.Background(),
				notify.Recipient{ID: "usr_ops", TenantID: "acme", Name: "Ops"},
				notify.Notification{
					Subject:  "Evento concorrente",
					Body:     "Mensagem de teste sob -race",
					Severity: notify.SeverityWarning,
					Metadata: map[string]string{"worker": string(rune('a' + (idx % 26)))},
				},
			)
			if dispatchErr != nil {
				t.Errorf("Dispatch failed: %v", dispatchErr)
				return
			}
			if report.Succeeded() != 1 || report.Failed() != 0 {
				t.Errorf("unexpected report: succeeded=%d failed=%d", report.Succeeded(), report.Failed())
			}
		}(i)
	}

	wg.Wait()

	if got := count.Load(); got != workers {
		t.Fatalf("expected %d webhook calls, got %d", workers, got)
	}
}
