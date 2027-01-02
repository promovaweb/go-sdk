// Package queue provides an in-process background job queue with delayed
// scheduling, dead-letter handling, and a graceful worker pool built
// exclusively with the Go standard library.
package queue

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"
)

var (
	// ErrEmpty is returned by Dequeue when no job is currently ready to run.
	ErrEmpty = errors.New("queue: no ready jobs")

	// ErrJobNotFound is returned by Ack or Nack when the job ID is not in flight.
	ErrJobNotFound = errors.New("queue: job not found")

	// ErrInvalidJob is returned when a Job fails validation.
	ErrInvalidJob = errors.New("queue: invalid job")

	// ErrInvalidHandler is returned when registering an empty job type or nil handler.
	ErrInvalidHandler = errors.New("queue: invalid handler")

	// ErrDuplicateHandler is returned when registering a handler for a job type that already exists.
	ErrDuplicateHandler = errors.New("queue: duplicate handler")

	// ErrUnknownHandler is returned when a worker dequeues a job with no registered handler.
	ErrUnknownHandler = errors.New("queue: unknown handler")

	// ErrNilQueue is returned when WorkerPool.Run is called with a nil Queue.
	ErrNilQueue = errors.New("queue: nil queue")
)

// Job represents a unit of background work managed by a Queue.
type Job struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	TenantID    string            `json:"tenant_id,omitempty"`
	Payload     json.RawMessage   `json:"payload,omitempty"`
	Attempts    int               `json:"attempts"`
	MaxAttempts int               `json:"max_attempts"`
	RunAt       time.Time         `json:"run_at"`
	CreatedAt   time.Time         `json:"created_at"`
	LastError   string            `json:"last_error,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// Validate checks whether the Job contains valid required fields.
func (j Job) Validate() error {
	if strings.TrimSpace(j.Type) == "" {
		return fmt.Errorf("%w: type is required", ErrInvalidJob)
	}
	if j.MaxAttempts < 0 {
		return fmt.Errorf("%w: max_attempts cannot be negative", ErrInvalidJob)
	}
	if j.Attempts < 0 {
		return fmt.Errorf("%w: attempts cannot be negative", ErrInvalidJob)
	}
	return nil
}

// Clone returns a deep copy of the Job, isolating its Payload and Metadata.
func (j Job) Clone() Job {
	if j.Payload != nil {
		j.Payload = json.RawMessage(bytes.Clone(j.Payload))
	}
	j.Metadata = maps.Clone(j.Metadata)
	return j
}

// Queue defines the contract for enqueuing, dequeuing, acknowledging,
// retrying, and inspecting dead-lettered background jobs.
type Queue interface {
	// Enqueue adds a job to the queue and returns the stored job with defaults applied.
	Enqueue(ctx context.Context, job Job) (Job, error)

	// Dequeue claims the next ready job for execution, or returns (nil, ErrEmpty) when none is ready.
	Dequeue(ctx context.Context) (*Job, error)

	// Ack marks an in-flight job as successfully completed and removes it from tracking.
	Ack(ctx context.Context, jobID string) error

	// Nack reports a failed attempt for an in-flight job, rescheduling it for retryAt
	// or moving it to the dead-letter queue when attempts are exhausted.
	Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error

	// DeadLetters returns a snapshot of all jobs currently in the dead-letter queue.
	DeadLetters(ctx context.Context) ([]Job, error)
}

// HandlerFunc processes a single dequeued Job.
type HandlerFunc func(ctx context.Context, job Job) error
