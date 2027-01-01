package composio

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// TestToolExecutionErrorClassification verifies that HTTP 200 responses with
// successful=false produce [*ToolExecutionError] separating upstream provider
// errors from Composio platform errors, with bounded Error() output and secret
// redaction.
func TestToolExecutionErrorClassification(t *testing.T) {
	t.Parallel()

	// 1. Structured nested provider error (code, error_subcode, type, status).
	nestedErr := newToolExecutionError(
		"GMAIL_FETCH_EMAILS",
		"log_prov_1",
		"Upstream mailbox error (code 9007)",
		json.RawMessage(`{"error":{"code":9007,"error_subcode":2207027,"type":"OAuthException"},"status":400}`),
		nil,
	)
	if !errors.Is(nestedErr, ErrToolExecution) || !errors.Is(nestedErr, ErrProviderError) || !nestedErr.IsProviderError() {
		t.Fatalf("nestedErr classification failed: %+v", nestedErr)
	}
	if nestedErr.Source != ToolErrorSourceProvider || nestedErr.ProviderCode != "9007" || nestedErr.ProviderSubcode != "2207027" || nestedErr.ProviderStatus != 400 {
		t.Fatalf("nestedErr fields = %+v", nestedErr)
	}
	if !strings.Contains(nestedErr.Error(), "[provider 9007]") || !strings.Contains(nestedErr.Error(), "log_prov_1") {
		t.Fatalf("nestedErr.Error() = %q", nestedErr.Error())
	}

	// 2. Structured nested provider error with "subcode" field.
	subErr := newToolExecutionError(
		"GMAIL_SEND_EMAIL",
		"log_prov_2",
		"Quota exceeded",
		json.RawMessage(`{"error":{"code":"QUOTA","subcode":"DAILY_LIMIT"}}`),
		nil,
	)
	if subErr.Source != ToolErrorSourceProvider || subErr.ProviderCode != "QUOTA" || subErr.ProviderSubcode != "DAILY_LIMIT" {
		t.Fatalf("subErr = %+v", subErr)
	}

	// 3. Structured serviceErrorCode + status_code error.
	svcErr := newToolExecutionError(
		"CRM_CREATE_RECORD",
		"log_prov_3",
		"Forbidden: missing scope",
		json.RawMessage(`{"serviceErrorCode":100,"status_code":403}`),
		nil,
	)
	if !errors.Is(svcErr, ErrProviderError) || svcErr.Source != ToolErrorSourceProvider || svcErr.ProviderCode != "100" || svcErr.ProviderStatus != 403 {
		t.Fatalf("svcErr = %+v", svcErr)
	}

	// 4. Top-level code field in data.
	topCodeErr := newToolExecutionError(
		"GITHUB_CREATE_ISSUE",
		"log_prov_4",
		"Validation failed",
		json.RawMessage(`{"code":"VALIDATION_FAILED"}`),
		nil,
	)
	if topCodeErr.Source != ToolErrorSourceProvider || topCodeErr.ProviderCode != "VALIDATION_FAILED" {
		t.Fatalf("topCodeErr = %+v", topCodeErr)
	}

	// 5. Generic upstream provider error (HTTP >= 400 in data).
	provErr := newToolExecutionError("SLACK_POST_MESSAGE", "log_p1", "channel_not_found", json.RawMessage(`{"status":404}`), nil)
	if provErr.Source != ToolErrorSourceProvider || !provErr.IsProviderError() {
		t.Fatalf("provErr = %+v", provErr)
	}

	// 6. Composio platform error (NOT a provider error).
	compErr := newToolExecutionError("GMAIL_FETCH_EMAILS", "log_c1", "Connected account ca_123 not found", nil, nil)
	if !errors.Is(compErr, ErrToolExecution) || errors.Is(compErr, ErrProviderError) || compErr.IsProviderError() {
		t.Fatalf("compErr = %+v, want composio non-provider error", compErr)
	}
	if compErr.Source != ToolErrorSourceComposio {
		t.Fatalf("compErr.Source = %q, want composio", compErr.Source)
	}
	if errors.Is(compErr, ErrNotFound) {
		t.Fatal("compErr should not match unrelated sentinel")
	}

	// 7. Default Composio error with empty slug + long message truncation + secret redaction.
	longMsg := strings.Repeat("secret_tok_999999 ", 50)
	longErr := newToolExecutionError("", "log_long", longMsg, json.RawMessage(`{"x":"secret_tok_999999"}`), []string{"secret_tok_999999"})
	if len(longErr.Error()) > maxErrorStringBytes {
		t.Fatalf("longErr.Error() len = %d, want <= %d", len(longErr.Error()), maxErrorStringBytes)
	}
	if strings.Contains(longErr.Error(), "secret_tok_999999") || strings.Contains(string(longErr.Data), "secret_tok_999999") {
		t.Fatal("secret leaked in ToolExecutionError")
	}

	// 8. parseJSONScalar edge cases.
	if parseJSONScalar(nil) != "" || parseJSONScalar(json.RawMessage("null")) != "" || parseJSONScalar(json.RawMessage(`"abc"`)) != "abc" || parseJSONScalar(json.RawMessage(`42`)) != "42" {
		t.Fatal("parseJSONScalar unexpected result")
	}
}

