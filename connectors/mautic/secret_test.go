package mautic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// TestSecretRedactionAndUnmarshal verifies Secret redaction and JSON unmarshaling.
func TestSecretRedactionAndUnmarshal(t *testing.T) {
	const raw = "super-secret-value-123"
	sec := NewSecret(raw)

	if sec.IsZero() {
		t.Fatal("expected non-zero secret")
	}
	if !(Secret{}).IsZero() {
		t.Fatal("expected zero secret")
	}
	if sec.Reveal() != raw {
		t.Fatalf("Reveal() = %q, want %q", sec.Reveal(), raw)
	}
	if (Secret{}).Reveal() != "" {
		t.Fatal("expected empty reveal for zero secret")
	}

	checks := []string{
		sec.String(),
		sec.GoString(),
		fmt.Sprintf("%v", sec),
		fmt.Sprintf("%+v", sec),
		fmt.Sprintf("%#v", sec),
		fmt.Sprintf("%s", sec),
		fmt.Sprintf("%q", sec),
		fmt.Sprintf("%x", sec),
	}
	for _, s := range checks {
		if strings.Contains(s, raw) {
			t.Fatalf("secret leaked in formatted output: %q", s)
		}
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, nil))
	logger.Info("auth", "secret", sec)
	if strings.Contains(logBuf.String(), raw) {
		t.Fatalf("secret leaked in slog: %s", logBuf.String())
	}

	tb, err := sec.MarshalText()
	if err != nil || strings.Contains(string(tb), raw) {
		t.Fatalf("MarshalText leaked or errored: %q %v", tb, err)
	}
	jb, err := json.Marshal(sec)
	if err != nil || strings.Contains(string(jb), raw) {
		t.Fatalf("MarshalJSON leaked or errored: %q %v", jb, err)
	}

	// UnmarshalJSON decodes string, accepts null, rejects non-string.
	var decoded Secret
	if err := json.Unmarshal([]byte(`"whsec-abc"`), &decoded); err != nil {
		t.Fatalf("UnmarshalJSON string: %v", err)
	}
	if decoded.Reveal() != "whsec-abc" {
		t.Fatalf("decoded = %q, want whsec-abc", decoded.Reveal())
	}
	if err := json.Unmarshal([]byte(`null`), &decoded); err != nil {
		t.Fatalf("UnmarshalJSON null: %v", err)
	}
	if !decoded.IsZero() {
		t.Fatal("expected zero secret after null")
	}
	if err := json.Unmarshal([]byte(`123`), &decoded); err == nil {
		t.Fatal("expected error for non-string secret JSON")
	}
}
