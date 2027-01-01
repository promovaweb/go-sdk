package chatwoot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// TestComputeIdentifierHashFixedVector verifies W2 against a fixed HMAC-SHA256
// test vector and rejects empty inputs.
func TestComputeIdentifierHashFixedVector(t *testing.T) {
	// HMAC-SHA256(key="inbox_hmac_secret", msg="user-42")
	const want = "fef89ab16dcb531ff0999e68ff1ccc792903f6dcd3be618e7fa3c6f798ee0af8"
	got, err := ComputeIdentifierHash("user-42", NewSecret("inbox_hmac_secret"))
	if err != nil {
		t.Fatalf("ComputeIdentifierHash: %v", err)
	}
	if got != want {
		t.Fatalf("want %s, got %s", want, got)
	}

	if _, err := ComputeIdentifierHash("", NewSecret("k")); err == nil {
		t.Fatal("expected error for empty identifier")
	}
	if _, err := ComputeIdentifierHash("user-42", Secret{}); err == nil {
		t.Fatal("expected error for empty hmac token")
	}
}

// TestResponseSecretsNeverLeak verifies that sensitive response fields
// (hmac_token, access_token, secret, hmac_identifier, pubsub_token) decode into
// Secret and never appear in String, %+v, MarshalJSON, or slog output.
func TestResponseSecretsNeverLeak(t *testing.T) {
	const rawSecret = "super_sensitive_token_987654"

	var inbox Inbox
	if err := json.Unmarshal([]byte(`{"id":1,"name":"Web","hmac_token":"`+rawSecret+`"}`), &inbox); err != nil {
		t.Fatalf("unmarshal inbox: %v", err)
	}
	if inbox.HMACToken.Reveal() != rawSecret {
		t.Fatalf("HMACToken not decoded")
	}

	var prof Profile
	if err := json.Unmarshal([]byte(`{"id":1,"access_token":"`+rawSecret+`","hmac_identifier":"`+rawSecret+`","pubsub_token":"`+rawSecret+`"}`), &prof); err != nil {
		t.Fatalf("unmarshal profile: %v", err)
	}
	if prof.HMACIdentifier.Reveal() != rawSecret || prof.AccessToken.Reveal() != rawSecret || prof.PubSubToken.Reveal() != rawSecret {
		t.Fatalf("Profile secrets not decoded")
	}

	var wh Webhook
	if err := json.Unmarshal([]byte(`{"id":1,"url":"https://x.test","secret":"`+rawSecret+`"}`), &wh); err != nil {
		t.Fatalf("unmarshal webhook: %v", err)
	}
	if wh.Secret.Reveal() != rawSecret {
		t.Fatalf("Webhook secret not decoded")
	}

	// Verify no leak in String, %+v, MarshalJSON, or slog.
	for _, s := range []Secret{inbox.HMACToken, prof.HMACIdentifier, prof.AccessToken, prof.PubSubToken, wh.Secret} {
		if strings.Contains(s.String(), rawSecret) || strings.Contains(fmt.Sprintf("%+v", s), rawSecret) {
			t.Fatal("secret leaked in fmt/String")
		}
		b, err := json.Marshal(s)
		if err != nil || strings.Contains(string(b), rawSecret) {
			t.Fatalf("secret leaked in MarshalJSON: %s %v", b, err)
		}
		var logBuf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logBuf, nil))
		logger.Info("check", "tok", s)
		if strings.Contains(logBuf.String(), rawSecret) {
			t.Fatalf("secret leaked in slog: %s", logBuf.String())
		}
	}

	// Secret.UnmarshalJSON handles null, empty string, and invalid non-string JSON.
	var s Secret
	if err := json.Unmarshal([]byte(`null`), &s); err != nil || !s.IsZero() {
		t.Fatalf("unmarshal null: %v %v", s.IsZero(), err)
	}
	if err := json.Unmarshal([]byte(`""`), &s); err != nil || !s.IsZero() {
		t.Fatalf("unmarshal empty: %v %v", s.IsZero(), err)
	}
	if err := json.Unmarshal([]byte(`123`), &s); err == nil {
		t.Fatal("expected error unmarshaling number into Secret")
	}
}
