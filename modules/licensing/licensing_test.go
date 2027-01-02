package licensing

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestGenerateAndValidateKey(t *testing.T) {
	key, err := GenerateKey("pro")
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}

	if !strings.HasPrefix(key, "PRO-") {
		t.Fatalf("expected uppercase prefix PRO-, got %q", key)
	}

	parts := strings.Split(key, "-")
	if len(parts) != 5 {
		t.Fatalf("expected 5 segments, got %d in %q", len(parts), key)
	}

	// Ensure body and checksum never contain ambiguous characters 0, O, 1, I.
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) != 4 {
			t.Fatalf("segment %d length = %d, want 4 (%q)", i, len(parts[i]), parts[i])
		}
		if strings.ContainsAny(parts[i], "0O1I") {
			t.Fatalf("segment %d contains ambiguous character: %q", i, parts[i])
		}
	}

	if err := ValidateKeyFormat(key); err != nil {
		t.Fatalf("ValidateKeyFormat(%q) unexpected error: %v", key, err)
	}
	if err := ValidateKeyFormat(strings.ToLower(key)); err != nil {
		t.Fatalf("ValidateKeyFormat(lowercase) unexpected error: %v", err)
	}

	// Mutating any single non-hyphen character must be detected.
	for i := 0; i < len(key); i++ {
		if key[i] == '-' {
			continue
		}
		mutated := []byte(key)
		// Pick a different valid character from the alphabet.
		if mutated[i] == 'A' {
			mutated[i] = 'B'
		} else {
			mutated[i] = 'A'
		}
		err := ValidateKeyFormat(string(mutated))
		if !errors.Is(err, ErrInvalidChecksum) {
			t.Fatalf("mutating index %d (%q -> %q): got %v, want ErrInvalidChecksum", i, key, string(mutated), err)
		}
	}

	invalidKeys := []string{
		"",
		"   ",
		" " + key,
		key + " ",
		"PRO-AAAA-BBBB-CCCC",
		"PRO-0000-AAAA-BBBB-CCCC",
		"PRO-OOOO-AAAA-BBBB-CCCC",
		"PRO-1111-AAAA-BBBB-CCCC",
		"PRO-IIII-AAAA-BBBB-CCCC",
		"-AAAA-BBBB-CCCC-DDDD",
		"PRO_1-AAAA-BBBB-CCCC-DDDD",
	}
	for _, bad := range invalidKeys {
		if err := ValidateKeyFormat(bad); err == nil {
			t.Fatalf("ValidateKeyFormat(%q) = nil, want error", bad)
		}
	}

	if _, err := GenerateKey(""); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("GenerateKey(\"\") = %v, want ErrInvalidKey", err)
	}
	if _, err := GenerateKey("PRO-BAD"); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("GenerateKey(\"PRO-BAD\") = %v, want ErrInvalidKey", err)
	}
}

