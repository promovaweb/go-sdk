package assistants

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/notify"
	"github.com/promovaweb/go-sdk/infra/scheduler"
)

// ChangeDetector reports whether current RunResult constitutes a meaningful
// novelty compared to the previous result and hash for a scheduled routine.
// When previous is nil, the routine is running for the first time.
type ChangeDetector func(ctx context.Context, previous *ScheduledState, current agents.RunResult) (changed bool, digest string, err error)

// NotificationBuilder builds the notify.Notification dispatched when a scheduled
// routine detects a relevant change. Returning a nil *notify.Notification skips
// notification delivery even when Changed is true.
type NotificationBuilder func(ctx context.Context, routine ScheduledRoutine, report ScheduledRunReport) (*notify.Notification, error)

// ScheduledState stores the last observed state of a scheduled routine for a tenant.
type ScheduledState struct {
	TenantID   string           `json:"tenant_id"`
	RoutineID  string           `json:"routine_id"`
	Hash       string           `json:"hash"`
	LastResult agents.RunResult `json:"last_result"`
	UpdatedAt  time.Time        `json:"updated_at"`
	RunCount   int64            `json:"run_count"`
}

// Clone returns a defensive copy of ScheduledState.
func (s ScheduledState) Clone() ScheduledState {
	cp := s
	cp.LastResult.Citations = slices.Clone(s.LastResult.Citations)
	cp.LastResult.ToolTrace = slices.Clone(s.LastResult.ToolTrace)
	return cp
}

// StateStore persists deduplication hashes and previous outputs for ScheduledAssistant.
type StateStore interface {
	Get(ctx context.Context, tenantID, routineID string) (*ScheduledState, error)
	Put(ctx context.Context, state ScheduledState) error
	Delete(ctx context.Context, tenantID, routineID string) error
}

// MemoryStateStore is a thread-safe in-memory StateStore isolated by tenant.
type MemoryStateStore struct {
	mu    sync.RWMutex
	items map[string]map[string]ScheduledState
}

// NewMemoryStateStore creates an empty in-memory StateStore.
func NewMemoryStateStore() *MemoryStateStore {
	return &MemoryStateStore{
		items: make(map[string]map[string]ScheduledState),
	}
}

// Get retrieves the last state for (tenantID, routineID), returning (nil, nil) if none exists.
func (s *MemoryStateStore) Get(ctx context.Context, tenantID, routineID string) (*ScheduledState, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	byTenant := s.items[tenantID]
	if byTenant == nil {
		return nil, nil
	}
	st, ok := byTenant[routineID]
	if !ok {
		return nil, nil
	}
	cp := st.Clone()
	return &cp, nil
}

