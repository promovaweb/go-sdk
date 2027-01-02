package licensing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const defaultKeyPrefix = "LIC"

// Option configures a Service instance.
type Option func(*Service)

// WithClock overrides the clock used for timestamps and expiration checks.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithIDGenerator overrides the ID generator used for issued licenses.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.newID = fn
		}
	}
}

// WithDefaultPrefix sets the default serial key prefix when IssueInput.Prefix is empty.
func WithDefaultPrefix(prefix string) Option {
	return func(s *Service) {
		if strings.TrimSpace(prefix) != "" {
			s.defaultPrefix = prefix
		}
	}
}

// IssueInput holds parameters for issuing a new license.
type IssueInput struct {
	Prefix         string
	Key            string
	Product        string
	Plan           string
	CustomerID     string
	MaxActivations int
	Entitlements   []string
	ExpiresAt      *time.Time
	Metadata       map[string]string
}

// Service manages multi-tenant license issuance, seat activation, verification,
// and lifecycle transitions. Every method is fail-closed and requires a validated
// tenant in ctx via tenant.FromContext / tenant.Require.
type Service struct {
	store         Store
	now           func() time.Time
	newID         func() string
	defaultPrefix string
}

// NewService creates a Service backed by store.
// If store is nil, a new MemoryStore is created automatically.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	svc := &Service{
		store:         store,
		now:           func() time.Time { return time.Now().UTC() },
		newID:         defaultIDGenerator,
		defaultPrefix: defaultKeyPrefix,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

// Issue creates and persists a new license in the current tenant.
// If CustomerID is empty and an authenticated actor exists in ctx via identity.FromContext,
// the actor's ID is used as CustomerID.
func (s *Service) Issue(ctx context.Context, input IssueInput) (License, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return License{}, err
	}

	product := strings.TrimSpace(input.Product)
	if product == "" {
		return License{}, fmt.Errorf("%w: product is required", ErrInvalidLicense)
	}
	plan := strings.TrimSpace(input.Plan)
	if plan == "" {
		return License{}, fmt.Errorf("%w: plan is required", ErrInvalidLicense)
	}

	maxAct := input.MaxActivations
	if maxAct < 0 {
		return License{}, fmt.Errorf("%w: max_activations cannot be negative", ErrInvalidLicense)
	}
	if maxAct == 0 {
		maxAct = 1
	}

	key := input.Key
	if key != "" {
		if err := ValidateKeyFormat(key); err != nil {
			return License{}, err
		}
		key = NormalizeKey(key)
	} else {
		prefix := input.Prefix
		if prefix == "" {
			prefix = s.defaultPrefix
		}
		key, err = GenerateKey(prefix)
		if err != nil {
			return License{}, err
		}
	}

	customerID := strings.TrimSpace(input.CustomerID)
	if customerID == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			customerID = actor.ID
		}
	}

	var expiresAt *time.Time
	if input.ExpiresAt != nil {
		t := input.ExpiresAt.UTC()
		expiresAt = &t
	}

	now := s.now().UTC()
	lic := License{
		ID:             "lic_" + s.newID(),
		TenantID:       tenantID,
		Key:            key,
		Product:        product,
		Plan:           plan,
		CustomerID:     customerID,
		Status:         StatusActive,
		MaxActivations: maxAct,
		Entitlements:   cleanEntitlements(input.Entitlements),
		ExpiresAt:      expiresAt,
		Metadata:       maps.Clone(input.Metadata),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.store.CreateLicense(ctx, tenantID, lic); err != nil {
		return License{}, err
	}
	return lic.Clone(), nil
}

// GetByKey validates the key format and checksum and returns the license for the current tenant.
func (s *Service) GetByKey(ctx context.Context, key string) (License, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return License{}, err
	}
	if err := ValidateKeyFormat(key); err != nil {
		return License{}, err
	}
	return s.store.GetLicenseByKey(ctx, tenantID, NormalizeKey(key))
}

// Activate binds a machine fingerprint to a license in the current tenant.
// Re-activating the same fingerprint is idempotent and refreshes LastSeenAt.
// Exceeding MaxActivations for a new fingerprint returns ErrMaxActivationsReached.
func (s *Service) Activate(ctx context.Context, key, fingerprint, label string) (Activation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Activation{}, err
	}
	if err := ValidateKeyFormat(key); err != nil {
		return Activation{}, err
	}
	fp := strings.TrimSpace(fingerprint)
	if fp == "" {
		return Activation{}, ErrInvalidFingerprint
	}

	lic, err := s.store.GetLicenseByKey(ctx, tenantID, NormalizeKey(key))
	if err != nil {
		return Activation{}, err
	}

	now := s.now().UTC()
	if err := checkLicenseUsable(lic, now); err != nil {
		return Activation{}, err
	}

	act := Activation{
		LicenseID:   lic.ID,
		Fingerprint: fp,
		Label:       strings.TrimSpace(label),
		ActivatedAt: now,
		LastSeenAt:  now,
	}
	return s.store.ActivateSeat(ctx, tenantID, lic.ID, lic.MaxActivations, act)
}

