package supabase

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestNullableStates verifies unset, null, and value semantics for Nullable[T].
func TestNullableStates(t *testing.T) {
	t.Parallel()

	var unset Nullable[string]
	if !unset.IsZero() || unset.IsSet() || unset.IsNull() {
		t.Fatalf("unexpected unset state: %+v", unset)
	}
	if _, ok := unset.Value(); ok {
		t.Fatal("unset.Value() returned ok=true")
	}
	if b, err := json.Marshal(unset); err != nil || string(b) != "null" {
		t.Fatalf("Marshal(unset) = %s, %v", string(b), err)
	}

	n := Null[string]()
	if n.IsZero() || !n.IsSet() || !n.IsNull() {
		t.Fatalf("unexpected null state: %+v", n)
	}
	if _, ok := n.Value(); ok {
		t.Fatal("null.Value() returned ok=true")
	}
	if b, err := json.Marshal(n); err != nil || string(b) != "null" {
		t.Fatalf("Marshal(null) = %s, %v", string(b), err)
	}

	s := Some("hello")
	if s.IsZero() || !s.IsSet() || s.IsNull() {
		t.Fatalf("unexpected some state: %+v", s)
	}
	if v, ok := s.Value(); !ok || v != "hello" {
		t.Fatalf("some.Value() = %q, %v", v, ok)
	}
	if b, err := json.Marshal(s); err != nil || string(b) != `"hello"` {
		t.Fatalf("Marshal(some) = %s, %v", string(b), err)
	}

	// UnmarshalJSON: null, valid value, invalid type.
	var dec Nullable[int]
	if err := json.Unmarshal([]byte(`null`), &dec); err != nil || !dec.IsNull() {
		t.Fatalf("Unmarshal null = %+v, %v", dec, err)
	}
	if err := json.Unmarshal([]byte(`42`), &dec); err != nil {
		t.Fatalf("Unmarshal 42: %v", err)
	}
	if v, ok := dec.Value(); !ok || v != 42 {
		t.Fatalf("decoded = %d, %v", v, ok)
	}
	if err := json.Unmarshal([]byte(`"not-an-int"`), &dec); err == nil {
		t.Fatal("expected Unmarshal error for invalid type")
	}
}

// TestWireJSONAndExtraHelpers verifies marshalWireJSON reveals Secrets only on
// the wire while handling Nullable, Extra, slices, maps, omitempty, and omitzero.
func TestWireJSONAndExtraHelpers(t *testing.T) {
	t.Parallel()

	type inner struct {
		Token   Secret                     `json:"token,omitzero"`
		Skipped string                     `json:"-"`
		Note    Nullable[string]           `json:"note,omitzero"`
		NullVal Nullable[string]           `json:"null_val,omitzero"`
		Unset   Nullable[string]           `json:"unset,omitzero"`
		Count   int                        `json:"count,omitempty"`
		Flag    bool                       `json:"flag,omitempty"`
		Rate    float64                    `json:"rate,omitempty"`
		UCount  uint                       `json:"u_count,omitempty"`
		Ptr     *string                    `json:"ptr,omitempty"`
		List    []Secret                   `json:"list,omitempty"`
		Arr     [1]Secret                  `json:"arr"`
		Map     map[string]Secret          `json:"map,omitempty"`
		Raw     json.RawMessage            `json:"raw,omitempty"`
		Extra   map[string]json.RawMessage `json:"-"`
		unexp   string
	}

	val := inner{
		Token:   NewSecret("wire_secret_top_123"),
		Skipped: "no",
		Note:    Some("hi"),
		NullVal: Null[string](),
		List:    []Secret{NewSecret("wire_secret_list_456")},
		Arr:     [1]Secret{NewSecret("wire_secret_arr_789")},
		Map:     map[string]Secret{"k": NewSecret("wire_secret_map_000")},
		Raw:     json.RawMessage(`{"a":1}`),
		Extra:   map[string]json.RawMessage{"custom": json.RawMessage(`"kept"`)},
		unexp:   "hidden",
	}

	// Local json.Marshal must NOT leak secrets.
	localBytes, err := json.Marshal(val)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if strings.Contains(string(localBytes), "wire_secret_") {
		t.Fatalf("local json.Marshal leaked secret: %s", string(localBytes))
	}

	// marshalWireJSON reveals secrets and returns them for redaction.
	wireBytes, secrets, err := marshalWireJSON(val)
	if err != nil {
		t.Fatalf("marshalWireJSON: %v", err)
	}
	wireStr := string(wireBytes)
	for _, want := range []string{"wire_secret_top_123", "wire_secret_list_456", "wire_secret_arr_789", "wire_secret_map_000"} {
		if !strings.Contains(wireStr, want) {
			t.Fatalf("wire JSON missing %q: %s", want, wireStr)
		}
	}
	// Verify custom MarshalJSON (Extra pattern) preserves Extra alongside revealed Secret.
	withExtraBytes, _, extraErr := marshalWireJSON(SecretResponse{
		Name:  "MY_KEY",
		Value: NewSecret("wire_secret_extra_1"),
		Extra: map[string]json.RawMessage{"custom": json.RawMessage(`"kept"`)},
	})
	if extraErr != nil || !strings.Contains(string(withExtraBytes), "wire_secret_extra_1") || !strings.Contains(string(withExtraBytes), `"custom":"kept"`) {
		t.Fatalf("marshalWireJSON(SecretResponse) = (%s, %v)", withExtraBytes, extraErr)
	}
	if len(secrets) != 4 {
		t.Fatalf("collected %d secrets, want 4: %v", len(secrets), secrets)
	}

	// Struct with no secrets takes fast path.
	noSec := struct {
		Name string `json:"name"`
	}{Name: "ok"}
	b, s2, err := marshalWireJSON(noSec)
	if err != nil || len(s2) != 0 || string(b) != `{"name":"ok"}` {
		t.Fatalf("noSec = %s, %v, %v", string(b), s2, err)
	}

	// Nil / pointer / slice / map edge cases in prepareWireValue.
	var nilPtr *inner
	if b, _, err := marshalWireJSON(nilPtr); err != nil || string(b) != "null" {
		t.Fatalf("nilPtr = %s, %v", string(b), err)
	}
	if b, _, err := marshalWireJSON(nil); err != nil || string(b) != "null" {
		t.Fatalf("nil = %s, %v", string(b), err)
	}
	var nilSlice []Secret
	var nilMap map[string]Secret
	_, _, _ = marshalWireJSON(struct {
		S []Secret          `json:"s"`
		M map[string]Secret `json:"m"`
		N Nullable[Secret]  `json:"n,omitzero"`
	}{S: nilSlice, M: nilMap, N: Some(NewSecret("nullable_sec_123"))})

	// encodeFormBody covers Secrets, pointers, strings, and nil pointers.
	form, fsecs := encodeFormBody(&OAUTHTokenBody{
		GrantType:    new("authorization_code"),
		ClientID:     new("cid_1"),
		ClientSecret: NewSecret("csec_999"),
		RefreshToken: NewSecret("rtok_888"),
	})
	if form.Get("grant_type") != "authorization_code" || form.Get("client_id") != "cid_1" || form.Get("client_secret") != "csec_999" || len(fsecs) != 2 {
		t.Fatalf("encodeFormBody = %v, %v", form, fsecs)
	}
	var nilForm *OAUTHTokenBody
	if f2, _ := encodeFormBody(nilForm); len(f2) != 0 {
		t.Fatalf("encodeFormBody(nil) = %v", f2)
	}
}

