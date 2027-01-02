// Package workflow provides a pure standard-library engine for sequential and
// parallel workflows with Saga rollback compensation, per-step timeouts, and
// execution state persistence.
package workflow

import (
	"context"
	"errors"
	"time"
)

// Status represents the lifecycle state of a workflow execution or individual step.
type Status string

const (
	// StatusPending indicates that execution has not started yet.
	StatusPending Status = "pending"
	// StatusRunning indicates that execution is currently in progress.
	StatusRunning Status = "running"
	// StatusCompleted indicates that execution finished without errors.
	StatusCompleted Status = "completed"
	// StatusFailed indicates that execution failed and no compensation ran.
	StatusFailed Status = "failed"
	// StatusCompensated indicates that a failure occurred and all applicable compensations succeeded.
	StatusCompensated Status = "compensated"
	// StatusCompensateFailed indicates that a failure occurred and at least one compensation failed.
	StatusCompensateFailed Status = "compensate_failed"
)

var (
	// ErrNotFound is returned when an execution report does not exist in a StateStore.
	ErrNotFound = errors.New("workflow: execution not found")
	// ErrNilDefinition is returned when Execute receives a nil workflow Definition.
	ErrNilDefinition = errors.New("workflow: definition is nil")
	// ErrEmptyWorkflow is returned when Execute receives a Definition with no steps.
	ErrEmptyWorkflow = errors.New("workflow: definition has no steps")
	// ErrInvalidStep is returned when a step has an empty name, a nil Run function,
	// or a parallel stage has no sub-steps.
	ErrInvalidStep = errors.New("workflow: invalid step definition")
)

// Step defines a single unit of work inside a workflow.
type Step struct {
	// Name uniquely identifies the step in execution reports.
	Name string
	// Timeout optionally bounds the execution duration of Run and Compensate.
	Timeout time.Duration
	// Run executes the forward action of the step.
	Run func(ctx context.Context, state *State) error
	// Compensate optionally reverts the effect of Run when a subsequent step fails.
	Compensate func(ctx context.Context, state *State) error
}

// StepReport records the outcome and timing of a single workflow step.
type StepReport struct {
	Name              string    `json:"name"`
	Status            Status    `json:"status"`
	StartedAt         time.Time `json:"started_at"`
	FinishedAt        time.Time `json:"finished_at,omitempty"`
	Error             string    `json:"error,omitempty"`
	CompensationError string    `json:"compensation_error,omitempty"`
}

// ExecutionReport records the full outcome of a workflow execution.
type ExecutionReport struct {
	ID           string       `json:"id"`
	WorkflowName string       `json:"workflow_name"`
	TenantID     string       `json:"tenant_id,omitempty"`
	Status       Status       `json:"status"`
	StartedAt    time.Time    `json:"started_at"`
	FinishedAt   time.Time    `json:"finished_at,omitempty"`
	Steps        []StepReport `json:"steps,omitempty"`
	Error        string       `json:"error,omitempty"`
}

type tenantContextKey struct{}

// WithTenantID attaches a tenant identifier to ctx so Engine.Execute records it
// in ExecutionReport.TenantID.
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, tenantContextKey{}, tenantID)
}

// TenantIDFromContext returns the tenant identifier stored in ctx, or an empty
// string if none is set.
func TenantIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(tenantContextKey{}).(string)
	return id
}
