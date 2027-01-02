package credits

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"
)

type walletKey struct {
	tenantID string
	walletID string
}

type holdKey struct {
	tenantID string
	holdID   string
}

type idempotencyKey struct {
	tenantID string
	walletID string
	kind     EntryKind
	key      string
}

type creditLot struct {
	id        string
	remaining int64
	expiresAt *time.Time
	createdAt time.Time
	seq       uint64
}

type lotAllocation struct {
	lotID  string
	amount int64
}

type holdRecord struct {
	hold        Hold
	allocations []lotAllocation
}

type walletState struct {
	lots     []*creditLot
	reserved int64
	entries  []LedgerEntry
	nextSeq  uint64
}

// MemoryStore is an in-memory, thread-safe Store implementation isolated by tenant.
type MemoryStore struct {
	mu           sync.Mutex
	wallets      map[walletKey]*walletState
	holds        map[holdKey]*holdRecord
	entryIdemp   map[idempotencyKey]LedgerEntry
	reserveIdemp map[idempotencyKey]Hold
}

// NewMemoryStore creates an initialized in-memory Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		wallets:      make(map[walletKey]*walletState),
		holds:        make(map[holdKey]*holdRecord),
		entryIdemp:   make(map[idempotencyKey]LedgerEntry),
		reserveIdemp: make(map[idempotencyKey]Hold),
	}
}

func (m *MemoryStore) getOrCreateWallet(tenantID, walletID string) *walletState {
	k := walletKey{tenantID: tenantID, walletID: walletID}
	w, ok := m.wallets[k]
	if !ok {
		w = &walletState{}
		m.wallets[k] = w
	}
	return w
}

func (w *walletState) available() int64 {
	var total int64
	for _, lot := range w.lots {
		total += lot.remaining
	}
	return total
}

func (w *walletState) expireLots(tenantID, walletID string, now time.Time, newID func() string) {
	if newID == nil {
		newID = defaultIDGenerator
	}
	// Collect lots that are expired and still have remaining balance, ordered by expiration time then seq.
	var expiring []*creditLot
	for _, lot := range w.lots {
		if lot.remaining > 0 && lot.expiresAt != nil && !lot.expiresAt.After(now) {
			expiring = append(expiring, lot)
		}
	}
	if len(expiring) == 0 {
		return
	}

	slices.SortFunc(expiring, compareLotsFIFO)

	for _, lot := range expiring {
		expired := lot.remaining
		lot.remaining = 0
		expCopy := lot.expiresAt.UTC()
		entry := LedgerEntry{
			ID:           newID(),
			TenantID:     tenantID,
			WalletID:     walletID,
			Kind:         KindExpire,
			Amount:       expired,
			BalanceAfter: w.available(),
			ExpiresAt:    &expCopy,
			CreatedAt:    now,
		}
		w.entries = append(w.entries, entry)
	}
}

func compareLotsFIFO(a, b *creditLot) int {
	switch {
	case a.expiresAt != nil && b.expiresAt != nil:
		if a.expiresAt.Before(*b.expiresAt) {
			return -1
		}
		if a.expiresAt.After(*b.expiresAt) {
			return 1
		}
	case a.expiresAt != nil && b.expiresAt == nil:
		return -1
	case a.expiresAt == nil && b.expiresAt != nil:
		return 1
	}
	if a.seq < b.seq {
		return -1
	}
	if a.seq > b.seq {
		return 1
	}
	return 0
}

func (w *walletState) consumeFIFO(amount int64) []lotAllocation {
	active := make([]*creditLot, 0, len(w.lots))
	for _, lot := range w.lots {
		if lot.remaining > 0 {
			active = append(active, lot)
		}
	}
	slices.SortFunc(active, compareLotsFIFO)

	remaining := amount
	allocs := make([]lotAllocation, 0, len(active))
	for _, lot := range active {
		if remaining == 0 {
			break
		}
		take := min(lot.remaining, remaining)
		lot.remaining -= take
		remaining -= take
		allocs = append(allocs, lotAllocation{lotID: lot.id, amount: take})
	}
	return allocs
}

func (w *walletState) refundAllocations(allocs []lotAllocation, amount int64) {
	if amount <= 0 {
		return
	}
	lotByID := make(map[string]*creditLot, len(w.lots))
	for _, lot := range w.lots {
		lotByID[lot.id] = lot
	}

	remaining := amount
	// Refund in reverse FIFO order so credits with later expiration (or no expiration)
	// are restored first while soonest-expiring credits remain consumed.
	for i := len(allocs) - 1; i >= 0 && remaining > 0; i-- {
		alloc := allocs[i]
		giveBack := min(alloc.amount, remaining)
		if lot, ok := lotByID[alloc.lotID]; ok {
			lot.remaining += giveBack
		}
		remaining -= giveBack
	}
}

