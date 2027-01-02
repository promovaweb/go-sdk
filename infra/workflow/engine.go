package workflow

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// EngineOption configures an Engine instance.
type EngineOption func(*Engine)

// WithStore attaches a StateStore to persist execution reports throughout the
// workflow lifecycle.
func WithStore(store StateStore) EngineOption {
	return func(e *Engine) {
		e.store = store
	}
}

// WithIDGenerator overrides the function used to generate execution IDs.
func WithIDGenerator(fn func() string) EngineOption {
	return func(e *Engine) {
		if fn != nil {
			e.idGen = fn
		}
	}
}

// Engine executes workflow definitions with sequential/parallel orchestration,
// per-step timeouts, Saga compensation rollback, and optional state persistence.
type Engine struct {
	store StateStore
	idGen func() string
}

var fallbackSeq atomic.Uint64

// NewEngine creates a new Engine with the provided options.
func NewEngine(opts ...EngineOption) *Engine {
	e := &Engine{
		idGen: defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(e)
		}
	}
	return e
}

func defaultIDGenerator() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("wf_%d", fallbackSeq.Add(1))
	}
	return "wf_" + hex.EncodeToString(buf[:])
}

type completedStep struct {
	step      Step
	reportIdx int
}

// Execute runs def with the given context and initial state values.
// If any step fails or the context is canceled, previously completed steps with a
// Compensate function are rolled back in reverse order.
func (e *Engine) Execute(ctx context.Context, def *Definition, initial map[string]any) (ExecutionReport, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := validateDefinition(def); err != nil {
		return ExecutionReport{}, err
	}

	now := time.Now().UTC()
	report := ExecutionReport{
		ID:           e.idGen(),
		WorkflowName: def.name,
		TenantID:     TenantIDFromContext(ctx),
		Status:       StatusRunning,
		StartedAt:    now,
	}

	if err := e.saveReport(ctx, report); err != nil {
		report.Status = StatusFailed
		report.FinishedAt = time.Now().UTC()
		report.Error = err.Error()
		return report, err
	}

	state := NewState(initial)
	var completed []completedStep

	for _, st := range def.stages {
		if err := ctx.Err(); err != nil {
			return e.failAndCompensate(ctx, report, state, completed, err)
		}

		if !st.parallel {
			step := st.steps[0]
			stepReport, err := runStep(ctx, step, state)
			report.Steps = append(report.Steps, stepReport)
			idx := len(report.Steps) - 1

			if err != nil {
				return e.failAndCompensate(ctx, report, state, completed, err)
			}

			completed = append(completed, completedStep{step: step, reportIdx: idx})
			if saveErr := e.saveReport(ctx, report); saveErr != nil {
				return e.failAndCompensate(ctx, report, state, completed, saveErr)
			}
			continue
		}

		stageCompleted, stageErr := e.executeParallel(ctx, st.steps, state, &report)
		completed = append(completed, stageCompleted...)

		if stageErr != nil {
			return e.failAndCompensate(ctx, report, state, completed, stageErr)
		}

		if saveErr := e.saveReport(ctx, report); saveErr != nil {
			return e.failAndCompensate(ctx, report, state, completed, saveErr)
		}
	}

	report.Status = StatusCompleted
	report.FinishedAt = time.Now().UTC()
	if err := e.saveReport(ctx, report); err != nil {
		report.Status = StatusFailed
		report.Error = err.Error()
		return report, err
	}

	return report, nil
}

