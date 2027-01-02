package scheduler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

var (
	// ErrInvalidTask is returned when a task name is empty or its callback is nil.
	ErrInvalidTask = errors.New("scheduler: invalid task")

	// ErrDuplicateTask is returned when registering a task with a name already in use.
	ErrDuplicateTask = errors.New("scheduler: duplicate task")

	// ErrNilQueue is returned when RegisterJob is called with a nil queue.Queue.
	ErrNilQueue = errors.New("scheduler: nil queue")

	// ErrTaskPanic is wrapped when a scheduled task panics during execution.
	ErrTaskPanic = errors.New("scheduler: task panic")
)

const (
	defaultLockTTL      = 2 * time.Minute
	defaultTickInterval = time.Second
	minuteKeyLayout     = "200601021504"
)

// Option configures a Scheduler created by New.
type Option func(*Scheduler)

// WithClock overrides the time source used by the Scheduler.
// When WithLocker is not set, the default MemoryLocker shares this clock.
func WithClock(fn func() time.Time) Option {
	return func(s *Scheduler) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithLocation sets the time zone used to evaluate cron schedules and lock keys.
// Defaults to time.UTC.
func WithLocation(loc *time.Location) Option {
	return func(s *Scheduler) {
		if loc != nil {
			s.loc = loc
		}
	}
}

// WithLocker sets the Locker used to prevent duplicate task runs within the same minute.
// Defaults to an internal MemoryLocker.
func WithLocker(l Locker) Option {
	return func(s *Scheduler) {
		if l != nil {
			s.locker = l
			s.customLocker = true
		}
	}
}

// WithOnError registers a callback invoked whenever a task fails, panics,
// or encounters a locker error during Tick.
func WithOnError(fn func(name string, err error)) Option {
	return func(s *Scheduler) {
		s.onError = fn
	}
}

// WithLockTTL overrides the TTL applied to anti-duplication lock keys.
// Non-positive values are ignored. Defaults to 2 minutes.
func WithLockTTL(ttl time.Duration) Option {
	return func(s *Scheduler) {
		if ttl > 0 {
			s.lockTTL = ttl
		}
	}
}

// WithTickInterval overrides how often Run evaluates scheduled tasks.
// Non-positive values are ignored. Defaults to 1 second.
func WithTickInterval(d time.Duration) Option {
	return func(s *Scheduler) {
		if d > 0 {
			s.tickInterval = d
		}
	}
}

// WithExecutionStore sets the ExecutionStore used to persist and query execution history.
// Defaults to an internal MemoryExecutionStore.
func WithExecutionStore(store ExecutionStore) Option {
	return func(s *Scheduler) {
		if store != nil {
			s.execStore = store
		}
	}
}

// WithNotifier registers a notification callback invoked on task failure,
// recovery (first success after a failure), and optionally on every success
// when WithNotifyOnSuccess(true) is configured.
func WithNotifier(fn func(ctx context.Context, ev NotificationEvent)) Option {
	return func(s *Scheduler) {
		s.notifier = fn
	}
}

// WithNotifyOnSuccess enables or disables NotifySuccess events for the configured notifier.
// Defaults to false (only NotifyFailure and NotifyRecovery are emitted).
func WithNotifyOnSuccess(enabled bool) Option {
	return func(s *Scheduler) {
		s.notifyOnSuccess = enabled
	}
}

// TaskOption configures per-task execution behavior in Register and RegisterJob.
type TaskOption func(*taskEntry)

// WithMaxRetries configures how many retry attempts a task performs after an initial failure.
// Negative values are ignored. Defaults to 0 (no retries).
func WithMaxRetries(n int) TaskOption {
	return func(t *taskEntry) {
		if n >= 0 {
			t.maxRetries = n
		}
	}
}

// WithRetryDelay configures the wait duration between retry attempts.
// Negative values are ignored. Defaults to 0.
func WithRetryDelay(d time.Duration) TaskOption {
	return func(t *taskEntry) {
		if d >= 0 {
			t.retryDelay = d
		}
	}
}

// TaskError captures an error returned or recovered from a scheduled task.
type TaskError struct {
	Name string
	Err  error
}

// TickReport summarizes the outcome of a single Scheduler.Tick evaluation.
type TickReport struct {
	At        time.Time
	Evaluated int
	Matched   int
	Executed  []string
	Skipped   []string
	Failed    []TaskError
}

type taskEntry struct {
	name       string
	schedule   *Schedule
	fn         func(context.Context) error
	paused     bool
	maxRetries int
	retryDelay time.Duration
	lastFailed bool
	lastRun    *ExecutionRecord
}

// Scheduler evaluates cron-scheduled tasks in a configured time zone,
// prevents duplicate executions per minute via Locker, recovers from panics,
// records execution history, supports operational controls (pause/resume/trigger),
// and integrates directly with queue.Queue.
type Scheduler struct {
	clock           func() time.Time
	loc             *time.Location
	locker          Locker
	customLocker    bool
	onError         func(name string, err error)
	lockTTL         time.Duration
	tickInterval    time.Duration
	execStore       ExecutionStore
	notifier        func(ctx context.Context, ev NotificationEvent)
	notifyOnSuccess bool

	runSeq atomic.Uint64

	mu        sync.RWMutex
	tasks     []*taskEntry
	taskIndex map[string]*taskEntry
}

// New creates a Scheduler configured with the provided options.
func New(opts ...Option) *Scheduler {
	s := &Scheduler{
		clock:        time.Now,
		loc:          time.UTC,
		lockTTL:      defaultLockTTL,
		tickInterval: defaultTickInterval,
		execStore:    NewMemoryExecutionStore(),
		taskIndex:    make(map[string]*taskEntry),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	if !s.customLocker {
		s.locker = NewMemoryLocker(WithLockerClock(s.clock))
	}
	return s
}

// Register adds a named cron task to the Scheduler.
func (s *Scheduler) Register(name, cronExpr string, fn func(context.Context) error, opts ...TaskOption) error {
	name = strings.TrimSpace(name)
	if name == "" || fn == nil {
		return ErrInvalidTask
	}

	sched, err := ParseCron(cronExpr)
	if err != nil {
		return err
	}

	entry := &taskEntry{
		name:     name,
		schedule: sched,
		fn:       fn,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(entry)
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.taskIndex[name]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateTask, name)
	}
	s.taskIndex[name] = entry
	s.tasks = append(s.tasks, entry)
	return nil
}

// RegisterJob registers a cron task that enqueues a defensive clone of job into q
// whenever cronExpr matches.
func (s *Scheduler) RegisterJob(name, cronExpr string, q queue.Queue, job queue.Job, opts ...TaskOption) error {
	if q == nil {
		return ErrNilQueue
	}
	if err := job.Validate(); err != nil {
		return err
	}

	template := job.Clone()
	return s.Register(name, cronExpr, func(ctx context.Context) error {
		_, err := q.Enqueue(ctx, template.Clone())
		return err
	}, opts...)
}

// PauseTask pauses scheduled executions of the named task during Tick.
func (s *Scheduler) PauseTask(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.taskIndex[strings.TrimSpace(name)]
	if !ok {
		return fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	entry.paused = true
	return nil
}

// ResumeTask resumes scheduled executions of a previously paused task.
func (s *Scheduler) ResumeTask(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.taskIndex[strings.TrimSpace(name)]
	if !ok {
		return fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	entry.paused = false
	return nil
}

// ListTasks returns a snapshot of all registered tasks with their schedule,
// pause state, next run time, and latest execution record.
func (s *Scheduler) ListTasks() []TaskInfo {
	now := s.clock().In(s.loc)

	s.mu.RLock()
	defer s.mu.RUnlock()

	infos := make([]TaskInfo, 0, len(s.tasks))
	for _, entry := range s.tasks {
		var lastRunCopy *ExecutionRecord
		if entry.lastRun != nil {
			cp := *entry.lastRun
			lastRunCopy = &cp
		}
		infos = append(infos, TaskInfo{
			Name:       entry.name,
			Expression: entry.schedule.String(),
			Paused:     entry.paused,
			NextRunAt:  entry.schedule.Next(now),
			LastRun:    lastRunCopy,
		})
	}
	return infos
}

// ListRuns queries execution history from the configured ExecutionStore.
func (s *Scheduler) ListRuns(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return s.execStore.List(ctx, filter)
}

// GetTaskStats returns aggregated execution metrics for taskName.
func (s *Scheduler) GetTaskStats(ctx context.Context, taskName string) (TaskStats, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return s.execStore.Stats(ctx, taskName)
}

// TriggerNow executes a registered task immediately, bypassing cron matching
// and the per-minute deduplication lock.
func (s *Scheduler) TriggerNow(ctx context.Context, name string) (ExecutionRecord, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return ExecutionRecord{}, err
	}

	s.mu.RLock()
	entry, ok := s.taskIndex[strings.TrimSpace(name)]
	if !ok {
		s.mu.RUnlock()
		return ExecutionRecord{}, fmt.Errorf("%w: %s", ErrTaskNotFound, name)
	}
	snap := *entry
	s.mu.RUnlock()

	rec, err := s.executeTask(ctx, entry, snap)
	return rec, err
}

// Tick evaluates all registered tasks against the current minute in the
// Scheduler's location. Matching tasks acquire a lock keyed by
// "<name>:<YYYYMMDDHHMM>" before running with panic recovery.
func (s *Scheduler) Tick(ctx context.Context) (TickReport, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	now := s.clock().In(s.loc)
	report := TickReport{At: now}

	if err := ctx.Err(); err != nil {
		return report, err
	}

	type taskSnap struct {
		entry *taskEntry
		copy  taskEntry
	}

	s.mu.RLock()
	snapshot := make([]taskSnap, len(s.tasks))
	for i, t := range s.tasks {
		snapshot[i] = taskSnap{entry: t, copy: *t}
	}
	s.mu.RUnlock()

	report.Evaluated = len(snapshot)
	minuteStamp := now.Format(minuteKeyLayout)

	for _, item := range snapshot {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		task := item.copy
		if !task.schedule.Matches(now) {
			continue
		}
		report.Matched++

		if task.paused {
			report.Skipped = append(report.Skipped, task.name)
			continue
		}

		lockKey := task.name + ":" + minuteStamp
		acquired, err := s.locker.Acquire(ctx, lockKey, s.lockTTL)
		if err != nil {
			report.Failed = append(report.Failed, TaskError{Name: task.name, Err: err})
			if s.onError != nil {
				s.onError(task.name, err)
			}
			continue
		}
		if !acquired {
			report.Skipped = append(report.Skipped, task.name)
			continue
		}

		if _, err := s.executeTask(ctx, item.entry, task); err != nil {
			report.Failed = append(report.Failed, TaskError{Name: task.name, Err: err})
			if s.onError != nil {
				s.onError(task.name, err)
			}
			continue
		}

		report.Executed = append(report.Executed, task.name)
	}

	return report, nil
}

func (s *Scheduler) executeTask(ctx context.Context, entry *taskEntry, snap taskEntry) (ExecutionRecord, error) {
	startedAt := s.clock().In(s.loc)
	runID := fmt.Sprintf("%s-%d-%d", snap.name, startedAt.UnixNano(), s.runSeq.Add(1))

	rec := ExecutionRecord{
		RunID:      runID,
		TaskName:   snap.name,
		Expression: snap.schedule.String(),
		Status:     StatusRunning,
		StartedAt:  startedAt,
		Attempt:    1,
		NextRunAt:  snap.schedule.Next(startedAt),
	}
	_ = s.execStore.Save(ctx, rec)

	maxAttempts := snap.maxRetries + 1
	var lastErr error
	var panicked bool

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		rec.Attempt = attempt
		lastErr, panicked = runTaskSafely(ctx, snap.fn)
		if lastErr == nil {
			break
		}
		if attempt < maxAttempts {
			if snap.retryDelay > 0 {
				timer := time.NewTimer(snap.retryDelay)
				select {
				case <-ctx.Done():
					timer.Stop()
					lastErr = ctx.Err()
					panicked = false
					attempt = maxAttempts
				case <-timer.C:
				}
			} else if ctx.Err() != nil {
				lastErr = ctx.Err()
				panicked = false
				break
			}
		}
	}

	finishedAt := s.clock().In(s.loc)
	rec.FinishedAt = finishedAt
	rec.Duration = finishedAt.Sub(startedAt)
	if rec.Duration < 0 {
		rec.Duration = 0
	}
	rec.NextRunAt = snap.schedule.Next(finishedAt)

	if lastErr == nil {
		rec.Status = StatusSucceeded
		rec.Error = ""
	} else {
		if panicked {
			rec.Status = StatusPanicked
		} else {
			rec.Status = StatusFailed
		}
		rec.Error = lastErr.Error()
	}

	_ = s.execStore.Save(ctx, rec)

	s.mu.Lock()
	wasFailed := entry.lastFailed
	if lastErr == nil {
		entry.lastFailed = false
	} else {
		entry.lastFailed = true
	}
	recCopy := rec
	entry.lastRun = &recCopy
	s.mu.Unlock()

	if s.notifier != nil {
		if lastErr != nil {
			s.notifier(ctx, NotificationEvent{
				Type:      NotifyFailure,
				TaskName:  snap.name,
				Record:    rec,
				Err:       lastErr,
				Timestamp: finishedAt,
			})
		} else {
			if wasFailed {
				s.notifier(ctx, NotificationEvent{
					Type:      NotifyRecovery,
					TaskName:  snap.name,
					Record:    rec,
					Timestamp: finishedAt,
				})
			}
			if s.notifyOnSuccess {
				s.notifier(ctx, NotificationEvent{
					Type:      NotifySuccess,
					TaskName:  snap.name,
					Record:    rec,
					Timestamp: finishedAt,
				})
			}
		}
	}

	return rec, lastErr
}

// Run evaluates scheduled tasks on a loop until ctx is cancelled,
// completing any in-flight Tick before returning nil.
func (s *Scheduler) Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return nil
	}

	_, _ = s.Tick(ctx)

	ticker := time.NewTicker(s.tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if ctx.Err() != nil {
				return nil
			}
			_, _ = s.Tick(ctx)
		}
	}
}

func runTaskSafely(ctx context.Context, fn func(context.Context) error) (err error, panicked bool) {
	defer func() {
		if r := recover(); r != nil {
			panicked = true
			err = fmt.Errorf("%w: %v", ErrTaskPanic, r)
		}
	}()
	return fn(ctx), false
}
