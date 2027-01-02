package kanban

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ErrNilDB is returned when NewSQLStore is called with a nil *sql.DB.
var ErrNilDB = errors.New("kanban: sql db is nil")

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

// CreateBoard inserts a board into the database.
func (s *SQLStore) CreateBoard(ctx context.Context, board Board) error {
	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO kanban_boards (id, tenant_id, name, description, currency, kind, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`), board.ID, board.TenantID, board.Name, board.Description, board.Currency, board.Kind, board.CreatedAt, board.UpdatedAt)
	return err
}

// GetBoard retrieves a board by ID within tenantID.
func (s *SQLStore) GetBoard(ctx context.Context, tenantID, boardID string) (Board, error) {
	var b Board
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, description, currency, kind, created_at, updated_at
		FROM kanban_boards
		WHERE tenant_id = ? AND id = ?
	`), tenantID, boardID).Scan(&b.ID, &b.TenantID, &b.Name, &b.Description, &b.Currency, &b.Kind, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Board{}, ErrNotFound
		}
		return Board{}, err
	}
	return b, nil
}

// ListBoards returns all boards belonging to tenantID ordered by CreatedAt then ID.
func (s *SQLStore) ListBoards(ctx context.Context, tenantID string) ([]Board, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, name, description, currency, kind, created_at, updated_at
		FROM kanban_boards
		WHERE tenant_id = ?
		ORDER BY created_at ASC, id ASC
	`), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Board, 0)
	for rows.Next() {
		var b Board
		if err := rows.Scan(&b.ID, &b.TenantID, &b.Name, &b.Description, &b.Currency, &b.Kind, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// CreateColumn inserts a column into a board and reindexes column positions atomically.
func (s *SQLStore) CreateColumn(ctx context.Context, col Column) (Column, error) {
	if _, err := s.GetBoard(ctx, col.TenantID, col.BoardID); err != nil {
		return Column{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Column{}, err
	}
	defer func() { _ = tx.Rollback() }()

	existing, err := s.listColumnsTx(ctx, tx, col.TenantID, col.BoardID)
	if err != nil {
		return Column{}, err
	}

	pos := col.Position
	if pos < 0 || pos > len(existing) {
		pos = len(existing)
	}

	ordered := make([]Column, 0, len(existing)+1)
	ordered = append(ordered, existing[:pos]...)
	ordered = append(ordered, col)
	ordered = append(ordered, existing[pos:]...)

	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO kanban_columns (id, tenant_id, board_id, name, position, wip_limit, probability, stage_kind)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`), col.ID, col.TenantID, col.BoardID, col.Name, pos, col.WIPLimit, col.Probability, string(col.StageKind))
	if err != nil {
		return Column{}, err
	}

	for i := range ordered {
		ordered[i].Position = i
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE kanban_columns SET position = ? WHERE tenant_id = ? AND id = ?
		`), i, col.TenantID, ordered[i].ID); err != nil {
			return Column{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Column{}, err
	}
	col.Position = pos
	return col, nil
}

// GetColumn retrieves a column by ID within tenantID.
func (s *SQLStore) GetColumn(ctx context.Context, tenantID, columnID string) (Column, error) {
	var col Column
	var stageKind string
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, board_id, name, position, wip_limit, probability, stage_kind
		FROM kanban_columns
		WHERE tenant_id = ? AND id = ?
	`), tenantID, columnID).Scan(&col.ID, &col.TenantID, &col.BoardID, &col.Name, &col.Position, &col.WIPLimit, &col.Probability, &stageKind)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Column{}, ErrNotFound
		}
		return Column{}, err
	}
	col.StageKind = StageKind(stageKind)
	return col, nil
}

// ListColumns returns all columns for boardID within tenantID ordered by Position then ID.
func (s *SQLStore) ListColumns(ctx context.Context, tenantID, boardID string) ([]Column, error) {
	if _, err := s.GetBoard(ctx, tenantID, boardID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, board_id, name, position, wip_limit, probability, stage_kind
		FROM kanban_columns
		WHERE tenant_id = ? AND board_id = ?
		ORDER BY position ASC, id ASC
	`), tenantID, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Column, 0)
	for rows.Next() {
		var col Column
		var stageKind string
		if err := rows.Scan(&col.ID, &col.TenantID, &col.BoardID, &col.Name, &col.Position, &col.WIPLimit, &col.Probability, &stageKind); err != nil {
			return nil, err
		}
		col.StageKind = StageKind(stageKind)
		out = append(out, col)
	}
	return out, rows.Err()
}

func (s *SQLStore) listColumnsTx(ctx context.Context, tx *sql.Tx, tenantID, boardID string) ([]Column, error) {
	rows, err := tx.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, board_id, name, position, wip_limit, probability, stage_kind
		FROM kanban_columns
		WHERE tenant_id = ? AND board_id = ?
		ORDER BY position ASC, id ASC
	`), tenantID, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Column, 0)
	for rows.Next() {
		var col Column
		var stageKind string
		if err := rows.Scan(&col.ID, &col.TenantID, &col.BoardID, &col.Name, &col.Position, &col.WIPLimit, &col.Probability, &stageKind); err != nil {
			return nil, err
		}
		col.StageKind = StageKind(stageKind)
		out = append(out, col)
	}
	return out, rows.Err()
}

