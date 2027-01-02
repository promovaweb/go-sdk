// Package kanban provides a multi-tenant Kanban domain module with ordered
// columns, WIP limits, and atomic card movement.
package kanban

import "errors"

var (
	// ErrNotFound indicates that the requested board, column, or card does not exist in the tenant.
	ErrNotFound = errors.New("kanban: resource not found")
	// ErrInvalidInput indicates that one or more input fields are missing or invalid.
	ErrInvalidInput = errors.New("kanban: invalid input")
	// ErrWIPLimitReached indicates that the target column has reached its work-in-progress limit.
	ErrWIPLimitReached = errors.New("kanban: column WIP limit reached")
	// ErrBoardMismatch indicates that the target column does not belong to the same board as the card.
	ErrBoardMismatch = errors.New("kanban: target column belongs to a different board")
)
