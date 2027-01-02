package queue

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	defaultConcurrency  = 1
	defaultPollInterval = 50 * time.Millisecond
	defaultBaseBackoff  = 100 * time.Millisecond
	maxBackoffShift     = 30
)

// WorkerOption configures a WorkerPool.
type WorkerOption func(*WorkerPool)

// WithConcurrency sets the number of concurrent worker goroutines.
// Non-positive values are ignored.
func WithConcurrency(n int) WorkerOption {
	return func(p *WorkerPool) {
		if n > 0 {
			p.concurrency = n
		}
	}
}

// WithPollInterval sets how long an idle worker waits between Dequeue polls
// when the queue returns ErrEmpty. Non-positive values are ignored.
func WithPollInterval(d time.Duration) WorkerOption {
	return func(p *WorkerPool) {
		if d > 0 {
			p.pollInterval = d
		}
	}
}

// WithBaseBackoff sets the initial delay for exponential backoff when a job
// attempt fails. Non-positive values are ignored.
func WithBaseBackoff(d time.Duration) WorkerOption {
	return func(p *WorkerPool) {
		if d > 0 {
			p.baseBackoff = d
		}
	}
}

// WithOnError registers a callback invoked whenever a job attempt fails,
// panics, or has no matching handler.
func WithOnError(fn func(Job, error)) WorkerOption {
	return func(p *WorkerPool) {
		p.onError = fn
	}
}

// WithOnComplete registers a callback invoked after a job succeeds and is acknowledged.
func WithOnComplete(fn func(Job)) WorkerOption {
	return func(p *WorkerPool) {
		p.onComplete = fn
	}
}

// WorkerPool polls a Queue concurrently, dispatches jobs to registered handlers,
// recovers from panics, retries failures with exponential backoff, and shuts
// down gracefully when its context is cancelled.
type WorkerPool struct {
	queue        Queue
	concurrency  int
	pollInterval time.Duration
	baseBackoff  time.Duration
	onError      func(Job, error)
	onComplete   func(Job)

	mu       sync.RWMutex
	handlers map[string]HandlerFunc
}

// NewWorkerPool creates a WorkerPool bound to q with the provided options.
func NewWorkerPool(q Queue, opts ...WorkerOption) *WorkerPool {
	p := &WorkerPool{
		queue:        q,
		concurrency:  defaultConcurrency,
		pollInterval: defaultPollInterval,
		baseBackoff:  defaultBaseBackoff,
		handlers:     make(map[string]HandlerFunc),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(p)
		}
	}
	return p
}

// Register binds a HandlerFunc to a specific jobType.
func (p *WorkerPool) Register(jobType string, h HandlerFunc) error {
	jobType = strings.TrimSpace(jobType)
	if jobType == "" || h == nil {
		return ErrInvalidHandler
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.handlers[jobType]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateHandler, jobType)
	}
	p.handlers[jobType] = h
	return nil
}

// Run starts the worker goroutines and blocks until ctx is cancelled and all
// in-flight jobs have finished processing and been acknowledged or nacked.
func (p *WorkerPool) Run(ctx context.Context) error {
	if p.queue == nil {
		return ErrNilQueue
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var wg sync.WaitGroup
	wg.Add(p.concurrency)
	for range p.concurrency {
		go func() {
			defer wg.Done()
			p.workerLoop(ctx)
		}()
	}

	wg.Wait()
	return nil
}

func (p *WorkerPool) workerLoop(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		job, err := p.queue.Dequeue(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			if !errors.Is(err, ErrEmpty) && p.onError != nil {
				p.onError(Job{}, err)
			}
			if !waitPoll(ctx, p.pollInterval) {
				return
			}
			continue
		}

		if job == nil {
			if !waitPoll(ctx, p.pollInterval) {
				return
			}
			continue
		}

		p.processJob(ctx, *job)
	}
}

func (p *WorkerPool) processJob(ctx context.Context, job Job) {
	finalizeCtx := context.WithoutCancel(ctx)

	handler, ok := p.lookupHandler(job.Type)
	if !ok {
		err := fmt.Errorf("%w: %s", ErrUnknownHandler, job.Type)
		_ = p.queue.Nack(finalizeCtx, job.ID, time.Time{}, err)
		if p.onError != nil {
			failed := job.Clone()
			failed.LastError = err.Error()
			p.onError(failed, err)
		}
		return
	}

	err := invokeHandler(ctx, handler, job.Clone())
	if err != nil {
		retryAt := time.Now().Add(p.backoffForAttempt(job.Attempts))
		_ = p.queue.Nack(finalizeCtx, job.ID, retryAt, err)
		if p.onError != nil {
			failed := job.Clone()
			failed.LastError = err.Error()
			p.onError(failed, err)
		}
		return
	}

	if ackErr := p.queue.Ack(finalizeCtx, job.ID); ackErr != nil {
		if p.onError != nil {
			p.onError(job.Clone(), ackErr)
		}
		return
	}

	if p.onComplete != nil {
		p.onComplete(job.Clone())
	}
}

func (p *WorkerPool) lookupHandler(jobType string) (HandlerFunc, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	h, ok := p.handlers[jobType]
	return h, ok
}

func (p *WorkerPool) backoffForAttempt(attempt int) time.Duration {
	if attempt <= 1 {
		return p.baseBackoff
	}
	shift := min(attempt-1, maxBackoffShift)
	backoff := p.baseBackoff << shift
	if backoff <= 0 {
		return p.baseBackoff
	}
	return backoff
}

func invokeHandler(ctx context.Context, h HandlerFunc, job Job) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("queue: handler panic: %v", r)
		}
	}()
	return h(ctx, job)
}

func waitPoll(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