// Put stores a defensive copy of state scoped by state.TenantID and state.RoutineID.
func (s *MemoryStateStore) Put(ctx context.Context, state ScheduledState) error {
	if err := tenant.Validate(state.TenantID); err != nil {
		return err
	}
	if strings.TrimSpace(state.RoutineID) == "" {
		return fmt.Errorf("%w: routine_id is required", ErrInvalidConfig)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	byTenant := s.items[state.TenantID]
	if byTenant == nil {
		byTenant = make(map[string]ScheduledState)
		s.items[state.TenantID] = byTenant
	}
	byTenant[state.RoutineID] = state.Clone()
	return nil
}

// Delete removes stored state for (tenantID, routineID).
func (s *MemoryStateStore) Delete(ctx context.Context, tenantID, routineID string) error {
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if byTenant := s.items[tenantID]; byTenant != nil {
		delete(byTenant, routineID)
		if len(byTenant) == 0 {
			delete(s.items, tenantID)
		}
	}
	return nil
}

// ScheduledRoutine defines a periodic proactive agent routine bound to a tenant.
type ScheduledRoutine struct {
	ID                  string
	Name                string
	Cron                string
	AgentID             string
	SessionID           string
	Prompt              string
	PromptFunc          func(ctx context.Context) (string, error)
	ExtraContext        map[string]string
	Actor               *identity.Actor
	SuppressEmpty       bool
	SkipInitialNotify   bool
	ChangeDetector      ChangeDetector
	Recipient           notify.Recipient
	Channels            []string
	Category            string
	Subject             string
	Severity            notify.Severity
	NotificationBuilder NotificationBuilder
	Metadata            map[string]string
	TaskOptions         []scheduler.TaskOption
}

// Clone returns a defensive copy of ScheduledRoutine.
func (r ScheduledRoutine) Clone() ScheduledRoutine {
	cp := r
	cp.ExtraContext = maps.Clone(r.ExtraContext)
	if r.Actor != nil {
		actorCopy := r.Actor.Clone()
		cp.Actor = &actorCopy
	}
	cp.Recipient = r.Recipient.Clone()
	cp.Channels = slices.Clone(r.Channels)
	cp.Metadata = maps.Clone(r.Metadata)
	cp.TaskOptions = slices.Clone(r.TaskOptions)
	return cp
}

// ScheduledRunReport summarizes a single execution of a ScheduledRoutine.
type ScheduledRunReport struct {
	TenantID       string                `json:"tenant_id"`
	RoutineID      string                `json:"routine_id"`
	TaskName       string                `json:"task_name"`
	Result         agents.RunResult      `json:"result"`
	PreviousHash   string                `json:"previous_hash,omitempty"`
	CurrentHash    string                `json:"current_hash"`
	FirstRun       bool                  `json:"first_run"`
	Changed        bool                  `json:"changed"`
	Notified       bool                  `json:"notified"`
	DispatchReport notify.DispatchReport `json:"dispatch_report"`
	ExecutedAt     time.Time             `json:"executed_at"`
}

// ScheduledOption configures a ScheduledAssistant.
type ScheduledOption func(*ScheduledAssistant)

// WithNotifyRouter attaches an infra/notify Router used to dispatch alerts when a
// routine produces changed output.
func WithNotifyRouter(router *notify.Router) ScheduledOption {
	return func(a *ScheduledAssistant) {
		a.notifier = router
	}
}

// WithStateStore overrides the StateStore used for alert-only-on-change deduplication.
func WithStateStore(store StateStore) ScheduledOption {
	return func(a *ScheduledAssistant) {
		if store != nil {
			a.store = store
		}
	}
}

// WithScheduledClock overrides the clock used for timestamps in ScheduledAssistant.
func WithScheduledClock(clock func() time.Time) ScheduledOption {
	return func(a *ScheduledAssistant) {
		if clock != nil {
			a.clock = clock
		}
	}
}

// WithOnScheduledRun sets an observer callback invoked after every routine execution.
func WithOnScheduledRun(fn func(ctx context.Context, report ScheduledRunReport, err error)) ScheduledOption {
	return func(a *ScheduledAssistant) {
		a.onRun = fn
	}
}

type registeredRoutine struct {
	tenantID string
	taskName string
	routine  ScheduledRoutine
}

// ScheduledAssistant coordinates cron-scheduled proactive agents with multi-tenant
// fail-closed execution, SHA-256 or custom alert-only-on-change deduplication,
// and optional notifications via infra/notify.
type ScheduledAssistant struct {
	runner   *agents.Runner
	sched    *scheduler.Scheduler
	notifier *notify.Router
	store    StateStore
	clock    func() time.Time
	onRun    func(ctx context.Context, report ScheduledRunReport, err error)

	mu       sync.RWMutex
	routines map[string]map[string]*registeredRoutine // tenantID -> routineID -> entry
}

// NewScheduledAssistant creates a ScheduledAssistant bound to runner and sched.
func NewScheduledAssistant(runner *agents.Runner, sched *scheduler.Scheduler, opts ...ScheduledOption) (*ScheduledAssistant, error) {
	if runner == nil {
		return nil, ErrNilRunner
	}
	if sched == nil {
		return nil, ErrNilScheduler
	}
	sa := &ScheduledAssistant{
		runner:   runner,
		sched:    sched,
		store:    NewMemoryStateStore(),
		clock:    func() time.Time { return time.Now().UTC() },
		routines: make(map[string]map[string]*registeredRoutine),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(sa)
		}
	}
	return sa, nil
}

