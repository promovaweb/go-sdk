package licensing

import (
	"errors"
	"maps"
	"slices"
	"time"
)

// Status represents the lifecycle state of a license.
type Status string

const (
	// StatusActive indicates the license is active and usable.
	StatusActive Status = "active"
	// StatusSuspended indicates the license is temporarily paused.
	StatusSuspended Status = "suspended"
	// StatusRevoked indicates the license has been permanently revoked.
	StatusRevoked Status = "revoked"
	// StatusExpired indicates the license has passed its expiration timestamp.
	StatusExpired Status = "expired"
)

// Valid reports whether s is a supported license status.
func (s Status) Valid() bool {
	switch s {
	case StatusActive, StatusSuspended, StatusRevoked, StatusExpired:
		return true
	default:
		return false
	}
}

// String returns the string representation of s.
func (s Status) String() string {
	return string(s)
}

var (
	// ErrInvalidKey indicates a malformed license key or invalid prefix.
	ErrInvalidKey = errors.New("licensing: invalid license key")
	// ErrInvalidChecksum indicates a license key failed checksum verification.
	ErrInvalidChecksum = errors.New("licensing: invalid license key checksum")
	// ErrInvalidLicense indicates invalid license input fields.
	ErrInvalidLicense = errors.New("licensing: invalid license")
	// ErrLicenseNotFound indicates no matching license exists in the current tenant.
	ErrLicenseNotFound = errors.New("licensing: license not found")
	// ErrLicenseAlreadyExists indicates a license with the same ID or key already exists.
	ErrLicenseAlreadyExists = errors.New("licensing: license already exists")
	// ErrLicenseSuspended indicates the license is currently suspended.
	ErrLicenseSuspended = errors.New("licensing: license is suspended")
	// ErrLicenseRevoked indicates the license has been permanently revoked.
	ErrLicenseRevoked = errors.New("licensing: license is revoked")
	// ErrLicenseExpired indicates the license has expired.
	ErrLicenseExpired = errors.New("licensing: license is expired")
	// ErrMaxActivationsReached indicates all available seats/activations are occupied.
	ErrMaxActivationsReached = errors.New("licensing: max activations reached")
	// ErrActivationNotFound indicates the machine fingerprint is not activated on the license.
	ErrActivationNotFound = errors.New("licensing: activation not found")
	// ErrInvalidFingerprint indicates an empty or invalid machine fingerprint.
	ErrInvalidFingerprint = errors.New("licensing: invalid fingerprint")
	// ErrInvalidToken indicates a malformed offline token or invalid key/claims.
	ErrInvalidToken = errors.New("licensing: invalid offline token")
	// ErrInvalidSignature indicates an offline token failed Ed25519 signature verification.
	ErrInvalidSignature = errors.New("licensing: invalid offline token signature")
	// ErrTokenExpired indicates an offline token has expired.
	ErrTokenExpired = errors.New("licensing: offline token expired")
)

// License represents a multi-tenant software license with seat limits and entitlements.
type License struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	Key            string            `json:"key"`
	Product        string            `json:"product"`
	Plan           string            `json:"plan"`
	CustomerID     string            `json:"customer_id,omitempty"`
	Status         Status            `json:"status"`
	MaxActivations int               `json:"max_activations"`
	Entitlements   []string          `json:"entitlements,omitempty"`
	ExpiresAt      *time.Time        `json:"expires_at,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

// Clone returns a deep copy of l with defensive copies of slices, maps, and pointers.
func (l License) Clone() License {
	cp := l
	cp.Entitlements = slices.Clone(l.Entitlements)
	cp.Metadata = maps.Clone(l.Metadata)
	if l.ExpiresAt != nil {
		t := *l.ExpiresAt
		cp.ExpiresAt = &t
	}
	return cp
}

// IsExpired reports whether the license has an expiration time at or before now.
func (l License) IsExpired(now time.Time) bool {
	if l.ExpiresAt == nil {
		return false
	}
	return !now.Before(*l.ExpiresAt)
}

// HasEntitlement reports whether entitlement is granted by the license.
func (l License) HasEntitlement(entitlement string) bool {
	if entitlement == "" {
		return false
	}
	return slices.Contains(l.Entitlements, entitlement)
}

// Activation represents a single machine/seat bound to a license.
type Activation struct {
	LicenseID   string    `json:"license_id"`
	Fingerprint string    `json:"fingerprint"`
	Label       string    `json:"label,omitempty"`
	ActivatedAt time.Time `json:"activated_at"`
	LastSeenAt  time.Time `json:"last_seen_at"`
}

// VerificationResult contains the validated license, activation, and entitlements.
type VerificationResult struct {
	License      License    `json:"license"`
	Activation   Activation `json:"activation"`
	Entitlements []string   `json:"entitlements,omitempty"`
}
