package kanban

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"maps"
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
	board := Board{
		ID:          s.idGen("brd"),
		TenantID:    tenantID,
		Name:        name,
		Description: strings.TrimSpace(input.Description),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateBoard(ctx, board); err != nil {
		return Board{}, err
	}
	return board, nil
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

	col := Column{
		ID:       s.idGen("col"),
		TenantID: tenantID,
		BoardID:  input.BoardID,
		Name:     name,
		Position: input.Position,
		WIPLimit: input.WIPLimit,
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

	now := s.clock()
	card := Card{
		ID:          s.idGen("crd"),
		TenantID:    tenantID,
		BoardID:     input.BoardID,
		ColumnID:    input.ColumnID,
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		AssigneeID:  strings.TrimSpace(input.AssigneeID),
		Labels:      input.Labels,
		DueAt:       input.DueAt,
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
	existing.AssigneeID = strings.TrimSpace(input.AssigneeID)
	existing.Labels = input.Labels
	existing.DueAt = input.DueAt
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