// Verify checks license status, expiration, and active machine fingerprint,
// returning the license entitlements on success.
func (s *Service) Verify(ctx context.Context, key, fingerprint string) (VerificationResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return VerificationResult{}, err
	}
	if err := ValidateKeyFormat(key); err != nil {
		return VerificationResult{}, err
	}
	fp := strings.TrimSpace(fingerprint)
	if fp == "" {
		return VerificationResult{}, ErrInvalidFingerprint
	}

	lic, err := s.store.GetLicenseByKey(ctx, tenantID, NormalizeKey(key))
	if err != nil {
		return VerificationResult{}, err
	}

	now := s.now().UTC()
	if err := checkLicenseUsable(lic, now); err != nil {
		return VerificationResult{}, err
	}

	act, err := s.store.TouchActivation(ctx, tenantID, lic.ID, fp, now)
	if err != nil {
		return VerificationResult{}, err
	}

	return VerificationResult{
		License:      lic.Clone(),
		Activation:   act,
		Entitlements: slices.Clone(lic.Entitlements),
	}, nil
}

// Deactivate releases the seat occupied by fingerprint on the given license.
func (s *Service) Deactivate(ctx context.Context, key, fingerprint string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if err := ValidateKeyFormat(key); err != nil {
		return err
	}
	fp := strings.TrimSpace(fingerprint)
	if fp == "" {
		return ErrInvalidFingerprint
	}

	lic, err := s.store.GetLicenseByKey(ctx, tenantID, NormalizeKey(key))
	if err != nil {
		return err
	}
	return s.store.DeleteActivation(ctx, tenantID, lic.ID, fp)
}

// ListActivations returns all active seats for the given license in the current tenant.
func (s *Service) ListActivations(ctx context.Context, key string) ([]Activation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := ValidateKeyFormat(key); err != nil {
		return nil, err
	}

	lic, err := s.store.GetLicenseByKey(ctx, tenantID, NormalizeKey(key))
	if err != nil {
		return nil, err
	}
	return s.store.ListActivations(ctx, tenantID, lic.ID)
}

// Suspend temporarily suspends a license. Revoked licenses cannot be suspended.
func (s *Service) Suspend(ctx context.Context, key string) (License, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return License{}, err
	}
	if err := ValidateKeyFormat(key); err != nil {
		return License{}, err
	}

	lic, err := s.store.GetLicenseByKey(ctx, tenantID, NormalizeKey(key))
	if err != nil {
		return License{}, err
	}
	if lic.Status == StatusRevoked {
		return License{}, ErrLicenseRevoked
	}

	lic.Status = StatusSuspended
	lic.UpdatedAt = s.now().UTC()
	if err := s.store.UpdateLicense(ctx, tenantID, lic); err != nil {
		return License{}, err
	}
	return lic.Clone(), nil
}

// Revoke permanently revokes a license.
func (s *Service) Revoke(ctx context.Context, key string) (License, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return License{}, err
	}
	if err := ValidateKeyFormat(key); err != nil {
		return License{}, err
	}

	lic, err := s.store.GetLicenseByKey(ctx, tenantID, NormalizeKey(key))
	if err != nil {
		return License{}, err
	}

	lic.Status = StatusRevoked
	lic.UpdatedAt = s.now().UTC()
	if err := s.store.UpdateLicense(ctx, tenantID, lic); err != nil {
		return License{}, err
	}
	return lic.Clone(), nil
}

// Renew extends a license expiration date and reactivates expired or suspended licenses
// when newExpiresAt is in the future. Revoked licenses cannot be renewed.
func (s *Service) Renew(ctx context.Context, key string, newExpiresAt time.Time) (License, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return License{}, err
	}
	if err := ValidateKeyFormat(key); err != nil {
		return License{}, err
	}
	if newExpiresAt.IsZero() {
		return License{}, fmt.Errorf("%w: new expiration time is required", ErrInvalidLicense)
	}

	lic, err := s.store.GetLicenseByKey(ctx, tenantID, NormalizeKey(key))
	if err != nil {
		return License{}, err
	}
	if lic.Status == StatusRevoked {
		return License{}, ErrLicenseRevoked
	}

	now := s.now().UTC()
	exp := newExpiresAt.UTC()
	lic.ExpiresAt = &exp
	if exp.After(now) {
		lic.Status = StatusActive
	} else {
		lic.Status = StatusExpired
	}
	lic.UpdatedAt = now

	if err := s.store.UpdateLicense(ctx, tenantID, lic); err != nil {
		return License{}, err
	}
	return lic.Clone(), nil
}

func checkLicenseUsable(lic License, now time.Time) error {
	switch lic.Status {
	case StatusRevoked:
		return ErrLicenseRevoked
	case StatusSuspended:
		return ErrLicenseSuspended
	case StatusExpired:
		return ErrLicenseExpired
	}
	if lic.IsExpired(now) {
		return ErrLicenseExpired
	}
	return nil
}

func cleanEntitlements(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func defaultIDGenerator() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("licensing: crypto/rand failed: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}
