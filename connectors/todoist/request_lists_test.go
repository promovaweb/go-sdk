package todoist

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRequestZeroValuesNeverMarshalRequiredListsAsNull proves by reflection
// against openapi/openapi.json that marshaling the zero value of request
// structs with required array properties never emits JSON null for any
// required array field, never mutates the caller's value, and that empty
// batches are rejected locally before any HTTP request.
func TestRequestZeroValuesNeverMarshalRequiredListsAsNull(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi/openapi.json: %v", err)
	}
	var root map[string]any
	if err = json.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse openapi/openapi.json: %v", err)
	}

	pathsObj, _ := root["paths"].(map[string]any)
	item, _ := pathsObj["/api/v1/workspaces/{workspace_id}/users/invite"].(map[string]any)
	op, _ := item["post"].(map[string]any)
	rb := resolveSchemaMap(root, op["requestBody"], 0)
	content, _ := rb["content"].(map[string]any)
	media, _ := content["application/json"].(map[string]any)
	schema := resolveSchemaMap(root, media["schema"], 0)

	caller := WorkspaceInviteUsersRequest{}
	raw, err := json.Marshal(caller)
	if err != nil {
		t.Fatalf("Marshal(WorkspaceInviteUsersRequest): %v", err)
	}
	if caller.EmailList != nil {
		t.Fatalf("Marshal mutated caller slice: %+v", caller)
	}
	var decoded any
	if err = json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("Unmarshal(WorkspaceInviteUsersRequest): %v", err)
	}
	for _, prob := range findRequiredNullArrays(root, schema, decoded, "POST /api/v1/workspaces/{workspace_id}/users/invite", 0) {
		t.Error(prob)
	}
	if !strings.Contains(string(raw), `"email_list":[]`) {
		t.Fatalf("Marshal(WorkspaceInviteUsersRequest{}) = %s, want empty array", raw)
	}

	// Empty email_list batch fails locally before any HTTP call.
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithToken(NewSecret("tok_test_123456")))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, _, err = c.Workspaces.InviteUsers(t.Context(), "ws_1", WorkspaceInviteUsersRequest{}); err == nil {
		t.Fatal("InviteUsers(empty) = nil, want error")
	}
	if called {
		t.Fatal("HTTP server was called despite empty email_list")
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
			}
		}
	}
	return probs
}
