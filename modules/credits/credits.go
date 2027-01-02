// Package credits provides an immutable credit ledger, FIFO expiring credit lots,
// preventive holds (reserve/commit/release), and unit-based metering isolated by
// tenant and actor using integer int64 accounting.
package credits

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

var (
	// ErrInsufficientCredits indicates that the wallet does not have enough available credits.
	ErrInsufficientCredits = errors.New("credits: insufficient credits")
	// ErrInvalidAmount indicates that an amount or unit count is invalid (zero, negative, overflow, or exceeds hold).
	ErrInvalidAmount = errors.New("credits: invalid amount")
	// ErrHoldNotFound indicates that the requested hold does not exist in the current tenant.
	ErrHoldNotFound = errors.New("credits: hold not found")
	// ErrHoldClosed indicates that the hold has already been committed or released.
	ErrHoldClosed = errors.New("credits: hold already closed")
	// ErrUnknownMeter indicates that no valid rate is configured for the requested meter.
	ErrUnknownMeter = errors.New("credits: unknown meter")
	// ErrNilStore indicates that a Service was initialized without a Store.
	ErrNilStore = errors.New("credits: nil store")
	// ErrEmptyWalletID indicates that a wallet identifier was not provided.
	ErrEmptyWalletID = errors.New("credits: empty wallet id")
	// ErrEmptyHoldID indicates that a hold identifier was not provided.
	ErrEmptyHoldID = errors.New("credits: empty hold id")
)

// EntryKind classifies an immutable ledger entry.
type EntryKind string

const (
	// KindGrant adds credits to a wallet, optionally with an expiration timestamp.
	KindGrant EntryKind = "grant"
	// KindDebit permanently deducts credits from a wallet.
	KindDebit EntryKind = "debit"
	// KindReserve moves available credits into a preventive hold.
	KindReserve EntryKind = "reserve"
	// KindCommit finalizes a hold, deducting the actual consumed amount and returning any difference.
	KindCommit EntryKind = "commit"
	// KindRelease cancels an open hold and returns all reserved credits to available balance.
	KindRelease EntryKind = "release"
	// KindExpire removes remaining credits from an expired grant lot.
	KindExpire EntryKind = "expire"
)

// HoldStatus describes the lifecycle state of a preventive credit reservation.
type HoldStatus string

const (
	// HoldOpen indicates the hold is active and awaiting commit or release.
	HoldOpen HoldStatus = "open"
	// HoldCommitted indicates the hold has been finalized via Commit.
	HoldCommitted HoldStatus = "committed"
	// HoldReleased indicates the hold has been canceled via Release.
	HoldReleased HoldStatus = "released"
)

// LedgerEntry represents a single immutable accounting record in a wallet's ledger.
type LedgerEntry struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	WalletID       string            `json:"wallet_id"`
	ActorID        string            `json:"actor_id,omitempty"`
	Kind           EntryKind         `json:"kind"`
	Amount         int64             `json:"amount"`
	BalanceAfter   int64             `json:"balance_after"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Source         string            `json:"source,omitempty"`
	Meter          string            `json:"meter,omitempty"`
	ExpiresAt      *time.Time        `json:"expires_at,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
}

// Clone returns a deep copy of the ledger entry with defensively cloned pointer and map fields.
func (e LedgerEntry) Clone() LedgerEntry {
	cloned := e
	if e.ExpiresAt != nil {
		t := e.ExpiresAt.UTC()
		cloned.ExpiresAt = &t
	}
	cloned.Metadata = maps.Clone(e.Metadata)
	return cloned
}

// Balance represents a wallet's point-in-time credit balance in integer units.
type Balance struct {
	WalletID  string `json:"wallet_id"`
	Available int64  `json:"available"`
	Reserved  int64  `json:"reserved"`
	Total     int64  `json:"total"`
}

