package kanban

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// Option configures a Service instance.
type Option func(*Service)

// WithClock overrides the clock used for CreatedAt and UpdatedAt timestamps.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// WithIDGenerator overrides the ID generator used for boards, columns, and cards.
func WithIDGenerator(gen func(prefix string) string) Option {
	return func(s *Service) {
		if gen != nil {
			s.idGen = gen
		}
	}
}

// WithActorMetadata records the authenticated identity.Actor ID in card metadata
// ("created_by" / "updated_by") when an actor is present in context.
func WithActorMetadata() Option {
	return func(s *Service) {
		s.actorMetadata = true
	}
}

// Service orchestrates Kanban operations with fail-closed tenant enforcement.
type Service struct {
	store         Store
	clock         func() time.Time
	idGen         func(prefix string) string
	actorMetadata bool
}

// NewService creates a new Kanban Service backed by store.
// If store is nil, an in-memory MemoryStore is used.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	svc := &Service{
		store: store,
		clock: func() time.Time { return time.Now().UTC() },
		idGen: defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

func defaultIDGenerator(prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b[:])
}

func requireTenant(ctx context.Context) (string, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return "", tenant.ErrMissingTenant
	}
	return tenantID, nil
}

// CreateBoard creates a new Kanban board for the tenant in ctx.
func (s *Service) CreateBoard(ctx context.Context, input CreateBoardInput) (Board, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Board{}, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Board{}, fmt.Errorf("%w: board name is required", ErrInvalidInput)
	}

	now := s.clock()
	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency == "" {
		currency = "BRL"
	}
	board := Board{
		ID:          s.idGen("brd"),
		TenantID:    tenantID,
		Name:        name,
		Description: strings.TrimSpace(input.Description),
		Currency:    currency,
		Kind:        strings.TrimSpace(input.Kind),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateBoard(ctx, board); err != nil {
		return Board{}, err
	}
	return board, nil
}

// ListBoards returns all boards belonging to the tenant in ctx.
func (s *Service) ListBoards(ctx context.Context) ([]*Board, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	boards, err := s.store.ListBoards(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]*Board, len(boards))
	for i := range boards {
		b := boards[i]
		out[i] = &b
	}
	return out, nil
}

// GetBoardView returns the board with all its columns and cards sorted by Position.
func (s *Service) GetBoardView(ctx context.Context, boardID string) (BoardView, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return BoardView{}, err
	}
	if strings.TrimSpace(boardID) == "" {
		return BoardView{}, fmt.Errorf("%w: board id is required", ErrInvalidInput)
	}

	board, err := s.store.GetBoard(ctx, tenantID, boardID)
	if err != nil {
		return BoardView{}, err
	}
	columns, err := s.store.ListColumns(ctx, tenantID, boardID)
	if err != nil {
		return BoardView{}, err
	}
	cards, err := s.store.ListCards(ctx, tenantID, boardID)
	if err != nil {
		return BoardView{}, err
	}

	sort.Slice(columns, func(i, j int) bool {
		if columns[i].Position != columns[j].Position {
			return columns[i].Position < columns[j].Position
		}
		return columns[i].ID < columns[j].ID
	})

	cardsByCol := make(map[string][]Card, len(columns))
	for _, c := range cards {
		cardsByCol[c.ColumnID] = append(cardsByCol[c.ColumnID], c)
	}

	colViews := make([]ColumnWithCards, 0, len(columns))
	for _, col := range columns {
		colCards := cardsByCol[col.ID]
		sort.Slice(colCards, func(i, j int) bool {
			if colCards[i].Position != colCards[j].Position {
				return colCards[i].Position < colCards[j].Position
			}
			return colCards[i].ID < colCards[j].ID
		})
		if colCards == nil {
			colCards = []Card{}
		}
		colViews = append(colViews, ColumnWithCards{
			Column: col,
			Cards:  colCards,
		})
	}

	return BoardView{
		Board:   board,
		Columns: colViews,
	}, nil
}

