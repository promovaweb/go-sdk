package supabase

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
