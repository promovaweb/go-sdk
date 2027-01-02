package notify_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func TestNotificationValidate(t *testing.T) {
	tests := []struct {
		name    string
		notif   notify.Notification
		wantErr bool
	}{
		{
			name:    "empty subject and body",
			notif:   notify.Notification{},
			wantErr: true,
		},
		{
			name:    "whitespace only",
			notif:   notify.Notification{Subject: "   ", Body: "\t\n"},
			wantErr: true,
		},
		{
			name:    "valid body only",
			notif:   notify.Notification{Body: "Deploy completed"},
			wantErr: false,
		},
		{
			name:    "valid subject and level",
			notif:   notify.Notification{Subject: "Alert", Body: "CPU high", Level: notify.LevelWarning},
			wantErr: false,
		},
		{
			name:    "invalid level",
			notif:   notify.Notification{Subject: "Alert", Body: "CPU high", Level: notify.Level("critical")},
			wantErr: true,
		},
		{
			name:    "empty channel name in list",
			notif:   notify.Notification{Body: "Hello", Channels: []string{"email", "  "}},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.notif.Validate()
			if tc.wantErr && !errors.Is(err, notify.ErrInvalidNotification) {
				t.Fatalf("expected ErrInvalidNotification, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}

func TestMemoryChannel(t *testing.T) {
	ch := notify.NewMemoryChannel("email")
	if ch.Name() != "email" {
		t.Fatalf("expected name email, got %q", ch.Name())
	}

	rec := notify.Recipient{
		ID:      "usr_1",
		Email:   "ana@acme.com",
		Address: map[string]string{"slack": "@ana"},
	}
	n := notify.Notification{
		ID:       "ntf_1",
		Subject:  "Welcome",
		Body:     "Hello Ana",
		Metadata: map[string]string{"env": "prod"},
	}

	if err := ch.Send(t.Context(), rec, n); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Mutate caller maps to ensure defensive cloning.
	rec.Address["slack"] = "@mutated"
	n.Metadata["env"] = "mutated"

	deliveries := ch.Deliveries()
	if len(deliveries) != 1 {
		t.Fatalf("expected 1 delivery, got %d", len(deliveries))
	}
	if deliveries[0].Recipient.Address["slack"] != "@ana" {
		t.Fatalf("recipient address was mutated: %v", deliveries[0].Recipient.Address)
	}
	if deliveries[0].Notification.Metadata["env"] != "prod" {
		t.Fatalf("notification metadata was mutated: %v", deliveries[0].Notification.Metadata)
	}

	boom := errors.New("smtp down")
	ch.SetError(boom)
	if err := ch.Send(t.Context(), rec, n); !errors.Is(err, boom) {
		t.Fatalf("expected boom error, got %v", err)
	}

	ch.Reset()
	if len(ch.Deliveries()) != 0 {
		t.Fatalf("expected 0 deliveries after Reset, got %d", len(ch.Deliveries()))
	}
}

func TestFuncChannel(t *testing.T) {
	var called bool
	ch := notify.NewFuncChannel("discord", func(ctx context.Context, r notify.Recipient, n notify.Notification) error {
		called = true
		if r.ID != "usr_42" || n.Body != "Build green" {
			t.Errorf("unexpected payload: %+v %+v", r, n)
		}
		return nil
	})

	if err := ch.Send(t.Context(), notify.Recipient{ID: "usr_42"}, notify.Notification{Body: "Build green"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("expected FuncChannel callback to be invoked")
	}

	nilCh := notify.NewFuncChannel("broken", nil)
	if err := nilCh.Send(t.Context(), notify.Recipient{}, notify.Notification{Body: "x"}); !errors.Is(err, notify.ErrInvalidChannel) {
		t.Fatalf("expected ErrInvalidChannel for nil func, got %v", err)
	}
}

func TestWebhookChannel(t *testing.T) {
	var gotHeader string
	var gotPayload notify.WebhookPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		gotHeader = r.Header.Get("X-Webhook-Token")
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Errorf("decode payload: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	ch, err := notify.NewWebhookChannel(
		"ops-webhook",
		srv.URL,
		notify.WithHTTPClient(srv.Client()),
		notify.WithHeader("X-Webhook-Token", "secret-123"),
	)
	if err != nil {
		t.Fatalf("NewWebhookChannel failed: %v", err)
	}

	err = ch.Send(
		t.Context(),
		notify.Recipient{ID: "usr_9", TenantID: "acme"},
		notify.Notification{ID: "ntf_9", Subject: "Deploy", Body: "v0.8.0 live", Level: notify.LevelSuccess},
	)
	if err != nil {
		t.Fatalf("WebhookChannel.Send failed: %v", err)
	}
	if gotHeader != "secret-123" {
		t.Fatalf("expected header secret-123, got %q", gotHeader)
	}
	if gotPayload.Channel != "ops-webhook" || gotPayload.Notification.ID != "ntf_9" || gotPayload.Recipient.TenantID != "acme" {
		t.Fatalf("unexpected webhook payload: %+v", gotPayload)
	}

	// Non-2xx status must return error.
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer failSrv.Close()

	failCh, err := notify.NewWebhookChannel("fail-hook", failSrv.URL, notify.WithHTTPClient(failSrv.Client()))
	if err != nil {
		t.Fatalf("NewWebhookChannel failed: %v", err)
	}
	if err := failCh.Send(t.Context(), notify.Recipient{}, notify.Notification{Body: "ping"}); err == nil {
		t.Fatal("expected error for HTTP 502, got nil")
	}
}

func TestRouterDispatchSuccessAndPartialFailure(t *testing.T) {
	emailCh := notify.NewMemoryChannel("email")
	whatsCh := notify.NewMemoryChannel("whatsapp")
	slackCh := notify.NewMemoryChannel("slack")

	router, err := notify.NewRouter(emailCh, whatsCh, slackCh)
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}

	if got := router.Channels(); !slices.Equal(got, []string{"email", "whatsapp", "slack"}) {
		t.Fatalf("unexpected channels order: %v", got)
	}

	// 1) Full success across all registered channels (n.Channels empty).
	report, err := router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "usr_1", Email: "ana@acme.com"},
		notify.Notification{ID: "ntf_all", Subject: "Notice", Body: "All systems operational"},
	)
	if err != nil {
		t.Fatalf("expected full success, got %v", err)
	}
	if !report.AllSucceeded() || report.Succeeded() != 3 || report.Failed() != 0 {
		t.Fatalf("unexpected report: %+v", report)
	}

	// 2) Partial failure: whatsapp fails, email and slack still receive the notification.
	whatsErr := errors.New("gateway timeout")
	whatsCh.SetError(whatsErr)

	report, err = router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "usr_2"},
		notify.Notification{
			ID:       "ntf_partial",
			Body:     "Invoice overdue",
			Level:    notify.LevelWarning,
			Channels: []string{"email", "whatsapp", "slack"},
		},
	)
	if !errors.Is(err, whatsErr) {
		t.Fatalf("expected aggregated error to wrap whatsErr, got %v", err)
	}
	if report.AllSucceeded() || report.Succeeded() != 2 || report.Failed() != 1 {
		t.Fatalf("unexpected partial report: %+v", report)
	}
	if len(emailCh.Deliveries()) != 2 || len(slackCh.Deliveries()) != 2 {
		t.Fatalf("expected email and slack to receive 2 deliveries each")
	}
}

func TestRouterUnknownChannelAndCancellation(t *testing.T) {
	emailCh := notify.NewMemoryChannel("email")
	router, err := notify.NewRouter(emailCh)
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}

	// Unknown channel should return ErrUnknownChannel while still delivering to valid channels.
	report, err := router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "usr_1"},
		notify.Notification{Body: "Hello", Channels: []string{"sms", "email"}},
	)
	if !errors.Is(err, notify.ErrUnknownChannel) {
		t.Fatalf("expected ErrUnknownChannel, got %v", err)
	}
	if report.Succeeded() != 1 || report.Failed() != 1 {
		t.Fatalf("expected 1 success and 1 failure, got %+v", report)
	}

	// Context cancellation.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	report, err = router.Dispatch(ctx, notify.Recipient{ID: "usr_1"}, notify.Notification{Body: "Canceled"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if report.Failed() != 1 {
		t.Fatalf("expected 1 failed result on canceled context, got %+v", report)
	}
}

func TestRouterConcurrentDispatch(t *testing.T) {
	mem := notify.NewMemoryChannel("memory")
	router, err := notify.NewRouter(mem)
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}

	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			_, dispatchErr := router.Dispatch(
				t.Context(),
				notify.Recipient{ID: "usr_concurrent"},
				notify.Notification{Body: "Concurrent ping"},
			)
			if dispatchErr != nil {
				t.Errorf("concurrent dispatch error: %v", dispatchErr)
			}
		}()
	}
	wg.Wait()

	if got := len(mem.Deliveries()); got != workers {
		t.Fatalf("expected %d deliveries, got %d", workers, got)
	}
}
