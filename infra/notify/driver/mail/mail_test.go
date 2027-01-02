package notifymail_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/infra/mail"
	"github.com/promovaweb/go-sdk/infra/notify"
	notifymail "github.com/promovaweb/go-sdk/infra/notify/driver/mail"
)

func TestNewValidation(t *testing.T) {
	t.Parallel()

	if _, err := notifymail.New(notifymail.Config{From: "noreply@acme.com"}); !errors.Is(err, notifymail.ErrNilMailer) {
		t.Fatalf("expected ErrNilMailer, got %v", err)
	}

	mailer := mail.NewMemoryMailer()
	if _, err := notifymail.New(notifymail.Config{Mailer: mailer}); !errors.Is(err, notifymail.ErrMissingFrom) {
		t.Fatalf("expected ErrMissingFrom, got %v", err)
	}

	ch, err := notifymail.New(notifymail.Config{
		Mailer: mailer,
		From:   "noreply@acme.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch.Name() != "mail" {
		t.Fatalf("expected default name %q, got %q", "mail", ch.Name())
	}

	custom, err := notifymail.New(notifymail.Config{
		Mailer: mailer,
		From:   "noreply@acme.com",
		Name:   "email-transacional",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if custom.Name() != "email-transacional" {
		t.Fatalf("expected custom name %q, got %q", "email-transacional", custom.Name())
	}
}

func TestSendRecipientEmailAndSafeHTML(t *testing.T) {
	t.Parallel()

	mailer := mail.NewMemoryMailer()
	ch, err := notifymail.New(notifymail.Config{
		Mailer:        mailer,
		From:          "noreply@acme.com",
		SubjectPrefix: "[ACME]",
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	err = ch.Send(
		context.Background(),
		notify.Recipient{ID: "usr_1", Email: "ana@acme.com"},
		notify.Notification{
			Subject: "Alerta <critico>",
			Body:    "Linha 1\n<script>alert(1)</script>",
		},
	)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	msg, ok := mailer.Last()
	if !ok {
		t.Fatal("expected message in MemoryMailer")
	}
	if msg.From != "noreply@acme.com" {
		t.Fatalf("unexpected From: %q", msg.From)
	}
	if len(msg.To) != 1 || msg.To[0] != "ana@acme.com" {
		t.Fatalf("unexpected To: %v", msg.To)
	}
	if msg.Subject != "[ACME] Alerta <critico>" {
		t.Fatalf("unexpected Subject: %q", msg.Subject)
	}
	if msg.Text != "Linha 1\n<script>alert(1)</script>" {
		t.Fatalf("unexpected Text: %q", msg.Text)
	}
	if strings.Contains(msg.HTML, "<script>") {
		t.Fatalf("expected HTML to escape script tags, got %q", msg.HTML)
	}
	if !strings.Contains(msg.HTML, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("expected escaped script in HTML, got %q", msg.HTML)
	}
	if !strings.Contains(msg.HTML, "Linha 1<br>") {
		t.Fatalf("expected newline converted to <br> in HTML, got %q", msg.HTML)
	}
}

func TestSendMetadataEmailPrecedence(t *testing.T) {
	t.Parallel()

	mailer := mail.NewMemoryMailer()
	ch, err := notifymail.New(notifymail.Config{
		Mailer:    mailer,
		From:      "noreply@acme.com",
		DefaultTo: []string{"fallback@acme.com"},
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	err = ch.Send(
		context.Background(),
		notify.Recipient{Email: "recipient@acme.com"},
		notify.Notification{
			Subject: "Override",
			Body:    "Usando metadata",
			Metadata: map[string]string{
				"email": "meta1@acme.com, meta2@acme.com",
			},
		},
	)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	msg, ok := mailer.Last()
	if !ok {
		t.Fatal("expected message")
	}
	if len(msg.To) != 2 || msg.To[0] != "meta1@acme.com" || msg.To[1] != "meta2@acme.com" {
		t.Fatalf("expected metadata emails, got %v", msg.To)
	}
}

func TestSendDefaultToFallback(t *testing.T) {
	t.Parallel()

	mailer := mail.NewMemoryMailer()
	ch, err := notifymail.New(notifymail.Config{
		Mailer:    mailer,
		From:      "noreply@acme.com",
		DefaultTo: []string{"ops@acme.com", "alerts@acme.com"},
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	err = ch.Send(
		context.Background(),
		notify.Recipient{ID: "usr_no_email"},
		notify.Notification{
			Subject: "Fallback",
			Body:    "Enviado para DefaultTo",
		},
	)
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	msg, ok := mailer.Last()
	if !ok {
		t.Fatal("expected message")
	}
	if len(msg.To) != 2 || msg.To[0] != "ops@acme.com" || msg.To[1] != "alerts@acme.com" {
		t.Fatalf("unexpected DefaultTo recipients: %v", msg.To)
	}
}

func TestSendNoRecipientsError(t *testing.T) {
	t.Parallel()

	mailer := mail.NewMemoryMailer()
	ch, err := notifymail.New(notifymail.Config{
		Mailer: mailer,
		From:   "noreply@acme.com",
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	err = ch.Send(
		context.Background(),
		notify.Recipient{ID: "usr_empty"},
		notify.Notification{
			Subject: "Sem destino",
			Body:    "Deve falhar",
		},
	)
	if !errors.Is(err, notifymail.ErrNoRecipients) {
		t.Fatalf("expected ErrNoRecipients, got %v", err)
	}
	if len(mailer.Messages()) != 0 {
		t.Fatalf("expected no messages sent, got %d", len(mailer.Messages()))
	}
}

func TestRouterIntegration(t *testing.T) {
	t.Parallel()

	mailer := mail.NewMemoryMailer()
	ch, err := notifymail.New(notifymail.Config{
		Mailer:        mailer,
		From:          "noreply@acme.com",
		SubjectPrefix: "[Billing]",
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	store := notify.NewMemoryStore()
	router, err := notify.NewRouter(ch)
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}
	router.WithStore(store)

	report, err := router.Dispatch(
		context.Background(),
		notify.Recipient{
			ID:       "usr_42",
			TenantID: "acme",
			Name:     "Ana Silva",
			Email:    "ana@acme.com",
		},
		notify.Notification{
			ID:       "ntf_42",
			Category: "billing",
			Subject:  "Fatura paga",
			Body:     "Pagamento confirmado com sucesso.",
			Severity: notify.SeveritySuccess,
		},
	)
	if err != nil {
		t.Fatalf("Dispatch failed: %v", err)
	}
	if !report.AllSucceeded() {
		t.Fatalf("expected all channels to succeed, got succeeded=%d failed=%d", report.Succeeded(), report.Failed())
	}

	msgs := mailer.Messages()
	if len(msgs) != 1 {
		t.Fatalf("expected 1 email, got %d", len(msgs))
	}
	if msgs[0].Subject != "[Billing] Fatura paga" {
		t.Fatalf("unexpected subject: %q", msgs[0].Subject)
	}

	unread, err := router.UnreadCount(context.Background(), "acme", "usr_42")
	if err != nil {
		t.Fatalf("UnreadCount failed: %v", err)
	}
	if unread != 1 {
		t.Fatalf("expected 1 unread notification, got %d", unread)
	}
}

func TestConcurrentDispatchRace(t *testing.T) {
	t.Parallel()

	mailer := mail.NewMemoryMailer()
	ch, err := notifymail.New(notifymail.Config{
		Mailer:        mailer,
		From:          "noreply@acme.com",
		DefaultTo:     []string{"fallback@acme.com"},
		SubjectPrefix: "[Race]",
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	router, err := notify.NewRouter(ch)
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}

	const workers = 32
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_, err := router.Dispatch(
				context.Background(),
				notify.Recipient{
					ID:    fmt.Sprintf("usr_%d", id),
					Email: fmt.Sprintf("user%d@acme.com", id),
				},
				notify.Notification{
					Subject: fmt.Sprintf("Evento %d", id),
					Body:    fmt.Sprintf("Corpo do evento %d", id),
				},
			)
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent dispatch failed: %v", err)
	}

	if got := len(mailer.Messages()); got != workers {
		t.Fatalf("expected %d emails, got %d", workers, got)
	}
}