// Grant adds a new credit lot to the wallet and appends a KindGrant ledger entry.
func (m *MemoryStore) Grant(_ context.Context, tenantID, walletID string, req GrantRequest) (LedgerEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if req.IdempotencyKey != "" {
		ik := idempotencyKey{tenantID: tenantID, walletID: walletID, kind: KindGrant, key: req.IdempotencyKey}
		if existing, ok := m.entryIdemp[ik]; ok {
			return existing.Clone(), nil
		}
	}

	w := m.getOrCreateWallet(tenantID, walletID)
	w.expireLots(tenantID, walletID, req.Now, req.NewID)

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}

	entryID := newID()
	w.nextSeq++
	var expCopy *time.Time
	if req.ExpiresAt != nil {
		t := req.ExpiresAt.UTC()
		expCopy = &t
	}

	lot := &creditLot{
		id:        entryID,
		remaining: req.Amount,
		expiresAt: expCopy,
		createdAt: req.Now,
		seq:       w.nextSeq,
	}
	w.lots = append(w.lots, lot)

	entry := LedgerEntry{
		ID:             entryID,
		TenantID:       tenantID,
		WalletID:       walletID,
		ActorID:        req.ActorID,
		Kind:           KindGrant,
		Amount:         req.Amount,
		BalanceAfter:   w.available(),
		IdempotencyKey: req.IdempotencyKey,
		Source:         req.Source,
		ExpiresAt:      expCopy,
		Metadata:       maps.Clone(req.Metadata),
		CreatedAt:      req.Now,
	}
	w.entries = append(w.entries, entry)

	// If the grant itself was already expired at req.Now, sweep it immediately.
	w.expireLots(tenantID, walletID, req.Now, newID)

	if req.IdempotencyKey != "" {
		ik := idempotencyKey{tenantID: tenantID, walletID: walletID, kind: KindGrant, key: req.IdempotencyKey}
		m.entryIdemp[ik] = entry.Clone()
	}

	return entry.Clone(), nil
}

// Debit atomically deducts credits in FIFO expiration order and appends a KindDebit ledger entry.
func (m *MemoryStore) Debit(_ context.Context, tenantID, walletID string, req DebitRequest) (LedgerEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if req.IdempotencyKey != "" {
		ik := idempotencyKey{tenantID: tenantID, walletID: walletID, kind: KindDebit, key: req.IdempotencyKey}
		if existing, ok := m.entryIdemp[ik]; ok {
			return existing.Clone(), nil
		}
	}

	w := m.getOrCreateWallet(tenantID, walletID)
	w.expireLots(tenantID, walletID, req.Now, req.NewID)

	if w.available() < req.Amount {
		return LedgerEntry{}, ErrInsufficientCredits
	}

	w.consumeFIFO(req.Amount)

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}

	entry := LedgerEntry{
		ID:             newID(),
		TenantID:       tenantID,
		WalletID:       walletID,
		ActorID:        req.ActorID,
		Kind:           KindDebit,
		Amount:         req.Amount,
		BalanceAfter:   w.available(),
		IdempotencyKey: req.IdempotencyKey,
		Source:         req.Source,
		Meter:          req.Meter,
		Metadata:       maps.Clone(req.Metadata),
		CreatedAt:      req.Now,
	}
	w.entries = append(w.entries, entry)

	if req.IdempotencyKey != "" {
		ik := idempotencyKey{tenantID: tenantID, walletID: walletID, kind: KindDebit, key: req.IdempotencyKey}
		m.entryIdemp[ik] = entry.Clone()
	}

	return entry.Clone(), nil
}

// Reserve creates an open hold by moving credits from available to reserved.
func (m *MemoryStore) Reserve(_ context.Context, tenantID, walletID string, req ReserveRequest) (Hold, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if req.IdempotencyKey != "" {
		ik := idempotencyKey{tenantID: tenantID, walletID: walletID, kind: KindReserve, key: req.IdempotencyKey}
		if existing, ok := m.reserveIdemp[ik]; ok {
			return existing, nil
		}
	}

	w := m.getOrCreateWallet(tenantID, walletID)
	w.expireLots(tenantID, walletID, req.Now, req.NewID)

	if w.available() < req.Amount {
		return Hold{}, ErrInsufficientCredits
	}

	allocs := w.consumeFIFO(req.Amount)
	w.reserved += req.Amount

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}

	holdID := newID()
	hold := Hold{
		ID:             holdID,
		TenantID:       tenantID,
		WalletID:       walletID,
		Amount:         req.Amount,
		Status:         HoldOpen,
		IdempotencyKey: req.IdempotencyKey,
		CreatedAt:      req.Now,
	}
	m.holds[holdKey{tenantID: tenantID, holdID: holdID}] = &holdRecord{
		hold:        hold,
		allocations: allocs,
	}

	entry := LedgerEntry{
		ID:             newID(),
		TenantID:       tenantID,
		WalletID:       walletID,
		ActorID:        req.ActorID,
		Kind:           KindReserve,
		Amount:         req.Amount,
		BalanceAfter:   w.available(),
		IdempotencyKey: req.IdempotencyKey,
		CreatedAt:      req.Now,
	}
	w.entries = append(w.entries, entry)

	if req.IdempotencyKey != "" {
		ik := idempotencyKey{tenantID: tenantID, walletID: walletID, kind: KindReserve, key: req.IdempotencyKey}
		m.reserveIdemp[ik] = hold
	}

	return hold, nil
}

