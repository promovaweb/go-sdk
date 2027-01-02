package scheduler

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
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
	name     string
	schedule *Schedule
	fn       func(context.Context) error
}

// Scheduler evaluates cron-scheduled tasks in a configured time zone,
// prevents duplicate executions per minute via Locker, recovers from panics,
// and integrates directly with queue.Queue.
type Scheduler struct {
	clock        func() time.Time
	loc          *time.Location
	locker       Locker
	customLocker bool
	onError      func(name string, err error)
	lockTTL      time.Duration
	tickInterval time.Duration

	mu        sync.RWMutex
	tasks     []taskEntry
	taskNames map[string]struct{}
}

// New creates a Scheduler configured with the provided options.
func New(opts ...Option) *Scheduler {
	s := &Scheduler{
		clock:        time.Now,
		loc:          time.UTC,
		lockTTL:      defaultLockTTL,
		tickInterval: defaultTickInterval,
		taskNames:    make(map[string]struct{}),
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
func (s *Scheduler) Register(name, cronExpr string, fn func(context.Context) error) error {
	name = strings.TrimSpace(name)
	if name == "" || fn == nil {
		return ErrInvalidTask
	}

	sched, err := ParseCron(cronExpr)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.taskNames[name]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateTask, name)
	}
	s.taskNames[name] = struct{}{}
	s.tasks = append(s.tasks, taskEntry{
		name:     name,
		schedule: sched,
		fn:       fn,
	})
	return nil
}

// RegisterJob registers a cron task that enqueues a defensive clone of job into q
// whenever cronExpr matches.
func (s *Scheduler) RegisterJob(name, cronExpr string, q queue.Queue, job queue.Job) error {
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
	})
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

	s.mu.RLock()
	snapshot := make([]taskEntry, len(s.tasks))
	copy(snapshot, s.tasks)
	s.mu.RUnlock()

	report.Evaluated = len(snapshot)
	minuteStamp := now.Format(minuteKeyLayout)

	for _, task := range snapshot {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if !task.schedule.Matches(now) {
			continue
		}
		report.Matched++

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

		if err := runTaskSafely(ctx, task.fn); err != nil {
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

func runTaskSafely(ctx context.Context, fn func(context.Context) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: %v", ErrTaskPanic, r)
		}
	}()
	return fn(ctx)
}
