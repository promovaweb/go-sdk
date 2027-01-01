package n8n

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestNullableFlexIDAndBoolOrDefault verifies three-state Nullable[T], FlexID
// string/number/null decoding, and BoolOrDefault bool/string/null encoding.
func TestNullableFlexIDAndBoolOrDefault(t *testing.T) {
	t.Parallel()

	// Nullable[T]
	type box struct {
		A Nullable[string] `json:"a,omitzero"`
		B Nullable[string] `json:"b,omitzero"`
		C Nullable[string] `json:"c,omitzero"`
	}
	in := box{B: Null[string](), C: Value("hi")}
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("Marshal box: %v", err)
	}
	if string(raw) != `{"b":null,"c":"hi"}` {
		t.Fatalf("Marshal box = %s", string(raw))
	}
	var unset Nullable[string]
	if b, err := unset.MarshalJSON(); err != nil || string(b) != "null" {
		t.Fatalf("unset.MarshalJSON = (%q, %v)", string(b), err)
	}
	var out box
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("Unmarshal box: %v", err)
	}
	if out.A.Set || !out.B.Set || !out.B.IsNull || !out.C.Set || out.C.IsNull || out.C.Val != "hi" {
		t.Fatalf("out = %+v", out)
	}
	var bad Nullable[int]
	if err := json.Unmarshal([]byte(`"not-an-int"`), &bad); err == nil {
		t.Fatal("expected error decoding string into Nullable[int]")
	}

	// FlexID
	var id FlexID
	for _, tc := range []struct {
		in   string
		want FlexID
	}{
		{`"abc"`, "abc"},
		{`12345`, "12345"},
		{`null`, ""},
	} {
		if err := json.Unmarshal([]byte(tc.in), &id); err != nil || id != tc.want {
			t.Fatalf("FlexID(%s) = (%q, %v), want %q", tc.in, id, err, tc.want)
		}
	}
	if err := id.UnmarshalJSON([]byte(`true`)); err == nil {
		t.Fatal("expected error decoding bool into FlexID")
	}
	if err := id.UnmarshalJSON([]byte(`"bad`)); err == nil {
		t.Fatal("expected error decoding invalid string into FlexID")
	}

	// BoolOrDefault
	var bd BoolOrDefault
	if !bd.IsZero() {
		t.Fatal("zero BoolOrDefault must be IsZero")
	}
	if b, err := bd.MarshalJSON(); err != nil || string(b) != "null" {
		t.Fatalf("unset BoolOrDefault = (%q, %v)", string(b), err)
	}
	bd = BoolValue(true)
	if b, err := json.Marshal(bd); err != nil || string(b) != "true" {
		t.Fatalf("BoolValue(true) = (%q, %v)", string(b), err)
	}
	bd = DefaultSettingValue("DEFAULT")
	if b, err := json.Marshal(bd); err != nil || string(b) != `"DEFAULT"` {
		t.Fatalf("DefaultSettingValue = (%q, %v)", string(b), err)
	}
	if err := json.Unmarshal([]byte(`null`), &bd); err != nil || bd.Set {
		t.Fatalf("Unmarshal null BoolOrDefault = (%+v, %v)", bd, err)
	}
	if err := json.Unmarshal([]byte(`false`), &bd); err != nil || !bd.Set || bd.Bool {
		t.Fatalf("Unmarshal false BoolOrDefault = (%+v, %v)", bd, err)
	}
	if err := json.Unmarshal([]byte(`"DEFAULT"`), &bd); err != nil || !bd.IsDefault || bd.Default != "DEFAULT" {
		t.Fatalf("Unmarshal string BoolOrDefault = (%+v, %v)", bd, err)
	}
	if err := bd.UnmarshalJSON([]byte(`123`)); err == nil {
		t.Fatal("expected error decoding number into BoolOrDefault")
	}
	if err := bd.UnmarshalJSON([]byte(`"bad`)); err == nil {
		t.Fatal("expected error decoding invalid string into BoolOrDefault")
	}
}

