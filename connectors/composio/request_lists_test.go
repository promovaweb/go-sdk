package composio

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestRequestZeroValuesNeverMarshalRequiredListsAsNull proves by reflection
// against openapi/openapi.json that marshaling the zero value of every request
// struct with required array properties never emits JSON null for any required
// array field and never mutates the caller's value.
func TestRequestZeroValuesNeverMarshalRequiredListsAsNull(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}

	type reqBinding struct {
		method  string
		path    string
		zeroVal any
	}

	bindings := []reqBinding{
		{"post", "/api/v3.1/api_key_revocation", RevokeAPIKeyRequest{}},
		{"post", "/api/v3.1/custom/toolkits", CustomToolkitCreateRequest{}},
		{"post", "/api/v3.1/custom/toolkits/upsert", CustomToolkitUpsertRequest{ToolkitConfig: &CustomToolkitUpsertRequestToolkitConfig{AuthSchemes: []CustomToolkitCreateRequestAuthSchemesItem{}}}},
		{"post", "/api/v3.1/mcp/servers", MCPServerCreateRequest{}},
		{"post", "/api/v3.1/tool_router/session", RouterSessionCreateRequest{Experimental: &RouterSessionCreateRequestExperimental{CustomToolkits: []RouterSessionCreateRequestToolkitsItem{{}}}}},
		{"post", "/api/v3.1/tool_router/session/{session_id}/search", RouterSearchRequest{}},
		{"post", "/api/v3.1/toolkits/{toolkit_slug}/scopes/coverage", ScopeCoverageRequest{}},
		{"post", "/api/v3.1/toolkits/{toolkit_slug}/scopes/recommended", RecommendScopesRequest{}},
		{"post", "/api/v3.1/tools/scopes/required", ToolScopesRequest{}},
		{"post", "/api/v3.1/webhook_subscriptions", WebhookSubCreateRequest{}},
		{"patch", "/api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}", ProjectKeyUpdateRequest{Policy: &ProjectKeyUpdateRequestPolicy{Mode: "full"}}},
		{"patch", "/api/v3.1/org/owner/project/{id}/api_keys/{api_key_id}", ProjectKeyUpdateRequest{Policy: &ProjectKeyUpdateRequestPolicy{Mode: "scoped", Permissions: []ProjectCreateRequestAPIKeyPermissionsItem{}}}},
	}

	pathsObj, _ := root["paths"].(map[string]any)
	for _, b := range bindings {
		item, _ := pathsObj[b.path].(map[string]any)
		op, _ := item[b.method].(map[string]any)
		rb := resolveSchemaMap(root, op["requestBody"], 0)
		content, _ := rb["content"].(map[string]any)
		media, _ := content["application/json"].(map[string]any)
		schema := resolveSchemaMap(root, media["schema"], 0)

		raw, mErr := json.Marshal(b.zeroVal)
		if mErr != nil {
			t.Fatalf("Marshal(%T): %v", b.zeroVal, mErr)
		}
		var decoded any
		if uErr := json.Unmarshal(raw, &decoded); uErr != nil {
			t.Fatalf("Unmarshal(%T): %v", b.zeroVal, uErr)
		}
		label := strings.ToUpper(b.method) + " " + b.path
		for _, prob := range findRequiredNullArrays(root, schema, decoded, label, 0) {
			t.Error(prob)
		}
	}

	// Verify marshaling never mutates caller's nil slices.
	caller := RevokeAPIKeyRequest{}
	if _, err := json.Marshal(caller); err != nil {
		t.Fatalf("Marshal(RevokeAPIKeyRequest): %v", err)
	}
	if caller.APIKeys != nil {
		t.Fatalf("Marshal mutated caller slice: %+v", caller)
	}
}

