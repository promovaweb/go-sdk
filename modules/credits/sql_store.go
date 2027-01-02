package credits

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrNilDB is returned when NewSQLStore receives a nil *sql.DB.
var ErrNilDB = errors.New("credits: nil db")

var _ Store = (*SQLStore)(nil)

// SQLOption configures a SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
// PostgreSQL $1, $2, ... numbered parameters.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implements Store over *sql.DB using standard SQL with zero CGO.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore constructs a SQLStore backed by db.
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	s := &SQLStore{db: db}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

func (s *SQLStore) q(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

type sqlLot struct {
	id        string
	remaining int64
	expiresAt *time.Time
	createdAt time.Time
	seq       int64
}

type sqlAllocation struct {
	LotID  string `json:"lot_id"`
	Amount int64  `json:"amount"`
}

func compareSQLLotsFIFO(a, b sqlLot) int {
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
	return strings.Compare(a.id, b.id)
}

func (s *SQLStore) loadActiveLotsTx(ctx context.Context, tx *sql.Tx, tenantID, walletID string) ([]sqlLot, error) {
	rows, err := tx.QueryContext(ctx, s.q(`
		SELECT id, remaining, expires_at, created_at, seq
		FROM credit_lots
		WHERE tenant_id = ? AND wallet_id = ? AND remaining > 0
		ORDER BY seq ASC, id ASC
	`), tenantID, walletID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lots []sqlLot
	for rows.Next() {
		var l sqlLot
		var exp sql.NullTime
		if err := rows.Scan(&l.id, &l.remaining, &exp, &l.createdAt, &l.seq); err != nil {
			return nil, err
		}
		if exp.Valid {
			t := exp.Time.UTC()
			l.expiresAt = &t
		}
		lots = append(lots, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.SortFunc(lots, compareSQLLotsFIFO)
	return lots, nil
}

func (s *SQLStore) expireLotsTx(ctx context.Context, tx *sql.Tx, tenantID, walletID string, now time.Time, newID func() string) (int64, error) {
	if newID == nil {
		newID = defaultIDGenerator
	}
	lots, err := s.loadActiveLotsTx(ctx, tx, tenantID, walletID)
	if err != nil {
		return 0, err
	}
	var avail int64
	for _, l := range lots {
		avail += l.remaining
	}
	for _, l := range lots {
		if l.remaining <= 0 || l.expiresAt == nil || l.expiresAt.After(now) {
			continue
		}
		expired := l.remaining
		avail -= expired
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE credit_lots SET remaining = 0
			WHERE tenant_id = ? AND id = ?
		`), tenantID, l.id); err != nil {
			return 0, err
		}
		expCopy := l.expiresAt.UTC()
		entry := LedgerEntry{
			ID:           newID(),
			TenantID:     tenantID,
			WalletID:     walletID,
			Kind:         KindExpire,
			Amount:       expired,
			BalanceAfter: avail,
			ExpiresAt:    &expCopy,
			CreatedAt:    now,
		}
		if err := s.insertLedgerEntryTx(ctx, tx, entry); err != nil {
			return 0, err
		}
	}
	return avail, nil
}

func (s *SQLStore) insertLedgerEntryTx(ctx context.Context, tx *sql.Tx, e LedgerEntry) error {
	metaJSON := "{}"
	if len(e.Metadata) > 0 {
		b, err := json.Marshal(e.Metadata)
		if err != nil {
			return fmt.Errorf("credits: marshal metadata: %w", err)
		}
		metaJSON = string(b)
	}
	_, err := tx.ExecContext(ctx, s.q(`
		INSERT INTO credit_ledger_entries (
			id, tenant_id, wallet_id, actor_id, kind, amount, balance_after,
			idempotency_key, source, meter, expires_at, metadata_json, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		e.ID, e.TenantID, e.WalletID, e.ActorID, string(e.Kind), e.Amount, e.BalanceAfter,
		e.IdempotencyKey, e.Source, e.Meter, e.ExpiresAt, metaJSON, e.CreatedAt,
	)
	return err
}

func (s *SQLStore) findEntryByIdempotencyTx(ctx context.Context, tx *sql.Tx, tenantID, walletID string, kind EntryKind, key string) (LedgerEntry, bool, error) {
	if key == "" {
		return LedgerEntry{}, false, nil
	}
	row := tx.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, wallet_id, actor_id, kind, amount, balance_after,
		       idempotency_key, source, meter, expires_at, metadata_json, created_at
		FROM credit_ledger_entries
		WHERE tenant_id = ? AND wallet_id = ? AND kind = ? AND idempotency_key = ?
		LIMIT 1
	`), tenantID, walletID, string(kind), key)
	entry, err := scanLedgerEntry(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return LedgerEntry{}, false, nil
		}
		return LedgerEntry{}, false, err
	}
	return entry, true, nil
}

// Grant adds a new credit lot to the wallet and appends a KindGrant ledger entry.
func (s *SQLStore) Grant(ctx context.Context, tenantID, walletID string, req GrantRequest) (LedgerEntry, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LedgerEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if existing, ok, err := s.findEntryByIdempotencyTx(ctx, tx, tenantID, walletID, KindGrant, req.IdempotencyKey); err != nil {
		return LedgerEntry{}, err
	} else if ok {
		return existing, nil
	}

	avail, err := s.expireLotsTx(ctx, tx, tenantID, walletID, req.Now, req.NewID)
	if err != nil {
		return LedgerEntry{}, err
	}

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}
	entryID := newID()

	var maxSeq sql.NullInt64
	if err := tx.QueryRowContext(ctx, s.q(`
		SELECT MAX(seq) FROM credit_lots WHERE tenant_id = ? AND wallet_id = ?
	`), tenantID, walletID).Scan(&maxSeq); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return LedgerEntry{}, err
	}
	nextSeq := maxSeq.Int64 + 1

	var expCopy *time.Time
	if req.ExpiresAt != nil {
		t := req.ExpiresAt.UTC()
		expCopy = &t
	}

	if _, err := tx.ExecContext(ctx, s.q(`
		INSERT INTO credit_lots (id, tenant_id, wallet_id, remaining, expires_at, created_at, seq)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`), entryID, tenantID, walletID, req.Amount, expCopy, req.Now, nextSeq); err != nil {
		return LedgerEntry{}, err
	}

	avail += req.Amount
	entry := LedgerEntry{
		ID:             entryID,
		TenantID:       tenantID,
		WalletID:       walletID,
		ActorID:        req.ActorID,
		Kind:           KindGrant,
		Amount:         req.Amount,
		BalanceAfter:   avail,
		IdempotencyKey: req.IdempotencyKey,
		Source:         req.Source,
		ExpiresAt:      expCopy,
		Metadata:       req.Metadata,
		CreatedAt:      req.Now,
	}
	if err := s.insertLedgerEntryTx(ctx, tx, entry); err != nil {
		return LedgerEntry{}, err
	}

	if expCopy != nil && !expCopy.After(req.Now) {
		if _, err := s.expireLotsTx(ctx, tx, tenantID, walletID, req.Now, newID); err != nil {
			return LedgerEntry{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return LedgerEntry{}, err
	}
	return entry.Clone(), nil
}

// Debit atomically deducts credits in FIFO expiration order and appends a KindDebit ledger entry.
func (s *SQLStore) Debit(ctx context.Context, tenantID, walletID string, req DebitRequest) (LedgerEntry, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LedgerEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if existing, ok, err := s.findEntryByIdempotencyTx(ctx, tx, tenantID, walletID, KindDebit, req.IdempotencyKey); err != nil {
		return LedgerEntry{}, err
	} else if ok {
		return existing, nil
	}

	avail, err := s.expireLotsTx(ctx, tx, tenantID, walletID, req.Now, req.NewID)
	if err != nil {
		return LedgerEntry{}, err
	}
	if avail < req.Amount {
		return LedgerEntry{}, ErrInsufficientCredits
	}

	lots, err := s.loadActiveLotsTx(ctx, tx, tenantID, walletID)
	if err != nil {
		return LedgerEntry{}, err
	}
	rem := req.Amount
	for _, l := range lots {
		if rem == 0 {
			break
		}
		take := min(l.remaining, rem)
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE credit_lots SET remaining = remaining - ?
			WHERE tenant_id = ? AND id = ?
		`), take, tenantID, l.id); err != nil {
			return LedgerEntry{}, err
		}
		rem -= take
	}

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
		BalanceAfter:   avail - req.Amount,
		IdempotencyKey: req.IdempotencyKey,
		Source:         req.Source,
		Meter:          req.Meter,
		Metadata:       req.Metadata,
		CreatedAt:      req.Now,
	}
	if err := s.insertLedgerEntryTx(ctx, tx, entry); err != nil {
		return LedgerEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return LedgerEntry{}, err
	}
	return entry.Clone(), nil
}

// Reserve creates an open hold by moving credits from available to reserved.
func (s *SQLStore) Reserve(ctx context.Context, tenantID, walletID string, req ReserveRequest) (Hold, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Hold{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if req.IdempotencyKey != "" {
		var h Hold
		var status string
		err := tx.QueryRowContext(ctx, s.q(`
			SELECT id, tenant_id, wallet_id, amount, status, idempotency_key, created_at
			FROM credit_holds
			WHERE tenant_id = ? AND wallet_id = ? AND idempotency_key = ?
			LIMIT 1
		`), tenantID, walletID, req.IdempotencyKey).Scan(
			&h.ID, &h.TenantID, &h.WalletID, &h.Amount, &status, &h.IdempotencyKey, &h.CreatedAt,
		)
		if err == nil {
			h.Status = HoldStatus(status)
			return h, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Hold{}, err
		}
	}

	avail, err := s.expireLotsTx(ctx, tx, tenantID, walletID, req.Now, req.NewID)
	if err != nil {
		return Hold{}, err
	}
	if avail < req.Amount {
		return Hold{}, ErrInsufficientCredits
	}

	lots, err := s.loadActiveLotsTx(ctx, tx, tenantID, walletID)
	if err != nil {
		return Hold{}, err
	}
	rem := req.Amount
	var allocs []sqlAllocation
	for _, l := range lots {
		if rem == 0 {
			break
		}
		take := min(l.remaining, rem)
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE credit_lots SET remaining = remaining - ?
			WHERE tenant_id = ? AND id = ?
		`), take, tenantID, l.id); err != nil {
			return Hold{}, err
		}
		allocs = append(allocs, sqlAllocation{LotID: l.id, Amount: take})
		rem -= take
	}

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}
	holdID := newID()
	allocsJSON, err := json.Marshal(allocs)
	if err != nil {
		return Hold{}, fmt.Errorf("credits: marshal allocations: %w", err)
	}

	hold := Hold{
		ID:             holdID,
		TenantID:       tenantID,
		WalletID:       walletID,
		Amount:         req.Amount,
		Status:         HoldOpen,
		IdempotencyKey: req.IdempotencyKey,
		CreatedAt:      req.Now,
	}
	if _, err := tx.ExecContext(ctx, s.q(`
		INSERT INTO credit_holds (id, tenant_id, wallet_id, amount, status, idempotency_key, allocations_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`), hold.ID, hold.TenantID, hold.WalletID, hold.Amount, string(hold.Status), hold.IdempotencyKey, string(allocsJSON), hold.CreatedAt); err != nil {
		return Hold{}, err
	}

	entry := LedgerEntry{
		ID:             newID(),
		TenantID:       tenantID,
		WalletID:       walletID,
		ActorID:        req.ActorID,
		Kind:           KindReserve,
		Amount:         req.Amount,
		BalanceAfter:   avail - req.Amount,
		IdempotencyKey: req.IdempotencyKey,
		CreatedAt:      req.Now,
	}
	if err := s.insertLedgerEntryTx(ctx, tx, entry); err != nil {
		return Hold{}, err
	}

	if err := tx.Commit(); err != nil {
		return Hold{}, err
	}
	return hold, nil
}

// Commit finalizes an open hold, consuming actualAmount and returning any unused difference.
func (s *SQLStore) Commit(ctx context.Context, tenantID, holdID string, req CommitRequest) (LedgerEntry, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LedgerEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var walletID, status, allocsJSON string
	var amount int64
	err = tx.QueryRowContext(ctx, s.q(`
		SELECT wallet_id, amount, status, allocations_json
		FROM credit_holds
		WHERE tenant_id = ? AND id = ?
	`), tenantID, holdID).Scan(&walletID, &amount, &status, &allocsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return LedgerEntry{}, ErrHoldNotFound
		}
		return LedgerEntry{}, err
	}
	if HoldStatus(status) != HoldOpen {
		return LedgerEntry{}, ErrHoldClosed
	}
	if req.ActualAmount < 0 || req.ActualAmount > amount {
		return LedgerEntry{}, fmt.Errorf("%w: actual amount %d outside [0, %d]", ErrInvalidAmount, req.ActualAmount, amount)
	}

	refund := amount - req.ActualAmount
	if refund > 0 {
		var allocs []sqlAllocation
		_ = json.Unmarshal([]byte(allocsJSON), &allocs)
		rem := refund
		for i := len(allocs) - 1; i >= 0 && rem > 0; i-- {
			giveBack := min(allocs[i].Amount, rem)
			if _, err := tx.ExecContext(ctx, s.q(`
				UPDATE credit_lots SET remaining = remaining + ?
				WHERE tenant_id = ? AND id = ?
			`), giveBack, tenantID, allocs[i].LotID); err != nil {
				return LedgerEntry{}, err
			}
			rem -= giveBack
		}
	}

	if _, err := tx.ExecContext(ctx, s.q(`
		UPDATE credit_holds SET status = ?
		WHERE tenant_id = ? AND id = ?
	`), string(HoldCommitted), tenantID, holdID); err != nil {
		return LedgerEntry{}, err
	}

	avail, err := s.expireLotsTx(ctx, tx, tenantID, walletID, req.Now, req.NewID)
	if err != nil {
		return LedgerEntry{}, err
	}

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}
	entry := LedgerEntry{
		ID:           newID(),
		TenantID:     tenantID,
		WalletID:     walletID,
		ActorID:      req.ActorID,
		Kind:         KindCommit,
		Amount:       req.ActualAmount,
		BalanceAfter: avail,
		CreatedAt:    req.Now,
	}
	if err := s.insertLedgerEntryTx(ctx, tx, entry); err != nil {
		return LedgerEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return LedgerEntry{}, err
	}
	return entry.Clone(), nil
}

// Release cancels an open hold and returns all reserved credits to available balance.
func (s *SQLStore) Release(ctx context.Context, tenantID, holdID string, req ReleaseRequest) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var walletID, status, allocsJSON string
	var amount int64
	err = tx.QueryRowContext(ctx, s.q(`
		SELECT wallet_id, amount, status, allocations_json
		FROM credit_holds
		WHERE tenant_id = ? AND id = ?
	`), tenantID, holdID).Scan(&walletID, &amount, &status, &allocsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrHoldNotFound
		}
		return err
	}
	if HoldStatus(status) != HoldOpen {
		return ErrHoldClosed
	}

	var allocs []sqlAllocation
	_ = json.Unmarshal([]byte(allocsJSON), &allocs)
	rem := amount
	for i := len(allocs) - 1; i >= 0 && rem > 0; i-- {
		giveBack := min(allocs[i].Amount, rem)
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE credit_lots SET remaining = remaining + ?
			WHERE tenant_id = ? AND id = ?
		`), giveBack, tenantID, allocs[i].LotID); err != nil {
			return err
		}
		rem -= giveBack
	}

	if _, err := tx.ExecContext(ctx, s.q(`
		UPDATE credit_holds SET status = ?
		WHERE tenant_id = ? AND id = ?
	`), string(HoldReleased), tenantID, holdID); err != nil {
		return err
	}

	avail, err := s.expireLotsTx(ctx, tx, tenantID, walletID, req.Now, req.NewID)
	if err != nil {
		return err
	}

	newID := req.NewID
	if newID == nil {
		newID = defaultIDGenerator
	}
	entry := LedgerEntry{
		ID:           newID(),
		TenantID:     tenantID,
		WalletID:     walletID,
		ActorID:      req.ActorID,
		Kind:         KindRelease,
		Amount:       amount,
		BalanceAfter: avail,
		CreatedAt:    req.Now,
	}
	if err := s.insertLedgerEntryTx(ctx, tx, entry); err != nil {
		return err
	}
	return tx.Commit()
}

// Balance returns the wallet's available, reserved, and total balance after expiring due lots.
func (s *SQLStore) Balance(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string) (Balance, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Balance{}, err
	}
	defer func() { _ = tx.Rollback() }()

	avail, err := s.expireLotsTx(ctx, tx, tenantID, walletID, now, newID)
	if err != nil {
		return Balance{}, err
	}

	var reserved sql.NullInt64
	if err := tx.QueryRowContext(ctx, s.q(`
		SELECT COALESCE(SUM(amount), 0)
		FROM credit_holds
		WHERE tenant_id = ? AND wallet_id = ? AND status = ?
	`), tenantID, walletID, string(HoldOpen)).Scan(&reserved); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Balance{}, err
	}

	if err := tx.Commit(); err != nil {
		return Balance{}, err
	}
	return Balance{
		WalletID:  walletID,
		Available: avail,
		Reserved:  reserved.Int64,
		Total:     avail + reserved.Int64,
	}, nil
}