// TestNullableAndUnionTypes verifies 3-state [Nullable], [InstantConfig],
// [TagsFilter], [HookAppliesTo], and [ScopeRequirementItem] JSON encoding and
// decoding including null tolerance.
func TestNullableAndUnionTypes(t *testing.T) {
	t.Parallel()

	// Nullable[string]: unset, explicit null, concrete value.
	type payload struct {
		A Nullable[string] `json:"a,omitzero"`
		B Nullable[string] `json:"b,omitzero"`
		C Nullable[string] `json:"c,omitzero"`
	}
	p := payload{B: Null[string](), C: Some("hello")}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal(payload) error = %v", err)
	}
	if string(raw) != `{"b":null,"c":"hello"}` {
		t.Fatalf("Marshal(payload) = %s, want {\"b\":null,\"c\":\"hello\"}", raw)
	}
	var dec payload
	if err := json.Unmarshal(raw, &dec); err != nil {
		t.Fatalf("Unmarshal(payload) error = %v", err)
	}
	if dec.A.Set || !dec.B.Set || !dec.B.Null || !dec.C.Set || dec.C.Null || dec.C.Value != "hello" {
		t.Fatalf("decoded payload = %+v", dec)
	}
	var zeroNull Nullable[string]
	if b, err := json.Marshal(zeroNull); err != nil || string(b) != "null" {
		t.Fatalf("zero Nullable marshal = %s, %v", b, err)
	}
	var badInt Nullable[int]
	if err := json.Unmarshal([]byte(`"not-int"`), &badInt); err == nil {
		t.Fatal("expected error unmarshaling string into Nullable[int]")
	}

	// InstantConfig: bool, object, null.
	var icBool InstantConfig
	if err := json.Unmarshal([]byte("false"), &icBool); err != nil || icBool.Enabled == nil || *icBool.Enabled {
		t.Fatalf("InstantConfig(false) = %+v, %v", icBool, err)
	}
	if b, err := json.Marshal(icBool); err != nil || string(b) != "false" {
		t.Fatalf("Marshal(icBool) = %s, %v", b, err)
	}
	var icObj InstantConfig
	if err := json.Unmarshal([]byte(`{"return_instant_charge":true,"toolkits":{"enable":["gmail"]},"extra_k":1}`), &icObj); err != nil {
		t.Fatalf("InstantConfig(obj) error = %v", err)
	}
	if b, err := json.Marshal(icObj); err != nil || !strings.Contains(string(b), `"return_instant_charge":true`) || !strings.Contains(string(b), `"extra_k":1`) {
		t.Fatalf("Marshal(icObj) = %s, %v", b, err)
	}
	if err := json.Unmarshal([]byte("null"), &icObj); err != nil {
		t.Fatalf("InstantConfig(null) error = %v", err)
	}

	// TagsFilter: array, object, null, error.
	var tfArr TagsFilter
	if err := json.Unmarshal([]byte(`["readOnlyHint"]`), &tfArr); err != nil || len(tfArr.List) != 1 {
		t.Fatalf("TagsFilter(arr) = %+v, %v", tfArr, err)
	}
	if b, err := json.Marshal(tfArr); err != nil || string(b) != `["readOnlyHint"]` {
		t.Fatalf("Marshal(tfArr) = %s, %v", b, err)
	}
	var tfObj TagsFilter
	if err := json.Unmarshal([]byte(`{"enable":["createHint"],"disable":["destructiveHint"]}`), &tfObj); err != nil {
		t.Fatalf("TagsFilter(obj) error = %v", err)
	}
	if b, err := json.Marshal(tfObj); err != nil || !strings.Contains(string(b), `"createHint"`) {
		t.Fatalf("Marshal(tfObj) = %s, %v", b, err)
	}
	if err := json.Unmarshal([]byte("null"), &tfObj); err != nil {
		t.Fatalf("TagsFilter(null) error = %v", err)
	}
	if err := json.Unmarshal([]byte(`123`), &tfObj); err == nil {
		t.Fatal("expected error for TagsFilter(123)")
	}

	// HookAppliesTo: "all", object, null, error.
	var haAll HookAppliesTo
	if err := json.Unmarshal([]byte(`"all"`), &haAll); err != nil || !haAll.All {
		t.Fatalf("HookAppliesTo(all) = %+v, %v", haAll, err)
	}
	if b, err := json.Marshal(haAll); err != nil || string(b) != `"all"` {
		t.Fatalf("Marshal(haAll) = %s, %v", b, err)
	}
	var haObj HookAppliesTo
	if err := json.Unmarshal([]byte(`{"toolkits":["gmail"]}`), &haObj); err != nil || len(haObj.Toolkits) != 1 {
		t.Fatalf("HookAppliesTo(obj) = %+v, %v", haObj, err)
	}
	if b, err := json.Marshal(haObj); err != nil || !strings.Contains(string(b), `"gmail"`) {
		t.Fatalf("Marshal(haObj) = %s, %v", b, err)
	}
	if err := json.Unmarshal([]byte("null"), &haObj); err != nil {
		t.Fatalf("HookAppliesTo(null) error = %v", err)
	}
	if err := json.Unmarshal([]byte(`123`), &haObj); err == nil {
		t.Fatal("expected error for HookAppliesTo(123)")
	}

	// ScopeRequirementItem: string, object, null, error.
	var srStr ScopeRequirementItem
	if err := json.Unmarshal([]byte(`"w_member_social"`), &srStr); err != nil || srStr.Scope != "w_member_social" {
		t.Fatalf("ScopeRequirementItem(str) = %+v, %v", srStr, err)
	}
	if b, err := json.Marshal(srStr); err != nil || string(b) != `"w_member_social"` {
		t.Fatalf("Marshal(srStr) = %s, %v", b, err)
	}
	var srObj ScopeRequirementItem
	if err := json.Unmarshal([]byte(`{"any_of":["a","b"],"source":"oauth"}`), &srObj); err != nil || len(srObj.AnyOf) != 2 {
		t.Fatalf("ScopeRequirementItem(obj) = %+v, %v", srObj, err)
	}
	if b, err := json.Marshal(srObj); err != nil || !strings.Contains(string(b), `"any_of"`) {
		t.Fatalf("Marshal(srObj) = %s, %v", b, err)
	}
	if err := json.Unmarshal([]byte("null"), &srObj); err != nil {
		t.Fatalf("ScopeRequirementItem(null) error = %v", err)
	}
	if err := json.Unmarshal([]byte(`123`), &srObj); err == nil {
		t.Fatal("expected error for ScopeRequirementItem(123)")
	}
}

