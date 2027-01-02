package queue

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const defaultMaxAttempts = 3

// QueueOption configures a MemoryQueue.
type QueueOption func(*MemoryQueue)

// WithClock overrides the clock function used by MemoryQueue for timestamps
// and delayed scheduling checks.
func WithClock(fn func() time.Time) QueueOption {
	return func(q *MemoryQueue) {
		if fn != nil {
			q.now = fn
		}
	}
}

// WithDefaultMaxAttempts sets the default MaxAttempts applied when Enqueue
// receives a job with MaxAttempts == 0.
func WithDefaultMaxAttempts(n int) QueueOption {
	return func(q *MemoryQueue) {
		if n > 0 {
			q.defaultMaxAttempts = n
		}
	}
}

// MemoryQueue is a thread-safe, in-memory implementation of Queue supporting
// delayed scheduling, in-flight tracking, retries, and a dead-letter queue.
type MemoryQueue struct {
	mu                 sync.Mutex
	now                func() time.Time
	defaultMaxAttempts int
	seq                uint64
	pending            []Job
	inFlight           map[string]Job
	deadLetters        []Job
}

// NewMemoryQueue creates a new MemoryQueue with the provided options.
func NewMemoryQueue(opts ...QueueOption) *MemoryQueue {
	q := &MemoryQueue{
		now:                time.Now,
		defaultMaxAttempts: defaultMaxAttempts,
		inFlight:           make(map[string]Job),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(q)
		}
	}
	return q
}

// Enqueue validates, applies defaults, and schedules a job in memory.
func (q *MemoryQueue) Enqueue(ctx context.Context, job Job) (Job, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return Job{}, err
		}
	}

	cloned := job.Clone()
	cloned.Type = strings.TrimSpace(cloned.Type)
	if err := cloned.Validate(); err != nil {
		return Job{}, err
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	now := q.now()
	if strings.TrimSpace(cloned.ID) == "" {
		q.seq++
		cloned.ID = fmt.Sprintf("job_%d", q.seq)
	}
	if cloned.MaxAttempts == 0 {
		cloned.MaxAttempts = q.defaultMaxAttempts
	}
	if cloned.CreatedAt.IsZero() {
		cloned.CreatedAt = now
	}
	if cloned.RunAt.IsZero() {
		cloned.RunAt = now
	}

	q.pending = append(q.pending, cloned)
	return cloned.Clone(), nil
}

// Dequeue returns the earliest ready job whose RunAt is less than or equal to
// the current clock time, increments its Attempts counter, and tracks it as in-flight.
// When no job is ready, it returns (nil, ErrEmpty).
func (q *MemoryQueue) Dequeue(ctx context.Context) (*Job, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	now := q.now()
	bestIdx := -1
	for i := range q.pending {
		if q.pending[i].RunAt.After(now) {
			continue
		}
		if bestIdx == -1 || q.pending[i].RunAt.Before(q.pending[bestIdx].RunAt) {
			bestIdx = i
		}
	}

	if bestIdx == -1 {
		return nil, ErrEmpty
	}

	job := q.pending[bestIdx]
	q.pending = append(q.pending[:bestIdx], q.pending[bestIdx+1:]...)

	job.Attempts++
	q.inFlight[job.ID] = job

	out := job.Clone()
	return &out, nil
}

// Ack marks an in-flight job as completed and removes it from tracking.
func (q *MemoryQueue) Ack(ctx context.Context, jobID string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	if _, ok := q.inFlight[jobID]; !ok {
		return fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	delete(q.inFlight, jobID)
	return nil
}

// Nack records a failed attempt for an in-flight job. When Attempts has reached
// MaxAttempts (or when cause wraps ErrUnknownHandler), the job is moved to the
// dead-letter queue; otherwise it is rescheduled to run at retryAt.
func (q *MemoryQueue) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	job, ok := q.inFlight[jobID]
	if !ok {
		return fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	delete(q.inFlight, jobID)

	if cause != nil {
		job.LastError = cause.Error()
	}

	if job.Attempts >= job.MaxAttempts || errors.Is(cause, ErrUnknownHandler) {
		q.deadLetters = append(q.deadLetters, job)
		return nil
	}

	if retryAt.IsZero() {
		retryAt = q.now()
	}
	job.RunAt = retryAt
	q.pending = append(q.pending, job)
	return nil
}

// DeadLetters returns defensive copies of all jobs currently in the dead-letter queue.
func (q *MemoryQueue) DeadLetters(ctx context.Context) ([]Job, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	out := make([]Job, len(q.deadLetters))
	for i := range q.deadLetters {
		out[i] = q.deadLetters[i].Clone()
	}
	return out, nil
}

// Pending returns the number of jobs waiting to be dequeued.
func (q *MemoryQueue) Pending() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.pending)
}

// InFlight returns the number of jobs currently being processed.
func (q *MemoryQueue) InFlight() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.inFlight)
}
