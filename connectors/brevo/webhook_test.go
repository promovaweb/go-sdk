package brevo

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"testing"
)

// TestVerifyWebhookRequiresVerifier proves that VerifyWebhook and ParseWebhook
// fail with ErrWebhookNoVerifier when no verification option is configured.
func TestVerifyWebhookRequiresVerifier(t *testing.T) {
	t.Parallel()

	if err := VerifyWebhook(http.Header{}); !errors.Is(err, ErrWebhookNoVerifier) {
		t.Fatalf("VerifyWebhook() = %v, want ErrWebhookNoVerifier", err)
	}
	if _, err := ParseWebhook([]byte(`{"event":"delivered"}`), http.Header{}); !errors.Is(err, ErrWebhookNoVerifier) {
		t.Fatalf("ParseWebhook() = %v, want ErrWebhookNoVerifier", err)
	}
}

// TestVerifyWebhookBearer covers valid, missing, malformed, and wrong Bearer
// tokens.
func TestVerifyWebhookBearer(t *testing.T) {
	t.Parallel()

	tok := NewSecret("brevo-wh-bearer-secret")
	hdr := http.Header{"Authorization": []string{"Bearer " + tok.Reveal()}}

	if err := VerifyWebhook(hdr, nil, WithWebhookBearerToken(tok)); err != nil {
		t.Fatalf("VerifyWebhook(valid bearer) = %v", err)
	}
	if err := VerifyWebhook(hdr, WithWebhookBearerToken(NewSecret(""))); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("empty expected bearer = %v, want ErrWebhookUnauthorized", err)
	}
	if err := VerifyWebhook(nil, WithWebhookBearerToken(tok)); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("nil header = %v, want ErrWebhookUnauthorized", err)
	}
	if err := VerifyWebhook(http.Header{}, WithWebhookBearerToken(tok)); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("missing header = %v, want ErrWebhookUnauthorized", err)
	}
	wrong := http.Header{"Authorization": []string{"Bearer wrong-token"}}
	if err := VerifyWebhook(wrong, WithWebhookBearerToken(tok)); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("wrong bearer = %v, want ErrWebhookUnauthorized", err)
	}
}

// TestVerifyWebhookBasic covers valid, invalid, and malformed HTTP Basic
// authentication headers.
func TestVerifyWebhookBasic(t *testing.T) {
	t.Parallel()

	pass := NewSecret("brevo-wh-basic-pass")
	good := http.Header{"Authorization": []string{"Basic " + base64.StdEncoding.EncodeToString([]byte("brevo:"+pass.Reveal()))}}

	if err := VerifyWebhook(good, WithWebhookBasicAuth("brevo", pass)); err != nil {
		t.Fatalf("VerifyWebhook(valid basic) = %v", err)
	}
	if err := VerifyWebhook(good, WithWebhookBasicAuth("", NewSecret(""))); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("empty expected basic = %v, want ErrWebhookUnauthorized", err)
	}
	if err := VerifyWebhook(nil, WithWebhookBasicAuth("brevo", pass)); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("nil header = %v, want ErrWebhookUnauthorized", err)
	}
	if err := VerifyWebhook(http.Header{}, WithWebhookBasicAuth("brevo", pass)); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("missing header = %v, want ErrWebhookUnauthorized", err)
	}
	badB64 := http.Header{"Authorization": []string{"Basic !!!not-base64!!!"}}
	if err := VerifyWebhook(badB64, WithWebhookBasicAuth("brevo", pass)); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("bad base64 = %v, want ErrWebhookUnauthorized", err)
	}
	noColon := http.Header{"Authorization": []string{"Basic " + base64.StdEncoding.EncodeToString([]byte("nocolon"))}}
	if err := VerifyWebhook(noColon, WithWebhookBasicAuth("brevo", pass)); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("missing colon = %v, want ErrWebhookUnauthorized", err)
	}
	wrongPass := http.Header{"Authorization": []string{"Basic " + base64.StdEncoding.EncodeToString([]byte("brevo:wrong"))}}
	if err := VerifyWebhook(wrongPass, WithWebhookBasicAuth("brevo", pass)); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("wrong pass = %v, want ErrWebhookUnauthorized", err)
	}
}

// TestVerifyWebhookCIDR covers IPv4, IPv6, host:port, invalid remote addresses,
// and combined verifiers.
func TestVerifyWebhookCIDR(t *testing.T) {
	t.Parallel()

	p4 := netip.MustParsePrefix("185.107.232.0/24")
	p6 := netip.MustParsePrefix("2001:db8::/32")

	if err := VerifyWebhook(nil,
		WithWebhookAllowedCIDRs(netip.Prefix{}, p4, p6),
		WithWebhookRemoteAddr("185.107.232.15:54321"),
	); err != nil {
		t.Fatalf("valid IPv4 host:port = %v", err)
	}
	if err := VerifyWebhook(nil,
		WithWebhookAllowedCIDRs(p6),
		WithWebhookRemoteAddr("2001:db8::42"),
	); err != nil {
		t.Fatalf("valid IPv6 = %v", err)
	}
	if err := VerifyWebhook(nil,
		WithWebhookAllowedCIDRs(p4),
		WithWebhookRemoteAddr(""),
	); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("empty remoteAddr = %v, want ErrWebhookUnauthorized", err)
	}
	if err := VerifyWebhook(nil,
		WithWebhookAllowedCIDRs(p4),
		WithWebhookRemoteAddr("not-an-ip"),
	); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("invalid remoteAddr = %v, want ErrWebhookUnauthorized", err)
	}
	if err := VerifyWebhook(nil,
		WithWebhookAllowedCIDRs(p4),
		WithWebhookRemoteAddr("198.51.100.10:1234"),
	); !errors.Is(err, ErrWebhookUnauthorized) {
		t.Fatalf("outside CIDR = %v, want ErrWebhookUnauthorized", err)
	}
}

// TestParseWebhookTypedAndUnknown verifies typed decoding, unknown event type
// preservation, Extra round-trip, and JSON error handling.
func TestParseWebhookTypedAndUnknown(t *testing.T) {
	t.Parallel()

	tok := NewSecret("brevo-wh-parse-secret")
	hdr := http.Header{"Authorization": []string{"Bearer " + tok.Reveal()}}
	payload := []byte(`{"event":"custom_future_event","email":"ada@brevo.example","message-id":"<m1@brevo.example>","ts_event":1735689600,"future_flag":true}`)

	ev, err := ParseWebhook(payload, hdr, WithWebhookBearerToken(tok))
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if ev.Event != WebhookEventType("custom_future_event") || ev.MessageID != "<m1@brevo.example>" || ev.Timestamp != 1735689600 {
		t.Fatalf("unexpected decoded event: %+v", ev)
	}
	if string(ev.Extra["future_flag"]) != "true" {
		t.Fatalf("expected future_flag in Extra, got %+v", ev.Extra)
	}
	if len(ev.Raw) == 0 {
		t.Fatal("expected Raw payload to be populated")
	}
	reencoded, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(reencoded, &m); err != nil || m["future_flag"] != true {
		t.Fatalf("Extra lost on round-trip: %s", string(reencoded))
	}

	if _, err := ParseWebhook([]byte(`{bad json`), hdr, WithWebhookBearerToken(tok)); err == nil {
		t.Fatal("expected error for invalid JSON payload")
	}
}