func TestIssueActivateVerifyLifecycle(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	svc := NewService(
		NewMemoryStore(),
		WithClock(clock),
		WithDefaultPrefix("SDK"),
	)

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "cust_ana",
		Type:     identity.TypeUser,
		TenantID: "acme",
	})

	exp := now.Add(30 * 24 * time.Hour)
	lic, err := svc.Issue(ctx, IssueInput{
		Product:        "cli-pro",
		Plan:           "team",
		MaxActivations: 2,
		Entitlements:   []string{"sync", "ai-assist", "sync"},
		ExpiresAt:      &exp,
		Metadata:       map[string]string{"order": "ord_123"},
	})
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if !strings.HasPrefix(lic.Key, "SDK-") {
		t.Fatalf("expected SDK- prefix, got %q", lic.Key)
	}
	if lic.CustomerID != "cust_ana" {
		t.Fatalf("expected CustomerID cust_ana from identity context, got %q", lic.CustomerID)
	}
	if lic.Status != StatusActive {
		t.Fatalf("expected StatusActive, got %q", lic.Status)
	}
	if !slices.Equal(lic.Entitlements, []string{"sync", "ai-assist"}) {
		t.Fatalf("unexpected entitlements: %v", lic.Entitlements)
	}

	// Defensive copy check.
	lic.Entitlements[0] = "tampered"
	lic.Metadata["order"] = "tampered"
	fetched, err := svc.GetByKey(ctx, lic.Key)
	if err != nil {
		t.Fatalf("GetByKey failed: %v", err)
	}
	if fetched.Entitlements[0] != "sync" || fetched.Metadata["order"] != "ord_123" {
		t.Fatalf("defensive copy violated: %+v", fetched)
	}

	// Verify before activation must fail with ErrActivationNotFound.
	if _, err := svc.Verify(ctx, lic.Key, "fp-mac-1"); !errors.Is(err, ErrActivationNotFound) {
		t.Fatalf("Verify before activate: got %v, want ErrActivationNotFound", err)
	}

	// Activate seat 1.
	act1, err := svc.Activate(ctx, lic.Key, "fp-mac-1", "MacBook Pro")
	if err != nil {
		t.Fatalf("Activate seat 1 failed: %v", err)
	}
	if act1.LicenseID != lic.ID || act1.Fingerprint != "fp-mac-1" || act1.Label != "MacBook Pro" {
		t.Fatalf("unexpected activation 1: %+v", act1)
	}

	// Idempotent re-activation on same fingerprint advances LastSeenAt without consuming another seat.
	now = now.Add(2 * time.Hour)
	act1Again, err := svc.Activate(ctx, lic.Key, "fp-mac-1", "MacBook Pro M4")
	if err != nil {
		t.Fatalf("Idempotent Activate failed: %v", err)
	}
	if !act1Again.ActivatedAt.Equal(act1.ActivatedAt) {
		t.Fatalf("ActivatedAt changed on idempotent activation: %v vs %v", act1Again.ActivatedAt, act1.ActivatedAt)
	}
	if !act1Again.LastSeenAt.Equal(now) || act1Again.Label != "MacBook Pro M4" {
		t.Fatalf("expected updated LastSeenAt and Label, got %+v", act1Again)
	}

	// Activate seat 2.
	if _, err := svc.Activate(ctx, lic.Key, "fp-linux-2", "Workstation"); err != nil {
		t.Fatalf("Activate seat 2 failed: %v", err)
	}

	// Activate seat 3 must fail with ErrMaxActivationsReached.
	if _, err := svc.Activate(ctx, lic.Key, "fp-win-3", "Desktop"); !errors.Is(err, ErrMaxActivationsReached) {
		t.Fatalf("Activate seat 3: got %v, want ErrMaxActivationsReached", err)
	}

	// Verify active seat returns entitlements.
	now = now.Add(1 * time.Hour)
	res, err := svc.Verify(ctx, lic.Key, "fp-mac-1")
	if err != nil {
		t.Fatalf("Verify active seat failed: %v", err)
	}
	if !slices.Equal(res.Entitlements, []string{"sync", "ai-assist"}) {
		t.Fatalf("unexpected verified entitlements: %v", res.Entitlements)
	}
	if !res.Activation.LastSeenAt.Equal(now) {
		t.Fatalf("Verify did not update LastSeenAt: %v vs %v", res.Activation.LastSeenAt, now)
	}

	// Deactivate seat 2 frees capacity for seat 3.
	if err := svc.Deactivate(ctx, lic.Key, "fp-linux-2"); err != nil {
		t.Fatalf("Deactivate seat 2 failed: %v", err)
	}
	if _, err := svc.Verify(ctx, lic.Key, "fp-linux-2"); !errors.Is(err, ErrActivationNotFound) {
		t.Fatalf("Verify after Deactivate: got %v, want ErrActivationNotFound", err)
	}
	if _, err := svc.Activate(ctx, lic.Key, "fp-win-3", "Desktop"); err != nil {
		t.Fatalf("Activate seat 3 after Deactivate failed: %v", err)
	}

	seats, err := svc.ListActivations(ctx, lic.Key)
	if err != nil || len(seats) != 2 {
		t.Fatalf("ListActivations: len=%d err=%v, want 2 seats", len(seats), err)
	}

	// Suspend blocks Verify and Activate.
	suspended, err := svc.Suspend(ctx, lic.Key)
	if err != nil || suspended.Status != StatusSuspended {
		t.Fatalf("Suspend failed: lic=%+v err=%v", suspended, err)
	}
	if _, err := svc.Verify(ctx, lic.Key, "fp-mac-1"); !errors.Is(err, ErrLicenseSuspended) {
		t.Fatalf("Verify suspended: got %v, want ErrLicenseSuspended", err)
	}
	if _, err := svc.Activate(ctx, lic.Key, "fp-mac-1", ""); !errors.Is(err, ErrLicenseSuspended) {
		t.Fatalf("Activate suspended: got %v, want ErrLicenseSuspended", err)
	}

	// Advance clock past expiration and verify Renew reactivates license.
	now = exp.Add(24 * time.Hour)
	newExp := now.Add(60 * 24 * time.Hour)
	renewed, err := svc.Renew(ctx, lic.Key, newExp)
	if err != nil {
		t.Fatalf("Renew failed: %v", err)
	}
	if renewed.Status != StatusActive || renewed.ExpiresAt == nil || !renewed.ExpiresAt.Equal(newExp) {
		t.Fatalf("unexpected renewed license: %+v", renewed)
	}
	if _, err := svc.Verify(ctx, lic.Key, "fp-mac-1"); err != nil {
		t.Fatalf("Verify after Renew failed: %v", err)
	}

	// Advance clock past new expiration -> ErrLicenseExpired.
	now = newExp.Add(time.Second)
	if _, err := svc.Verify(ctx, lic.Key, "fp-mac-1"); !errors.Is(err, ErrLicenseExpired) {
		t.Fatalf("Verify expired: got %v, want ErrLicenseExpired", err)
	}

	// Revoke permanently blocks Verify, Suspend, and Renew.
	revoked, err := svc.Revoke(ctx, lic.Key)
	if err != nil || revoked.Status != StatusRevoked {
		t.Fatalf("Revoke failed: lic=%+v err=%v", revoked, err)
	}
	if _, err := svc.Verify(ctx, lic.Key, "fp-mac-1"); !errors.Is(err, ErrLicenseRevoked) {
		t.Fatalf("Verify revoked: got %v, want ErrLicenseRevoked", err)
	}
	if _, err := svc.Suspend(ctx, lic.Key); !errors.Is(err, ErrLicenseRevoked) {
		t.Fatalf("Suspend revoked: got %v, want ErrLicenseRevoked", err)
	}
	if _, err := svc.Renew(ctx, lic.Key, now.Add(30*24*time.Hour)); !errors.Is(err, ErrLicenseRevoked) {
		t.Fatalf("Renew revoked: got %v, want ErrLicenseRevoked", err)
	}
}