// AddColumn adds an ordered column to an existing board in the tenant.
func (s *Service) AddColumn(ctx context.Context, input AddColumnInput) (Column, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Column{}, err
	}
	if strings.TrimSpace(input.BoardID) == "" {
		return Column{}, fmt.Errorf("%w: board id is required", ErrInvalidInput)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Column{}, fmt.Errorf("%w: column name is required", ErrInvalidInput)
	}
	if input.WIPLimit < 0 {
		return Column{}, fmt.Errorf("%w: WIP limit cannot be negative", ErrInvalidInput)
	}
	if input.Probability < 0 || input.Probability > 100 {
		return Column{}, fmt.Errorf("%w: probability must be between 0 and 100", ErrInvalidInput)
	}
	stageKind := input.StageKind
	if stageKind == "" {
		stageKind = StageOpen
	}
	switch stageKind {
	case StageOpen, StageWon, StageLost:
	default:
		return Column{}, fmt.Errorf("%w: invalid stage kind %q", ErrInvalidInput, stageKind)
	}

	col := Column{
		ID:          s.idGen("col"),
		TenantID:    tenantID,
		BoardID:     input.BoardID,
		Name:        name,
		Position:    input.Position,
		WIPLimit:    input.WIPLimit,
		Probability: input.Probability,
		StageKind:   stageKind,
	}
	return s.store.CreateColumn(ctx, col)
}

// CreateCard creates a card inside a column, respecting the column's WIP limit.
func (s *Service) CreateCard(ctx context.Context, input CreateCardInput) (Card, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Card{}, err
	}
	if strings.TrimSpace(input.BoardID) == "" || strings.TrimSpace(input.ColumnID) == "" {
		return Card{}, fmt.Errorf("%w: board id and column id are required", ErrInvalidInput)
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return Card{}, fmt.Errorf("%w: card title is required", ErrInvalidInput)
	}
	if input.ValueCents < 0 {
		return Card{}, fmt.Errorf("%w: value in cents cannot be negative", ErrInvalidInput)
	}

	var meta map[string]string
	if input.Metadata != nil {
		meta = maps.Clone(input.Metadata)
	}
	if s.actorMetadata {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			if meta == nil {
				meta = make(map[string]string)
			}
			meta["created_by"] = actor.ID
			meta["updated_by"] = actor.ID
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency == "" {
		if board, err := s.store.GetBoard(ctx, tenantID, input.BoardID); err == nil && board.Currency != "" {
			currency = board.Currency
		}
	}

	now := s.clock()
	card := Card{
		ID:          s.idGen("crd"),
		TenantID:    tenantID,
		BoardID:     input.BoardID,
		ColumnID:    input.ColumnID,
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		OwnerID:     strings.TrimSpace(input.OwnerID),
		AssigneeID:  strings.TrimSpace(input.AssigneeID),
		AssigneeIDs: input.AssigneeIDs,
		ValueCents:  input.ValueCents,
		Currency:    currency,
		ContactID:   strings.TrimSpace(input.ContactID),
		Labels:      input.Labels,
		Tags:        input.Tags,
		Priority:    strings.TrimSpace(input.Priority),
		DueAt:       input.DueAt,
		LostReason:  strings.TrimSpace(input.LostReason),
		ClosedAt:    input.ClosedAt,
		Metadata:    meta,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	return s.store.CreateCard(ctx, card)
}

// UpdateCard updates mutable attributes of an existing card in the tenant.
func (s *Service) UpdateCard(ctx context.Context, cardID string, input UpdateCardInput) (Card, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Card{}, err
	}
	if strings.TrimSpace(cardID) == "" {
		return Card{}, fmt.Errorf("%w: card id is required", ErrInvalidInput)
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return Card{}, fmt.Errorf("%w: card title is required", ErrInvalidInput)
	}
	if input.ValueCents < 0 {
		return Card{}, fmt.Errorf("%w: value in cents cannot be negative", ErrInvalidInput)
	}

	existing, err := s.store.GetCard(ctx, tenantID, cardID)
	if err != nil {
		return Card{}, err
	}

	var meta map[string]string
	if input.Metadata != nil {
		meta = maps.Clone(input.Metadata)
	}
	if s.actorMetadata {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			if meta == nil {
				meta = make(map[string]string)
			}
			meta["updated_by"] = actor.ID
		}
	}

	existing.Title = title
	existing.Description = strings.TrimSpace(input.Description)
	existing.OwnerID = strings.TrimSpace(input.OwnerID)
	existing.AssigneeID = strings.TrimSpace(input.AssigneeID)
	existing.AssigneeIDs = input.AssigneeIDs
	existing.ValueCents = input.ValueCents
	if cur := strings.ToUpper(strings.TrimSpace(input.Currency)); cur != "" {
		existing.Currency = cur
	}
	existing.ContactID = strings.TrimSpace(input.ContactID)
	existing.Labels = input.Labels
	existing.Tags = input.Tags
	existing.Priority = strings.TrimSpace(input.Priority)
	existing.DueAt = input.DueAt
	if reason := strings.TrimSpace(input.LostReason); reason != "" {
		existing.LostReason = reason
	}
	if input.ClosedAt != nil {
		existing.ClosedAt = input.ClosedAt
	}
	existing.Metadata = meta
	existing.UpdatedAt = s.clock()

	return s.store.UpdateCard(ctx, existing)
}

