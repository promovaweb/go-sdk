package api_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/api"
)

func TestSecretMasking(t *testing.T) {
	const raw = "sk_live_super_secret_token_987654"
	s := api.Secret(raw)

	if got := s.Value(); got != raw {
		t.Fatalf("Value() = %q, want %q", got, raw)
	}

	if got := s.String(); got != "[REDACTED]" {
		t.Fatalf("String() = %q, want [REDACTED]", got)
	}

	if got := s.GoString(); got != "[REDACTED]" {
		t.Fatalf("GoString() = %q, want [REDACTED]", got)
	}

	formatted := fmt.Sprintf("s=%s v=%v go=%#v", s, s, s)
	if strings.Contains(formatted, raw) {
		t.Fatalf("fmt.Sprintf leaked secret: %q", formatted)
	}
	if formatted != "s=[REDACTED] v=[REDACTED] go=[REDACTED]" {
		t.Fatalf("unexpected fmt output: %q", formatted)
	}

	text, err := s.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText() error: %v", err)
	}
	if string(text) != "[REDACTED]" {
		t.Fatalf("MarshalText() = %q, want [REDACTED]", string(text))
	}

	payload := struct {
		Token api.Secret `json:"token"`
	}{Token: s}

	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json.Marshal() error: %v", err)
	}
	if strings.Contains(string(encoded), raw) {
		t.Fatalf("json.Marshal leaked secret: %s", string(encoded))
	}
	if string(encoded) != `{"token":"[REDACTED]"}` {
		t.Fatalf("json.Marshal() = %s, want {\"token\":\"[REDACTED]\"}", string(encoded))
	}
}