// Statement returns paginated ledger entries in chronological order after expiring due lots.
func (s *SQLStore) Statement(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string, limit, offset int) ([]LedgerEntry, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := s.expireLotsTx(ctx, tx, tenantID, walletID, now, newID); err != nil {
		return nil, err
	}

	query := `
		SELECT id, tenant_id, wallet_id, actor_id, kind, amount, balance_after,
		       idempotency_key, source, meter, expires_at, metadata_json, created_at
		FROM credit_ledger_entries
		WHERE tenant_id = ? AND wallet_id = ?
		ORDER BY created_at ASC, id ASC`
	args := []any{tenantID, walletID}
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}
	if offset > 0 {
		query += " OFFSET ?"
		args = append(args, offset)
	}

	rows, err := tx.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []LedgerEntry
	for rows.Next() {
		e, err := scanLedgerEntry(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if out == nil {
		out = []LedgerEntry{}
	}
	return out, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanLedgerEntry(s scanner) (LedgerEntry, error) {
	var e LedgerEntry
	var kind, metaJSON string
	var exp sql.NullTime
	err := s.Scan(
		&e.ID, &e.TenantID, &e.WalletID, &e.ActorID, &kind, &e.Amount, &e.BalanceAfter,
		&e.IdempotencyKey, &e.Source, &e.Meter, &exp, &metaJSON, &e.CreatedAt,
	)
	if err != nil {
		return LedgerEntry{}, err
	}
	e.Kind = EntryKind(kind)
	if exp.Valid {
		t := exp.Time.UTC()
		e.ExpiresAt = &t
	}
	if metaJSON != "" && metaJSON != "{}" && metaJSON != "null" {
		_ = json.Unmarshal([]byte(metaJSON), &e.Metadata)
	}
	return e, nil
}
