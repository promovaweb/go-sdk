package licensing

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"
)

// Store defines the multi-tenant persistence contract for licenses and activations.
// Every method receives tenantID explicitly to enforce strict tenant isolation.
type Store interface {
	CreateLicense(ctx context.Context, tenantID string, lic License) error
	GetLicenseByKey(ctx context.Context, tenantID, key string) (License, error)
	GetLicenseByID(ctx context.Context, tenantID, id string) (License, error)
	UpdateLicense(ctx context.Context, tenantID string, lic License) error
	ActivateSeat(ctx context.Context, tenantID, licenseID string, maxActivations int, act Activation) (Activation, error)
	GetActivation(ctx context.Context, tenantID, licenseID, fingerprint string) (Activation, error)
	TouchActivation(ctx context.Context, tenantID, licenseID, fingerprint string, seenAt time.Time) (Activation, error)
	DeleteActivation(ctx context.Context, tenantID, licenseID, fingerprint string) error
	ListActivations(ctx context.Context, tenantID, licenseID string) ([]Activation, error)
}

type tenantBucket struct {
	licensesByID  map[string]License
	licenseIDByKey map[string]string
	activations   map[string]map[string]Activation // licenseID -> fingerprint -> Activation
}

func newTenantBucket() *tenantBucket {
	return &tenantBucket{
		licensesByID:   make(map[string]License),
		licenseIDByKey: make(map[string]string),
		activations:    make(map[string]map[string]Activation),
	}
}

// MemoryStore is a concurrency-safe in-memory implementation of Store
// with strict per-tenant isolation and defensive copies.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}

// NewMemoryStore creates an initialized in-memory Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]*tenantBucket),
	}
}

func (m *MemoryStore) bucket(tenantID string, create bool) *tenantBucket {
	b, ok := m.tenants[tenantID]
	if !ok && create {
		b = newTenantBucket()
		m.tenants[tenantID] = b
	}
	return b
}

// CreateLicense stores a new license inside tenantID.
func (m *MemoryStore) CreateLicense(_ context.Context, tenantID string, lic License) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b := m.bucket(tenantID, true)
	if _, exists := b.licensesByID[lic.ID]; exists {
		return ErrLicenseAlreadyExists
	}
	if _, exists := b.licenseIDByKey[lic.Key]; exists {
		return ErrLicenseAlreadyExists
	}

	cp := lic.Clone()
	cp.TenantID = tenantID
	b.licensesByID[cp.ID] = cp
	b.licenseIDByKey[cp.Key] = cp.ID
	return nil
}

// GetLicenseByKey retrieves a license by its normalized key within tenantID.
func (m *MemoryStore) GetLicenseByKey(_ context.Context, tenantID, key string) (License, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b := m.bucket(tenantID, false)
	if b == nil {
		return License{}, ErrLicenseNotFound
	}
	id, ok := b.licenseIDByKey[key]
	if !ok {
		return License{}, ErrLicenseNotFound
	}
	lic, ok := b.licensesByID[id]
	if !ok {
		return License{}, ErrLicenseNotFound
	}
	return lic.Clone(), nil
}

// GetLicenseByID retrieves a license by ID within tenantID.
func (m *MemoryStore) GetLicenseByID(_ context.Context, tenantID, id string) (License, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b := m.bucket(tenantID, false)
	if b == nil {
		return License{}, ErrLicenseNotFound
	}
	lic, ok := b.licensesByID[id]
	if !ok {
		return License{}, ErrLicenseNotFound
	}
	return lic.Clone(), nil
}

// UpdateLicense updates an existing license inside tenantID.
func (m *MemoryStore) UpdateLicense(_ context.Context, tenantID string, lic License) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b := m.bucket(tenantID, false)
	if b == nil {
		return ErrLicenseNotFound
	}
	existing, ok := b.licensesByID[lic.ID]
	if !ok {
		return ErrLicenseNotFound
	}

	cp := lic.Clone()
	cp.TenantID = tenantID
	if existing.Key != cp.Key {
		if _, collision := b.licenseIDByKey[cp.Key]; collision {
			return ErrLicenseAlreadyExists
		}
		delete(b.licenseIDByKey, existing.Key)
		b.licenseIDByKey[cp.Key] = cp.ID
	}
	b.licensesByID[cp.ID] = cp
	return nil
}