// CreateCard validates board/column ownership and WIP limit, then inserts the card at the end of its column.
func (s *SQLStore) CreateCard(ctx context.Context, card Card) (Card, error) {
	if _, err := s.GetBoard(ctx, card.TenantID, card.BoardID); err != nil {
		return Card{}, err
	}
	col, err := s.GetColumn(ctx, card.TenantID, card.ColumnID)
	if err != nil {
		return Card{}, err
	}
	if col.BoardID != card.BoardID {
		return Card{}, ErrBoardMismatch
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Card{}, err
	}
	defer func() { _ = tx.Rollback() }()

	colCards, err := s.listColumnCardsTx(ctx, tx, card.TenantID, card.ColumnID)
	if err != nil {
		return Card{}, err
	}
	if col.WIPLimit > 0 && len(colCards) >= col.WIPLimit {
		return Card{}, ErrWIPLimitReached
	}

	stored := cloneCard(card)
	stored.Position = len(colCards)

	assigneesJSON, labelsJSON, tagsJSON, metaJSON, err := marshalCardJSON(stored)
	if err != nil {
		return Card{}, err
	}

	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO kanban_cards (
			id, tenant_id, board_id, column_id, title, description, position,
			owner_id, assignee_id, assignee_ids_json, value_cents, currency, contact_id,
			labels_json, tags_json, priority, due_at, lost_reason, closed_at,
			metadata_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		stored.ID, stored.TenantID, stored.BoardID, stored.ColumnID, stored.Title, stored.Description, stored.Position,
		stored.OwnerID, stored.AssigneeID, assigneesJSON, stored.ValueCents, stored.Currency, stored.ContactID,
		labelsJSON, tagsJSON, stored.Priority, stored.DueAt, stored.LostReason, stored.ClosedAt,
		metaJSON, stored.CreatedAt, stored.UpdatedAt,
	)
	if err != nil {
		return Card{}, err
	}
	if err := tx.Commit(); err != nil {
		return Card{}, err
	}
	return cloneCard(stored), nil
}

// GetCard retrieves a card by ID within tenantID.
func (s *SQLStore) GetCard(ctx context.Context, tenantID, cardID string) (Card, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, board_id, column_id, title, description, position,
		       owner_id, assignee_id, assignee_ids_json, value_cents, currency, contact_id,
		       labels_json, tags_json, priority, due_at, lost_reason, closed_at,
		       metadata_json, created_at, updated_at
		FROM kanban_cards
		WHERE tenant_id = ? AND id = ?
	`), tenantID, cardID)
	c, err := scanCard(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Card{}, ErrNotFound
		}
		return Card{}, err
	}
	return c, nil
}

// UpdateCard updates mutable fields of a card while preserving BoardID, ColumnID, Position, and CreatedAt.
func (s *SQLStore) UpdateCard(ctx context.Context, card Card) (Card, error) {
	existing, err := s.GetCard(ctx, card.TenantID, card.ID)
	if err != nil {
		return Card{}, err
	}

	updated := cloneCard(card)
	updated.BoardID = existing.BoardID
	updated.ColumnID = existing.ColumnID
	updated.Position = existing.Position
	updated.CreatedAt = existing.CreatedAt

	assigneesJSON, labelsJSON, tagsJSON, metaJSON, err := marshalCardJSON(updated)
	if err != nil {
		return Card{}, err
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE kanban_cards
		SET title = ?, description = ?, owner_id = ?, assignee_id = ?, assignee_ids_json = ?,
		    value_cents = ?, currency = ?, contact_id = ?, labels_json = ?, tags_json = ?,
		    priority = ?, due_at = ?, lost_reason = ?, closed_at = ?, metadata_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		updated.Title, updated.Description, updated.OwnerID, updated.AssigneeID, assigneesJSON,
		updated.ValueCents, updated.Currency, updated.ContactID, labelsJSON, tagsJSON,
		updated.Priority, updated.DueAt, updated.LostReason, updated.ClosedAt, metaJSON, updated.UpdatedAt,
		updated.TenantID, updated.ID,
	)
	if err != nil {
		return Card{}, err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return Card{}, ErrNotFound
	}
	return cloneCard(updated), nil
}

// DeleteCard removes a card and reindexes remaining cards in its column.
func (s *SQLStore) DeleteCard(ctx context.Context, tenantID, cardID string) error {
	existing, err := s.GetCard(ctx, tenantID, cardID)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.q(`DELETE FROM kanban_cards WHERE tenant_id = ? AND id = ?`), tenantID, cardID); err != nil {
		return err
	}

	remaining, err := s.listColumnCardsTx(ctx, tx, tenantID, existing.ColumnID)
	if err != nil {
		return err
	}
	for i := range remaining {
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE kanban_cards SET position = ? WHERE tenant_id = ? AND id = ?
		`), i, tenantID, remaining[i].ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListCards returns all cards for boardID within tenantID ordered by ColumnID, Position, and ID.
