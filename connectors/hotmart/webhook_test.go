package hotmart

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestVerifyAndParseWebhook covers constant-time X-HOTMART-HOTTOK validation,
// body size limits, all 16 documented v2.0.0 events, typed decoders, unknown
// event preservation, and HTTP request parsing.
func TestVerifyAndParseWebhook(t *testing.T) {
	hottok := NewSecret("my-hottok-123")
	validHeader := make(http.Header)
	validHeader.Set(DefaultWebhookHeader, "my-hottok-123")

	if err := VerifyWebhook(validHeader, hottok); err != nil {
		t.Fatalf("VerifyWebhook valid: %v", err)
	}
	customHeader := make(http.Header)
	customHeader.Set("X-Custom", "my-hottok-123")
	if err := VerifyWebhook(customHeader, hottok, WithWebhookHeader("X-Custom"), WithWebhookHeader(" "), nil); err != nil {
		t.Fatalf("VerifyWebhook custom header: %v", err)
	}
	if err := VerifyWebhook(validHeader, Secret{}); !errors.Is(err, ErrInvalidWebhookToken) {
		t.Fatalf("empty secret: %v", err)
	}
	if err := VerifyWebhook(nil, hottok); !errors.Is(err, ErrInvalidWebhookToken) {
		t.Fatalf("nil header: %v", err)
	}
	if err := VerifyWebhook(http.Header{}, hottok); !errors.Is(err, ErrInvalidWebhookToken) {
		t.Fatalf("missing header: %v", err)
	}
	wrongHeader := make(http.Header)
	wrongHeader.Set(DefaultWebhookHeader, "wrong")
	if err := VerifyWebhook(wrongHeader, hottok); !errors.Is(err, ErrInvalidWebhookToken) {
		t.Fatalf("wrong token: %v", err)
	}

	// Verify all 16 documented v2.0.0 event types + unknown event.
	events := []WebhookEventType{
		EventPurchaseApproved,
		EventPurchaseBilletPrinted,
		EventPurchaseCanceled,
		EventPurchaseChargeback,
		EventPurchaseComplete,
		EventPurchaseDelayed,
		EventPurchaseExpired,
		EventPurchaseProtest,
		EventPurchaseRefunded,
		EventSubscriptionCancellation,
		EventSwitchPlan,
		EventUpdateSubscriptionChargeDate,
		EventCartAbandonment,
		EventClubFirstAccess,
		EventClubModuleCompleted,
		EventOrderFulfillment,
		WebhookEventType("FUTURE_CUSTOM_EVENT"),
	}
	for _, et := range events {
		payload := []byte(`{"id":"uuid-1","creation_date":1700000000000,"event":"` + string(et) + `","version":"2.0.0","data":{"raw":true}}`)
		ev, err := ParseWebhook(payload, validHeader, hottok)
		if err != nil {
			t.Fatalf("ParseWebhook(%s): %v", et, err)
		}
		if ev.ID != "uuid-1" || ev.Event != et || ev.Version != "2.0.0" || len(ev.Data) == 0 {
			t.Fatalf("unexpected event for %s: %+v", et, ev)
		}
	}

	// Typed decoders for all 8 payload families.
	checkDecode := func(name, dataJSON string, fn func(WebhookEvent) error) {
		t.Helper()
		ev := WebhookEvent{ID: "id-1", Data: []byte(dataJSON)}
		if err := fn(ev); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	checkDecode("PurchaseData", `{"product":{"id":1,"name":"P"},"buyer":{"email":"a@b.c"},"purchase":{"transaction":"HP1","price":{"value":99.90,"currency_value":"BRL"}}}`, func(e WebhookEvent) error {
		d, err := e.PurchaseData()
		if err == nil && d.Purchase.Price.CurrencyValue != "BRL" {
			return errors.New("wrong currency_value")
		}
		return err
	})
	checkDecode("SubscriptionCancellationData", `{"cancellation_date":1700000000000,"subscriber":{"code":"S1"},"subscription":{"status":"CANCELED_BY_VENDOR"}}`, func(e WebhookEvent) error {
		d, err := e.SubscriptionCancellationData()
		if err == nil && d.Subscription.Status != SubscriptionStatusCanceledByVendor {
			return errors.New("wrong status")
		}
		return err
	})
	checkDecode("SwitchPlanData", `{"switch_plan_date":1700000000000,"plans":[{"id":1,"name":"Pro"}]}`, func(e WebhookEvent) error {
		_, err := e.SwitchPlanData()
		return err
	})
	checkDecode("UpdateChargeDateData", `{"subscriber":{"code":"S1"},"subscription":{"id":2,"date_next_charge":1700000000000}}`, func(e WebhookEvent) error {
		_, err := e.UpdateChargeDateData()
		return err
	})
	checkDecode("CartAbandonmentData", `{"product":{"id":1},"buyer":{"email":"a@b.c"},"offer":{"code":"o1"}}`, func(e WebhookEvent) error {
		_, err := e.CartAbandonmentData()
		return err
	})
	checkDecode("ClubFirstAccessData", `{"product":{"id":1},"user":{"email":"a@b.c"}}`, func(e WebhookEvent) error {
		_, err := e.ClubFirstAccessData()
		return err
	})
	checkDecode("ClubModuleCompletedData", `{"product":{"id":1},"user":{"email":"a@b.c"},"module":{"module_id":"m1"}}`, func(e WebhookEvent) error {
		_, err := e.ClubModuleCompletedData()
		return err
	})
	checkDecode("OrderFulfillmentData", `{"transaction":"HP1","price":{"value":50.00,"currency_value":"BRL"}}`, func(e WebhookEvent) error {
		_, err := e.OrderFulfillmentData()
		return err
	})

	// Empty and malformed data errors.
	if _, err := (WebhookEvent{}).PurchaseData(); err == nil {
		t.Fatal("expected error for empty data")
	}
	if _, err := (WebhookEvent{Data: []byte(`{invalid}`)}).PurchaseData(); err == nil {
		t.Fatal("expected error for invalid data")
	}

	// Size limit and invalid JSON on ParseWebhook.
	if _, err := ParseWebhook([]byte(`{}`), http.Header{}, hottok); !errors.Is(err, ErrInvalidWebhookToken) {
		t.Fatalf("expected invalid token, got %v", err)
	}
	if _, err := ParseWebhook([]byte(strings.Repeat("x", 64)), validHeader, hottok, WithWebhookMaxBytes(32), WithWebhookMaxBytes(0)); !errors.Is(err, ErrWebhookPayloadTooLarge) {
		t.Fatalf("expected ErrWebhookPayloadTooLarge, got %v", err)
	}
	if _, err := ParseWebhook([]byte(`{bad`), validHeader, hottok); err == nil {
		t.Fatal("expected decode error")
	}

	// ParseWebhookRequest.
	if _, err := ParseWebhookRequest(nil, hottok); err == nil {
		t.Fatal("expected error for nil request")
	}
	reqNoAuth := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", strings.NewReader(`{}`))
	if _, err := ParseWebhookRequest(reqNoAuth, hottok); !errors.Is(err, ErrInvalidWebhookToken) {
		t.Fatalf("expected invalid token, got %v", err)
	}
	reqNilBody := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", nil)
	reqNilBody.Body = nil
	reqNilBody.Header = validHeader.Clone()
	if _, err := ParseWebhookRequest(reqNilBody, hottok); err == nil {
		t.Fatal("expected error for nil body")
	}
	reqBig := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", strings.NewReader(strings.Repeat("a", 64)))
	reqBig.Header = validHeader.Clone()
	if _, err := ParseWebhookRequest(reqBig, hottok, WithWebhookMaxBytes(16)); !errors.Is(err, ErrWebhookPayloadTooLarge) {
		t.Fatalf("expected ErrWebhookPayloadTooLarge, got %v", err)
	}
	reqReadErr := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", io.NopCloser(errReader{err: errors.New("read failed")}))
	reqReadErr.Header = validHeader.Clone()
	if _, err := ParseWebhookRequest(reqReadErr, hottok); err == nil {
		t.Fatal("expected read error")
	}
	reqBadJSON := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", strings.NewReader(`{bad`))
	reqBadJSON.Header = validHeader.Clone()
	if _, err := ParseWebhookRequest(reqBadJSON, hottok); err == nil {
		t.Fatal("expected decode error")
	}
	reqOK := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/webhook", bytes.NewBufferString(`{"id":"evt-ok","event":"PURCHASE_APPROVED","version":"2.0.0","data":{}}`))
	reqOK.Header = validHeader.Clone()
	ev, err := ParseWebhookRequest(reqOK, hottok)
	if err != nil || ev.ID != "evt-ok" {
		t.Fatalf("ParseWebhookRequest ok: %+v, %v", ev, err)
	}
}

// errReader always returns err on Read.
type errReader struct {
	// err is the error returned by Read.
	err error
}

// Read returns 0, e.err.
func (e errReader) Read([]byte) (int, error) {
	return 0, e.err
}