// Hold represents a preventive credit reservation against a wallet.
type Hold struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	WalletID       string     `json:"wallet_id"`
	Amount         int64      `json:"amount"`
	Status         HoldStatus `json:"status"`
	IdempotencyKey string     `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// GrantOptions configures optional attributes for a credit grant.
type GrantOptions struct {
	ExpiresAt      *time.Time
	IdempotencyKey string
	Source         string
	Metadata       map[string]string
}

// DebitOptions configures optional attributes for a credit debit.
type DebitOptions struct {
	IdempotencyKey string
	Source         string
	Meter          string
	Metadata       map[string]string
}

// GrantRequest holds normalized parameters passed from Service to Store.Grant.
type GrantRequest struct {
	ActorID        string
	Amount         int64
	ExpiresAt      *time.Time
	IdempotencyKey string
	Source         string
	Metadata       map[string]string
	Now            time.Time
	NewID          func() string
}

// DebitRequest holds normalized parameters passed from Service to Store.Debit.
type DebitRequest struct {
	ActorID        string
	Amount         int64
	IdempotencyKey string
	Source         string
	Meter          string
	Metadata       map[string]string
	Now            time.Time
	NewID          func() string
}

// ReserveRequest holds normalized parameters passed from Service to Store.Reserve.
type ReserveRequest struct {
	ActorID        string
	Amount         int64
	IdempotencyKey string
	Now            time.Time
	NewID          func() string
}

// CommitRequest holds normalized parameters passed from Service to Store.Commit.
type CommitRequest struct {
	ActorID      string
	ActualAmount int64
	Now          time.Time
	NewID        func() string
}

// ReleaseRequest holds normalized parameters passed from Service to Store.Release.
type ReleaseRequest struct {
	ActorID string
	Now     time.Time
	NewID   func() string
}

// Store defines the atomic multi-tenant persistence contract for the credit ledger.
type Store interface {
	Grant(ctx context.Context, tenantID, walletID string, req GrantRequest) (LedgerEntry, error)
	Debit(ctx context.Context, tenantID, walletID string, req DebitRequest) (LedgerEntry, error)
	Reserve(ctx context.Context, tenantID, walletID string, req ReserveRequest) (Hold, error)
	Commit(ctx context.Context, tenantID, holdID string, req CommitRequest) (LedgerEntry, error)
	Release(ctx context.Context, tenantID, holdID string, req ReleaseRequest) error
	Balance(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string) (Balance, error)
	Statement(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string, limit, offset int) ([]LedgerEntry, error)
}

// Option customizes a Service instance.
type Option func(*Service)

// WithClock overrides the UTC clock used by Service (useful for deterministic tests).
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithIDGenerator overrides the default entry and hold ID generator.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// WithRateTable attaches a RateTable to the Service for metered debits.
func WithRateTable(rt *RateTable) Option {
	return func(s *Service) {
		if rt != nil {
			s.rates = rt
		}
	}
}

// Service orchestrates tenant-isolated credit accounting, holds, and metering.
type Service struct {
	store Store
	clock func() time.Time
	idGen func() string
	rates *RateTable
}

// NewService creates a new credit Service backed by store.
func NewService(store Store, opts ...Option) *Service {
	s := &Service{
		store: store,
		clock: func() time.Time { return time.Now().UTC() },
		idGen: defaultIDGenerator,
		rates: NewRateTable(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Rates returns the RateTable configured on the Service.
func (s *Service) Rates() *RateTable {
	return s.rates
}

// Grant credits amount to walletID in the current tenant.
// Grants with ExpiresAt are consumed in FIFO order by earliest expiration.
func (s *Service) Grant(ctx context.Context, walletID string, amount int64, opts GrantOptions) (LedgerEntry, error) {
	if s == nil || s.store == nil {
		return LedgerEntry{}, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return LedgerEntry{}, tenant.ErrMissingTenant
	}
	if walletID == "" {
		return LedgerEntry{}, ErrEmptyWalletID
	}
	if amount <= 0 {
		return LedgerEntry{}, fmt.Errorf("%w: grant amount must be positive", ErrInvalidAmount)
	}

	var expiresAt *time.Time
	if opts.ExpiresAt != nil {
		t := opts.ExpiresAt.UTC()
		expiresAt = &t
	}

	req := GrantRequest{
		ActorID:        actorIDFromContext(ctx),
		Amount:         amount,
		ExpiresAt:      expiresAt,
		IdempotencyKey: opts.IdempotencyKey,
		Source:         opts.Source,
		Metadata:       maps.Clone(opts.Metadata),
		Now:            s.clock().UTC(),
		NewID:          s.idGen,
	}
	return s.store.Grant(ctx, tenantID, walletID, req)
}

// Debit atomically deducts amount from walletID in the current tenant.
// It is idempotent when opts.IdempotencyKey is non-empty and fails with
// ErrInsufficientCredits if the wallet's available balance is lower than amount.
func (s *Service) Debit(ctx context.Context, walletID string, amount int64, opts DebitOptions) (LedgerEntry, error) {
	if s == nil || s.store == nil {
		return LedgerEntry{}, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return LedgerEntry{}, tenant.ErrMissingTenant
	}
	if walletID == "" {
		return LedgerEntry{}, ErrEmptyWalletID
	}
	if amount <= 0 {
		return LedgerEntry{}, fmt.Errorf("%w: debit amount must be positive", ErrInvalidAmount)
	}

	req := DebitRequest{
		ActorID:        actorIDFromContext(ctx),
		Amount:         amount,
		IdempotencyKey: opts.IdempotencyKey,
		Source:         opts.Source,
		Meter:          opts.Meter,
		Metadata:       maps.Clone(opts.Metadata),
		Now:            s.clock().UTC(),
		NewID:          s.idGen,
	}
	return s.store.Debit(ctx, tenantID, walletID, req)
}

// Reserve places a preventive hold of amount on walletID in the current tenant.
// It is idempotent when idempotencyKey is non-empty.
func (s *Service) Reserve(ctx context.Context, walletID string, amount int64, idempotencyKey string) (Hold, error) {
	if s == nil || s.store == nil {
		return Hold{}, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Hold{}, tenant.ErrMissingTenant
	}
	if walletID == "" {
		return Hold{}, ErrEmptyWalletID
	}
	if amount <= 0 {
		return Hold{}, fmt.Errorf("%w: reserve amount must be positive", ErrInvalidAmount)
	}

	req := ReserveRequest{
		ActorID:        actorIDFromContext(ctx),
		Amount:         amount,
		IdempotencyKey: idempotencyKey,
		Now:            s.clock().UTC(),
		NewID:          s.idGen,
	}
	return s.store.Reserve(ctx, tenantID, walletID, req)
}

// Commit finalizes an open hold, consuming actualAmount and returning any unused
// difference (hold.Amount - actualAmount) back to the wallet's available balance.
func (s *Service) Commit(ctx context.Context, holdID string, actualAmount int64) (LedgerEntry, error) {
	if s == nil || s.store == nil {
		return LedgerEntry{}, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return LedgerEntry{}, tenant.ErrMissingTenant
	}
	if holdID == "" {
		return LedgerEntry{}, ErrEmptyHoldID
	}
	if actualAmount < 0 {
		return LedgerEntry{}, fmt.Errorf("%w: commit amount cannot be negative", ErrInvalidAmount)
	}

	req := CommitRequest{
		ActorID:      actorIDFromContext(ctx),
		ActualAmount: actualAmount,
		Now:          s.clock().UTC(),
		NewID:        s.idGen,
	}
	return s.store.Commit(ctx, tenantID, holdID, req)
}

// Release cancels an open hold and returns all reserved credits to the wallet's available balance.
func (s *Service) Release(ctx context.Context, holdID string) error {
	if s == nil || s.store == nil {
		return ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	if holdID == "" {
		return ErrEmptyHoldID
	}

	req := ReleaseRequest{
		ActorID: actorIDFromContext(ctx),
		Now:     s.clock().UTC(),
		NewID:   s.idGen,
	}
	return s.store.Release(ctx, tenantID, holdID, req)
}

// Balance returns the current available, reserved, and total credits for walletID
// after applying any lot expirations up to the current clock time.
func (s *Service) Balance(ctx context.Context, walletID string) (Balance, error) {
	if s == nil || s.store == nil {
		return Balance{}, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Balance{}, tenant.ErrMissingTenant
	}
	if walletID == "" {
		return Balance{}, ErrEmptyWalletID
	}

	return s.store.Balance(ctx, tenantID, walletID, s.clock().UTC(), s.idGen)
}

// Statement returns ledger entries for walletID in chronological order with
// offset/limit pagination. A non-positive limit returns all entries from offset.
func (s *Service) Statement(ctx context.Context, walletID string, limit, offset int) ([]LedgerEntry, error) {
	if s == nil || s.store == nil {
		return nil, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	if walletID == "" {
		return nil, ErrEmptyWalletID
	}

	return s.store.Statement(ctx, tenantID, walletID, s.clock().UTC(), s.idGen, limit, offset)
}

func actorIDFromContext(ctx context.Context) string {
	actor, ok := identity.FromContext(ctx)
	if !ok {
		return ""
	}
	return actor.ID
}

func defaultIDGenerator() string {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("cr_%d", time.Now().UTC().UnixNano())
	}
	return "cr_" + hex.EncodeToString(buf[:])
}
