package kanban

import (
	"maps"
	"slices"
	"time"
)

// Board represents a Kanban board scoped to a single tenant.
type Board struct {
	ID          string
	TenantID    string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Column represents an ordered column inside a Kanban board.
// A WIPLimit of 0 means unlimited cards.
type Column struct {
	ID       string
	TenantID string
	BoardID  string
	Name     string
	Position int
	WIPLimit int
}

// Card represents a work item placed in a column of a Kanban board.
type Card struct {
	ID          string
	TenantID    string
	BoardID     string
	ColumnID    string
	Title       string
	Description string
	Position    int
	AssigneeID  string
	Labels      []string
	DueAt       *time.Time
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
}

// AddColumnInput defines the fields required to add a column to a board.
// Position < 0 appends the column to the end of the board.
type AddColumnInput struct {
	BoardID  string
	Name     string
	Position int
	WIPLimit int
}

// CreateCardInput defines the fields required to create a new card in a column.
type CreateCardInput struct {
	BoardID     string
	ColumnID    string
	Title       string
	Description string
	AssigneeID  string
	Labels      []string
	DueAt       *time.Time
	Metadata    map[string]string
}

// UpdateCardInput defines the mutable fields of a card.
type UpdateCardInput struct {
	Title       string
	Description string
	AssigneeID  string
	Labels      []string
	DueAt       *time.Time
	Metadata    map[string]string
}

func cloneCard(c Card) Card {
	out := c
	if c.Labels != nil {
		out.Labels = slices.Clone(c.Labels)
	}
	if c.Metadata != nil {
		out.Metadata = maps.Clone(c.Metadata)
	}
	if c.DueAt != nil {
		t := *c.DueAt
		out.DueAt = &t
	}
	return out
}
