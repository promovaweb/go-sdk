package brevotest_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
	"github.com/promovaweb/go-sdk/connectors/brevo/brevotest"
)

// TestServerContactsAndEmail verifies the fake server's built-in account,
// contact, transactional email idempotency, authentication, and custom handler
// behaviors.
func TestServerContactsAndEmail(t *testing.T) {
	t.Parallel()

	srv := brevotest.NewServer(t,
		brevotest.WithAPIKey("custom-api-key"),
		brevotest.WithPartnerKey("custom-partner-key"),
		nil,
	)
	client := srv.Client(t)
	ctx := context.Background()

	// Account GET succeeds.
	acc, _, err := client.Account.Get(ctx)
	if err != nil {
		t.Fatalf("Account.Get: %v", err)
	}
	if acc.Email != "account@brevo.example" {
		t.Fatalf("got email %q", acc.Email)
	}

	// Send transactional email with and without idempotencyKey.
	r1, _, err := client.TransactionalEmails.Send(ctx, brevo.SendEmailParams{
		IdempotencyKey: "key-123",
		Subject:        "Hello",
	})
	if err != nil || r1.MessageID == "" {
		t.Fatalf("Send 1: %v, %+v", err, r1)
	}
	r2, _, err := client.TransactionalEmails.Send(ctx, brevo.SendEmailParams{
		IdempotencyKey: "key-123",
		Subject:        "Hello",
	})
	if err != nil || r2.MessageID != r1.MessageID {
		t.Fatalf("Send 2 expected same messageId %q, got %q (err=%v)", r1.MessageID, r2.MessageID, err)
	}
	r3, _, err := client.TransactionalEmails.Send(ctx, brevo.SendEmailParams{
		Subject: "No key",
	})
	if err != nil || r3.MessageID == "" || r3.MessageID == r1.MessageID {
		t.Fatalf("Send 3 expected fresh messageId, got %q (err=%v)", r3.MessageID, err)
	}

	// Create, list, get by ID and email, and delete contact.
	created, _, err := client.Contacts.Create(ctx, brevo.CreateContactParams{
		Email: "ada@brevo.example",
	})
	if err != nil || created.ID == 0 {
		t.Fatalf("Contacts.Create: %v, %+v", err, created)
	}
	list, _, err := client.Contacts.List(ctx, nil)
	if err != nil || list.Count != 1 {
		t.Fatalf("Contacts.List: %v, %+v", err, list)
	}
	gotByID, _, err := client.Contacts.Get(ctx, brevo.ContactID(created.ID), nil)
	if err != nil || gotByID.Email != "ada@brevo.example" {
		t.Fatalf("Contacts.Get by ID: %v, %+v", err, gotByID)
	}
	gotByEmail, _, err := client.Contacts.Get(ctx, brevo.ContactEmail("ada@brevo.example"), nil)
	if err != nil || gotByEmail.ID != created.ID {
		t.Fatalf("Contacts.Get by email: %v, %+v", err, gotByEmail)
	}
	if _, delErr := client.Contacts.Delete(ctx, brevo.ContactID(created.ID), nil); delErr != nil {
		t.Fatalf("Contacts.Delete: %v", delErr)
	}
	if _, _, getErr := client.Contacts.Get(ctx, brevo.ContactID(created.ID), nil); !errors.Is(getErr, brevo.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", getErr)
	}

	// Bad request on empty contact email.
	if _, _, createErr := client.Contacts.Create(ctx, brevo.CreateContactParams{}); !errors.Is(createErr, brevo.ErrBadRequest) {
		t.Fatalf("expected ErrBadRequest, got %v", createErr)
	}

	// Method not allowed on PUT /contacts/{id}.
	c2, _, _ := client.Contacts.Create(ctx, brevo.CreateContactParams{Email: "grace@brevo.example"})
	if _, updErr := client.Contacts.Update(ctx, brevo.ContactID(c2.ID), brevo.UpdateContactParams{}, nil); updErr == nil {
		t.Fatal("expected method not allowed error")
	}

	// Unknown route returns 404.
	if _, _, nfErr := client.Senders.List(ctx, nil); !errors.Is(nfErr, brevo.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on unhandled route, got %v", nfErr)
	}

	// Custom handler override.
	srv.Handle(http.MethodGet, "/senders", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"senders":[]}`))
	})
	if _, _, customErr := client.Senders.List(ctx, nil); customErr != nil {
		t.Fatalf("custom handler failed: %v", customErr)
	}

	// Unauthorized requests fail cleanly.
	badClient, err := brevo.NewClient(
		brevo.WithBaseURL(srv.URL()),
		brevo.WithAPIKey(brevo.NewSecret("wrong-key")),
		brevo.WithRetry(brevo.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, _, unauthErr := badClient.Account.Get(ctx); !errors.Is(unauthErr, brevo.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", unauthErr)
	}
	if _, _, corpErr := badClient.MasterAccount.Get(ctx); !errors.Is(corpErr, brevo.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized on corporate route, got %v", corpErr)
	}

	// Malformed JSON to /smtp/email returns 400.
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL()+"/smtp/email", http.NoBody)
	req.Header.Set("api-key", "custom-api-key")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("raw POST /smtp/email: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	// Recorded requests are populated.
	if len(srv.Requests()) == 0 {
		t.Fatal("expected recorded requests")
	}
}

// TestWebhookHelpers verifies BearerHeader and BasicHeader work with
// brevo.VerifyWebhook.
func TestWebhookHelpers(t *testing.T) {
	t.Parallel()

	tok := brevo.NewSecret("wh-bearer-secret")
	if err := brevo.VerifyWebhook(brevotest.BearerHeader(tok), brevo.WithWebhookBearerToken(tok)); err != nil {
		t.Fatalf("BearerHeader verify: %v", err)
	}
	pass := brevo.NewSecret("wh-basic-pass")
	if err := brevo.VerifyWebhook(brevotest.BasicHeader("brevo", pass), brevo.WithWebhookBasicAuth("brevo", pass)); err != nil {
		t.Fatalf("BasicHeader verify: %v", err)
	}
}