// DeleteCard deletes a card and reindexes remaining cards in its column.
func (s *Service) DeleteCard(ctx context.Context, cardID string) error {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(cardID) == "" {
		return fmt.Errorf("%w: card id is required", ErrInvalidInput)
	}
	return s.store.DeleteCard(ctx, tenantID, cardID)
}

// MoveCard moves a card to targetColumnID at targetPosition.
// It validates tenant and board ownership, enforces the target column's WIPLimit
// (returning ErrWIPLimitReached when full), and reindexes positions consistently.
func (s *Service) MoveCard(ctx context.Context, cardID, targetColumnID string, targetPosition int) (Card, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Card{}, err
	}
	if strings.TrimSpace(cardID) == "" || strings.TrimSpace(targetColumnID) == "" {
		return Card{}, fmt.Errorf("%w: card id and target column id are required", ErrInvalidInput)
	}
	return s.store.MoveCard(ctx, tenantID, cardID, targetColumnID, targetPosition, s.clock())
}

// FilterCards returns all cards in boardID matching the non-empty criteria in filter.
func (s *Service) FilterCards(ctx context.Context, boardID string, filter CardFilter) ([]*Card, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(boardID) == "" {
		return nil, fmt.Errorf("%w: board id is required", ErrInvalidInput)
	}

	cards, err := s.store.ListCards(ctx, tenantID, boardID)
	if err != nil {
		return nil, err
	}

	ownerID := strings.TrimSpace(filter.OwnerID)
	assigneeID := strings.TrimSpace(filter.AssigneeID)
	contactID := strings.TrimSpace(filter.ContactID)
	columnID := strings.TrimSpace(filter.ColumnID)
	tag := strings.TrimSpace(filter.Tag)
	query := strings.ToLower(strings.TrimSpace(filter.Query))

	out := make([]*Card, 0)
	for i := range cards {
		c := cards[i]
		if ownerID != "" && c.OwnerID != ownerID {
			continue
		}
		if assigneeID != "" && c.AssigneeID != assigneeID && !slices.Contains(c.AssigneeIDs, assigneeID) {
			continue
		}
		if contactID != "" && c.ContactID != contactID {
			continue
		}
		if columnID != "" && c.ColumnID != columnID {
			continue
		}
		if tag != "" && !slices.Contains(c.Tags, tag) && !slices.Contains(c.Labels, tag) {
			continue
		}
		if query != "" {
			if !strings.Contains(strings.ToLower(c.Title), query) &&
				!strings.Contains(strings.ToLower(c.Description), query) {
				continue
			}
		}
		cloned := cloneCard(c)
		out = append(out, &cloned)
	}
	return out, nil
}