// ActivateSeat atomically activates a machine fingerprint on licenseID.
// If the fingerprint is already activated, it updates LastSeenAt (and Label if provided)
// and returns the existing activation idempotently.
// If the seat limit is reached for a new fingerprint, it returns ErrMaxActivationsReached.
func (m *MemoryStore) ActivateSeat(_ context.Context, tenantID, licenseID string, maxActivations int, act Activation) (Activation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	b := m.bucket(tenantID, false)
	if b == nil {
		return Activation{}, ErrLicenseNotFound
	}
	if _, ok := b.licensesByID[licenseID]; !ok {
		return Activation{}, ErrLicenseNotFound
	}

	seats := b.activations[licenseID]
	if seats == nil {
		seats = make(map[string]Activation)
		b.activations[licenseID] = seats
	}

	if existing, ok := seats[act.Fingerprint]; ok {
		existing.LastSeenAt = act.LastSeenAt
		if act.Label != "" {
			existing.Label = act.Label
		}
		seats[act.Fingerprint] = existing
		return existing, nil
	}

	if len(seats) >= maxActivations {
		return Activation{}, ErrMaxActivationsReached
	}

	act.LicenseID = licenseID
	seats[act.Fingerprint] = act
	return act, nil
}

// GetActivation retrieves an activation for a specific fingerprint within tenantID.
func (m *MemoryStore) GetActivation(_ context.Context, tenantID, licenseID, fingerprint string) (Activation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b := m.bucket(tenantID, false)
	if b == nil {
		return Activation{}, ErrActivationNotFound
	}
	seats := b.activations[licenseID]
	if seats == nil {
		return Activation{}, ErrActivationNotFound
	}
	act, ok := seats[fingerprint]
	if !ok {
		return Activation{}, ErrActivationNotFound
	}
	return act, nil
}

// TouchActivation updates LastSeenAt for an existing activation and returns it.
func (m *MemoryStore) TouchActivation(_ context.Context, tenantID, licenseID, fingerprint string, seenAt time.Time) (Activation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	b := m.bucket(tenantID, false)
	if b == nil {
		return Activation{}, ErrActivationNotFound
	}
	seats := b.activations[licenseID]
	if seats == nil {
		return Activation{}, ErrActivationNotFound
	}
	act, ok := seats[fingerprint]
	if !ok {
		return Activation{}, ErrActivationNotFound
	}
	act.LastSeenAt = seenAt
	seats[fingerprint] = act
	return act, nil
}

// DeleteActivation removes an activation for fingerprint from licenseID.
func (m *MemoryStore) DeleteActivation(_ context.Context, tenantID, licenseID, fingerprint string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b := m.bucket(tenantID, false)
	if b == nil {
		return ErrActivationNotFound
	}
	seats := b.activations[licenseID]
	if seats == nil {
		return ErrActivationNotFound
	}
	if _, ok := seats[fingerprint]; !ok {
		return ErrActivationNotFound
	}
	delete(seats, fingerprint)
	return nil
}

// ListActivations returns all activations for licenseID sorted deterministically by ActivatedAt then Fingerprint.
func (m *MemoryStore) ListActivations(_ context.Context, tenantID, licenseID string) ([]Activation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b := m.bucket(tenantID, false)
	if b == nil {
		return nil, ErrLicenseNotFound
	}
	if _, ok := b.licensesByID[licenseID]; !ok {
		return nil, ErrLicenseNotFound
	}

	seats := b.activations[licenseID]
	out := make([]Activation, 0, len(seats))
	for _, act := range seats {
		out = append(out, act)
	}
	slices.SortFunc(out, func(a, b Activation) int {
		if a.ActivatedAt.Before(b.ActivatedAt) {
			return -1
		}
		if a.ActivatedAt.After(b.ActivatedAt) {
			return 1
		}
		return strings.Compare(a.Fingerprint, b.Fingerprint)
	})
	return out, nil
}