// Register registers a cron routine scoped strictly to the tenant present in ctx
// (fail-closed via tenant.Require). The underlying scheduler task is registered
// under "<tenantID>:<routineID>".
func (a *ScheduledAssistant) Register(ctx context.Context, routine ScheduledRoutine) (string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return "", err
	}

	routine.ID = strings.TrimSpace(routine.ID)
	routine.AgentID = strings.TrimSpace(routine.AgentID)
	routine.Cron = strings.TrimSpace(routine.Cron)

	if routine.ID == "" {
		return "", fmt.Errorf("%w: routine ID is required", ErrInvalidConfig)
	}
	if routine.AgentID == "" {
		return "", fmt.Errorf("%w: agent ID is required", ErrInvalidConfig)
	}
	if routine.Cron == "" {
		return "", fmt.Errorf("%w: cron expression is required", ErrInvalidConfig)
	}
	if strings.TrimSpace(routine.Prompt) == "" && routine.PromptFunc == nil {
		return "", fmt.Errorf("%w: prompt or prompt function is required", ErrInvalidConfig)
	}
	if routine.Severity != "" && !routine.Severity.Valid() {
		return "", fmt.Errorf("%w: invalid notification severity %q", ErrInvalidConfig, routine.Severity)
	}

	// Ensure agent exists for this tenant before registering the cron job.
	if _, err := a.runner.GetAgent(ctx, routine.AgentID); err != nil {
		return "", err
	}

	taskName := tenantID + ":" + routine.ID
	cloned := routine.Clone()
	if cloned.Name == "" {
		cloned.Name = cloned.ID
	}

	a.mu.Lock()
	byTenant := a.routines[tenantID]
	if byTenant == nil {
		byTenant = make(map[string]*registeredRoutine)
		a.routines[tenantID] = byTenant
	}
	if _, exists := byTenant[cloned.ID]; exists {
		a.mu.Unlock()
		return "", fmt.Errorf("%w: %s", ErrDuplicateRoutine, cloned.ID)
	}

	entry := &registeredRoutine{
		tenantID: tenantID,
		taskName: taskName,
		routine:  cloned,
	}
	byTenant[cloned.ID] = entry
	a.mu.Unlock()

	regErr := a.sched.Register(taskName, cloned.Cron, func(runCtx context.Context) error {
		tenantCtx, tErr := tenant.WithTenant(runCtx, tenantID)
		if tErr != nil {
			return tErr
		}
		_, execErr := a.executeEntry(tenantCtx, entry)
		return execErr
	}, cloned.TaskOptions...)
	if regErr != nil {
		a.mu.Lock()
		delete(a.routines[tenantID], cloned.ID)
		if len(a.routines[tenantID]) == 0 {
			delete(a.routines, tenantID)
		}
		a.mu.Unlock()
		return "", regErr
	}

	return taskName, nil
}

// RunNow executes a registered routine immediately in the context of the tenant
// present in ctx (fail-closed), returning the detailed ScheduledRunReport.
func (a *ScheduledAssistant) RunNow(ctx context.Context, routineID string) (ScheduledRunReport, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ScheduledRunReport{}, err
	}
	routineID = strings.TrimSpace(routineID)

	a.mu.RLock()
	var entry *registeredRoutine
	if byTenant := a.routines[tenantID]; byTenant != nil {
		entry = byTenant[routineID]
	}
	a.mu.RUnlock()

	if entry == nil {
		return ScheduledRunReport{}, fmt.Errorf("%w: %s", ErrRoutineNotFound, routineID)
	}
	return a.executeEntry(ctx, entry)
}

// Pause pauses cron evaluations for routineID in the current tenant.
func (a *ScheduledAssistant) Pause(ctx context.Context, routineID string) error {
	entry, err := a.lookupRoutine(ctx, routineID)
	if err != nil {
		return err
	}
	return a.sched.PauseTask(entry.taskName)
}

// Resume resumes cron evaluations for routineID in the current tenant.
func (a *ScheduledAssistant) Resume(ctx context.Context, routineID string) error {
	entry, err := a.lookupRoutine(ctx, routineID)
	if err != nil {
		return err
	}
	return a.sched.ResumeTask(entry.taskName)
}

