package n8n_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
)

// TestResourceExtraRoundTrip proves that every n8n API resource struct
// preserves unknown JSON fields in Extra across UnmarshalJSON -> MarshalJSON
// round-trips, treats JSON null as a no-op, handles empty Extra cleanly, and
// lets known fields take precedence over duplicate keys in Extra.
func TestResourceExtraRoundTrip(t *testing.T) {
	t.Parallel()

	resourceTypes := []reflect.Type{
		reflect.TypeFor[n8n.Workflow](),
		reflect.TypeFor[n8n.WorkflowNode](),
		reflect.TypeFor[n8n.WorkflowSettings](),
		reflect.TypeFor[n8n.Execution](),
		reflect.TypeFor[n8n.Credential](),
		reflect.TypeFor[n8n.DataTable](),
		reflect.TypeFor[n8n.DataTableColumn](),
		reflect.TypeFor[n8n.User](),
		reflect.TypeFor[n8n.Project](),
		reflect.TypeFor[n8n.Folder](),
		reflect.TypeFor[n8n.Tag](),
		reflect.TypeFor[n8n.Variable](),
		reflect.TypeFor[n8n.CommunityPackage](),
		reflect.TypeFor[n8n.Agent](),
		reflect.TypeFor[n8n.AgentVersion](),
		reflect.TypeFor[n8n.Skill](),
		reflect.TypeFor[n8n.AIPreference](),
		reflect.TypeFor[n8n.ExecutionLimitPolicy](),
		reflect.TypeFor[n8n.PolicyEffective](),
		reflect.TypeFor[n8n.PolicyDocument](),
		reflect.TypeFor[n8n.RateLimitSettings](),
		reflect.TypeFor[n8n.SecurityPolicy](),
		reflect.TypeFor[n8n.Role](),
		reflect.TypeFor[n8n.RoleMappingRule](),
		reflect.TypeFor[n8n.PromotionProvider](),
		reflect.TypeFor[n8n.PromotionEnvironment](),
		reflect.TypeFor[n8n.PromotionReview](),
		reflect.TypeFor[n8n.PromotionSettings](),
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

// TestExtraKnownFieldPrecedence proves that a known struct field wins over a
// duplicate key placed in Extra during MarshalJSON.
func TestExtraKnownFieldPrecedence(t *testing.T) {
	t.Parallel()

	tag := n8n.Tag{
		ID:   "t1",
		Name: "real-name",
		Extra: map[string]json.RawMessage{
			"name":        json.RawMessage(`"stale-extra"`),
			"future_meta": json.RawMessage(`"kept"`),
		},
	}

	b, err := json.Marshal(tag)
	if err != nil {
		t.Fatalf("Marshal(Tag): %v", err)
	}
	var got map[string]any
	if err = json.Unmarshal(b, &got); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got["name"] != "real-name" {
		t.Fatalf("name = %v, want real-name", got["name"])
	}
	if got["future_meta"] != "kept" {
		t.Fatalf("future_meta = %v, want kept", got["future_meta"])
	}
}

// TestWorkflowGetPutPreservesExtra proves an end-to-end GET -> PUT round-trip
// keeps unknown root fields in Workflow.Extra without sending them in the
// closed root PUT payload, while preserving and sending back unknown fields in
// WorkflowNode.Extra and WorkflowSettings.Extra.
func TestWorkflowGetPutPreservesExtra(t *testing.T) {
	t.Parallel()

	var putBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/workflows/wf-1":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":          "wf-1",
				"name":        "Billing",
				"active":      true,
				"createdAt":   "2027-01-01T00:00:00Z",
				"updatedAt":   "2027-01-01T00:00:00Z",
				"futureField": map[string]any{"version": 2},
				"nodes": []any{
					map[string]any{
						"id":              "n1",
						"name":            "Start",
						"type":            "n8n-nodes-base.manualTrigger",
						"typeVersion":     1,
						"position":        []any{100, 200},
						"createdAt":       "2027-01-01T00:00:00Z",
						"futureNodeField": "keep-me",
					},
				},
				"connections": map[string]any{},
				"settings": map[string]any{
					"executionOrder":     "v1",
					"futureSettingField": true,
				},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/workflows/wf-1":
			if err := json.NewDecoder(r.Body).Decode(&putBody); err != nil {
				t.Errorf("decode PUT body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(putBody)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	client, err := n8n.NewClient(n8n.WithAPIKey(n8n.NewSecret("test-key")), n8n.WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	wf, _, err := client.Workflows.Get(context.Background(), "wf-1", nil)
	if err != nil {
		t.Fatalf("Workflows.Get: %v", err)
	}
	if len(wf.Extra) != 1 {
		t.Fatalf("wf.Extra = %v, want 1 unknown root field", wf.Extra)
	}

	wf.Name = "Billing v2"
	updated, _, err := client.Workflows.Update(context.Background(), "wf-1", *wf)
	if err != nil {
		t.Fatalf("Workflows.Update: %v", err)
	}
	if updated.Name != "Billing v2" {
		t.Fatalf("updated.Name = %q, want Billing v2", updated.Name)
	}
	if _, leaked := putBody["futureField"]; leaked {
		t.Fatalf("PUT root body must omit Workflow.Extra (additionalProperties: false): %v", putBody)
	}
	for _, ro := range []string{"id", "active", "createdAt", "updatedAt"} {
		if _, leaked := putBody[ro]; leaked {
			t.Fatalf("PUT root body leaked readOnly field %q: %v", ro, putBody)
		}
	}
	nodes, _ := putBody["nodes"].([]any)
	node0, _ := nodes[0].(map[string]any)
	if node0["futureNodeField"] != "keep-me" {
		t.Fatalf("PUT node lost futureNodeField: %v", node0)
	}
	if _, leaked := node0["createdAt"]; leaked {
		t.Fatalf("PUT node leaked readOnly createdAt: %v", node0)
	}
	settings, _ := putBody["settings"].(map[string]any)
	if settings["futureSettingField"] != true {
		t.Fatalf("PUT settings lost futureSettingField: %v", settings)
	}
}