// GetBoardSummary computes card counts, total value, and weighted forecast (in int64 cents)
// per column and across the entire board, including won value and lost count.
func (s *Service) GetBoardSummary(ctx context.Context, boardID string) (*BoardSummary, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(boardID) == "" {
		return nil, fmt.Errorf("%w: board id is required", ErrInvalidInput)
	}

	board, err := s.store.GetBoard(ctx, tenantID, boardID)
	if err != nil {
		return nil, err
	}
	columns, err := s.store.ListColumns(ctx, tenantID, boardID)
	if err != nil {
		return nil, err
	}
	cards, err := s.store.ListCards(ctx, tenantID, boardID)
	if err != nil {
		return nil, err
	}

	sort.Slice(columns, func(i, j int) bool {
		if columns[i].Position != columns[j].Position {
			return columns[i].Position < columns[j].Position
		}
		return columns[i].ID < columns[j].ID
	})

	cardsByCol := make(map[string][]Card, len(columns))
	for _, c := range cards {
		cardsByCol[c.ColumnID] = append(cardsByCol[c.ColumnID], c)
	}

	summary := &BoardSummary{
		BoardID:  board.ID,
		Currency: board.Currency,
		Columns:  make([]ColumnSummary, 0, len(columns)),
	}

	for _, col := range columns {
		colCards := cardsByCol[col.ID]
		cs := ColumnSummary{
			ColumnID:    col.ID,
			Name:        col.Name,
			StageKind:   col.StageKind,
			Probability: col.Probability,
			CardCount:   len(colCards),
		}
		for _, c := range colCards {
			cs.TotalValueCents += c.ValueCents
			cs.WeightedValueCents += (c.ValueCents * int64(col.Probability)) / 100
		}

		summary.CardCount += cs.CardCount
		summary.TotalValueCents += cs.TotalValueCents
		summary.WeightedValueCents += cs.WeightedValueCents
		if col.StageKind == StageWon {
			summary.WonCount += cs.CardCount
			summary.WonValueCents += cs.TotalValueCents
		}
		if col.StageKind == StageLost {
			summary.LostCount += cs.CardCount
			summary.LostValueCents += cs.TotalValueCents
		}

		summary.Columns = append(summary.Columns, cs)
	}

	return summary, nil
}

// MarkWon marks a card/deal as won, sets ClosedAt, clears LostReason, and moves it
// to the board's StageWon column if one exists.
func (s *Service) MarkWon(ctx context.Context, cardID string) (*Card, error) {
	return s.markDealClosed(ctx, cardID, StageWon, "")
}

// MarkLost marks a card/deal as lost with the given reason, sets ClosedAt, and moves it
// to the board's StageLost column if one exists.
func (s *Service) MarkLost(ctx context.Context, cardID, reason string) (*Card, error) {
	return s.markDealClosed(ctx, cardID, StageLost, reason)
}

func (s *Service) markDealClosed(ctx context.Context, cardID string, targetStage StageKind, reason string) (*Card, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cardID) == "" {
		return nil, fmt.Errorf("%w: card id is required", ErrInvalidInput)
	}

	card, err := s.store.GetCard(ctx, tenantID, cardID)
	if err != nil {
		return nil, err
	}

	columns, err := s.store.ListColumns(ctx, tenantID, card.BoardID)
	if err != nil {
		return nil, err
	}

	now := s.clock()
	var targetColID string
	for _, col := range columns {
		if col.StageKind == targetStage {
			targetColID = col.ID
			break
		}
	}

	if targetColID != "" && card.ColumnID != targetColID {
		moved, err := s.store.MoveCard(ctx, tenantID, card.ID, targetColID, 1<<30, now)
		if err != nil {
			return nil, err
		}
		card = moved
	}

	closed := now
	card.ClosedAt = &closed
	card.UpdatedAt = now
	if targetStage == StageLost {
		card.LostReason = strings.TrimSpace(reason)
	} else {
		card.LostReason = ""
	}

	updated, err := s.store.UpdateCard(ctx, card)
	if err != nil {
		return nil, err
	}
	return &updated, nil
}
