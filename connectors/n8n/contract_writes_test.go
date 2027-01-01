package n8n

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestIdempotencyKeyOpenAPIParity parses openapi/decorator-routes.json and
// proves that idempotentPostPaths matches 100% of operations declaring
// Idempotency-Key (all 51 are POST) and that unsupported operations fail
// locally with ErrIdempotencyKeyUnsupported before sending any HTTP request.
func TestIdempotencyKeyOpenAPIParity(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("openapi/decorator-routes.json")
	if err != nil {
		t.Fatalf("ReadFile(decorator-routes.json): %v", err)
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err = json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("Unmarshal(decorator-routes.json): %v", err)
	}

	type opParam struct {
		Name string `json:"name"`
	}
	type opSpec struct {
		Parameters []opParam `json:"parameters"`
	}

	var specPaths []string
	for path, methods := range doc.Paths {
		for method, rawOp := range methods {
			if method == "parameters" {
				continue
			}
			var op opSpec
			if unmarshalErr := json.Unmarshal(rawOp, &op); unmarshalErr != nil {
				continue
			}
			for _, p := range op.Parameters {
				if strings.EqualFold(p.Name, "Idempotency-Key") {
					if !strings.EqualFold(method, http.MethodPost) {
						t.Fatalf("OpenAPI declares Idempotency-Key on non-POST %s %s", method, path)
					}
					specPaths = append(specPaths, path)
					break
				}
			}
		}
	}
	slices.Sort(specPaths)
	want := slices.Clone(idempotentPostPaths)
	slices.Sort(want)
	if !slices.Equal(specPaths, want) {
		t.Fatalf("idempotentPostPaths drift:\nspec=%v\ncode=%v", specPaths, want)
	}
	if len(specPaths) != 51 {
		t.Fatalf("len(specPaths) = %d, want 51", len(specPaths))
	}

	// Verify matchOpenAPIPath edge case with empty segment.
	if matchOpenAPIPath("/workflows/{workflowId}/test-runs", []string{"workflows", "", "test-runs"}) {
		t.Fatal("matchOpenAPIPath matched empty param segment")
	}

	// Prove unsupported methods and unsupported POST routes fail before HTTP.
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(DefaultRetryPolicy()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	if _, _, err := c.Workflows.Update(ctx, "wf-1", Workflow{Name: "A"}, WithIdempotencyKey("k1")); !errors.Is(err, ErrIdempotencyKeyUnsupported) {
		t.Fatalf("Workflows.Update error = %v, want ErrIdempotencyKeyUnsupported", err)
	}
	if _, _, err := c.Workflows.Delete(ctx, "wf-1", WithIdempotencyKey("k1")); !errors.Is(err, ErrIdempotencyKeyUnsupported) {
		t.Fatalf("Workflows.Delete error = %v, want ErrIdempotencyKeyUnsupported", err)
	}
	if _, _, err := c.Workflows.Publish(ctx, "wf-1", nil, WithIdempotencyKey("k1")); !errors.Is(err, ErrIdempotencyKeyUnsupported) {
		t.Fatalf("Workflows.Publish error = %v, want ErrIdempotencyKeyUnsupported", err)
	}
	if _, _, err := c.Credentials.Test(ctx, "c-1", WithIdempotencyKey("k1")); !errors.Is(err, ErrIdempotencyKeyUnsupported) {
		t.Fatalf("Credentials.Test error = %v, want ErrIdempotencyKeyUnsupported", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("unsupported Idempotency-Key sent %d HTTP requests, want 0", hits.Load())
	}

	// Also prove retry.go never treats PUT/PATCH/DELETE as idempotent even with header.
	h := http.Header{"Idempotency-Key": []string{"k1"}}
	for _, m := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if isIdempotentRequest(m, h) {
			t.Fatalf("isIdempotentRequest(%s, Idempotency-Key) = true, want false", m)
		}
	}
}

// TestWorkflowReadModifyWriteMatchesOpenAPISchema reads a full workflow
// containing readOnly fields, unknown root/node/settings fields, pinData,
// staticData, connections, and large 64-bit integers, saves it via Update and
// Create, and validates every key of the sent JSON against the OpenAPI schema.
func TestWorkflowReadModifyWriteMatchesOpenAPISchema(t *testing.T) {
	t.Parallel()

	spec := loadDecoratorSpec(t)

	const largeInt = "9007199254740993" // > 2^53 (cannot survive float64 round-trip)
	fullWorkflowJSON := `{
		"id": "wf-42",
		"name": "Orders Pipeline",
		"description": "Processes incoming orders",
		"active": true,
		"isArchived": false,
		"createdAt": "2027-01-01T00:00:00Z",
		"updatedAt": "2027-01-01T01:00:00Z",
		"versionId": "ver-1",
		"activeVersionId": "ver-1",
		"triggerCount": 2,
		"meta": {"instanceId": "inst-1"},
		"tags": [{"id": "t1", "name": "prod"}],
		"projectId": "proj-1",
		"parentFolderId": "fold-1",
		"unknownRootField": {"keepOnlyInExtra": true},
		"nodes": [
			{
				"id": "n1",
				"name": "Webhook",
				"type": "n8n-nodes-base.webhook",
				"typeVersion": 2,
				"position": [240, 300],
				"parameters": {"path": "orders", "bigOrderId": ` + largeInt + `},
				"credentials": {"httpHeaderAuth": {"id": "c1", "name": "Auth"}},
				"createdAt": "2027-01-01T00:00:00Z",
				"updatedAt": "2027-01-01T00:00:00Z",
				"customNodeExtension": {"retryMode": "fast"}
			}
		],
		"connections": {"Webhook": {"main": [[{"node": "Done", "type": "main", "index": 0}]]}},
		"settings": {
			"executionOrder": "v1",
			"saveManualExecutions": true,
			"customSettingExtension": "preserved"
		},
		"staticData": {"lastCursor": ` + largeInt + `},
		"pinData": {"Webhook": [{"json": {"invoiceId": ` + largeInt + `}}]},
		"nodeGroups": [{"id": "g1", "name": "Ingress", "nodeIds": ["n1"]}],
		"shared": [
			{
				"role": "workflow:owner",
				"workflowId": "wf-42",
				"projectId": "proj-1",
				"createdAt": "2027-01-01T00:00:00Z",
				"updatedAt": "2027-01-01T00:00:00Z",
				"project": {"id": "proj-1", "name": "Core", "type": "team"}
			}
		]
	}`

	var lastPutRaw, lastPostRaw []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/workflows/wf-42":
			_, _ = w.Write([]byte(fullWorkflowJSON))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/workflows/wf-42":
			lastPutRaw, _ = io.ReadAll(r.Body)
			_, _ = w.Write([]byte(fullWorkflowJSON))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/workflows":
			lastPostRaw, _ = io.ReadAll(r.Body)
			_, _ = w.Write([]byte(fullWorkflowJSON))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	wf, _, err := c.Workflows.Get(ctx, "wf-42", nil)
	if err != nil {
		t.Fatalf("Workflows.Get: %v", err)
	}
	if _, ok := wf.Extra["unknownRootField"]; !ok {
		t.Fatalf("wf.Extra missing unknownRootField: %v", wf.Extra)
	}

	wf.Name = "Orders Pipeline v2"
	if _, _, err := c.Workflows.Update(ctx, "wf-42", *wf); err != nil {
		t.Fatalf("Workflows.Update: %v", err)
	}
	if _, _, err := c.Workflows.Create(ctx, *wf); err != nil {
		t.Fatalf("Workflows.Create: %v", err)
	}

	// Validate PUT body against PUT /workflows/{workflowId} schema:
	// no readOnly keys, no unknown root keys (additionalProperties: false),
	// no readOnly keys in nodes[] or shared[].
	assertBodyMatchesWriteSchema(t, spec, "put", "/workflows/{workflowId}", lastPutRaw, true)
	// Validate POST body against POST /workflows schema.
	assertBodyMatchesWriteSchema(t, spec, "post", "/workflows", lastPostRaw, true)

	// Verify node/settings unknown fields, connections, pinData, staticData, and large integer survived bit-for-bit.
	putStr := string(lastPutRaw)
	for _, mustKeep := range []string{
		`"Orders Pipeline v2"`,
		`"customNodeExtension":{"retryMode":"fast"}`,
		`"customSettingExtension":"preserved"`,
		`"bigOrderId":` + largeInt,
		`"lastCursor":` + largeInt,
		`"invoiceId":` + largeInt,
		`"connections":{"Webhook"`,
	} {
		if !strings.Contains(putStr, mustKeep) {
			t.Fatalf("PUT body missing %s:\n%s", mustKeep, putStr)
		}
	}
	if strings.Contains(putStr, "unknownRootField") {
		t.Fatalf("PUT body leaked unknownRootField: %s", putStr)
	}
}

// TestOtherWriteResourcesStripReadOnlyAndRootExtra proves that passing read
// structs into Create/Update/Put/Patch for tags, variables, projects, settings,
// AI preferences, execution limits, skills, agents, policies, roles,
// promotions, and credentials strips readOnly fields and root Extra.
func TestOtherWriteResourcesStripReadOnlyAndRootExtra(t *testing.T) {
	t.Parallel()

	spec := loadDecoratorSpec(t)
	now := time.Now().UTC()
	extra := map[string]json.RawMessage{"unknown_root": json.RawMessage(`true`)}

	var gotRaw []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRaw, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	// Tags
	_, _, _ = c.Tags.Update(ctx, "t1", Tag{ID: "t1", Name: "prod", CreatedAt: &now, UpdatedAt: &now, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/tags/{tagId}", gotRaw, false)

	// Variables
	_, _ = c.Variables.Update(ctx, "v1", Variable{ID: "v1", Key: "K", Value: "V", Type: "string", Project: &Project{ID: "p1"}, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/variables/{id}", gotRaw, false)

	// Projects
	_, _, _ = c.Projects.Create(ctx, Project{ID: "p1", Name: "Team", Type: "team", CreatorID: "u1", CreatedAt: &now, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "post", "/projects", gotRaw, false)
	_, _ = c.Projects.Update(ctx, "p1", Project{ID: "p1", Name: "Team 2", Type: "team", Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/projects/{projectId}", gotRaw, false)

	// Settings
	_, _, _ = c.Settings.UpdateRateLimits(ctx, RateLimitSettings{Enabled: true, EnvManagedFields: []string{"enabled"}, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/settings/rate-limits", gotRaw, false)
	_, _, _ = c.Settings.UpdateSecurityPolicy(ctx, SecurityPolicy{PersonalSpacePublishing: true, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/settings/security-policy", gotRaw, false)

	// AI Preferences
	_, _, _ = c.AIPreferences.Update(ctx, "ap1", AIPreference{ID: "ap1", Scope: "instance", Content: "be brief", Source: "api", CreatedAt: "now", Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/ai-preferences/{aiPreferenceId}", gotRaw, false)

	// Execution Limits
	_, _, _ = c.ExecutionLimits.UpdatePolicy(ctx, "el1", ExecutionLimitPolicy{ID: "el1", Name: "Standard", PeriodUnit: "month", ProjectCount: 5, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "patch", "/execution-limits/policies/{policyId}", gotRaw, false)
	_, _, _ = c.ExecutionLimits.PutScopePolicy(ctx, "newProjects", ExecutionLimitScopePolicy{PolicyID: Value("el1"), PolicyName: "Standard"})
	assertBodyMatchesWriteSchema(t, spec, "put", "/execution-limits/scopes/{scope}", gotRaw, false)

	// Skills & Agents
	_, _, _ = c.Skills.Create(ctx, Skill{ID: "s1", Name: "S", Description: "D", Source: "api", LatestVersion: 2, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "post", "/skills", gotRaw, false)
	_, _, _ = c.Skills.Update(ctx, "s1", Skill{ID: "s1", Name: "S", Description: "D", Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/skills/{skillId}", gotRaw, false)
	_, _, _ = c.Agents.Update(ctx, "a1", Agent{ID: "a1", Name: "A", Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/agents/{agentId}", gotRaw, false)

	// Policies
	_, _, _ = c.Policies.PutNodeTypeInstancePolicy(ctx, PolicyEffective{DefaultAction: "allow", ScopeID: "inst", Version: 1, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "put", "/node-type-policies/instance", gotRaw, false)
	_, _, _ = c.Policies.CreateNodeTypePolicyDocument(ctx, PolicyDocument{ID: "pd1", Kind: "node", Version: 1, Rules: []PolicyRule{}, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "post", "/node-type-policies/policies", gotRaw, false)
	_, _, _ = c.Policies.ReplaceNodeTypePolicyAttachments(ctx, "s1", PolicyAttachments{
		Attachments: []PolicyAttachment{{PolicyID: "p1", Priority: 1, IsFloor: true, Rules: []PolicyRule{{ID: "r1"}}}},
		Version:     1,
	})
	if strings.Contains(string(gotRaw), `"rules"`) {
		t.Fatalf("PolicyAttachments PUT leaked read-only rules: %s", gotRaw)
	}

	// Roles
	_, _, _ = c.Roles.Create(ctx, Role{Slug: "custom", DisplayName: "Custom", Scopes: []string{"workflow:read"}, SystemRole: true, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "post", "/roles", gotRaw, false)
	_, _, _ = c.Roles.CreateMappingRule(ctx, RoleMappingRule{ID: "rm1", Type: "instance", Role: "custom", Expression: "true", CreatedAt: &now, Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "post", "/role-mapping-rules", gotRaw, false)

	// Promotions
	_, _, _ = c.Promotions.UpdateEnvironment(ctx, "env1", PromotionEnvironment{
		ID: "env1", Name: "Prod", Scope: "instance", Direction: "apply",
		Remote: PromotionRemote{RemoteURL: "https://git.example/repo.git", RepositoryPath: "repo", SchemaVersion: 1},
		Extra:  extra,
	})
	assertBodyMatchesWriteSchema(t, spec, "put", "/promotions/environments/{promotionEnvironmentId}", gotRaw, false)
	_, _, _ = c.Promotions.UpdateSettings(ctx, PromotionSettings{RequireApproval: "alwaysRequired", Extra: extra})
	assertBodyMatchesWriteSchema(t, spec, "patch", "/promotions/settings", gotRaw, false)

	// Credentials Create omits readOnly createdAt/updatedAt
	_, _, _ = c.Credentials.Create(ctx, CredentialCreate{Name: "DB", Type: "postgres", Data: CredentialData{"port": 5432}, CreatedAt: &now, UpdatedAt: &now})
	if strings.Contains(string(gotRaw), `"createdAt"`) || strings.Contains(string(gotRaw), `"updatedAt"`) {
		t.Fatalf("Credentials.Create leaked readOnly timestamps: %s", gotRaw)
	}
}

// TestCredentialDataMixedTypesAndRedaction proves CredentialData transmits
// Secret, *Secret, string, int, bool, slices, and nested objects on the wire
// while redacting all strings and Secrets in String, GoString, Format, slog,
// MarshalJSON, and echoed APIError responses.
func TestCredentialDataMixedTypesAndRedaction(t *testing.T) {
	t.Parallel()

	const rawPass = "pg_super_secret_pw_99"
	const rawHost = "pg-internal-secret.corp"
	const rawNested = "nested_client_cert_key"
	const rawSlice = "slice_secret_token_88"
	ptrSecret := NewSecret("ptr_secret_token_77")
	var nilSecret *Secret

	data := CredentialData{
		"host":      rawHost,
		"port":      5432,
		"ssl":       true,
		"password":  NewSecret(rawPass),
		"altSecret": &ptrSecret,
		"nilSecret": nilSecret,
		"emptyStr":  "",
		"options": map[string]any{
			"connectTimeout": 10,
			"clientKey":      rawNested,
		},
		"nestedData": CredentialData{
			"region": "us-east-1",
		},
		"nilMap":   map[string]any(nil),
		"nilData":  CredentialData(nil),
		"nilSlice": []any(nil),
		"tags":     []any{rawSlice, 42, false},
	}

	// 1. Direct formatting, slog, and MarshalJSON never leak any string/Secret.
	var logBuf bytes.Buffer
	slog.New(slog.NewJSONHandler(&logBuf, nil)).Info("cred", "data", data)
	marshaled, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("json.Marshal(CredentialData): %v", err)
	}
	nilMarshaled, err := json.Marshal(CredentialData(nil))
	if err != nil || string(nilMarshaled) != "null" {
		t.Fatalf("json.Marshal(nil CredentialData) = (%s, %v), want null", nilMarshaled, err)
	}
	dump := fmt.Sprintf("%s %s %v %+v %#v %s %s", data.String(), data.GoString(), data, data, data, logBuf.String(), string(marshaled))
	for _, secret := range []string{rawPass, rawHost, rawNested, rawSlice, "ptr_secret_token_77", "us-east-1"} {
		if strings.Contains(dump, secret) {
			t.Fatalf("CredentialData leaked %q in dump: %s", secret, dump)
		}
	}
	// Non-string values (port, ssl) remain structured in MarshalJSON.
	if !strings.Contains(string(marshaled), `"port":5432`) || !strings.Contains(string(marshaled), `"ssl":true`) {
		t.Fatalf("CredentialData.MarshalJSON lost port/ssl: %s", marshaled)
	}

	// 2. Wire transmission sends real JSON types (int, bool, nested object, revealed secrets)
	// and redacts echoed plain strings + Secrets in APIError.
	var gotWire map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotWire, _ = body["data"].(map[string]any)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/credentials" && r.Header.Get("X-Fail") == "1" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"message":"failed host=%s pass=%s nested=%s slice=%s"}`, rawHost, rawPass, rawNested, rawSlice)
			return
		}
		_, _ = w.Write([]byte(`{"id":"c1","name":"DB","type":"postgres"}`))
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, _, createErr := c.Credentials.Create(context.Background(), CredentialCreate{
		Name: "DB",
		Type: "postgres",
		Data: data,
	}); createErr != nil {
		t.Fatalf("Credentials.Create: %v", createErr)
	}
	if gotWire["host"] != rawHost || gotWire["password"] != rawPass || gotWire["port"] != float64(5432) || gotWire["ssl"] != true {
		t.Fatalf("wire data mismatch: %#v", gotWire)
	}
	optsMap, _ := gotWire["options"].(map[string]any)
	if optsMap["connectTimeout"] != float64(10) || optsMap["clientKey"] != rawNested {
		t.Fatalf("wire nested options mismatch: %#v", optsMap)
	}

	// Verify nil CredentialData marshals cleanly on the wire too.
	if _, _, updErr := c.Credentials.Update(context.Background(), "c1", CredentialUpdate{Name: "DB2", Data: nil}); updErr != nil {
		t.Fatalf("Credentials.Update(nil Data): %v", updErr)
	}

	// Echoed error must redact both plain strings and Secrets from CredentialData.
	cFail, _ := NewClient(WithBaseURL(srv.URL), WithHeader("X-Fail", "1"), WithRetry(NoRetry()))
	_, _, err = cFail.Credentials.Create(context.Background(), CredentialCreate{Name: "DB", Type: "postgres", Data: data})
	if err == nil {
		t.Fatal("expected error")
	}
	for _, secret := range []string{rawHost, rawPass, rawNested, rawSlice} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("APIError leaked %q: %s", secret, err.Error())
		}
	}
}

// TestPackagesWriteRefusesRedirects proves Packages.Export and Packages.Import
// (POST) refuse 307/302 redirects.
func TestPackagesWriteRefusesRedirects(t *testing.T) {
	t.Parallel()

	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, r.URL.Path, http.StatusFound)
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx := context.Background()

	if _, _, err := c.Packages.Export(ctx, PackageExportRequest{}, PackageExportOptions{}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("Packages.Export redirect error = %v, want errRedirectBlocked", err)
	}
	if _, _, err := c.Packages.Import(ctx, PackageImportRequest{Package: strings.NewReader("gz")}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("Packages.Import redirect error = %v, want errRedirectBlocked", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits = %d, want 2 (1 per call)", hits.Load())
	}
}

// loadDecoratorSpec loads openapi/decorator-routes.json as a generic map for
// schema validation in tests.
func loadDecoratorSpec(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile("openapi/decorator-routes.json")
	if err != nil {
		t.Fatalf("ReadFile(decorator-routes.json): %v", err)
	}
	var spec map[string]any
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("Unmarshal(decorator-routes.json): %v", err)
	}
	return spec
}

// resolveSchemaMap follows local #/components/schemas/ $ref pointers.
func resolveSchemaMap(spec, schema map[string]any) map[string]any {
	if schema == nil {
		return nil
	}
	ref, ok := schema["$ref"].(string)
	if !ok || !strings.HasPrefix(ref, "#/components/schemas/") {
		return schema
	}
	name := strings.TrimPrefix(ref, "#/components/schemas/")
	comps, _ := spec["components"].(map[string]any)
	schemas, _ := comps["schemas"].(map[string]any)
	target, _ := schemas[name].(map[string]any)
	return resolveSchemaMap(spec, target)
}

// assertBodyMatchesWriteSchema validates a sent JSON object against the
// OpenAPI requestBody schema for method+path: no readOnly keys at root (or
// nested nodes[]/shared[] when allowNodeAndSettingsExtra is true), and no
// unknown keys when additionalProperties is false.
func assertBodyMatchesWriteSchema(t *testing.T, spec map[string]any, method, path string, raw []byte, allowNodeAndSettingsExtra bool) {
	t.Helper()
	paths, _ := spec["paths"].(map[string]any)
	item, _ := paths[path].(map[string]any)
	op, _ := item[method].(map[string]any)
	rb, _ := op["requestBody"].(map[string]any)
	content, _ := rb["content"].(map[string]any)
	appJSON, _ := content["application/json"].(map[string]any)
	rawSchema, _ := appJSON["schema"].(map[string]any)
	schema := resolveSchemaMap(spec, rawSchema)

	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("%s %s sent invalid JSON: %v\n%s", method, path, err, raw)
	}

	props, _ := schema["properties"].(map[string]any)
	addl, hasAddl := schema["additionalProperties"].(bool)
	for k := range body {
		propRaw, known := props[k]
		if !known {
			if hasAddl && !addl {
				t.Fatalf("%s %s sent unknown root field %q (additionalProperties: false): %s", method, path, k, raw)
			}
			continue
		}
		propSchema := resolveSchemaMap(spec, propRaw.(map[string]any))
		if ro, _ := propSchema["readOnly"].(bool); ro {
			t.Fatalf("%s %s sent readOnly root field %q: %s", method, path, k, raw)
		}
	}

	if allowNodeAndSettingsExtra {
		if nodes, ok := body["nodes"].([]any); ok {
			for i, n := range nodes {
				nm, _ := n.(map[string]any)
				for _, ro := range []string{"createdAt", "updatedAt"} {
					if _, exists := nm[ro]; exists {
						t.Fatalf("%s %s nodes[%d] sent readOnly %q", method, path, i, ro)
					}
				}
			}
		}
		if shared, ok := body["shared"].([]any); ok {
			for i, s := range shared {
				sm, _ := s.(map[string]any)
				for _, ro := range []string{"createdAt", "updatedAt"} {
					if _, exists := sm[ro]; exists {
						t.Fatalf("%s %s shared[%d] sent readOnly %q", method, path, i, ro)
					}
				}
				if proj, ok := sm["project"].(map[string]any); ok {
					for _, ro := range []string{"id", "type"} {
						if _, exists := proj[ro]; exists {
							t.Fatalf("%s %s shared[%d].project sent readOnly %q", method, path, i, ro)
						}
					}
				}
			}
		}
	}
}