// TestIdempotencyKeyAndWriteRetryPolicy verifies Idempotency-Key validation,
// WithPublishIfActive, and that PUT/DELETE only retry when Idempotency-Key is
// supplied.
func TestIdempotencyKeyAndWriteRetryPolicy(t *testing.T) {
	t.Parallel()

	// Validation errors
	if _, _, err := applyCallOptions([]CallOption{nil}); err == nil {
		t.Fatal("expected error for nil CallOption")
	}
	if _, _, err := applyCallOptions([]CallOption{WithIdempotencyKey("")}); err == nil {
		t.Fatal("expected error for empty idempotency key")
	}
	if _, _, err := applyCallOptions([]CallOption{WithIdempotencyKey(strings.Repeat("a", 129))}); err == nil {
		t.Fatal("expected error for >128 char idempotency key")
	}
	if _, _, err := applyCallOptions([]CallOption{WithIdempotencyKey("bad space")}); err == nil {
		t.Fatal("expected error for whitespace in idempotency key")
	}
	h, q, err := applyCallOptions([]CallOption{WithIdempotencyKey("key-123"), WithPublishIfActive(false)})
	if err != nil || h.Get("Idempotency-Key") != "key-123" || q["publishIfActive"] != "false" {
		t.Fatalf("applyCallOptions = (%v, %v, %v)", h, q, err)
	}

	// PUT never retries automatically; supported POST with Idempotency-Key DOES retry.
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if r.Header.Get("Idempotency-Key") == "idem-post-1" && n == 2 {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"wf_1","name":"Updated"}`))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"message":"busy"}`))
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	attempts.Store(0)
	if _, _, putErr := c.Workflows.Update(context.Background(), "wf_1", Workflow{Name: "X"}, WithPublishIfActive(false)); putErr == nil {
		t.Fatal("expected 503 error")
	}
	if attempts.Load() != 1 {
		t.Fatalf("PUT without Idempotency-Key attempts = %d, want 1", attempts.Load())
	}

	// PUT does not support Idempotency-Key in the OpenAPI contract and must fail
	// before sending any request.
	attempts.Store(0)
	if _, _, putErr := c.Workflows.Update(context.Background(), "wf_1", Workflow{Name: "X"}, WithIdempotencyKey("idem-put-1"), WithPublishIfActive(false)); !errors.Is(putErr, ErrIdempotencyKeyUnsupported) {
		t.Fatalf("PUT with Idempotency-Key error = %v, want ErrIdempotencyKeyUnsupported", putErr)
	}
	if attempts.Load() != 0 {
		t.Fatalf("PUT with unsupported Idempotency-Key sent %d requests, want 0", attempts.Load())
	}

	// Supported POST (POST /workflows) retries when Idempotency-Key is supplied.
	attempts.Store(0)
	wf, _, err := c.Workflows.Create(context.Background(), Workflow{Name: "X"}, WithIdempotencyKey("idem-post-1"))
	if err != nil || wf.Name != "Updated" {
		t.Fatalf("POST with Idempotency-Key = (%+v, %v)", wf, err)
	}
	if attempts.Load() != 2 {
		t.Fatalf("POST with Idempotency-Key attempts = %d, want 2", attempts.Load())
	}
}

// TestWireEncodingRevealsSecretsOnlyOnWire verifies that encodeRequestBody
// transmits Secret and Nullable[Secret] values over the wire while Secret
// itself always marshals as [REDACTED] when marshaled directly, and collects
// all secrets and PII for error redaction.
func TestWireEncodingRevealsSecretsOnlyOnWire(t *testing.T) {
	t.Parallel()

	type nested struct {
		Password Secret            `json:"password,omitzero"`
		Opt      Nullable[Secret]  `json:"opt,omitzero"`
		NullOpt  Nullable[Secret]  `json:"nullOpt,omitzero"`
		Email    string            `json:"email,omitempty"`
		Ignored  string            `json:"-"`
		Count    int               `json:"count,omitempty"`
		Flag     bool              `json:"flag,omitempty"`
		Rate     float64           `json:"rate,omitempty"`
		Ptr      *string           `json:"ptr,omitempty"`
		List     []Secret          `json:"list,omitempty"`
		Extra    map[string]Secret `json:"extra,omitempty"`
		hidden   string
	}

	in := nested{
		Password: NewSecret("top_secret_1"),
		Opt:      Value(NewSecret("top_secret_2")),
		NullOpt:  Null[Secret](),
		Email:    "user@example.com",
		Ignored:  "skip",
		List:     []Secret{NewSecret("top_secret_3")},
		Extra:    map[string]Secret{"k": NewSecret("top_secret_4")},
		hidden:   "unexported",
	}

	// Direct json.Marshal MUST redact!
	direct, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("direct json.Marshal: %v", err)
	}
	if strings.Contains(string(direct), "top_secret") {
		t.Fatalf("direct json.Marshal leaked secret: %s", string(direct))
	}

	// encodeRequestBody reveals for HTTPS wire payload and collects all secrets + PII
	wire, secrets, err := encodeRequestBody(in)
	if err != nil {
		t.Fatalf("encodeRequestBody: %v", err)
	}
	wireStr := string(wire)
	for _, want := range []string{"top_secret_1", "top_secret_2", "top_secret_3", "top_secret_4", `"nullOpt":null`} {
		if !strings.Contains(wireStr, want) {
			t.Fatalf("wire payload missing %q: %s", want, wireStr)
		}
	}
	if strings.Contains(wireStr, "skip") || strings.Contains(wireStr, "count") {
		t.Fatalf("wire payload included skipped/empty fields: %s", wireStr)
	}
	joined := strings.Join(secrets, " ")
	for _, want := range []string{"top_secret_1", "top_secret_2", "top_secret_3", "top_secret_4", "user@example.com"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("collected secrets missing %q: %v", want, secrets)
		}
	}

	// Edge cases: nil input, nil pointer, empty slice/map
	if b, s, err := encodeRequestBody(nil); err != nil || b != nil || s != nil {
		t.Fatalf("encodeRequestBody(nil) = (%v, %v, %v)", b, s, err)
	}
	var nilPtr *nested
	if b, _, err := encodeRequestBody(nilPtr); err != nil || string(b) != "null" {
		t.Fatalf("encodeRequestBody(nilPtr) = (%q, %v)", string(b), err)
	}
}
