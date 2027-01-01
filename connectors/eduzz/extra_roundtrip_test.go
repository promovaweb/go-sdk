package eduzz_test

import (
	"encoding/json"
	"reflect"
	"testing"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// TestResourceExtraRoundTrip proves that every Eduzz API and webhook resource
// struct preserves unknown JSON fields in Extra across UnmarshalJSON ->
// MarshalJSON round-trips, treats JSON null as a no-op, handles empty Extra
// cleanly, and lets known fields take precedence over duplicate keys in Extra.
func TestResourceExtraRoundTrip(t *testing.T) {
	t.Parallel()

	resourceTypes := []reflect.Type{
		reflect.TypeFor[eduzz.AccountUser](),
		reflect.TypeFor[eduzz.Sale](),
		reflect.TypeFor[eduzz.SalesSummary](),
		reflect.TypeFor[eduzz.ChargebackItem](),
		reflect.TypeFor[eduzz.Subscription](),
		reflect.TypeFor[eduzz.SubscriptionCustomer](),
		reflect.TypeFor[eduzz.SubscriptionInvoice](),
		reflect.TypeFor[eduzz.AdditionalCharge](),
		reflect.TypeFor[eduzz.BulkCancelResult](),
		reflect.TypeFor[eduzz.Product](),
		reflect.TypeFor[eduzz.ProductOffer](),
		reflect.TypeFor[eduzz.ProductCampaign](),
		reflect.TypeFor[eduzz.ProductPartner](),
		reflect.TypeFor[eduzz.ProductCoupon](),
		reflect.TypeFor[eduzz.Customer](),
		reflect.TypeFor[eduzz.Affiliate](),
		reflect.TypeFor[eduzz.FinancialStatementEntry](),
		reflect.TypeFor[eduzz.Transfer](),
		reflect.TypeFor[eduzz.FiscalDocument](),
		reflect.TypeFor[eduzz.WebhookSubscription](),
		reflect.TypeFor[eduzz.WebhookSubscriptionSummary](),
		reflect.TypeFor[eduzz.WebhookOrigin](),
		reflect.TypeFor[eduzz.WebhookSecret](),
		reflect.TypeFor[eduzz.WebhookEvent](),
		reflect.TypeFor[eduzz.WebhookMyEduzzProducer](),
		reflect.TypeFor[eduzz.WebhookMyEduzzData](),
		reflect.TypeFor[eduzz.SunCart](),
		reflect.TypeFor[eduzz.NutrorStudent](),
		reflect.TypeFor[eduzz.NutrorEnrollment](),
		reflect.TypeFor[eduzz.NutrorCourse](),
		reflect.TypeFor[eduzz.NutrorModule](),
		reflect.TypeFor[eduzz.NutrorLesson](),
		reflect.TypeFor[eduzz.NutrorComment](),
		reflect.TypeFor[eduzz.NutrorAnswer](),
		reflect.TypeFor[eduzz.AlpaclassTeam](),
		reflect.TypeFor[eduzz.AlpaclassStudent](),
		reflect.TypeFor[eduzz.AlpaclassEnrollment](),
		reflect.TypeFor[eduzz.AlpaclassDelivery](),
		reflect.TypeFor[eduzz.AlpaclassCourse](),
		reflect.TypeFor[eduzz.BlinketEvent](),
		reflect.TypeFor[eduzz.BlinketAttendanceTag](),
		reflect.TypeFor[eduzz.BlinketAttendance](),
		reflect.TypeFor[eduzz.HeyCampSpace](),
		reflect.TypeFor[eduzz.HeyCampInvitation](),
		reflect.TypeFor[eduzz.HeyCampMember](),
		reflect.TypeFor[eduzz.HeyCampMemberEngagement](),
		reflect.TypeFor[eduzz.HeyCampPost](),
		reflect.TypeFor[eduzz.HeyCampPostComments](),
		reflect.TypeFor[eduzz.SafeVideoMedia](),
	}

	const rawWithUnknown = `{"future_flag":true,"future_nested":{"k":"v"}}`

	for _, rt := range resourceTypes {
		t.Run(rt.Name(), func(t *testing.T) {
			t.Parallel()

			ptr := reflect.New(rt)
			if err := json.Unmarshal([]byte(rawWithUnknown), ptr.Interface()); err != nil {
				t.Fatalf("Unmarshal(rawWithUnknown) into %s: %v", rt.Name(), err)
			}

			extraVal := ptr.Elem().FieldByName("Extra")
			if !extraVal.IsValid() {
				t.Fatalf("%s missing Extra field", rt.Name())
			}
			extraMap, ok := extraVal.Interface().(map[string]json.RawMessage)
			if !ok || len(extraMap) != 2 {
				t.Fatalf("%s Extra = %v, want 2 keys", rt.Name(), extraMap)
			}

			encoded, err := json.Marshal(ptr.Elem().Interface())
			if err != nil {
				t.Fatalf("Marshal(%s with Extra): %v", rt.Name(), err)
			}
			var got map[string]any
			if err = json.Unmarshal(encoded, &got); err != nil {
				t.Fatalf("Unmarshal(encoded %s): %v", rt.Name(), err)
			}
			if got["future_flag"] != true {
				t.Fatalf("%s round-trip lost future_flag: %v", rt.Name(), got)
			}
			nested, ok := got["future_nested"].(map[string]any)
			if !ok || nested["k"] != "v" {
				t.Fatalf("%s round-trip lost future_nested: %v", rt.Name(), got)
			}

			// Null JSON leaves the struct untouched.
			if err = json.Unmarshal([]byte(`null`), ptr.Interface()); err != nil {
				t.Fatalf("Unmarshal(null) into %s: %v", rt.Name(), err)
			}

			// Empty Extra marshals cleanly.
			zeroVal := reflect.Zero(rt).Interface()
			if _, err = json.Marshal(zeroVal); err != nil {
				t.Fatalf("Marshal(zero %s): %v", rt.Name(), err)
			}

			// Invalid JSON returns an error.
			badPtr := reflect.New(rt)
			if err = json.Unmarshal([]byte(`"not-an-object"`), badPtr.Interface()); err == nil {
				t.Fatalf("Unmarshal(string) into %s = nil, want error", rt.Name())
			}
		})
	}

	// Known struct fields take precedence over duplicate keys in Extra.
	u := eduzz.AccountUser{
		ID:    "real_id",
		Name:  "Ana",
		Email: "ana@example.com",
		Extra: map[string]json.RawMessage{
			"id":     json.RawMessage(`"stale_extra_id"`),
			"custom": json.RawMessage(`"kept"`),
		},
	}
	b, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("Marshal AccountUser: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("Unmarshal AccountUser map: %v", err)
	}
	if m["id"] != "real_id" || m["custom"] != "kept" {
		t.Fatalf("precedence failed: %v", m)
	}
}