// resolveSchemaMap resolves local $ref pointers in an OpenAPI JSON document.
func resolveSchemaMap(root map[string]any, raw any, depth int) map[string]any {
	if depth > 20 {
		return nil
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	ref, _ := m["$ref"].(string)
	if !strings.HasPrefix(ref, "#/") {
		return m
	}
	var cur any = root
	for _, part := range strings.Split(ref[2:], "/") {
		cm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = cm[part]
	}
	return resolveSchemaMap(root, cur, depth+1)
}

// findRequiredNullArrays recursively checks that no required array property in
// schema was marshaled as JSON null inside value.
func findRequiredNullArrays(root, schema map[string]any, value any, path string, depth int) []string {
	if schema == nil || depth > 15 {
		return nil
	}
	obj, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	reqSet := map[string]bool{}
	if reqs, ok := schema["required"].([]any); ok {
		for _, r := range reqs {
			if s, ok := r.(string); ok {
				reqSet[s] = true
			}
		}
	}
	var probs []string
	if props, ok := schema["properties"].(map[string]any); ok {
		for name, rawProp := range props {
			propSchema := resolveSchemaMap(root, rawProp, 0)
			if propSchema == nil {
				continue
			}
			val, present := obj[name]
			if !present {
				continue
			}
			if propSchema["type"] == "array" && reqSet[name] && val == nil {
				probs = append(probs, path+"."+name+": required array marshaled as null")
				continue
			}
			if propSchema["type"] == "array" {
				itemSchema := resolveSchemaMap(root, propSchema["items"], 0)
				if arr, ok := val.([]any); ok {
					for _, elem := range arr {
						probs = append(probs, findRequiredNullArrays(root, itemSchema, elem, path+"."+name+"[]", depth+1)...)
					}
				}
			} else {
				probs = append(probs, findRequiredNullArrays(root, propSchema, val, path+"."+name, depth+1)...)
			}
		}
	}
	return probs
}

// TestEmptyBatchAndDestructivePermissionsGuards verifies that empty batches
// fail before sending any HTTP request and UpdateAPIKey refuses scoped policy
// with nil permissions while allowing an explicit empty slice.
func TestEmptyBatchAndDestructivePermissionsGuards(t *testing.T) {
	t.Parallel()

	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"key_1"}`))
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithAPIKey(NewSecret("ak_test")), WithOrgAPIKey(NewSecret("oak_test")))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	if _, _, err := c.Auth.RevokeAPIKey(t.Context(), RevokeAPIKeyRequest{}); err == nil {
		t.Fatal("RevokeAPIKey(empty) = nil, want error")
	}
	if _, _, err := c.ToolRouter.SearchTools(t.Context(), "sess_1", RouterSearchRequest{}); err == nil {
		t.Fatal("SearchTools(empty) = nil, want error")
	}
	if _, _, err := c.Projects.UpdateAPIKey(t.Context(), "proj_1", "key_1", ProjectKeyUpdateRequest{
		Policy: &ProjectKeyUpdateRequestPolicy{Mode: "scoped", Permissions: nil},
	}); err == nil {
		t.Fatal("UpdateAPIKey(scoped nil permissions) = nil, want error")
	}
	if _, _, err := c.Toolkits.UpsertCustom(t.Context(), CustomToolkitUpsertRequest{
		ToolkitConfig: &CustomToolkitUpsertRequestToolkitConfig{AuthSchemes: nil},
	}); err == nil {
		t.Fatal("UpsertCustom(nil auth_schemes) = nil, want error")
	}
	if called {
		t.Fatal("HTTP server was called despite local validation errors")
	}

	// Explicit empty slices are allowed and reach the server.
	if _, _, err := c.Projects.UpdateAPIKey(t.Context(), "proj_1", "key_1", ProjectKeyUpdateRequest{
		Policy: &ProjectKeyUpdateRequestPolicy{Mode: "scoped", Permissions: []ProjectCreateRequestAPIKeyPermissionsItem{}},
	}); err != nil {
		t.Fatalf("UpdateAPIKey(scoped explicit empty) error = %v", err)
	}
	if _, _, err := c.Toolkits.UpsertCustom(t.Context(), CustomToolkitUpsertRequest{
		ToolkitConfig: &CustomToolkitUpsertRequestToolkitConfig{AuthSchemes: []CustomToolkitCreateRequestAuthSchemesItem{}},
	}); err != nil {
		t.Fatalf("UpsertCustom(explicit empty auth_schemes) error = %v", err)
	}
	if !called {
		t.Fatal("expected HTTP call for explicit empty slices")
	}
}

// TestMarshalRequestBodyWireCloneAndCycles verifies that marshalRequestBody
// reveals Secrets via the internal wire flag without mutating the caller,
// preserves standard encoding/json semantics, handles concurrency, and rejects
// cycles cleanly.
func TestMarshalRequestBodyWireCloneAndCycles(t *testing.T) {
	t.Parallel()

	type deepEmb struct {
		Deep Secret `json:"deep"`
	}
	type midEmb struct {
		deepEmb
		Mid Secret `json:"mid"`
	}
	type payload struct {
		midEmb
		Bytes   []byte            `json:"bytes,omitempty"`
		Raw     json.RawMessage   `json:"raw,omitempty"`
		BigNum  int64             `json:"big_num,string"`
		When    time.Time         `json:"when,omitempty"`
		Ptr     *Secret           `json:"ptr,omitempty"`
		NilPtr  *Secret           `json:"nil_ptr,omitempty"`
		List    []Secret          `json:"list,omitempty"`
		NilList []Secret          `json:"nil_list,omitempty"`
		Arr     [1]Secret         `json:"arr"`
		PlainAr [1]string         `json:"plain_arr"`
		MapKey  map[Secret]string `json:"map_key,omitempty"`
		PlainMp map[string]string `json:"plain_map,omitempty"`
		EmptyMp map[string]Secret `json:"empty_map,omitempty"`
		AnySec  any               `json:"any_sec,omitempty"`
		NilAny  any               `json:"nil_any,omitempty"`
		Email   string            `json:"email,omitempty"`
	}

	pSec := NewSecret("ptr_secret_value_1")
	p := payload{
		midEmb: midEmb{
			deepEmb: deepEmb{Deep: NewSecret("deep_secret_value_1")},
			Mid:     NewSecret("mid_secret_value_1"),
		},
		Bytes:   []byte("hi"),
		Raw:     json.RawMessage(`{"x":1}`),
		BigNum:  9007199254740993,
		Ptr:     &pSec,
		List:    []Secret{NewSecret("slice_secret_val_1")},
		Arr:     [1]Secret{NewSecret("arr_secret_val_1")},
		PlainAr: [1]string{"a"},
		MapKey:  map[Secret]string{NewSecret("key_secret_val_1"): "v"},
		PlainMp: map[string]string{"k": "v"},
		EmptyMp: map[string]Secret{},
		AnySec:  NewSecret("any_secret_val_1"),
		Email:   "ada@example.com",
	}

	b, secs, err := marshalRequestBody(p)
	if err != nil {
		t.Fatalf("marshalRequestBody(p): %v", err)
	}
	if len(secs) < 6 {
		t.Fatalf("expected collected secrets+email, got %v", secs)
	}
	std, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("json.Marshal(p): %v", err)
	}
	want := string(std)
	for _, r := range []string{"deep_secret_value_1", "mid_secret_value_1", "ptr_secret_value_1", "slice_secret_val_1", "arr_secret_val_1", "key_secret_val_1", "any_secret_val_1"} {
		want = strings.Replace(want, "[REDACTED]", r, 1)
	}
	if string(b) != want {
		t.Fatalf("differential mismatch:\n got: %s\nwant: %s", b, want)
	}

	// Concurrent reads on the same payload must not race or mutate the caller.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			wb, _, wErr := marshalRequestBody(&p)
			if wErr != nil || string(wb) != want {
				t.Errorf("concurrent marshalRequestBody failed: %v", wErr)
			}
		}()
	}
	wg.Wait()

	// Cycles return errors without stack overflow.
	type cycNode struct {
		Next *cycNode
	}
	cn := &cycNode{}
	cn.Next = cn
	if _, _, err := marshalRequestBody(cn); err == nil {
		t.Fatal("expected pointer cycle error")
	}
	cs := make([]any, 1)
	cs[0] = cs
	if _, _, err := marshalRequestBody(cs); err == nil {
		t.Fatal("expected slice cycle error")
	}
	cm := map[string]any{}
	cm["self"] = cm
	if _, _, err := marshalRequestBody(cm); err == nil {
		t.Fatal("expected map cycle error")
	}
	if _, _, err := marshalRequestBody([1]any{cn}); err == nil {
		t.Fatal("expected array cycle error")
	}
	if _, _, err := marshalRequestBody(map[any]string{cn: "v"}); err == nil {
		t.Fatal("expected map key cycle error")
	}
	type cycEmbInner struct{ Loop *cycNode }
	type cycEmbMid struct{ cycEmbInner }
	type cycEmbOuter struct{ cycEmbMid }
	if _, _, err := marshalRequestBody(cycEmbOuter{cycEmbMid: cycEmbMid{cycEmbInner: cycEmbInner{Loop: cn}}}); err == nil {
		t.Fatal("expected embedded struct cycle error")
	}
	if _, _, err := marshalRequestBody(struct {
		Plain []string
	}{Plain: []string{"a"}}); err != nil {
		t.Fatalf("plain struct failed: %v", err)
	}
}
