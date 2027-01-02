// Package jobs provides typed job dispatching, sequential chains, and tracked
// batches built on top of github.com/promovaweb/go-sdk/infra/queue and
// github.com/promovaweb/go-sdk/core/tenant using only the Go standard library.
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	// MetaQueue stores the logical queue name attached to a dispatched queue.Job.
	MetaQueue = "queue"
	// MetaBatchID stores the batch identifier attached to a batch member job.
	MetaBatchID = "batch_id"
	// MetaChainID stores the chain identifier attached to a chain member job.
	MetaChainID = "chain_id"
	// MetaChainStep stores the zero-based step index of a job within a chain.
	MetaChainStep = "chain_step"

	defaultQueueName = "default"
)

var (
	// ErrNilQueue is returned when a required queue.Queue is nil.
	ErrNilQueue = errors.New("jobs: nil queue")
	// ErrNilDispatcher is returned when an operation requires a non-nil Dispatcher.
	ErrNilDispatcher = errors.New("jobs: nil dispatcher")
	// ErrNilJob is returned when a nil Job is passed to dispatch, chain, or batch.
	ErrNilJob = errors.New("jobs: nil job")
	// ErrInvalidJobType is returned when a Job returns an empty JobType or an empty type is registered.
	ErrInvalidJobType = errors.New("jobs: invalid job type")
	// ErrNilPool is returned when Register is called with a nil queue.WorkerPool.
	ErrNilPool = errors.New("jobs: nil worker pool")
	// ErrNilHandler is returned when Register is called with a nil handler function.
	ErrNilHandler = errors.New("jobs: nil handler")
	// ErrNilRunner is returned when Chain.Run is called with a nil runner.
	ErrNilRunner = errors.New("jobs: nil chain runner")
	// ErrEmptyChain is returned when a Chain has no jobs to execute or dispatch.
	ErrEmptyChain = errors.New("jobs: empty chain")
	// ErrBatchNotFound is returned when a batch ID does not exist in a BatchStore.
	ErrBatchNotFound = errors.New("jobs: batch not found")
	// ErrNilBatchStore is returned when a batch operation requires a non-nil BatchStore.
	ErrNilBatchStore = errors.New("jobs: nil batch store")
)

// Job represents a strongly typed background job that can be serialized to JSON
// and dispatched onto a queue.Queue.
type Job interface {
	JobType() string
}

// DispatcherOption configures a Dispatcher.
type DispatcherOption func(*Dispatcher)

// WithClock overrides the clock used by Dispatcher for delayed scheduling and
// batch timestamps.
func WithClock(fn func() time.Time) DispatcherOption {
	return func(d *Dispatcher) {
		if fn != nil {
			d.now = fn
		}
	}
}

// WithDefaultQueueName sets the default logical queue name recorded in job
// metadata when OnQueue is not called explicitly.
func WithDefaultQueueName(name string) DispatcherOption {
	return func(d *Dispatcher) {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			d.defaultQueueName = trimmed
		}
	}
}

// WithNamedQueue maps a logical queue name to a dedicated queue.Queue instance.
// When OnQueue(name) matches a registered name, jobs are enqueued into that queue;
// otherwise they fall back to the dispatcher's default queue with the name recorded
// in Metadata[MetaQueue].
func WithNamedQueue(name string, q queue.Queue) DispatcherOption {
	return func(d *Dispatcher) {
		trimmed := strings.TrimSpace(name)
		if trimmed != "" && q != nil {
			d.queues[trimmed] = q
		}
	}
}

// WithBatchStore configures the BatchStore used by batches created through the
// Dispatcher.
func WithBatchStore(store BatchStore) DispatcherOption {
	return func(d *Dispatcher) {
		if store != nil {
			d.batches = store
		}
	}
}

// Dispatcher dispatches typed Jobs onto a queue.Queue, automatically propagating
// tenant context and supporting named queues, delays, retries, and batches.
type Dispatcher struct {
	defaultQueue     queue.Queue
	defaultQueueName string
	queues           map[string]queue.Queue
	now              func() time.Time

	mu      sync.RWMutex
	batches BatchStore
}

// NewDispatcher creates a Dispatcher backed by q and configured with opts.
func NewDispatcher(q queue.Queue, opts ...DispatcherOption) *Dispatcher {
	d := &Dispatcher{
		defaultQueue:     q,
		defaultQueueName: defaultQueueName,
		queues:           make(map[string]queue.Queue),
		now:              time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(d)
		}
	}
	return d
}

// Dispatch begins a fluent dispatch builder for job using ctx.
func (d *Dispatcher) Dispatch(ctx context.Context, job Job) *PendingDispatch {
	return &PendingDispatch{
		dispatcher: d,
		ctx:        ctx,
		job:        job,
	}
}

// NewBatch creates a BatchBuilder pre-bound to this Dispatcher and its BatchStore.
func (d *Dispatcher) NewBatch(name string, jobs ...Job) *BatchBuilder {
	return NewBatch(name, jobs...).
		WithDispatcher(d).
		WithStore(d.BatchStore()).
		WithClock(d.clock())
}