// TestMarshalRequestBodyRevealsSecretsAndCollectsPII verifies that
// marshalRequestBody sends revealed [Secret] values on the wire while omitting
// zero optional secrets, handling nested structs/slices/maps/Extra, and
// collecting secrets and PII for error redaction.
func TestMarshalRequestBodyRevealsSecretsAndCollectsPII(t *testing.T) {
	t.Parallel()

	if b, s, err := marshalRequestBody(nil); err != nil || b != nil || s != nil {
		t.Fatalf("marshalRequestBody(nil) = %v, %v, %v", b, s, err)
	}

	type innerPlain struct {
		Label string `json:"label"`
	}
	type reqStruct struct {
		APIKey      Secret           `json:"api_key,omitzero"`
		EmptySecret Secret           `json:"empty_secret,omitzero"`
		Optional    Nullable[string] `json:"optional,omitzero"`
		Ignored     string           `json:"-"`
		Unnamed     string
		Plain       innerPlain        `json:"plain"`
		List        []Secret          `json:"list,omitzero"`
		NilList     []Secret          `json:"nil_list,omitzero"`
		MapVal      map[string]Secret `json:"map_val,omitzero"`
		NilMap      map[string]Secret `json:"nil_map,omitzero"`
		Raw         json.RawMessage   `json:"raw,omitzero"`
		Email       string            `json:"email,omitzero"`
		unexported  string
		Extra       map[string]json.RawMessage `json:"-"`
	}

	in := reqStruct{
		APIKey:     NewSecret("ak_wire_secret_123"),
		Optional:   Some("ok"),
		Ignored:    "skip",
		Unnamed:    "u",
		Plain:      innerPlain{Label: "p"},
		List:       []Secret{NewSecret("list_sec_123456")},
		MapVal:     map[string]Secret{"k": NewSecret("map_sec_123456")},
		Raw:        json.RawMessage(`{"r":1}`),
		Email:      "user@example.com",
		unexported: "hidden",
		Extra:      map[string]json.RawMessage{"custom": json.RawMessage(`"v"`)},
	}

	b, secrets, err := marshalRequestBody(in)
	if err != nil {
		t.Fatalf("marshalRequestBody() error = %v", err)
	}
	wire := string(b)
	for _, want := range []string{"ak_wire_secret_123", "list_sec_123456", "map_sec_123456"} {
		if !strings.Contains(wire, want) {
			t.Fatalf("wire JSON missing %q: %s", want, wire)
		}
	}
	// Verify custom MarshalJSON (Extra pattern) preserves Extra alongside revealed Secret.
	subBytes, _, subErr := marshalRequestBody(WebhookSubscription{
		ID:     "sub_1",
		Secret: NewSecret("whsec_wire_123456"),
		Extra:  map[string]json.RawMessage{"custom": json.RawMessage(`"v"`)},
	})
	if subErr != nil || !strings.Contains(string(subBytes), "whsec_wire_123456") || !strings.Contains(string(subBytes), `"custom":"v"`) {
		t.Fatalf("marshalRequestBody(WebhookSubscription) = (%s, %v)", subBytes, subErr)
	}
	if strings.Contains(wire, "empty_secret") || strings.Contains(wire, "[REDACTED]") {
		t.Fatalf("wire JSON leaked redacted or empty_secret: %s", wire)
	}
	if len(secrets) < 4 {
		t.Fatalf("collected secrets = %v, want at least 4 (3 secrets + email)", secrets)
	}

	// Standard json.Marshal on the same struct must still emit [REDACTED].
	stdJSON, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("json.Marshal(in) error = %v", err)
	}
	if strings.Contains(string(stdJSON), "ak_wire_secret_123") {
		t.Fatalf("std json.Marshal leaked secret: %s", stdJSON)
	}

	// Cover nil pointer, slice, map, and empty PII field name edge cases.
	var nilPtr *reqStruct
	if b, _, mErr := marshalRequestBody(nilPtr); mErr != nil || string(b) != "null" {
		t.Fatalf("marshalRequestBody(nil ptr) = (%q, %v)", string(b), mErr)
	}
	var nilSlice []Secret
	if b, _, mErr := marshalRequestBody(nilSlice); mErr != nil || string(b) != "null" {
		t.Fatalf("marshalRequestBody(nil slice) = (%q, %v)", string(b), mErr)
	}
	var nilMap map[string]Secret
	if b, _, mErr := marshalRequestBody(nilMap); mErr != nil || string(b) != "null" {
		t.Fatalf("marshalRequestBody(nil map) = (%q, %v)", string(b), mErr)
	}
	if isPIIFieldName("") {
		t.Fatal("empty field name should not be PII")
	}
}
