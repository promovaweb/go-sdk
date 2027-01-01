package todoist_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	"github.com/promovaweb/go-sdk/connectors/todoist/todoisttest"
)

// TestWebhookAll25EventsAndSecurity verifies HMAC-SHA256 base64 signature
// validation, X-Todoist-Delivery-ID extraction, bounded ReadAndParseWebhook,
// DecodeEventData, and all 25 official webhook event constants.
func TestWebhookAll25EventsAndSecurity(t *testing.T) {
	t.Parallel()

	allEvents := []todoist.WebhookEventName{
		todoist.WebhookEventItemAdded,
		todoist.WebhookEventItemUpdated,
		todoist.WebhookEventItemDeleted,
		todoist.WebhookEventItemCompleted,
		todoist.WebhookEventItemUncompleted,
		todoist.WebhookEventNoteAdded,
		todoist.WebhookEventNoteUpdated,
		todoist.WebhookEventNoteDeleted,
		todoist.WebhookEventProjectAdded,
		todoist.WebhookEventProjectUpdated,
		todoist.WebhookEventProjectDeleted,
		todoist.WebhookEventProjectArchived,
		todoist.WebhookEventProjectUnarchived,
		todoist.WebhookEventSectionAdded,
		todoist.WebhookEventSectionUpdated,
		todoist.WebhookEventSectionDeleted,
		todoist.WebhookEventSectionArchived,
		todoist.WebhookEventSectionUnarchived,
		todoist.WebhookEventLabelAdded,
		todoist.WebhookEventLabelUpdated,
		todoist.WebhookEventLabelDeleted,
		todoist.WebhookEventFilterAdded,
		todoist.WebhookEventFilterUpdated,
		todoist.WebhookEventFilterDeleted,
		todoist.WebhookEventReminderFired,
	}
	if len(allEvents) != 25 {
		t.Fatalf("expected 25 webhook events, got %d", len(allEvents))
	}

	secret := todoist.NewSecret("client_secret_wh_123456")
	payload := `{"event_name":"item:added","user_id":"123","version":"10","triggered_at":"2027-01-01T12:00:00Z","initiator":{"id":"123","email":"a@b.com","full_name":"Ana"},"event_data":{"id":"t1","content":"Ship SDK"}}`
	hdr := todoisttest.SignWebhook([]byte(payload), secret, "deliv-uuid-1")

	ev, err := todoist.ReadAndParseWebhook(strings.NewReader(payload), hdr, secret,
		todoist.WithWebhookMaxBytes(1<<20),
		todoist.WithWebhookHeader(todoist.DefaultWebhookHeader),
		nil,
	)
	if err != nil {
		t.Fatalf("ReadAndParseWebhook() error = %v", err)
	}
	if ev.DeliveryID != "deliv-uuid-1" || ev.EventName != todoist.WebhookEventItemAdded || ev.Initiator == nil || ev.Initiator.FullName != "Ana" {
		t.Fatalf("unexpected event: %+v", ev)
	}

	var task todoist.Task
	if err := ev.DecodeEventData(&task); err != nil || task.ID != "t1" {
		t.Fatalf("DecodeEventData() = (%+v, %v)", task, err)
	}
	if err := (todoist.WebhookEvent{}).DecodeEventData(&task); err == nil {
		t.Fatal("expected error decoding empty event_data")
	}

	// Oversized payload rejected with ErrWebhookPayloadTooLarge.
	if _, err := todoist.ReadAndParseWebhook(strings.NewReader(payload), hdr, secret, todoist.WithWebhookMaxBytes(10)); !errors.Is(err, todoist.ErrWebhookPayloadTooLarge) {
		t.Fatalf("oversized webhook error = %v, want ErrWebhookPayloadTooLarge", err)
	}
	// Nil reader rejected.
	if _, err := todoist.ReadAndParseWebhook(nil, hdr, secret); err == nil {
		t.Fatal("expected error for nil reader")
	}
	// Read error propagated.
	if _, err := todoist.ReadAndParseWebhook(failReader{}, hdr, secret); err == nil {
		t.Fatal("expected read error")
	}

	// Invalid signature cases.
	if err := todoist.VerifyWebhook([]byte(payload), hdr, todoist.Secret{}); !errors.Is(err, todoist.ErrInvalidSignature) {
		t.Fatalf("empty secret error = %v", err)
	}
	if err := todoist.VerifyWebhook([]byte(payload), nil, secret); !errors.Is(err, todoist.ErrInvalidSignature) {
		t.Fatalf("nil header error = %v", err)
	}
	if err := todoist.VerifyWebhook([]byte(payload), http.Header{}, secret); !errors.Is(err, todoist.ErrInvalidSignature) {
		t.Fatalf("missing header error = %v", err)
	}
	badB64 := make(http.Header)
	badB64.Set(todoist.DefaultWebhookHeader, "not-valid-base64!!!")
	if err := todoist.VerifyWebhook([]byte(payload), badB64, secret); !errors.Is(err, todoist.ErrInvalidSignature) {
		t.Fatalf("bad base64 error = %v", err)
	}
	wrongSig := todoisttest.SignWebhook([]byte(payload), todoist.NewSecret("wrong_secret_123456"), "d2")
	if _, err := todoist.ParseWebhook([]byte(payload), wrongSig, secret); !errors.Is(err, todoist.ErrInvalidSignature) {
		t.Fatalf("wrong secret error = %v", err)
	}

	// Valid signature over invalid JSON fails decoding.
	badJSON := []byte(`{bad`)
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write(badJSON)
	badJSONHdr := make(http.Header)
	badJSONHdr.Set(todoist.DefaultWebhookHeader, base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	if _, err := todoist.ParseWebhook(badJSON, badJSONHdr, secret); err == nil {
		t.Fatal("expected JSON decode error for malformed webhook payload")
	}
}

// failReader always returns an error on Read.
type failReader struct{}

// Read returns an I/O error.
func (failReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}