func (s *SQLStore) ListCards(ctx context.Context, tenantID, boardID string) ([]Card, error) {
	if _, err := s.GetBoard(ctx, tenantID, boardID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, board_id, column_id, title, description, position,
		       owner_id, assignee_id, assignee_ids_json, value_cents, currency, contact_id,
		       labels_json, tags_json, priority, due_at, lost_reason, closed_at,
		       metadata_json, created_at, updated_at
		FROM kanban_cards
		WHERE tenant_id = ? AND board_id = ?
		ORDER BY column_id ASC, position ASC, id ASC
	`), tenantID, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Card, 0)
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// MoveCard atomically moves a card to targetColumnID at targetPosition.
func (s *SQLStore) MoveCard(ctx context.Context, tenantID, cardID, targetColumnID string, targetPosition int, updatedAt time.Time) (Card, error) {
	card, err := s.GetCard(ctx, tenantID, cardID)
	if err != nil {
		return Card{}, err
	}
	targetCol, err := s.GetColumn(ctx, tenantID, targetColumnID)
	if err != nil {
		return Card{}, err
	}
	if targetCol.BoardID != card.BoardID {
		return Card{}, ErrBoardMismatch
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Card{}, err
	}
	defer func() { _ = tx.Rollback() }()

	sourceColumnID := card.ColumnID

	if sourceColumnID == targetColumnID {
		colCards, err := s.listColumnCardsTx(ctx, tx, tenantID, sourceColumnID)
		if err != nil {
			return Card{}, err
		}
		without := make([]Card, 0, len(colCards))
		for _, c := range colCards {
			if c.ID != card.ID {
				without = append(without, c)
			}
		}
		pos := clampPosition(targetPosition, len(without))
		card.UpdatedAt = updatedAt
		card.Position = pos

		reordered := make([]Card, 0, len(without)+1)
		reordered = append(reordered, without[:pos]...)
		reordered = append(reordered, card)
		reordered = append(reordered, without[pos:]...)

		for i := range reordered {
			reordered[i].Position = i
			if _, err := tx.ExecContext(ctx, s.q(`
				UPDATE kanban_cards SET position = ?, updated_at = ? WHERE tenant_id = ? AND id = ?
			`), i, reordered[i].UpdatedAt, tenantID, reordered[i].ID); err != nil {
				return Card{}, err
			}
		}
		if err := tx.Commit(); err != nil {
			return Card{}, err
		}
		return cloneCard(card), nil
	}

	targetCards, err := s.listColumnCardsTx(ctx, tx, tenantID, targetColumnID)
	if err != nil {
		return Card{}, err
	}
	if targetCol.WIPLimit > 0 && len(targetCards) >= targetCol.WIPLimit {
		return Card{}, ErrWIPLimitReached
	}

	sourceCards, err := s.listColumnCardsTx(ctx, tx, tenantID, sourceColumnID)
	if err != nil {
		return Card{}, err
	}
	idx := 0
	for _, c := range sourceCards {
		if c.ID == card.ID {
			continue
		}
		if _, err := tx.ExecContext(ctx, s.q(`
			UPDATE kanban_cards SET position = ? WHERE tenant_id = ? AND id = ?
		`), idx, tenantID, c.ID); err != nil {
			return Card{}, err
		}
		idx++
	}

	pos := clampPosition(targetPosition, len(targetCards))
	card.ColumnID = targetColumnID
	card.Position = pos
	card.UpdatedAt = updatedAt
	if targetCol.StageKind == StageWon || targetCol.StageKind == StageLost {
		if card.ClosedAt == nil {
			closed := updatedAt
			card.ClosedAt = &closed
		}
	} else {
		card.ClosedAt = nil
		card.LostReason = ""
	}

	newTarget := make([]Card, 0, len(targetCards)+1)
	newTarget = append(newTarget, targetCards[:pos]...)
	newTarget = append(newTarget, card)
	newTarget = append(newTarget, targetCards[pos:]...)

	for i := range newTarget {
		newTarget[i].Position = i
		if newTarget[i].ID == card.ID {
			if _, err := tx.ExecContext(ctx, s.q(`
				UPDATE kanban_cards
				SET column_id = ?, position = ?, closed_at = ?, lost_reason = ?, updated_at = ?
				WHERE tenant_id = ? AND id = ?
			`), card.ColumnID, i, card.ClosedAt, card.LostReason, card.UpdatedAt, tenantID, card.ID); err != nil {
				return Card{}, err
			}
		} else {
			if _, err := tx.ExecContext(ctx, s.q(`
				UPDATE kanban_cards SET position = ? WHERE tenant_id = ? AND id = ?
			`), i, tenantID, newTarget[i].ID); err != nil {
				return Card{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return Card{}, err
	}
	return cloneCard(card), nil
}

func (s *SQLStore) listColumnCardsTx(ctx context.Context, tx *sql.Tx, tenantID, columnID string) ([]Card, error) {
	rows, err := tx.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, board_id, column_id, title, description, position,
		       owner_id, assignee_id, assignee_ids_json, value_cents, currency, contact_id,
		       labels_json, tags_json, priority, due_at, lost_reason, closed_at,
		       metadata_json, created_at, updated_at
		FROM kanban_cards
		WHERE tenant_id = ? AND column_id = ?
		ORDER BY position ASC, id ASC
	`), tenantID, columnID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]Card, 0)
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func marshalCardJSON(c Card) (assigneesJSON, labelsJSON, tagsJSON, metaJSON string, err error) {
	a, err := json.Marshal(c.AssigneeIDs)
	if err != nil {
		return "", "", "", "", fmt.Errorf("kanban: marshal assignee_ids: %w", err)
	}
	l, err := json.Marshal(c.Labels)
	if err != nil {
		return "", "", "", "", fmt.Errorf("kanban: marshal labels: %w", err)
	}
	t, err := json.Marshal(c.Tags)
	if err != nil {
		return "", "", "", "", fmt.Errorf("kanban: marshal tags: %w", err)
	}
	m, err := json.Marshal(c.Metadata)
	if err != nil {
		return "", "", "", "", fmt.Errorf("kanban: marshal metadata: %w", err)
	}
	return string(a), string(l), string(t), string(m), nil
}

