package kanban

import (
	"context"
	"sort"
	"sync"
	"time"
)

// Store defines the persistence contract for the kanban module.
// All operations must enforce strict isolation by tenantID.
type Store interface {
	CreateBoard(ctx context.Context, board Board) error
	GetBoard(ctx context.Context, tenantID, boardID string) (Board, error)
	ListBoards(ctx context.Context, tenantID string) ([]Board, error)

	CreateColumn(ctx context.Context, col Column) (Column, error)
	GetColumn(ctx context.Context, tenantID, columnID string) (Column, error)
	ListColumns(ctx context.Context, tenantID, boardID string) ([]Column, error)

	CreateCard(ctx context.Context, card Card) (Card, error)
	GetCard(ctx context.Context, tenantID, cardID string) (Card, error)
	UpdateCard(ctx context.Context, card Card) (Card, error)
	DeleteCard(ctx context.Context, tenantID, cardID string) error
	ListCards(ctx context.Context, tenantID, boardID string) ([]Card, error)

	// MoveCard atomically moves a card to targetColumnID at targetPosition,
	// enforcing board ownership, tenant isolation, WIP limits, and consistent
	// position reindexing.
	MoveCard(ctx context.Context, tenantID, cardID, targetColumnID string, targetPosition int, updatedAt time.Time) (Card, error)
}

type tenantData struct {
	boards  map[string]Board
	columns map[string]Column
	cards   map[string]Card
}

// MemoryStore is a thread-safe, in-memory implementation of Store isolated by TenantID.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantData
}

// NewMemoryStore creates an empty thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]*tenantData),
	}
}

func (s *MemoryStore) getOrCreateTenant(tenantID string) *tenantData {
	td, ok := s.tenants[tenantID]
	if !ok {
		td = &tenantData{
			boards:  make(map[string]Board),
			columns: make(map[string]Column),
			cards:   make(map[string]Card),
		}
		s.tenants[tenantID] = td
	}
	return td
}

func (s *MemoryStore) CreateBoard(_ context.Context, board Board) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	td := s.getOrCreateTenant(board.TenantID)
	td.boards[board.ID] = board
	return nil
}

func (s *MemoryStore) GetBoard(_ context.Context, tenantID, boardID string) (Board, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	td, ok := s.tenants[tenantID]
	if !ok {
		return Board{}, ErrNotFound
	}
	b, ok := td.boards[boardID]
	if !ok {
		return Board{}, ErrNotFound
	}
	return b, nil
}