func (e *Engine) executeParallel(
	ctx context.Context,
	steps []Step,
	state *State,
	report *ExecutionReport,
) ([]completedStep, error) {
	baseIdx := len(report.Steps)
	for _, s := range steps {
		report.Steps = append(report.Steps, StepReport{
			Name:   s.Name,
			Status: StatusPending,
		})
	}

	stageCtx, cancelStage := context.WithCancel(ctx)
	defer cancelStage()

	var (
		mu             sync.Mutex
		wg             sync.WaitGroup
		stageCompleted []completedStep
		errs           []error
	)

	for i, s := range steps {
		idx := baseIdx + i
		step := s
		wg.Add(1)
		go func() {
			defer wg.Done()
			sr, err := runStep(stageCtx, step, state)

			mu.Lock()
			defer mu.Unlock()
			report.Steps[idx] = sr
			if err != nil {
				errs = append(errs, fmt.Errorf("step %q: %w", step.Name, err))
				cancelStage()
				return
			}
			stageCompleted = append(stageCompleted, completedStep{
				step:      step,
				reportIdx: idx,
			})
		}()
	}

	wg.Wait()

	if len(errs) > 0 {
		return stageCompleted, errors.Join(errs...)
	}
	return stageCompleted, nil
}

func (e *Engine) failAndCompensate(
	ctx context.Context,
	report ExecutionReport,
	state *State,
	completed []completedStep,
	execErr error,
) (ExecutionReport, error) {
	compCtx := context.WithoutCancel(ctx)

	var (
		compensatedAny bool
		compErrs       []error
	)

	for i := len(completed) - 1; i >= 0; i-- {
		entry := completed[i]
		if entry.step.Compensate == nil {
			continue
		}

		compErr := runCompensation(compCtx, entry.step, state)
		if compErr != nil {
			report.Steps[entry.reportIdx].Status = StatusCompensateFailed
			report.Steps[entry.reportIdx].CompensationError = compErr.Error()
			compErrs = append(compErrs, fmt.Errorf("compensate %q: %w", entry.step.Name, compErr))
			continue
		}

		compensatedAny = true
		report.Steps[entry.reportIdx].Status = StatusCompensated
	}

	switch {
	case len(compErrs) > 0:
		report.Status = StatusCompensateFailed
	case compensatedAny:
		report.Status = StatusCompensated
	default:
		report.Status = StatusFailed
	}

	finalErr := execErr
	if len(compErrs) > 0 {
		finalErr = errors.Join(append([]error{execErr}, compErrs...)...)
	}

	report.FinishedAt = time.Now().UTC()
	report.Error = finalErr.Error()

	if saveErr := e.saveReport(compCtx, report); saveErr != nil {
		finalErr = errors.Join(finalErr, saveErr)
		report.Error = finalErr.Error()
	}

	return report, finalErr
}

func runStep(ctx context.Context, step Step, state *State) (StepReport, error) {
	started := time.Now().UTC()
	sr := StepReport{
		Name:      step.Name,
		Status:    StatusRunning,
		StartedAt: started,
	}

	stepCtx := ctx
	var cancel context.CancelFunc
	if step.Timeout > 0 {
		stepCtx, cancel = context.WithTimeout(ctx, step.Timeout)
		defer cancel()
	}

	err := step.Run(stepCtx, state)

	sr.FinishedAt = time.Now().UTC()
	if err != nil {
		sr.Status = StatusFailed
		sr.Error = err.Error()
		return sr, err
	}

	sr.Status = StatusCompleted
	return sr, nil
}

func runCompensation(ctx context.Context, step Step, state *State) error {
	compCtx := ctx
	var cancel context.CancelFunc
	if step.Timeout > 0 {
		compCtx, cancel = context.WithTimeout(ctx, step.Timeout)
		defer cancel()
	}

	err := step.Compensate(compCtx, state)
	if err == nil && compCtx.Err() != nil {
		return compCtx.Err()
	}
	return err
}

func (e *Engine) saveReport(ctx context.Context, report ExecutionReport) error {
	if e.store == nil {
		return nil
	}
	return e.store.Save(ctx, report)
}

func validateDefinition(def *Definition) error {
	if def == nil {
		return ErrNilDefinition
	}
	if len(def.stages) == 0 {
		return ErrEmptyWorkflow
	}
	for _, st := range def.stages {
		if len(st.steps) == 0 {
			return ErrInvalidStep
		}
		for _, s := range st.steps {
			if s.Name == "" || s.Run == nil {
				return ErrInvalidStep
			}
		}
	}
	return nil
}
