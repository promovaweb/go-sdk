package webhooks

import (
	"errors"
	"testing"
	"time"
)

func TestSignAndVerify(t *testing.T) {
	secret := "whsec_test_secret_123"
	id := "evt_01"
	ts := time.Now().UTC().Truncate(time.Second)
	payload := []byte(`{"amount":1000,"currency":"BRL"}`)

	sig := Sign(secret, id, ts, payload)
	if sig == "" {
		t.Fatal("expected non-empty signature")
	}

	if err := Verify(secret, id, ts, payload, sig, DefaultTolerance); err != nil {
		t.Fatalf("expected valid signature, got error: %v", err)
	}
}

func TestVerifyTamperedPayloadOrSignature(t *testing.T) {
	secret := "whsec_test_secret_123"
	id := "evt_02"
	ts := time.Now().UTC().Truncate(time.Second)
	payload := []byte(`{"status":"paid"}`)
	sig := Sign(secret, id, ts, payload)

	if err := Verify(secret, id, ts, []byte(`{"status":"refunded"}`), sig, DefaultTolerance); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature for tampered payload, got %v", err)
	}

	if err := Verify(secret, id, ts, payload, "v1=deadbeef", DefaultTolerance); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature for tampered sig, got %v", err)
	}

	if err := Verify("", id, ts, payload, sig, DefaultTolerance); !errors.Is(err, ErrEmptySecret) {
		t.Fatalf("expected ErrEmptySecret, got %v", err)
	}
}

func TestVerifyTimestampExpired(t *testing.T) {
	secret := "whsec_test_secret_123"
	id := "evt_03"
	oldTS := time.Now().UTC().Add(-10 * time.Minute)
	payload := []byte(`{"ok":true}`)
	sig := Sign(secret, id, oldTS, payload)

	if err := Verify(secret, id, oldTS, payload, sig, 5*time.Minute); !errors.Is(err, ErrTimestampExpired) {
		t.Fatalf("expected ErrTimestampExpired for old timestamp, got %v", err)
	}

	futureTS := time.Now().UTC().Add(10 * time.Minute)
	futureSig := Sign(secret, id, futureTS, payload)
	if err := Verify(secret, id, futureTS, payload, futureSig, 5*time.Minute); !errors.Is(err, ErrTimestampExpired) {
		t.Fatalf("expected ErrTimestampExpired for future timestamp, got %v", err)
	}

	// Negative tolerance disables replay window check.
	if err := Verify(secret, id, oldTS, payload, sig, -1); err != nil {
		t.Fatalf("expected nil when tolerance disabled, got %v", err)
	}
}

func TestVerifyAnySecretRotation(t *testing.T) {
	oldSecret := "whsec_old"
	newSecret := "whsec_new"
	id := "evt_rot_1"
	ts := time.Now().UTC().Truncate(time.Second)
	payload := []byte(`{"rotated":true}`)

	sigOld := Sign(oldSecret, id, ts, payload)
	sigNew := Sign(newSecret, id, ts, payload)

	secrets := []string{newSecret, oldSecret}

	if err := VerifyAny(secrets, id, ts, payload, sigOld, DefaultTolerance); err != nil {
		t.Fatalf("expected old secret to verify during rotation, got %v", err)
	}
	if err := VerifyAny(secrets, id, ts, payload, sigNew, DefaultTolerance); err != nil {
		t.Fatalf("expected new secret to verify during rotation, got %v", err)
	}
	if err := VerifyAny(secrets, id, ts, payload, Sign("whsec_other", id, ts, payload), DefaultTolerance); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature for unknown secret, got %v", err)
	}
	if err := VerifyAny([]string{"", ""}, id, ts, payload, sigNew, DefaultTolerance); !errors.Is(err, ErrEmptySecret) {
		t.Fatalf("expected ErrEmptySecret when all secrets empty, got %v", err)
	}
}
