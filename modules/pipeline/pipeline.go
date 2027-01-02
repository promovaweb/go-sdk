// Package pipeline provides a multi-tenant sales and operational funnel domain
// module with stages, probabilities, deals, transition history, and exact
// cent-based weighted summaries.
package pipeline

import (
	"errors"
	"maps"
	"slices"
	"time"
)

// DealStatus represents the lifecycle state of a deal.
type DealStatus string

const (
	// StatusOpen indicates an active deal moving through pipeline stages.
	StatusOpen DealStatus = "open"
	// StatusWon indicates a deal closed as won.
	StatusWon DealStatus = "won"
	// StatusLost indicates a deal closed as lost.
	StatusLost DealStatus = "lost"
)

var (
	// ErrPipelineNotFound indicates that the requested pipeline does not exist in the tenant.
	ErrPipelineNotFound = errors.New("pipeline: pipeline not found")
	// ErrStageNotFound indicates that the requested stage does not exist in the tenant.
	ErrStageNotFound = errors.New("pipeline: stage not found")
	// ErrDealNotFound indicates that the requested deal does not exist in the tenant.
	ErrDealNotFound = errors.New("pipeline: deal not found")
	// ErrDealClosed indicates that a mutation was attempted on an already closed deal.
	ErrDealClosed = errors.New("pipeline: deal is already closed")
	// ErrInvalidName indicates that a pipeline or stage name is empty.
	ErrInvalidName = errors.New("pipeline: name is required")
	// ErrInvalidTitle indicates that a deal title is empty.
	ErrInvalidTitle = errors.New("pipeline: deal title is required")
	// ErrInvalidProbability indicates that a stage probability is outside 0..100.
	ErrInvalidProbability = errors.New("pipeline: probability must be between 0 and 100")
	// ErrInvalidValue indicates that a deal value in cents is negative.
	ErrInvalidValue = errors.New("pipeline: value in cents must be non-negative")
	// ErrInvalidPosition indicates that a stage position is negative.
	ErrInvalidPosition = errors.New("pipeline: stage position must be non-negative")
	// ErrStageMismatch indicates that a stage does not belong to the deal's pipeline.
	ErrStageMismatch = errors.New("pipeline: stage does not belong to pipeline")
)

// Pipeline represents a multi-tenant funnel with ordered stages.
type Pipeline struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

// Stage represents an ordered step inside a pipeline with a win probability (0..100).
type Stage struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	PipelineID  string `json:"pipeline_id"`
	Name        string `json:"name"`
	Position    int    `json:"position"`
	Probability int    `json:"probability"`
}

// Transition records a stage movement or closing event on a deal.
type Transition struct {
	FromStageID string    `json:"from_stage_id"`
	ToStageID   string    `json:"to_stage_id"`
	ActorID     string    `json:"actor_id,omitempty"`
	Note        string    `json:"note,omitempty"`
	MovedAt     time.Time `json:"moved_at"`
}

// Deal represents an opportunity tracked inside a pipeline.
type Deal struct {
	ID         string            `json:"id"`
	TenantID   string            `json:"tenant_id"`
	PipelineID string            `json:"pipeline_id"`
	StageID    string            `json:"stage_id"`
	Title      string            `json:"title"`
	ValueCents int64             `json:"value_cents"`
	Currency   string            `json:"currency"`
	Status     DealStatus        `json:"status"`
	OwnerID    string            `json:"owner_id,omitempty"`
	LostReason string            `json:"lost_reason,omitempty"`
	ClosedAt   *time.Time        `json:"closed_at,omitempty"`
	History    []Transition      `json:"history,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

// Clone returns a deep copy of the deal so callers cannot mutate internal state.
func (d Deal) Clone() Deal {
	cloned := d
	if d.ClosedAt != nil {
		t := *d.ClosedAt
		cloned.ClosedAt = &t
	}
	cloned.History = slices.Clone(d.History)
	cloned.Metadata = maps.Clone(d.Metadata)
	return cloned
}

// StageSummary aggregates open deal metrics for a single stage using exact integer cents.
type StageSummary struct {
	StageID            string `json:"stage_id"`
	StageName          string `json:"stage_name"`
	Position           int    `json:"position"`
	Probability        int    `json:"probability"`
	OpenCount          int    `json:"open_count"`
	OpenValueCents     int64  `json:"open_value_cents"`
	WeightedValueCents int64  `json:"weighted_value_cents"`
}

// Summary aggregates deal counts and cent-based monetary totals for a pipeline.
type Summary struct {
	PipelineID         string         `json:"pipeline_id"`
	OpenCount          int            `json:"open_count"`
	WonCount           int            `json:"won_count"`
	LostCount          int            `json:"lost_count"`
	OpenValueCents     int64          `json:"open_value_cents"`
	WeightedValueCents int64          `json:"weighted_value_cents"`
	WonValueCents      int64          `json:"won_value_cents"`
	ByStage            []StageSummary `json:"by_stage"`
}

// CreatePipelineInput holds parameters for creating a pipeline.
type CreatePipelineInput struct {
	Name     string
	Currency string
}

// AddStageInput holds parameters for adding a stage to a pipeline.
type AddStageInput struct {
	PipelineID  string
	Name        string
	Position    int
	Probability int
}

// CreateDealInput holds parameters for creating a deal in a pipeline stage.
type CreateDealInput struct {
	PipelineID string
	StageID    string
	Title      string
	ValueCents int64
	Currency   string
	OwnerID    string
	Metadata   map[string]string
}
