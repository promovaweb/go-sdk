package brevo

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// TestSecretMasksAllRepresentations proves that Secret never leaks its raw
// value through fmt verbs (%v, %+v, %#v, %s, %q, %x, %X), String, GoString,
// slog, TextMarshaler, or JSON marshaling.
func TestSecretMasksAllRepresentations(t *testing.T) {
	t.Parallel()

	const raw = "sk_live_super_secret_987654321"
	hexRaw := hex.EncodeToString([]byte(raw))
	s := NewSecret(raw)

	if s.Reveal() != raw {
		t.Fatalf("Reveal() = %q, want %q", s.Reveal(), raw)
	}
	if s.IsZero() {
		t.Fatal("IsZero() = true for non-empty secret")
	}
	if !(Secret{}).IsZero() {
		t.Fatal("IsZero() = false for zero secret")
	}

	verbs := []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X"}
	for _, verb := range verbs {
		t.Run("fmt_"+verb, func(t *testing.T) {
			t.Parallel()
			out := fmt.Sprintf(verb, s)
			if strings.Contains(out, raw) || strings.Contains(strings.ToLower(out), hexRaw) {
				t.Fatalf("fmt.Sprintf(%q, secret) leaked credential: %q", verb, out)
			}
		})
	}

	type holder struct {
		// Token stores a secret inside an enclosing struct.
		Token Secret `json:"token,omitzero"`
	}
	h := holder{Token: s}
	for _, verb := range []string{"%v", "%+v", "%#v"} {
		out := fmt.Sprintf(verb, h)
		if strings.Contains(out, raw) {
			t.Fatalf("fmt.Sprintf(%q, holder) leaked credential: %q", verb, out)
		}
	}

	emptyJSON, err := json.Marshal(holder{})
	if err != nil {
		t.Fatalf("json.Marshal(empty holder) error = %v", err)
	}
	if string(emptyJSON) != "{}" {
		t.Fatalf("json.Marshal(empty holder) = %s, want {}", string(emptyJSON))
	}

	if got := s.String(); got != redactedValue {
		t.Fatalf("String() = %q, want %q", got, redactedValue)
	}
	if got := s.GoString(); strings.Contains(got, raw) {
		t.Fatalf("GoString() leaked credential: %q", got)
	}

	textBytes, err := s.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText() error = %v", err)
	}
	if strings.Contains(string(textBytes), raw) {
		t.Fatalf("MarshalText() leaked credential: %q", string(textBytes))
	}

	jsonBytes, err := json.Marshal(h)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if strings.Contains(string(jsonBytes), raw) {
		t.Fatalf("json.Marshal() leaked credential: %s", string(jsonBytes))
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	logger.Info("auth check", "secret", s)
	if strings.Contains(logBuf.String(), raw) {
		t.Fatalf("slog output leaked credential: %s", logBuf.String())
	}
}

// secretHolder keeps a [Secret] in an unexported field, where fmt cannot call
// its methods and falls back to reflection.
type secretHolder struct {
	// key is the credential that must stay hidden.
	key Secret
}

// TestSecretHiddenInUnexportedFields proves that formatting a struct containing
// a [Secret] in an unexported field never prints the raw credential.
func TestSecretHiddenInUnexportedFields(t *testing.T) {
	t.Parallel()

	const raw = "sk_live_unexported"
	for _, value := range []any{secretHolder{key: NewSecret(raw)}, &secretHolder{key: NewSecret(raw)}} {
		for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
			if got := fmt.Sprintf(format, value); strings.Contains(got, raw) {
				t.Errorf("Sprintf(%q, %T) leaked the secret: %s", format, value, got)
			}
		}
	}
}

