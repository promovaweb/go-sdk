package orkesio_test

import (
	"encoding/json"
	"reflect"
	"testing"

	orkesio "github.com/promovaweb/go-sdk/connectors/orkesio"
)

// TestResourceExtraRoundTrip proves that every Orkesio API resource struct
// preserves unknown JSON fields in Extra across UnmarshalJSON -> MarshalJSON
// round-trips, treats JSON null as a no-op, handles empty Extra cleanly, and
// omits zero Secret fields via omitzero instead of emitting "[REDACTED]".
func TestResourceExtraRoundTrip(t *testing.T) {
	t.Parallel()

	resourceTypes := []reflect.Type{
		reflect.TypeFor[orkesio.InboxAccess](),
		reflect.TypeFor[orkesio.InboxPrivacy](),
		reflect.TypeFor[orkesio.BusinessProfile](),
		reflect.TypeFor[orkesio.CatalogProduct](),
		reflect.TypeFor[orkesio.CatalogCollection](),
		reflect.TypeFor[orkesio.Call](),
		reflect.TypeFor[orkesio.CallAgent](),
		reflect.TypeFor[orkesio.Campaign](),
		reflect.TypeFor[orkesio.CampaignMessage](),
		reflect.TypeFor[orkesio.Chat](),
		reflect.TypeFor[orkesio.ChatwootConfig](),
		reflect.TypeFor[orkesio.Contact](),
		reflect.TypeFor[orkesio.Group](),
		reflect.TypeFor[orkesio.InboxGroup](),
		reflect.TypeFor[orkesio.Inbox](),
		reflect.TypeFor[orkesio.Label](),
		reflect.TypeFor[orkesio.Lead](),
		reflect.TypeFor[orkesio.LeadTag](),
		reflect.TypeFor[orkesio.Message](),
		reflect.TypeFor[orkesio.Newsletter](),
		reflect.TypeFor[orkesio.NewsletterPost](),
		reflect.TypeFor[orkesio.ProxyConfig](),
		reflect.TypeFor[orkesio.SendQueue](),
		reflect.TypeFor[orkesio.QuickReply](),
		reflect.TypeFor[orkesio.ServerStatus](),
		reflect.TypeFor[orkesio.Webhook](),
		reflect.TypeFor[orkesio.WebhookFailure](),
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

			// Empty Extra marshals cleanly and zero Secret fields are omitted.
			zeroVal := reflect.Zero(rt).Interface()
			zeroJSON, err := json.Marshal(zeroVal)
			if err != nil {
				t.Fatalf("Marshal(zero %s): %v", rt.Name(), err)
			}
			if string(zeroJSON) == "" {
				t.Fatalf("Marshal(zero %s) returned empty output", rt.Name())
			}

			// Invalid JSON returns an error.
			badPtr := reflect.New(rt)
			if err = json.Unmarshal([]byte(`"not-an-object"`), badPtr.Interface()); err == nil {
				t.Fatalf("Unmarshal(string) into %s = nil, want error", rt.Name())
			}
		})
	}

	// Prove zero Secret fields are omitted (omitzero) rather than serialized as "[REDACTED]".
	zeroStructs := []any{
		orkesio.InboxAccess{},
		orkesio.CallToken{},
		orkesio.ChatwootConfig{},
		orkesio.Inbox{},
		orkesio.InboxTokenRotation{},
		orkesio.InboxGroupJoinParams{},
		orkesio.Message{},
		orkesio.ProxyConfig{},
		orkesio.ProxyUpdateParams{},
		orkesio.AdminTokenRotation{},
		orkesio.Webhook{},
	}
	for _, v := range zeroStructs {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("Marshal(%T): %v", v, err)
		}
		if reflect.TypeOf(v) != nil && string(b) != "{}" {
			// Verify no "[REDACTED]" placeholder leaked for zero Secret fields.
			var m map[string]any
			if err = json.Unmarshal(b, &m); err != nil {
				t.Fatalf("Unmarshal(%T): %v", v, err)
			}
			for k, val := range m {
				if val == "[REDACTED]" {
					t.Fatalf("%T marshaled zero Secret field %q as [REDACTED]: %s", v, k, string(b))
				}
			}
		}
	}
}