func (s *MemoryStore) ListBoards(_ context.Context, tenantID string) ([]Board, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	td, ok := s.tenants[tenantID]
	if !ok {
		return []Board{}, nil
	}
	out := make([]Board, 0, len(td.boards))
	for _, b := range td.boards {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *MemoryStore) CreateColumn(_ context.Context, col Column) (Column, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	td, ok := s.tenants[col.TenantID]
	if !ok {
		return Column{}, ErrNotFound
	}
	if _, exists := td.boards[col.BoardID]; !exists {
		return Column{}, ErrNotFound
	}

	existing := sortedColumnsLocked(td, col.BoardID)
	pos := col.Position
	if pos < 0 || pos > len(existing) {
		pos = len(existing)
	}

	ordered := make([]Column, 0, len(existing)+1)
	ordered = append(ordered, existing[:pos]...)
	ordered = append(ordered, col)
	ordered = append(ordered, existing[pos:]...)

	for i := range ordered {
		ordered[i].Position = i
		td.columns[ordered[i].ID] = ordered[i]
	}

	return td.columns[col.ID], nil
}

func (s *MemoryStore) GetColumn(_ context.Context, tenantID, columnID string) (Column, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	td, ok := s.tenants[tenantID]
	if !ok {
		return Column{}, ErrNotFound
	}
	col, ok := td.columns[columnID]
	if !ok {
		return Column{}, ErrNotFound
	}
	return col, nil
}

func (s *MemoryStore) ListColumns(_ context.Context, tenantID, boardID string) ([]Column, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	td, ok := s.tenants[tenantID]
	if !ok {
		return nil, ErrNotFound
	}
	if _, exists := td.boards[boardID]; !exists {
		return nil, ErrNotFound
	}
	return sortedColumnsLocked(td, boardID), nil
}

func (s *MemoryStore) CreateCard(_ context.Context, card Card) (Card, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	td, ok := s.tenants[card.TenantID]
	if !ok {
		return Card{}, ErrNotFound
	}
	if _, exists := td.boards[card.BoardID]; !exists {
		return Card{}, ErrNotFound
	}
	col, exists := td.columns[card.ColumnID]
	if !exists {
		return Card{}, ErrNotFound
	}
	if col.BoardID != card.BoardID {
		return Card{}, ErrBoardMismatch
	}

	colCards := sortedColumnCardsLocked(td, card.ColumnID)
	if col.WIPLimit > 0 && len(colCards) >= col.WIPLimit {
		return Card{}, ErrWIPLimitReached
	}

	stored := cloneCard(card)
	stored.Position = len(colCards)
	td.cards[stored.ID] = stored
	return cloneCard(stored), nil
}

func (s *MemoryStore) GetCard(_ context.Context, tenantID, cardID string) (Card, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	td, ok := s.tenants[tenantID]
	if !ok {
		return Card{}, ErrNotFound
	}
	c, ok := td.cards[cardID]
	if !ok {
		return Card{}, ErrNotFound
	}
	return cloneCard(c), nil
}

func (s *MemoryStore) UpdateCard(_ context.Context, card Card) (Card, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	td, ok := s.tenants[card.TenantID]
	if !ok {
		return Card{}, ErrNotFound
	}
	existing, ok := td.cards[card.ID]
	if !ok {
		return Card{}, ErrNotFound
	}

	updated := cloneCard(card)
	updated.BoardID = existing.BoardID
	updated.ColumnID = existing.ColumnID
	updated.Position = existing.Position
	updated.CreatedAt = existing.CreatedAt
	td.cards[updated.ID] = updated
	return cloneCard(updated), nil
}

func (s *MemoryStore) DeleteCard(_ context.Context, tenantID, cardID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	td, ok := s.tenants[tenantID]
	if !ok {
		return ErrNotFound
	}
	existing, ok := td.cards[cardID]
	if !ok {
		return ErrNotFound
	}

	delete(td.cards, cardID)

	remaining := sortedColumnCardsLocked(td, existing.ColumnID)
	for i := range remaining {
		remaining[i].Position = i
		td.cards[remaining[i].ID] = remaining[i]
	}
	return nil
}

func (s *MemoryStore) ListCards(_ context.Context, tenantID, boardID string) ([]Card, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	td, ok := s.tenants[tenantID]
	if !ok {
		return nil, ErrNotFound
	}
	if _, exists := td.boards[boardID]; !exists {
		return nil, ErrNotFound
	}

	out := make([]Card, 0)
	for _, c := range td.cards {
		if c.BoardID == boardID {
			out = append(out, cloneCard(c))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ColumnID != out[j].ColumnID {
			return out[i].ColumnID < out[j].ColumnID
		}
		if out[i].Position != out[j].Position {
			return out[i].Position < out[j].Position
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *MemoryStore) MoveCard(_ context.Context, tenantID, cardID, targetColumnID string, targetPosition int, updatedAt time.Time) (Card, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	td, ok := s.tenants[tenantID]
	if !ok {
		return Card{}, ErrNotFound
	}
	card, ok := td.cards[cardID]
	if !ok {
		return Card{}, ErrNotFound
	}
	targetCol, ok := td.columns[targetColumnID]
	if !ok {
		return Card{}, ErrNotFound
	}
	if targetCol.BoardID != card.BoardID {
		return Card{}, ErrBoardMismatch
	}

	sourceColumnID := card.ColumnID

	if sourceColumnID == targetColumnID {
		colCards := sortedColumnCardsLocked(td, sourceColumnID)
		without := make([]Card, 0, len(colCards)-1)
		for _, c := range colCards {
			if c.ID != card.ID {
				without = append(without, c)
			}
		}

		pos := clampPosition(targetPosition, len(without))
		card.UpdatedAt = updatedAt

		reordered := make([]Card, 0, len(colCards))
		reordered = append(reordered, without[:pos]...)
		reordered = append(reordered, card)
		reordered = append(reordered, without[pos:]...)

		for i := range reordered {
			reordered[i].Position = i
			td.cards[reordered[i].ID] = reordered[i]
		}
		return cloneCard(td.cards[card.ID]), nil
	}

	targetCards := sortedColumnCardsLocked(td, targetColumnID)
	if targetCol.WIPLimit > 0 && len(targetCards) >= targetCol.WIPLimit {
		return Card{}, ErrWIPLimitReached
	}

	sourceCards := sortedColumnCardsLocked(td, sourceColumnID)
	remainingSource := make([]Card, 0, len(sourceCards)-1)
	for _, c := range sourceCards {
		if c.ID != card.ID {
			remainingSource = append(remainingSource, c)
		}
	}
	for i := range remainingSource {
		remainingSource[i].Position = i
		td.cards[remainingSource[i].ID] = remainingSource[i]
	}

	pos := clampPosition(targetPosition, len(targetCards))
	card.ColumnID = targetColumnID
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
		td.cards[newTarget[i].ID] = newTarget[i]
	}

	return cloneCard(td.cards[card.ID]), nil
}

func clampPosition(pos, max int) int {
	if pos < 0 {
		return 0
	}
	if pos > max {
		return max
	}
	return pos
}

func sortedColumnsLocked(td *tenantData, boardID string) []Column {
	cols := make([]Column, 0)
	for _, col := range td.columns {
		if col.BoardID == boardID {
			cols = append(cols, col)
		}
	}
	sort.Slice(cols, func(i, j int) bool {
		if cols[i].Position != cols[j].Position {
			return cols[i].Position < cols[j].Position
		}
		return cols[i].ID < cols[j].ID
	})
	return cols
}

func sortedColumnCardsLocked(td *tenantData, columnID string) []Card {
	cards := make([]Card, 0)
	for _, c := range td.cards {
		if c.ColumnID == columnID {
			cards = append(cards, c)
		}
	}
	sort.Slice(cards, func(i, j int) bool {
		if cards[i].Position != cards[j].Position {
			return cards[i].Position < cards[j].Position
		}
		return cards[i].ID < cards[j].ID
	})
	return cards
}