// TestSecretUnmarshalJSON proves that Secret.UnmarshalJSON decodes JSON
// strings, treats empty string as zero, treats null as a no-op, and rejects
// non-string values without leaking raw input.
func TestSecretUnmarshalJSON(t *testing.T) {
	t.Parallel()

	// Decodes a JSON string into a Secret.
	var s Secret
	if err := json.Unmarshal([]byte(`"tok_live_123"`), &s); err != nil {
		t.Fatalf("Unmarshal(string) error = %v", err)
	}
	if s.Reveal() != "tok_live_123" {
		t.Fatalf("Reveal() = %q, want tok_live_123", s.Reveal())
	}

	// JSON null is a no-op that leaves an existing Secret untouched.
	if err := json.Unmarshal([]byte(`null`), &s); err != nil {
		t.Fatalf("Unmarshal(null) error = %v", err)
	}
	if s.Reveal() != "tok_live_123" {
		t.Fatalf("Reveal() after null = %q, want tok_live_123", s.Reveal())
	}

	// Empty JSON string resets to zero.
	if err := json.Unmarshal([]byte(`""`), &s); err != nil {
		t.Fatalf("Unmarshal(empty) error = %v", err)
	}
	if !s.IsZero() {
		t.Fatal("IsZero() after empty string = false, want true")
	}

	// Non-string JSON value returns an error without leaking input.
	var bad Secret
	err := json.Unmarshal([]byte(`123456789`), &bad)
	if err == nil {
		t.Fatal("Unmarshal(number) = nil, want error")
	}
	if strings.Contains(err.Error(), "123456789") {
		t.Fatalf("error leaked raw input: %v", err)
	}
}

// secretWireCustomMarshaler preserves Extra fields alongside a Secret to prove
// marshalRequestBody delegates to encoding/json without dropping custom
// MarshalJSON behavior.
type secretWireCustomMarshaler struct {
	// Token holds a credential revealed only on wire copies.
	Token Secret `json:"token"`
	// RawBytes verifies []byte stays base64-encoded.
	RawBytes []byte `json:"raw_bytes"`
	// RawJSON verifies json.RawMessage stays raw JSON.
	RawJSON json.RawMessage `json:"raw_json"`
	// Extra holds unknown fields preserved by MarshalJSON.
	Extra map[string]json.RawMessage `json:"-"`
}

// MarshalJSON encodes secretWireCustomMarshaler including Extra fields.
func (v secretWireCustomMarshaler) MarshalJSON() ([]byte, error) {
	type alias secretWireCustomMarshaler
	return marshalWithExtra(alias(v), v.Extra)
}