// Commit finalizes an open hold, consuming actualAmount and returning any unused difference.
func (m *MemoryStore) Commit(_ context.Context, tenantID, holdID string, req CommitRequest) (LedgerEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	rec, ok := m.holds[holdKey{tenantID: tenantID, holdID: holdID}]
	if !ok {
		return LedgerEntry{}, ErrHoldNotFound
	}
	if rec.hold.Status != HoldOpen {
		return LedgerEntry{}, ErrHoldClosed
	}
	if req.ActualAmount < 0 || req.ActualAmount > rec.hold.Amount {
		return LedgerEntry{}, fmt.Errorf("%w: actual amount %d outside [0, %d]", ErrInvalidAmount, req.ActualAmount, rec.hold.Amount)
	}

	w := m.getOrCreateWallet(tenantID, rec.hold.WalletID)
	w.expireLots(tenantID, rec.hold.WalletID, req.Now, req.NewID)

	refund := rec.hold.Amount - req.ActualAmount
	w.reserved -= rec.hold.Amount
	w.refundAllocations(rec.allocations, refund)
	w.expireLots(tenantID, rec.hold.WalletID, req.Now, req.NewID)

	rec.hold.Status = HoldCommitted

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}

	entry := LedgerEntry{
		ID:           newID(),
		TenantID:     tenantID,
		WalletID:     rec.hold.WalletID,
		ActorID:      req.ActorID,
		Kind:         KindCommit,
		Amount:       req.ActualAmount,
		BalanceAfter: w.available(),
		CreatedAt:    req.Now,
	}
	w.entries = append(w.entries, entry)

	return entry.Clone(), nil
}

// Release cancels an open hold and returns all reserved credits to available balance.
func (m *MemoryStore) Release(_ context.Context, tenantID, holdID string, req ReleaseRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	rec, ok := m.holds[holdKey{tenantID: tenantID, holdID: holdID}]
	if !ok {
		return ErrHoldNotFound
	}
	if rec.hold.Status != HoldOpen {
		return ErrHoldClosed
	}

	w := m.getOrCreateWallet(tenantID, rec.hold.WalletID)
	w.expireLots(tenantID, rec.hold.WalletID, req.Now, req.NewID)

	w.reserved -= rec.hold.Amount
	w.refundAllocations(rec.allocations, rec.hold.Amount)
	w.expireLots(tenantID, rec.hold.WalletID, req.Now, req.NewID)

	rec.hold.Status = HoldReleased

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}

	entry := LedgerEntry{
		ID:           newID(),
		TenantID:     tenantID,
		WalletID:     rec.hold.WalletID,
		ActorID:      req.ActorID,
		Kind:         KindRelease,
		Amount:       rec.hold.Amount,
		BalanceAfter: w.available(),
		CreatedAt:    req.Now,
	}
	w.entries = append(w.entries, entry)

	return nil
}

// Balance returns the wallet's available, reserved, and total balance after expiring due lots.
func (m *MemoryStore) Balance(_ context.Context, tenantID, walletID string, now time.Time, newID func() string) (Balance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	w, ok := m.wallets[walletKey{tenantID: tenantID, walletID: walletID}]
	if !ok {
		return Balance{WalletID: walletID}, nil
	}
	w.expireLots(tenantID, walletID, now, newID)

	avail := w.available()
	return Balance{
		WalletID:  walletID,
		Available: avail,
		Reserved:  w.reserved,
		Total:     avail + w.reserved,
	}, nil
}

// Statement returns paginated ledger entries in chronological order after expiring due lots.
func (m *MemoryStore) Statement(_ context.Context, tenantID, walletID string, now time.Time, newID func() string, limit, offset int) ([]LedgerEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	w, ok := m.wallets[walletKey{tenantID: tenantID, walletID: walletID}]
	if !ok {
		return []LedgerEntry{}, nil
	}
	w.expireLots(tenantID, walletID, now, newID)

	if offset < 0 {
		offset = 0
	}
	if offset >= len(w.entries) {
		return []LedgerEntry{}, nil
	}

	end := len(w.entries)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}

	result := make([]LedgerEntry, 0, end-offset)
	for _, entry := range w.entries[offset:end] {
		result = append(result, entry.Clone())
	}
	return result, nil
}