type sqlScanner interface {
	Scan(dest ...any) error
}

func scanCard(sc sqlScanner) (Card, error) {
	var c Card
	var assigneesJSON, labelsJSON, tagsJSON, metaJSON string
	var dueAt, closedAt sql.NullTime
	err := sc.Scan(
		&c.ID, &c.TenantID, &c.BoardID, &c.ColumnID, &c.Title, &c.Description, &c.Position,
		&c.OwnerID, &c.AssigneeID, &assigneesJSON, &c.ValueCents, &c.Currency, &c.ContactID,
		&labelsJSON, &tagsJSON, &c.Priority, &dueAt, &c.LostReason, &closedAt,
		&metaJSON, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return Card{}, err
	}
	if dueAt.Valid {
		t := dueAt.Time
		c.DueAt = &t
	}
	if closedAt.Valid {
		t := closedAt.Time
		c.ClosedAt = &t
	}
	if assigneesJSON != "" && assigneesJSON != "null" && assigneesJSON != "[]" {
		_ = json.Unmarshal([]byte(assigneesJSON), &c.AssigneeIDs)
	}
	if labelsJSON != "" && labelsJSON != "null" && labelsJSON != "[]" {
		_ = json.Unmarshal([]byte(labelsJSON), &c.Labels)
	}
	if tagsJSON != "" && tagsJSON != "null" && tagsJSON != "[]" {
		_ = json.Unmarshal([]byte(tagsJSON), &c.Tags)
	}
	if metaJSON != "" && metaJSON != "null" && metaJSON != "{}" {
		_ = json.Unmarshal([]byte(metaJSON), &c.Metadata)
	}
	return c, nil
}