// TestSecretWireDesign covers cloneForWire, cloneEmbeddedStruct, MarshalText
// wire mode, custom MarshalJSON/Extra, []byte, json.RawMessage, arrays,
// interfaces, map keys, unexported embedded structs, cycle detection, and
// concurrent calls under -race.
func TestSecretWireDesign(t *testing.T) {
	t.Parallel()

	// Wire-enabled Secret reveals in MarshalText/MarshalJSON but still redacts
	// in String/GoString/Format/LogValue.
	wireSec := Secret{value: NewSecret("wire-tok-123").value, wire: true}
	if mt, err := wireSec.MarshalText(); err != nil || string(mt) != "wire-tok-123" {
		t.Fatalf("wire MarshalText = (%q, %v), want wire-tok-123", string(mt), err)
	}
	if wireSec.String() != redactedValue || strings.Contains(wireSec.GoString(), "wire-tok-123") {
		t.Fatalf("wire Secret leaked in String/GoString")
	}

	// Custom MarshalJSON with Extra, []byte, and json.RawMessage.
	custom := secretWireCustomMarshaler{
		Token:    NewSecret("custom-sec-999"),
		RawBytes: []byte("abc"),
		RawJSON:  json.RawMessage(`{"k":1}`),
		Extra:    map[string]json.RawMessage{"extra_field": json.RawMessage(`"kept"`)},
	}
	b, secrets, _, err := marshalRequestBody(custom)
	if err != nil {
		t.Fatalf("marshalRequestBody(custom): %v", err)
	}
	got := string(b)
	for _, want := range []string{`"token":"custom-sec-999"`, `"raw_bytes":"YWJj"`, `"raw_json":{"k":1}`, `"extra_field":"kept"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("custom wire JSON missing %s: %s", want, got)
		}
	}
	if len(secrets) != 1 || secrets[0] != "custom-sec-999" {
		t.Fatalf("secrets = %v, want [custom-sec-999]", secrets)
	}
	// Caller's value still redacts under direct json.Marshal.
	direct, _ := json.Marshal(custom)
	if strings.Contains(string(direct), "custom-sec-999") {
		t.Fatalf("direct json.Marshal leaked secret: %s", string(direct))
	}

	// Unexported embedded structs (nested), arrays, interfaces, map keys, and
	// unchanged values (no secrets).
	type deepEmbedded struct {
		DeepSecret Secret `json:"deep_secret"`
		Plain      string `json:"plain"`
	}
	type midEmbedded struct {
		deepEmbedded
		MidSecret Secret `json:"mid_secret"`
	}
	type complexCarrier struct {
		midEmbedded
		Arr        [2]Secret         `json:"arr"`
		PlainArr   [2]string         `json:"plain_arr"`
		Iface      any               `json:"iface"`
		NilIface   any               `json:"nil_iface"`
		PlainIface any               `json:"plain_iface"`
		KeyMap     map[Secret]string `json:"key_map"`
		PlainMap   map[string]string `json:"plain_map"`
		PlainList  []string          `json:"plain_list"`
	}
	secKey := NewSecret("map-key-secret")
	complexVal := complexCarrier{
		midEmbedded: midEmbedded{
			deepEmbedded: deepEmbedded{DeepSecret: NewSecret("deep-sec"), Plain: "ok"},
			MidSecret:    NewSecret("mid-sec"),
		},
		Arr:        [2]Secret{NewSecret("arr-sec-0"), NewSecret("arr-sec-1")},
		PlainArr:   [2]string{"a", "b"},
		Iface:      NewSecret("iface-sec"),
		PlainIface: "plain",
		KeyMap:     map[Secret]string{secKey: "val"},
		PlainMap:   map[string]string{"x": "y"},
		PlainList:  []string{"p"},
	}
	cb, csec, _, err := marshalRequestBody(&complexVal)
	if err != nil {
		t.Fatalf("marshalRequestBody(complex): %v", err)
	}
	cstr := string(cb)
	for _, want := range []string{"deep-sec", "mid-sec", "arr-sec-0", "arr-sec-1", "iface-sec", `"map-key-secret":"val"`} {
		if !strings.Contains(cstr, want) {
			t.Fatalf("complex wire JSON missing %s: %s", want, cstr)
		}
	}
	if len(csec) != 6 {
		t.Fatalf("expected 6 secrets, got %d (%v)", len(csec), csec)
	}

	// Unexported embedded struct without any secret (changed=false path).
	type plainEmbedded struct {
		Tag string `json:"tag"`
	}
	type plainWrapper struct {
		plainEmbedded
	}
	if pb, ps, _, err := marshalRequestBody(plainWrapper{plainEmbedded: plainEmbedded{Tag: "v"}}); err != nil || len(ps) != 0 || string(pb) != `{"tag":"v"}` {
		t.Fatalf("plainWrapper = (%s, %v, %v)", string(pb), ps, err)
	}

	// Cycle detection across pointer, slice, array, map key/value, interface,
	// struct field, and unexported embedded struct.
	type node struct {
		Next *node `json:"next"`
	}
	cycPtr := &node{}
	cycPtr.Next = cycPtr
	if _, _, _, err := marshalRequestBody(cycPtr); err == nil {
		t.Error("expected error for cyclic pointer")
	}

	var cycSlice []any
	cycSlice = append(cycSlice, nil)
	cycSlice[0] = cycSlice
	if _, _, _, err := marshalRequestBody(cycSlice); err == nil {
		t.Error("expected error for cyclic slice")
	}

	cycMap := map[string]any{}
	cycMap["self"] = cycMap
	if _, _, _, err := marshalRequestBody(cycMap); err == nil {
		t.Error("expected error for cyclic map")
	}

	cycKeyMap := map[*node]string{cycPtr: "v"}
	if _, _, _, err := marshalRequestBody(cycKeyMap); err == nil {
		t.Error("expected error for cyclic map key")
	}

	cycArr := [1]any{cycPtr}
	if _, _, _, err := marshalRequestBody(cycArr); err == nil {
		t.Error("expected error for cyclic array element")
	}

	type cycEmbedded struct {
		Loop *node `json:"loop"`
	}
	type cycMidEmbedded struct {
		cycEmbedded
	}
	type cycOuter struct {
		cycMidEmbedded
	}
	if _, _, _, err := marshalRequestBody(cycOuter{cycMidEmbedded: cycMidEmbedded{cycEmbedded: cycEmbedded{Loop: cycPtr}}}); err == nil {
		t.Error("expected error for cyclic unexported embedded struct")
	}

	// Concurrent calls on the same shared body under -race.
	done := make(chan error, 8)
	for range 8 {
		go func() {
			out, _, _, mErr := marshalRequestBody(&complexVal)
			if mErr != nil {
				done <- mErr
				return
			}
			if !strings.Contains(string(out), "deep-sec") {
				done <- fmt.Errorf("missing secret in concurrent marshal: %s", string(out))
				return
			}
			done <- nil
		}()
	}
	for range 8 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}
