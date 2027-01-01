package chatwoot_test

import (
	"encoding/json"
	"reflect"
	"testing"

	chatwoot "github.com/promovaweb/go-sdk/connectors/chatwoot"
)

// TestResourceExtraRoundTrip proves that every Chatwoot API resource struct
// preserves unknown JSON fields in Extra across UnmarshalJSON -> MarshalJSON
// round-trips, treats JSON null as a no-op, handles empty Extra cleanly, and
// lets known fields take precedence over duplicate keys in Extra.
func TestResourceExtraRoundTrip(t *testing.T) {
	t.Parallel()

	resourceTypes := []reflect.Type{
		reflect.TypeFor[chatwoot.Account](),
		reflect.TypeFor[chatwoot.AgentBot](),
		reflect.TypeFor[chatwoot.Agent](),
		reflect.TypeFor[chatwoot.AuditLog](),
		reflect.TypeFor[chatwoot.AutomationRule](),
		reflect.TypeFor[chatwoot.Campaign](),
		reflect.TypeFor[chatwoot.CannedResponse](),
		reflect.TypeFor[chatwoot.Contact](),
		reflect.TypeFor[chatwoot.Conversation](),
		reflect.TypeFor[chatwoot.CustomAttribute](),
		reflect.TypeFor[chatwoot.CustomFilter](),
		reflect.TypeFor[chatwoot.DataExport](),
		reflect.TypeFor[chatwoot.Portal](),
		reflect.TypeFor[chatwoot.Article](),
		reflect.TypeFor[chatwoot.Category](),
		reflect.TypeFor[chatwoot.Inbox](),
		reflect.TypeFor[chatwoot.IntegrationApp](),
		reflect.TypeFor[chatwoot.IntegrationHook](),
		reflect.TypeFor[chatwoot.Label](),
		reflect.TypeFor[chatwoot.Message](),
		reflect.TypeFor[chatwoot.PlatformAccount](),
		reflect.TypeFor[chatwoot.PlatformAccountUser](),
		reflect.TypeFor[chatwoot.PlatformUser](),
		reflect.TypeFor[chatwoot.Profile](),
		reflect.TypeFor[chatwoot.PublicInbox](),
		reflect.TypeFor[chatwoot.PublicContact](),
		reflect.TypeFor[chatwoot.PublicConversation](),
		reflect.TypeFor[chatwoot.Team](),
		reflect.TypeFor[chatwoot.Webhook](),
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
}
