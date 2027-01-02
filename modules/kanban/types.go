package kanban

import (
	"maps"
	"slices"
	"time"
)

// StageKind classifies the pipeline stage of a Kanban column.
type StageKind string

const (
	// StageOpen represents an active, in-progress pipeline stage (default).
	StageOpen StageKind = "open"
	// StageWon represents a closed-won pipeline stage.
	StageWon StageKind = "won"
	// StageLost represents a closed-lost pipeline stage.
	StageLost StageKind = "lost"
)

const (
	// BoardKindDeals identifies a sales/deals pipeline board.
	BoardKindDeals = "deals"
	// BoardKindTasks identifies a general tasks board.
	BoardKindTasks = "tasks"
)

// Board represents a Kanban board scoped to a single tenant.
type Board struct {
	ID          string
	TenantID    string
	Name        string
	Description string
	Currency    string
	Kind        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Column represents an ordered column inside a Kanban board.
// A WIPLimit of 0 means unlimited cards.
type Column struct {
	ID          string
	TenantID    string
	BoardID     string
	Name        string
	Position    int
	WIPLimit    int
	Probability int
	StageKind   StageKind
}

// Card represents a work item or deal placed in a column of a Kanban board.
type Card struct {
	ID          string
	TenantID    string
	BoardID     string
	ColumnID    string
	Title       string
	Description string
	Position    int
	OwnerID     string
	AssigneeID  string
	AssigneeIDs []string
	ValueCents  int64
	Currency    string
	ContactID   string
	Labels      []string
	Tags        []string
	Priority    string
	DueAt       *time.Time
	LostReason  string
	ClosedAt    *time.Time
	Metadata    map[string]string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ColumnWithCards pairs a column with its cards ordered by Position.
type ColumnWithCards struct {
	Column
	Cards []Card
}

// BoardView is the read model of a board with all its ordered columns and cards.
type BoardView struct {
	Board   Board
	Columns []ColumnWithCards
}

// CreateBoardInput defines the fields required to create a new board.
type CreateBoardInput struct {
	Name        string
	Description string
	Currency    string
	Kind        string
}

// AddColumnInput defines the fields required to add a column to a board.
// Position < 0 appends the column to the end of the board.
type AddColumnInput struct {
	BoardID     string
	Name        string
	Position    int
	WIPLimit    int
	Probability int
	StageKind   StageKind
}

// CreateCardInput defines the fields required to create a new card in a column.
type CreateCardInput struct {
	BoardID     string
	ColumnID    string
	Title       string
	Description string
	OwnerID     string
	AssigneeID  string
	AssigneeIDs []string
	ValueCents  int64
	Currency    string
	ContactID   string
	Labels      []string
	Tags        []string
	Priority    string
	DueAt       *time.Time
	LostReason  string
	ClosedAt    *time.Time
	Metadata    map[string]string
}

// UpdateCardInput defines the mutable fields of a card.
type UpdateCardInput struct {
	Title       string
	Description string
	OwnerID     string
	AssigneeID  string
	AssigneeIDs []string
	ValueCents  int64
	Currency    string
	ContactID   string
	Labels      []string
	Tags        []string
	Priority    string
	DueAt       *time.Time
	LostReason  string
	ClosedAt    *time.Time
	Metadata    map[string]string
}

// CardFilter defines criteria for filtering cards within a board.
type CardFilter struct {
	OwnerID    string
	AssigneeID string
	ContactID  string
	ColumnID   string
	Tag        string
	Query      string
}

// ColumnSummary aggregates deal counts and monetary values (in cents) for a single column.
type ColumnSummary struct {
	ColumnID           string
	Name               string
	StageKind          StageKind
	Probability        int
	CardCount          int
	TotalValueCents    int64
	WeightedValueCents int64
}

// BoardSummary aggregates deal counts, totals, and weighted forecast (in cents) for a board.
type BoardSummary struct {
	BoardID            string
	Currency           string
	CardCount          int
	TotalValueCents    int64
	WeightedValueCents int64
	WonCount           int
	WonValueCents      int64
	LostCount          int
	LostValueCents     int64
	Columns            []ColumnSummary
}

func cloneCard(c Card) Card {
	out := c
	if c.AssigneeIDs != nil {
		out.AssigneeIDs = slices.Clone(c.AssigneeIDs)
	}
	if c.Labels != nil {
		out.Labels = slices.Clone(c.Labels)
	}
	if c.Tags != nil {
		out.Tags = slices.Clone(c.Tags)
	}
	if c.Metadata != nil {
		out.Metadata = maps.Clone(c.Metadata)
	}
	if c.DueAt != nil {
		t := *c.DueAt
		out.DueAt = &t
	}
	if c.ClosedAt != nil {
		t := *c.ClosedAt
		out.ClosedAt = &t
	}
	return out
}