// ListRoutines returns all registered routines for the tenant in ctx, sorted by ID.
func (a *ScheduledAssistant) ListRoutines(ctx context.Context) ([]ScheduledRoutine, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}

	a.mu.RLock()
	defer a.mu.RUnlock()

	byTenant := a.routines[tenantID]
	if len(byTenant) == 0 {
		return nil, nil
	}
	out := make([]ScheduledRoutine, 0, len(byTenant))
	for _, entry := range byTenant {
		out = append(out, entry.routine.Clone())
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// ResetState clears the stored deduplication state for routineID in the current tenant.
func (a *ScheduledAssistant) ResetState(ctx context.Context, routineID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if _, err := a.lookupRoutine(ctx, routineID); err != nil {
		return err
	}
	return a.store.Delete(ctx, tenantID, strings.TrimSpace(routineID))
}

func (a *ScheduledAssistant) lookupRoutine(ctx context.Context, routineID string) (*registeredRoutine, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	routineID = strings.TrimSpace(routineID)

	a.mu.RLock()
	defer a.mu.RUnlock()

	if byTenant := a.routines[tenantID]; byTenant != nil {
		if entry, ok := byTenant[routineID]; ok {
			return entry, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrRoutineNotFound, routineID)
}

func (a *ScheduledAssistant) executeEntry(ctx context.Context, entry *registeredRoutine) (ScheduledRunReport, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ScheduledRunReport{}, err
	}
	if tenantID != entry.tenantID {
		return ScheduledRunReport{}, fmt.Errorf("%w: routine belongs to another tenant", ErrRoutineNotFound)
	}

	routine := entry.routine.Clone()
	runCtx := ctx
	if routine.Actor != nil {
		actor := routine.Actor.Clone()
		if actor.TenantID == "" {
			actor.TenantID = tenantID
		}
		runCtx = identity.WithActor(runCtx, actor)
	} else if _, hasActor := identity.FromContext(runCtx); !hasActor {
		runCtx = identity.WithActor(runCtx, identity.Actor{
			ID:       "scheduled:" + routine.ID,
			Type:     identity.TypeSystem,
			TenantID: tenantID,
			Name:     routine.Name,
		})
	}

	prompt := routine.Prompt
	if routine.PromptFunc != nil {
		generated, pErr := routine.PromptFunc(runCtx)
		if pErr != nil {
			a.emitRun(runCtx, ScheduledRunReport{
				TenantID:   tenantID,
				RoutineID:  routine.ID,
				TaskName:   entry.taskName,
				ExecutedAt: a.clock(),
			}, pErr)
			return ScheduledRunReport{}, pErr
		}
		prompt = generated
	}

	res, runErr := a.runner.Run(runCtx, agents.RunRequest{
		AgentID:      routine.AgentID,
		SessionID:    routine.SessionID,
		Input:        prompt,
		ExtraContext: maps.Clone(routine.ExtraContext),
	})
	now := a.clock()
	if runErr != nil {
		rep := ScheduledRunReport{
			TenantID:   tenantID,
			RoutineID:  routine.ID,
			TaskName:   entry.taskName,
			Result:     res,
			ExecutedAt: now,
		}
		a.emitRun(runCtx, rep, runErr)
		return rep, runErr
	}

	prev, storeErr := a.store.Get(runCtx, tenantID, routine.ID)
	if storeErr != nil {
		rep := ScheduledRunReport{
			TenantID:   tenantID,
			RoutineID:  routine.ID,
			TaskName:   entry.taskName,
			Result:     res,
			ExecutedAt: now,
		}
		a.emitRun(runCtx, rep, storeErr)
		return rep, storeErr
	}

	var prevHash string
	firstRun := prev == nil
	if prev != nil {
		prevHash = prev.Hash
	}

	var (
		changed bool
		digest  string
		detErr  error
	)
	if routine.ChangeDetector != nil {
		changed, digest, detErr = routine.ChangeDetector(runCtx, prev, res)
		if detErr != nil {
			rep := ScheduledRunReport{
				TenantID:     tenantID,
				RoutineID:    routine.ID,
				TaskName:     entry.taskName,
				Result:       res,
				PreviousHash: prevHash,
				FirstRun:     firstRun,
				ExecutedAt:   now,
			}
			a.emitRun(runCtx, rep, detErr)
			return rep, detErr
		}
		if digest == "" {
			digest = ContentHashSHA256(res.Content)
		}
	} else {
		digest = ContentHashSHA256(res.Content)
		if routine.SuppressEmpty && strings.TrimSpace(res.Content) == "" {
			changed = false
		} else {
			changed = prev == nil || prev.Hash != digest
		}
	}

	var runCount int64 = 1
	if prev != nil {
		runCount = prev.RunCount + 1
	}
	newState := ScheduledState{
		TenantID:   tenantID,
		RoutineID:  routine.ID,
		Hash:       digest,
		LastResult: res,
		UpdatedAt:  now,
		RunCount:   runCount,
	}
	if putErr := a.store.Put(runCtx, newState); putErr != nil {
		rep := ScheduledRunReport{
			TenantID:     tenantID,
			RoutineID:    routine.ID,
			TaskName:     entry.taskName,
			Result:       res,
			PreviousHash: prevHash,
			CurrentHash:  digest,
			FirstRun:     firstRun,
			Changed:      changed,
			ExecutedAt:   now,
		}
		a.emitRun(runCtx, rep, putErr)
		return rep, putErr
	}

	report := ScheduledRunReport{
		TenantID:     tenantID,
		RoutineID:    routine.ID,
		TaskName:     entry.taskName,
		Result:       res,
		PreviousHash: prevHash,
		CurrentHash:  digest,
		FirstRun:     firstRun,
		Changed:      changed,
		ExecutedAt:   now,
	}

	shouldNotify := changed && a.notifier != nil && !(firstRun && routine.SkipInitialNotify)
	if shouldNotify {
		notif, bErr := a.buildNotification(runCtx, tenantID, routine, report)
		if bErr != nil {
			a.emitRun(runCtx, report, bErr)
			return report, bErr
		}
		if notif != nil {
			rec := routine.Recipient.Clone()
			if rec.TenantID == "" {
				rec.TenantID = tenantID
			}
			dReport, dErr := a.notifier.Dispatch(runCtx, rec, *notif)
			report.DispatchReport = dReport
			if dErr != nil {
				a.emitRun(runCtx, report, dErr)
				return report, dErr
			}
			report.Notified = dReport.Succeeded() > 0
		}
	}

	a.emitRun(runCtx, report, nil)
	return report, nil
}

func (a *ScheduledAssistant) buildNotification(
	ctx context.Context,
	tenantID string,
	routine ScheduledRoutine,
	report ScheduledRunReport,
) (*notify.Notification, error) {
	if routine.NotificationBuilder != nil {
		n, err := routine.NotificationBuilder(ctx, routine, report)
		if err != nil || n == nil {
			return n, err
		}
		cp := n.Clone()
		if cp.TenantID == "" {
			cp.TenantID = tenantID
		}
		if cp.CreatedAt.IsZero() {
			cp.CreatedAt = report.ExecutedAt
		}
		return &cp, nil
	}

	body := strings.TrimSpace(report.Result.Content)
	subject := strings.TrimSpace(routine.Subject)
	if subject == "" {
		subject = "Alerta do assistente: " + routine.Name
	}
	if body == "" {
		body = subject
	}
	severity := routine.Severity
	if severity == "" {
		severity = notify.SeverityInfo
	}
	category := routine.Category
	if category == "" {
		category = "assistant.scheduled"
	}
	meta := maps.Clone(routine.Metadata)
	if meta == nil {
		meta = make(map[string]string, 3)
	}
	meta["routine_id"] = routine.ID
	meta["agent_id"] = routine.AgentID
	meta["content_hash"] = report.CurrentHash

	n := notify.Notification{
		TenantID:  tenantID,
		Category:  category,
		Subject:   subject,
		Body:      body,
		Severity:  severity,
		Level:     notify.Level(severity),
		Channels:  slices.Clone(routine.Channels),
		Metadata:  meta,
		CreatedAt: report.ExecutedAt,
	}
	return &n, nil
}

func (a *ScheduledAssistant) emitRun(ctx context.Context, report ScheduledRunReport, err error) {
	if a.onRun != nil {
		a.onRun(ctx, report, err)
	}
}