func TestOfflineTokenSignAndVerify(t *testing.T) {
	pub, priv, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair failed: %v", err)
	}

	now := time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)
	key, err := GenerateKey("PRO")
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}

	claims := OfflineClaims{
		LicenseID:    "lic_01",
		Key:          key,
		Product:      "desktop-app",
		Plan:         "enterprise",
		Fingerprint:  "hw-fp-999",
		Entitlements: []string{"offline-mode", "export-pdf"},
		IssuedAt:     now,
		ExpiresAt:    now.Add(7 * 24 * time.Hour),
	}

	token, err := SignOfflineToken(priv, claims)
	if err != nil {
		t.Fatalf("SignOfflineToken failed: %v", err)
	}

	// Valid verification before expiry.
	verified, err := VerifyOfflineToken(pub, token, now.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("VerifyOfflineToken valid token failed: %v", err)
	}
	if verified.LicenseID != claims.LicenseID || verified.Key != claims.Key || verified.Fingerprint != claims.Fingerprint {
		t.Fatalf("claims mismatch: got %+v, want %+v", verified, claims)
	}
	if !slices.Equal(verified.Entitlements, claims.Entitlements) {
		t.Fatalf("entitlements mismatch: got %v, want %v", verified.Entitlements, claims.Entitlements)
	}

	// Expired token must fail with ErrTokenExpired.
	if _, err := VerifyOfflineToken(pub, token, claims.ExpiresAt); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("VerifyOfflineToken at expiry: got %v, want ErrTokenExpired", err)
	}

	// Tampered payload must fail with ErrInvalidSignature.
	parts := strings.Split(token, ".")
	tamperedClaims := claims
	tamperedClaims.Entitlements = append(tamperedClaims.Entitlements, "super-admin")
	rawTampered, _ := json.Marshal(tamperedClaims)
	tamperedToken := base64.RawURLEncoding.EncodeToString(rawTampered) + "." + parts[1]
	if _, err := VerifyOfflineToken(pub, tamperedToken, now); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("VerifyOfflineToken tampered payload: got %v, want ErrInvalidSignature", err)
	}

	// Tampered signature must fail with ErrInvalidSignature.
	sigBytes, _ := base64.RawURLEncoding.DecodeString(parts[1])
	sigBytes[0] ^= 0xFF
	badSigToken := parts[0] + "." + base64.RawURLEncoding.EncodeToString(sigBytes)
	if _, err := VerifyOfflineToken(pub, badSigToken, now); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("VerifyOfflineToken tampered signature: got %v, want ErrInvalidSignature", err)
	}

	// Wrong public key must fail with ErrInvalidSignature.
	otherPub, _, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair(2) failed: %v", err)
	}
	if _, err := VerifyOfflineToken(otherPub, token, now); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("VerifyOfflineToken wrong public key: got %v, want ErrInvalidSignature", err)
	}

	// Invalid key sizes and malformed tokens must fail with ErrInvalidToken.
	if _, err := SignOfflineToken(ed25519.PrivateKey("short"), claims); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("SignOfflineToken short key: got %v, want ErrInvalidToken", err)
	}
	if _, err := VerifyOfflineToken(ed25519.PublicKey("short"), token, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("VerifyOfflineToken short key: got %v, want ErrInvalidToken", err)
	}
	if _, err := VerifyOfflineToken(pub, "not-a-valid-token", now); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("VerifyOfflineToken malformed: got %v, want ErrInvalidToken", err)
	}
}

