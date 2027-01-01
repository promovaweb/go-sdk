package hotmart_test

import (
	"encoding/json"
	"reflect"
	"testing"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

// TestResourceExtraRoundTrip proves that every Hotmart API resource struct
// preserves unknown JSON fields in Extra across UnmarshalJSON -> MarshalJSON
// round-trips, treats JSON null as a no-op, handles empty Extra cleanly, and
// omits zero Secret fields via omitzero instead of emitting "[REDACTED]".
func TestResourceExtraRoundTrip(t *testing.T) {
	t.Parallel()

	resourceTypes := []reflect.Type{
		reflect.TypeFor[hotmart.ClubModule](),
		reflect.TypeFor[hotmart.ClubPageV2](),
		reflect.TypeFor[hotmart.ClubPageV1](),
		reflect.TypeFor[hotmart.ClubUser](),
		reflect.TypeFor[hotmart.Coupon](),
		reflect.TypeFor[hotmart.PaymentLink](),
		reflect.TypeFor[hotmart.Product](),
		reflect.TypeFor[hotmart.ProductOffer](),
		reflect.TypeFor[hotmart.ProductPlan](),
		reflect.TypeFor[hotmart.SalesHistoryItem](),
		reflect.TypeFor[hotmart.SalesSummaryItem](),
		reflect.TypeFor[hotmart.SalesUsersItem](),
		reflect.TypeFor[hotmart.SalesCommissionsItem](),
		reflect.TypeFor[hotmart.SalesPriceDetailsItem](),
		reflect.TypeFor[hotmart.SubscriptionItem](),
		reflect.TypeFor[hotmart.SubscriptionSummaryItem](),
		reflect.TypeFor[hotmart.SubscriptionTransactionItem](),
		reflect.TypeFor[hotmart.EventInfo](),
		reflect.TypeFor[hotmart.EventParticipant](),
		reflect.TypeFor[hotmart.UserProfile](),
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

	// Prove zero Token.AccessToken is omitted via omitzero instead of "[REDACTED]".
	zeroTok, err := json.Marshal(hotmart.Token{})
	if err != nil {
		t.Fatalf("Marshal(zero Token): %v", err)
	}
	if string(zeroTok) != "{}" {
		t.Fatalf("Marshal(zero Token) = %s, want {}", string(zeroTok))
	}
}