// BatchStore returns the BatchStore associated with the Dispatcher, lazily
// initializing a MemoryBatchStore if none was configured.
func (d *Dispatcher) BatchStore() BatchStore {
	if d == nil {
		return nil
	}
	d.mu.RLock()
	store := d.batches
	d.mu.RUnlock()
	if store != nil {
		return store
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.batches == nil {
		d.batches = NewMemoryBatchStore()
	}
	return d.batches
}

// Queue resolves the queue.Queue for the given logical queue name, falling back
// to the default queue when no dedicated queue was registered for name.
func (d *Dispatcher) Queue(name string) queue.Queue {
	if d == nil {
		return nil
	}
	trimmed := strings.TrimSpace(name)
	if trimmed != "" {
		if q, ok := d.queues[trimmed]; ok {
			return q
		}
	}
	return d.defaultQueue
}

func (d *Dispatcher) clock() func() time.Time {
	if d == nil || d.now == nil {
		return time.Now
	}
	return d.now
}

// PendingDispatch is a fluent builder for enqueuing a typed Job onto a queue.Queue.
type PendingDispatch struct {
	dispatcher  *Dispatcher
	ctx         context.Context
	job         Job
	queueName   string
	delay       time.Duration
	maxAttempts int
	tenantID    string
	metadata    map[string]string
}

// OnQueue sets the logical queue name for the dispatched job.
func (p *PendingDispatch) OnQueue(name string) *PendingDispatch {
	p.queueName = strings.TrimSpace(name)
	return p
}

// Delay schedules the job to run after duration d from the dispatcher's clock.
// Non-positive durations leave RunAt unset (immediate execution).
func (p *PendingDispatch) Delay(d time.Duration) *PendingDispatch {
	if d > 0 {
		p.delay = d
	} else {
		p.delay = 0
	}
	return p
}

// MaxAttempts sets the maximum number of execution attempts for the job.
func (p *PendingDispatch) MaxAttempts(n int) *PendingDispatch {
	p.maxAttempts = n
	return p
}

// WithMetadata attaches a key-value metadata pair to the dispatched queue.Job.
func (p *PendingDispatch) WithMetadata(k, v string) *PendingDispatch {
	k = strings.TrimSpace(k)
	if k == "" {
		return p
	}
	if p.metadata == nil {
		p.metadata = make(map[string]string)
	}
	p.metadata[k] = v
	return p
}

// WithTenant sets an explicit tenant ID for the dispatched job, overriding any
// tenant present in the dispatch context.
func (p *PendingDispatch) WithTenant(tenantID string) *PendingDispatch {
	p.tenantID = strings.TrimSpace(tenantID)
	return p
}

// Send serializes the Job to JSON, propagates tenant context if present, and
// enqueues the resulting queue.Job.
func (p *PendingDispatch) Send() (queue.Job, error) {
	if p == nil || p.dispatcher == nil {
		return queue.Job{}, ErrNilDispatcher
	}
	if isNilJob(p.job) {
		return queue.Job{}, ErrNilJob
	}

	jobType := strings.TrimSpace(p.job.JobType())
	if jobType == "" {
		return queue.Job{}, ErrInvalidJobType
	}

	qName := p.queueName
	if qName == "" {
		qName = p.dispatcher.defaultQueueName
	}

	targetQueue := p.dispatcher.Queue(qName)
	if targetQueue == nil {
		return queue.Job{}, ErrNilQueue
	}

	ctx := p.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	payload, err := json.Marshal(p.job)
	if err != nil {
		return queue.Job{}, fmt.Errorf("jobs: marshal %s: %w", jobType, err)
	}

	meta := maps.Clone(p.metadata)
	if meta == nil {
		meta = make(map[string]string)
	}
	if qName != "" {
		meta[MetaQueue] = qName
	}

	tenantID := p.tenantID
	if tenantID == "" {
		if tid, ok := tenant.FromContext(ctx); ok {
			tenantID = tid
		}
	}

	qJob := queue.Job{
		Type:        jobType,
		TenantID:    tenantID,
		Payload:     json.RawMessage(payload),
		MaxAttempts: p.maxAttempts,
		Metadata:    meta,
	}
	if p.delay > 0 {
		qJob.RunAt = p.dispatcher.clock()().Add(p.delay)
	}

	return targetQueue.Enqueue(ctx, qJob)
}

// Register binds a strongly typed job handler to pool for jobType.
// Incoming queue.Job payloads are unmarshaled as JSON into T before invoking fn.
// If the queue.Job carries a valid TenantID and ctx does not already have a tenant,
// the tenant is propagated into ctx before calling fn.
func Register[T Job](pool *queue.WorkerPool, jobType string, fn func(context.Context, T) error) error {
	if pool == nil {
		return ErrNilPool
	}
	if fn == nil {
		return ErrNilHandler
	}
	jobType = strings.TrimSpace(jobType)
	if jobType == "" {
		return ErrInvalidJobType
	}

	return pool.Register(jobType, func(ctx context.Context, raw queue.Job) error {
		var payload T
		if len(raw.Payload) > 0 {
			if err := json.Unmarshal(raw.Payload, &payload); err != nil {
				return fmt.Errorf("jobs: decode %s: %w", jobType, err)
			}
		}

		if raw.TenantID != "" {
			if _, ok := tenant.FromContext(ctx); !ok {
				if withTenant, err := tenant.WithTenant(ctx, raw.TenantID); err == nil {
					ctx = withTenant
				}
			}
		}

		return fn(ctx, payload)
	})
}

func isNilJob(j Job) bool {
	if j == nil {
		return true
	}
	v := reflect.ValueOf(j)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}