func TestMultiTenantIsolationAndFailClosed(t *testing.T) {
	svc := NewService(NewMemoryStore())

	// Fail-closed: missing tenant in context must return tenant.ErrMissingTenant.
	bg := context.Background()
	validKey, _ := GenerateKey("APP")

	if _, err := svc.Issue(bg, IssueInput{Product: "p", Plan: "pro"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Issue without tenant: got %v, want tenant.ErrMissingTenant", err)
	}
	if _, err := svc.GetByKey(bg, validKey); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("GetByKey without tenant: got %v, want tenant.ErrMissingTenant", err)
	}
	if _, err := svc.Activate(bg, validKey, "fp", ""); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Activate without tenant: got %v, want tenant.ErrMissingTenant", err)
	}
	if _, err := svc.Verify(bg, validKey, "fp"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Verify without tenant: got %v, want tenant.ErrMissingTenant", err)
	}
	if err := svc.Deactivate(bg, validKey, "fp"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Deactivate without tenant: got %v, want tenant.ErrMissingTenant", err)
	}
	if _, err := svc.Suspend(bg, validKey); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Suspend without tenant: got %v, want tenant.ErrMissingTenant", err)
	}
	if _, err := svc.Revoke(bg, validKey); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Revoke without tenant: got %v, want tenant.ErrMissingTenant", err)
	}
	if _, err := svc.Renew(bg, validKey, time.Now().Add(time.Hour)); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Renew without tenant: got %v, want tenant.ErrMissingTenant", err)
	}

	// Tenant A issues and activates a license; Tenant B must never see or alter it.
	ctxA := tenant.MustWithTenant(bg, "tenant-a")
	ctxB := tenant.MustWithTenant(bg, "tenant-b")

	licA, err := svc.Issue(ctxA, IssueInput{
		Product:        "suite",
		Plan:           "pro",
		MaxActivations: 3,
		Entitlements:   []string{"reports"},
	})
	if err != nil {
		t.Fatalf("tenant A Issue failed: %v", err)
	}
	if _, err := svc.Activate(ctxA, licA.Key, "fp-a", "A1"); err != nil {
		t.Fatalf("tenant A Activate failed: %v", err)
	}

	if _, err := svc.GetByKey(ctxB, licA.Key); !errors.Is(err, ErrLicenseNotFound) {
		t.Fatalf("tenant B GetByKey: got %v, want ErrLicenseNotFound", err)
	}
	if _, err := svc.Activate(ctxB, licA.Key, "fp-b", "B1"); !errors.Is(err, ErrLicenseNotFound) {
		t.Fatalf("tenant B Activate: got %v, want ErrLicenseNotFound", err)
	}
	if _, err := svc.Verify(ctxB, licA.Key, "fp-a"); !errors.Is(err, ErrLicenseNotFound) {
		t.Fatalf("tenant B Verify: got %v, want ErrLicenseNotFound", err)
	}
	if _, err := svc.Revoke(ctxB, licA.Key); !errors.Is(err, ErrLicenseNotFound) {
		t.Fatalf("tenant B Revoke: got %v, want ErrLicenseNotFound", err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	const maxSeats = 5
	const workers = 30

	lic, err := svc.Issue(ctx, IssueInput{
		Product:        "engine",
		Plan:           "scale",
		MaxActivations: maxSeats,
		Entitlements:   []string{"cluster"},
	})
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}

	var succeeded atomic.Int32
	var limitErrs atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			fp := fmt.Sprintf("machine-%02d", idx)
			_, err := svc.Activate(ctx, lic.Key, fp, "worker")
			switch {
			case err == nil:
				succeeded.Add(1)
				if _, vErr := svc.Verify(ctx, lic.Key, fp); vErr != nil {
					t.Errorf("Verify(%s) failed: %v", fp, vErr)
				}
			case errors.Is(err, ErrMaxActivationsReached):
				limitErrs.Add(1)
			default:
				t.Errorf("unexpected error for %s: %v", fp, err)
			}
		}(i)
	}

	wg.Wait()

	if succeeded.Load() != maxSeats {
		t.Fatalf("succeeded = %d, want %d", succeeded.Load(), maxSeats)
	}
	if limitErrs.Load() != workers-maxSeats {
		t.Fatalf("limitErrs = %d, want %d", limitErrs.Load(), workers-maxSeats)
	}

	seats, err := svc.ListActivations(ctx, lic.Key)
	if err != nil {
		t.Fatalf("ListActivations failed: %v", err)
	}
	if len(seats) != maxSeats {
		t.Fatalf("stored seats = %d, want %d", len(seats), maxSeats)
	}
}
