package credits

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// RateTable stores integer unit costs per meter name in a thread-safe map.
type RateTable struct {
	mu    sync.RWMutex
	rates map[string]int64
}

// NewRateTable creates an empty RateTable.
func NewRateTable() *RateTable {
	return &RateTable{
		rates: make(map[string]int64),
	}
}

// SetRate configures the integer unit cost for meter.
// If meter is empty or unitCost is not positive, any existing rate for meter is removed.
func (rt *RateTable) SetRate(meter string, unitCost int64) {
	if rt == nil || meter == "" {
		return
	}
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.rates == nil {
		rt.rates = make(map[string]int64)
	}
	if unitCost <= 0 {
		delete(rt.rates, meter)
		return
	}
	rt.rates[meter] = unitCost
}

// Rate returns the configured unit cost for meter and whether it exists.
func (rt *RateTable) Rate(meter string) (int64, bool) {
	if rt == nil || meter == "" {
		return 0, false
	}
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	cost, ok := rt.rates[meter]
	if !ok || cost <= 0 {
		return 0, false
	}
	return cost, true
}

// DeleteRate removes the rate configured for meter.
func (rt *RateTable) DeleteRate(meter string) {
	if rt == nil || meter == "" {
		return
	}
	rt.mu.Lock()
	defer rt.mu.Unlock()
	delete(rt.rates, meter)
}

// MeteredDebit calculates total cost as units * unitCost from the Service's RateTable
// and atomically debits walletID with idempotency support.
func (s *Service) MeteredDebit(ctx context.Context, walletID, meter string, units int64, idempotencyKey string) (LedgerEntry, error) {
	if s == nil || s.store == nil {
		return LedgerEntry{}, ErrNilStore
	}
	if _, ok := tenant.FromContext(ctx); !ok {
		return LedgerEntry{}, tenant.ErrMissingTenant
	}
	if units <= 0 {
		return LedgerEntry{}, fmt.Errorf("%w: metered units must be positive", ErrInvalidAmount)
	}
	unitCost, ok := s.rates.Rate(meter)
	if !ok {
		return LedgerEntry{}, fmt.Errorf("%w: %s", ErrUnknownMeter, meter)
	}
	if units > math.MaxInt64/unitCost {
		return LedgerEntry{}, fmt.Errorf("%w: metered debit overflow", ErrInvalidAmount)
	}

	totalCost := units * unitCost
	return s.Debit(ctx, walletID, totalCost, DebitOptions{
		IdempotencyKey: idempotencyKey,
		Source:         "meter:" + meter,
		Meter:          meter,
	})
}
