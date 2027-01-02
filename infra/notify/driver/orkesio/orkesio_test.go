package notifyorkesio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/infra/notify"
)

func newTestClient(t *testing.T, baseURL, token, inboxID string) *orkesio.Client {
	t.Helper()
	client, err := orkesio.NewClient(
		orkesio.WithBaseURL(baseURL),
		orkesio.WithToken(orkesio.NewSecret(token)),
		orkesio.WithInboxID(inboxID),
	)
	if err != nil {
		t.Fatalf("orkesio.NewClient: %v", err)
	}
	return client
}

func TestNew_ValidationAndDefaults(t *testing.T) {
	if _, err := New(Config{}); !errors.Is(err, ErrNilClient) {
		t.Fatalf("esperado ErrNilClient, obtido %v", err)
	}

	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_secret_123", "inb_01")
	ch, err := New(Config{Client: client})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if ch.Name() != "orkesio" {
		t.Fatalf("Name() = %q, esperado %q", ch.Name(), "orkesio")
	}

	custom, err := New(Config{Client: client, Name: "whatsapp-ops"})
	if err != nil {
		t.Fatalf("New custom: %v", err)
	}
	if custom.Name() != "whatsapp-ops" {
		t.Fatalf("Name() = %q, esperado %q", custom.Name(), "whatsapp-ops")
	}
}

func TestChannel_Send_DefaultNumber(t *testing.T) {
	var gotPath, gotToken, gotInboxID string
	var gotPayload map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotToken = r.Header.Get("token")
		gotInboxID = r.Header.Get("inboxid")
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"msg_01","status":"queued"}`))
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_default_123", "inb_default")
	ch, err := New(Config{
		Client:        client,
		DefaultNumber: "5511999990000",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = ch.Send(context.Background(), notify.Recipient{ID: "usr_1"}, notify.Notification{
		ID:       "ntf_01",
		Subject:  "Deploy concluído",
		Body:     "Versão v1.2.0 publicada com sucesso.",
		Severity: notify.SeveritySuccess,
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	if gotPath != "/messages" {
		t.Errorf("path = %q, esperado /messages", gotPath)
	}
	if gotToken != "tok_default_123" {
		t.Errorf("header token = %q, esperado tok_default_123", gotToken)
	}
	if gotInboxID != "inb_default" {
		t.Errorf("header inboxid = %q, esperado inb_default", gotInboxID)
	}
	if gotPayload["to"] != "5511999990000" {
		t.Errorf("to = %v, esperado 5511999990000", gotPayload["to"])
	}
	if gotPayload["type"] != "text" {
		t.Errorf("type = %v, esperado text", gotPayload["type"])
	}
	wantText := "[SUCCESS] Deploy concluído\n\nVersão v1.2.0 publicada com sucesso."
	if gotPayload["text"] != wantText {
		t.Errorf("text = %q, esperado %q", gotPayload["text"], wantText)
	}
}

func TestChannel_Send_MetadataPhoneOverridesDefault(t *testing.T) {
	var gotTo string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if v, ok := payload["to"].(string); ok {
			gotTo = v
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"msg_02","status":"queued"}`))
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_meta_123", "inb_meta")
	ch, err := New(Config{
		Client:        client,
		DefaultNumber: "5511000000000",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = ch.Send(context.Background(), notify.Recipient{Phone: "5511888888888"}, notify.Notification{
		Subject:  "Alerta",
		Body:     "Uso de CPU acima de 90%.",
		Severity: notify.SeverityWarning,
		Metadata: map[string]string{
			"phone": "5511977776666",
		},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	if gotTo != "5511977776666" {
		t.Fatalf("to = %q, esperado 5511977776666", gotTo)
	}
}

func TestChannel_Send_MissingRecipient(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_missing_123", "inb_missing")
	ch, err := New(Config{Client: client})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = ch.Send(context.Background(), notify.Recipient{}, notify.Notification{
		Subject: "Sem destino",
		Body:    "Deve falhar antes de chamar a API.",
	})
	if !errors.Is(err, ErrMissingRecipient) {
		t.Fatalf("esperado ErrMissingRecipient, obtido %v", err)
	}
	if called {
		t.Fatal("servidor HTTP não deveria ter sido chamado sem destinatário")
	}
}

func TestChannel_Send_HTTP401_DoesNotLeakToken(t *testing.T) {
	const secretToken = "ork_super_secret_token_do_not_leak_987654"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w, `{"error":"unauthorized","message":"invalid token %s"}`, secretToken)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, secretToken, "inb_401")
	ch, err := New(Config{
		Client:        client,
		DefaultNumber: "5511999990000",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = ch.Send(context.Background(), notify.Recipient{}, notify.Notification{
		Subject:  "Falha de auth",
		Body:     "Testando 401.",
		Severity: notify.SeverityError,
	})
	if err == nil {
		t.Fatal("esperado erro para HTTP 401, obtido nil")
	}
	if strings.Contains(err.Error(), secretToken) {
		t.Fatalf("erro vazou o token secreto: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "401") {
		t.Fatalf("erro deveria mencionar status 401, obtido: %q", err.Error())
	}
}

func TestChannel_RouterIntegration(t *testing.T) {
	var hits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"msg_router","status":"queued"}`))
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_router_123", "inb_router")
	ch, err := New(Config{
		Client:        client,
		DefaultNumber: "5511999991111",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	store := notify.NewMemoryStore()
	router, err := notify.NewRouter(ch)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	router.WithStore(store)

	report, err := router.Dispatch(
		context.Background(),
		notify.Recipient{
			ID:       "usr_42",
			TenantID: "acme",
			Name:     "Maria",
		},
		notify.Notification{
			ID:       "ntf_router_1",
			Category: "billing",
			Subject:  "Fatura paga",
			Body:     "Pagamento confirmado.",
			Severity: notify.SeverityInfo,
			Channels: []string{"orkesio"},
		},
	)
	if err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if report.Succeeded() != 1 || report.Failed() != 0 {
		t.Fatalf("report inesperado: succeeded=%d failed=%d", report.Succeeded(), report.Failed())
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, esperado 1", hits.Load())
	}

	unread, err := router.UnreadCount(context.Background(), "acme", "usr_42")
	if err != nil {
		t.Fatalf("UnreadCount: %v", err)
	}
	if unread != 1 {
		t.Fatalf("unread = %d, esperado 1", unread)
	}
}

func TestChannel_Send_Concurrent(t *testing.T) {
	var hits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"msg_conc","status":"queued"}`))
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_conc_123", "inb_conc")
	ch, err := New(Config{
		Client:        client,
		DefaultNumber: "5511999992222",
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			err := ch.Send(context.Background(), notify.Recipient{ID: fmt.Sprintf("u_%d", idx)}, notify.Notification{
				ID:       fmt.Sprintf("ntf_%d", idx),
				Subject:  "Evento concorrente",
				Body:     fmt.Sprintf("Mensagem %d", idx),
				Severity: notify.SeverityInfo,
				Metadata: map[string]string{
					"number": fmt.Sprintf("551190000%04d", idx),
				},
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("erro concorrente: %v", err)
	}
	if hits.Load() != workers {
		t.Fatalf("hits = %d, esperado %d", hits.Load(), workers)
	}
}