// TestAnalyticsErrorAndJitAccessConfig verifies union marshaling/unmarshaling
// and Extra round-trips for AnalyticsError and JitAccessConfigResponse.
func TestAnalyticsErrorAndJitAccessConfig(t *testing.T) {
	t.Parallel()

	// AnalyticsError: null, string, object, invalid JSON.
	var ae AnalyticsError
	if err := json.Unmarshal([]byte(`null`), &ae); err != nil || ae.Text != "" || len(ae.Errors) != 0 {
		t.Fatalf("null = %+v, %v", ae, err)
	}
	if b, err := json.Marshal(ae); err != nil || string(b) != "null" {
		t.Fatalf("marshal empty = %s, %v", string(b), err)
	}
	if err := json.Unmarshal([]byte(`"query failed"`), &ae); err != nil || ae.Text != "query failed" {
		t.Fatalf("string = %+v, %v", ae, err)
	}
	if b, err := json.Marshal(ae); err != nil || string(b) != `"query failed"` {
		t.Fatalf("marshal string = %s, %v", string(b), err)
	}
	if err := json.Unmarshal([]byte(`{"code":400,"message":"bad sql","status":"INVALID_ARGUMENT","errors":[{"domain":"bq","location":"sql","locationType":"parameter","message":"syntax","reason":"invalid"}]}`), &ae); err != nil || len(ae.Errors) != 1 || ae.Status != "INVALID_ARGUMENT" {
		t.Fatalf("object = %+v, %v", ae, err)
	}
	if b, err := json.Marshal(ae); err != nil || !strings.Contains(string(b), `"locationType":"parameter"`) {
		t.Fatalf("marshal object = %s, %v", string(b), err)
	}
	aeRaw := AnalyticsError{Raw: json.RawMessage(`123`)}
	if b, err := json.Marshal(aeRaw); err != nil || string(b) != "123" {
		t.Fatalf("marshal raw = %s, %v", string(b), err)
	}
	if err := json.Unmarshal([]byte(`"unterminated`), &ae); err == nil {
		t.Fatal("expected invalid string error")
	}
	if err := json.Unmarshal([]byte(`{bad`), &ae); err == nil {
		t.Fatal("expected invalid object error")
	}

	// JitAccessConfigResponse with Extra round-trip.
	var jit JitAccessConfigResponse
	if err := json.Unmarshal([]byte(`{"state":"unavailable","unavailableReason":"ssl_enforcement_required","future_flag":true}`), &jit); err != nil {
		t.Fatalf("Unmarshal JitAccessConfigResponse: %v", err)
	}
	if jit.State != "unavailable" || jit.UnavailableReason != "ssl_enforcement_required" {
		t.Fatalf("unexpected jit: %+v", jit)
	}
	b, err := json.Marshal(jit)
	if err != nil || !strings.Contains(string(b), `"future_flag":true`) {
		t.Fatalf("Marshal JitAccessConfigResponse = %s, %v", string(b), err)
	}
	if err := json.Unmarshal([]byte(`"bad"`), &jit); err == nil {
		t.Fatal("expected error for non-object JitAccessConfigResponse")
	}
}
