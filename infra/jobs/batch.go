package jobs

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

var batchSeq atomic.Uint64

// BatchState represents the tracked execution state of a Batch.
type BatchState struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Total      int        `json:"total"`
	Processed  int        `json:"processed"`
	Failed     int        `json:"failed"`
	Cancelled  bool       `json:"cancelled"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Errors     []string   `json:"errors,omitempty"`
}

// Clone returns a deep copy of BatchState isolating FinishedAt and Errors.
func (s BatchState) Clone() BatchState {
	if s.FinishedAt != nil {
		t := *s.FinishedAt
		s.FinishedAt = &t
	}
	if s.Errors != nil {
		s.Errors = slices.Clone(s.Errors)
	}
	return s
}

// Pending returns the number of jobs in the batch that have neither succeeded
// nor failed yet.
func (s BatchState) Pending() int {
	rem := s.Total - s.Processed - s.Failed
	if rem < 0 {
		return 0
	}
	return rem
}

// Finished reports whether the batch has reached a terminal state.
func (s BatchState) Finished() bool {
	return s.FinishedAt != nil
}

// HasFailures reports whether at least one job in the batch failed.
func (s BatchState) HasFailures() bool {
	return s.Failed > 0
}

// BatchStore persists and retrieves BatchState snapshots.
type BatchStore interface {
	Create(ctx context.Context, state BatchState) error
	Get(ctx context.Context, id string) (BatchState, error)
	Update(ctx context.Context, state BatchState) error
}

// MemoryBatchStore is a thread-safe in-memory implementation of BatchStore.
type MemoryBatchStore struct {
	mu      sync.RWMutex
	batches map[string]BatchState
}

// NewMemoryBatchStore creates a new MemoryBatchStore.
func NewMemoryBatchStore() *MemoryBatchStore {
	return &MemoryBatchStore{
		batches: make(map[string]BatchState),
	}
}

// Create stores a new BatchState snapshot.
func (s *MemoryBatchStore) Create(ctx context.Context, state BatchState) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches[state.ID] = state.Clone()
	return nil
}

// Get returns a defensive copy of the BatchState for id, or ErrBatchNotFound.
func (s *MemoryBatchStore) Get(ctx context.Context, id string) (BatchState, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return BatchState{}, err
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.batches[id]
	if !ok {
		return BatchState{}, fmt.Errorf("%w: %s", ErrBatchNotFound, id)
	}
	return state.Clone(), nil
}

// Update replaces the stored BatchState for state.ID, or returns ErrBatchNotFound.
func (s *MemoryBatchStore) Update(ctx context.Context, state BatchState) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.batches[state.ID]; !ok {
		return fmt.Errorf("%w: %s", ErrBatchNotFound, state.ID)
	}
	s.batches[state.ID] = state.Clone()
	return nil
}

// BatchBuilder configures and dispatches a tracked Batch of Jobs.
type BatchBuilder struct {
	name          string
	jobs          []Job
	dispatcher    *Dispatcher
	queue         queue.Queue
	store         BatchStore
	now           func() time.Time
	allowFailures bool
	queueName     string
	delay         time.Duration
	maxAttempts   int
	metadata      map[string]string
	onThen        []func(BatchState)
	onCatch       []func(BatchState, error)
	onFinally     []func(BatchState)
}

// NewBatch creates a BatchBuilder with the given name and jobs.
func NewBatch(name string, jobs ...Job) *BatchBuilder {
	copied := make([]Job, len(jobs))
	copy(copied, jobs)
	return &BatchBuilder{
		name: strings.TrimSpace(name),
		jobs: copied,
	}
}

// WithDispatcher binds the BatchBuilder to a Dispatcher.
func (b *BatchBuilder) WithDispatcher(d *Dispatcher) *BatchBuilder {
	b.dispatcher = d
	return b
}

// WithQueue binds the BatchBuilder to a queue.Queue directly.
// If WithDispatcher is also set, the Dispatcher takes precedence.
func (b *BatchBuilder) WithQueue(q queue.Queue) *BatchBuilder {
	b.queue = q
	return b
}

// WithStore sets the BatchStore used to persist the batch state.
func (b *BatchBuilder) WithStore(store BatchStore) *BatchBuilder {
	b.store = store
	return b
}

// WithClock overrides the clock used for batch timestamps.
func (b *BatchBuilder) WithClock(fn func() time.Time) *BatchBuilder {
	b.now = fn
	return b
}

// AllowFailures allows the batch to continue processing remaining jobs even
// after one or more jobs fail, instead of cancelling on the first error.
func (b *BatchBuilder) AllowFailures() *BatchBuilder {
	b.allowFailures = true
	return b
}

// OnQueue sets the logical queue name for all jobs in the batch.
func (b *BatchBuilder) OnQueue(name string) *BatchBuilder {
	b.queueName = strings.TrimSpace(name)
	return b
}

// Delay schedules all jobs in the batch with the given delay.
func (b *BatchBuilder) Delay(d time.Duration) *BatchBuilder {
	if d > 0 {
		b.delay = d
	} else {
		b.delay = 0
	}
	return b
}

// MaxAttempts sets the max attempts for all jobs in the batch.
func (b *BatchBuilder) MaxAttempts(n int) *BatchBuilder {
	b.maxAttempts = n
	return b
}

// WithMetadata attaches a key-value metadata pair to all jobs in the batch.
func (b *BatchBuilder) WithMetadata(k, v string) *BatchBuilder {
	k = strings.TrimSpace(k)
	if k == "" {
		return b
	}
	if b.metadata == nil {
		b.metadata = make(map[string]string)
	}
	b.metadata[k] = v
	return b
}

// Then registers a callback invoked when all jobs in the batch succeed without
// failures or cancellation.
func (b *BatchBuilder) Then(fn func(BatchState)) *BatchBuilder {
	if fn != nil {
		b.onThen = append(b.onThen, fn)
	}
	return b
}

// Catch registers a callback invoked on the first job failure in the batch.
func (b *BatchBuilder) Catch(fn func(BatchState, error)) *BatchBuilder {
	if fn != nil {
		b.onCatch = append(b.onCatch, fn)
	}
	return b
}

// Finally registers a callback always invoked when the batch finishes (whether
// all jobs succeeded, some failed, or the batch was cancelled).
func (b *BatchBuilder) Finally(fn func(BatchState)) *BatchBuilder {
	if fn != nil {
		b.onFinally = append(b.onFinally, fn)
	}
	return b
}

// Dispatch persists the initial BatchState, enqueues all jobs onto the queue
// tagged with MetaBatchID, and returns a handle to track completion.
func (b *BatchBuilder) Dispatch(ctx context.Context) (*Batch, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	dispatcher := b.dispatcher
	if dispatcher == nil && b.queue != nil {
		dispatcher = NewDispatcher(b.queue)
	}
	if dispatcher == nil {
		return nil, ErrNilDispatcher
	}

	store := b.store
	if store == nil {
		store = dispatcher.BatchStore()
	}
	if store == nil {
		store = NewMemoryBatchStore()
	}

	clock := b.now
	if clock == nil {
		clock = dispatcher.clock()
	}

	for _, job := range b.jobs {
		if isNilJob(job) {
			return nil, ErrNilJob
		}
		if strings.TrimSpace(job.JobType()) == "" {
			return nil, ErrInvalidJobType
		}
	}

	id := fmt.Sprintf("batch_%d", batchSeq.Add(1))
	now := clock()
	state := BatchState{
		ID:        id,
		Name:      b.name,
		Total:     len(b.jobs),
		CreatedAt: now,
	}

	batch := &Batch{
		id:            id,
		store:         store,
		now:           clock,
		allowFailures: b.allowFailures,
		onThen:        slices.Clone(b.onThen),
		onCatch:       slices.Clone(b.onCatch),
		onFinally:     slices.Clone(b.onFinally),
		dispatched:    make([]queue.Job, 0, len(b.jobs)),
	}

	if len(b.jobs) == 0 {
		fin := now
		state.FinishedAt = &fin
		if err := store.Create(ctx, state); err != nil {
			return nil, err
		}
		batch.finishedFired = true
		snap := state.Clone()
		for _, fn := range batch.onThen {
			fn(snap)
		}
		for _, fn := range batch.onFinally {
			fn(snap)
		}
		return batch, nil
	}

	if err := store.Create(ctx, state); err != nil {
		return nil, err
	}

	baseMeta := maps.Clone(b.metadata)
	for _, job := range b.jobs {
		pending := dispatcher.Dispatch(ctx, job)
		if b.queueName != "" {
			pending.OnQueue(b.queueName)
		}
		if b.delay > 0 {
			pending.Delay(b.delay)
		}
		if b.maxAttempts > 0 {
			pending.MaxAttempts(b.maxAttempts)
		}
		for k, v := range baseMeta {
			pending.WithMetadata(k, v)
		}
		pending.WithMetadata(MetaBatchID, id)

		qJob, err := pending.Send()
		if err != nil {
			return nil, err
		}
		batch.dispatched = append(batch.dispatched, qJob)
	}

	return batch, nil
}

// Batch tracks the execution progress and lifecycle callbacks of a dispatched
// group of jobs.
type Batch struct {
	id            string
	store         BatchStore
	now           func() time.Time
	allowFailures bool
	onThen        []func(BatchState)
	onCatch       []func(BatchState, error)
	onFinally     []func(BatchState)

	mu            sync.Mutex
	catchFired    bool
	finishedFired bool
	dispatched    []queue.Job
}

// ID returns the unique batch identifier.
func (b *Batch) ID() string {
	if b == nil {
		return ""
	}
	return b.id
}

// Jobs returns defensive copies of the queue.Job records dispatched for this batch.
func (b *Batch) Jobs() []queue.Job {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]queue.Job, len(b.dispatched))
	for i := range b.dispatched {
		out[i] = b.dispatched[i].Clone()
	}
	return out
}

// State retrieves the current BatchState from the underlying BatchStore.
func (b *Batch) State(ctx context.Context) (BatchState, error) {
	if b == nil || b.store == nil {
		return BatchState{}, ErrNilBatchStore
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return b.store.Get(ctx, b.id)
}

// RecordSuccess increments Processed and fires Then (when no failures occurred)
// and Finally once the last job in the batch finishes.
func (b *Batch) RecordSuccess(ctx context.Context) (BatchState, error) {
	if b == nil || b.store == nil {
		return BatchState{}, ErrNilBatchStore
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var (
		runThen    []func(BatchState)
		runFinally []func(BatchState)
		snapshot   BatchState
	)

	b.mu.Lock()
	state, err := b.store.Get(ctx, b.id)
	if err != nil {
		b.mu.Unlock()
		return BatchState{}, err
	}
	if state.Finished() {
		b.mu.Unlock()
		return state, nil
	}

	state.Processed++
	if state.Processed+state.Failed >= state.Total {
		fin := b.now()
		state.FinishedAt = &fin
		if !b.finishedFired {
			b.finishedFired = true
			if state.Failed == 0 && !state.Cancelled {
				runThen = b.onThen
			}
			runFinally = b.onFinally
		}
	}

	if err := b.store.Update(ctx, state); err != nil {
		b.mu.Unlock()
		return BatchState{}, err
	}
	snapshot = state.Clone()
	b.mu.Unlock()

	for _, fn := range runThen {
		fn(snapshot)
	}
	for _, fn := range runFinally {
		fn(snapshot)
	}
	return snapshot, nil
}

// RecordFailure increments Failed, records jobErr in Errors, fires Catch on the
// first failure, and fires Finally when the batch finishes (either immediately
// when AllowFailures is false, or after the last job completes when AllowFailures
// is true).
func (b *Batch) RecordFailure(ctx context.Context, jobErr error) (BatchState, error) {
	if b == nil || b.store == nil {
		return BatchState{}, ErrNilBatchStore
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var (
		runCatch   []func(BatchState, error)
		runFinally []func(BatchState)
		snapshot   BatchState
	)

	b.mu.Lock()
	state, err := b.store.Get(ctx, b.id)
	if err != nil {
		b.mu.Unlock()
		return BatchState{}, err
	}
	if state.Finished() {
		b.mu.Unlock()
		return state, nil
	}

	state.Failed++
	if jobErr != nil {
		state.Errors = append(state.Errors, jobErr.Error())
	}

	if !b.catchFired {
		b.catchFired = true
		runCatch = b.onCatch
	}

	if !b.allowFailures {
		state.Cancelled = true
		fin := b.now()
		state.FinishedAt = &fin
		if !b.finishedFired {
			b.finishedFired = true
			runFinally = b.onFinally
		}
	} else if state.Processed+state.Failed >= state.Total {
		fin := b.now()
		state.FinishedAt = &fin
		if !b.finishedFired {
			b.finishedFired = true
			runFinally = b.onFinally
		}
	}

	if err := b.store.Update(ctx, state); err != nil {
		b.mu.Unlock()
		return BatchState{}, err
	}
	snapshot = state.Clone()
	b.mu.Unlock()

	for _, fn := range runCatch {
		fn(snapshot, jobErr)
	}
	for _, fn := range runFinally {
		fn(snapshot)
	}
	return snapshot, nil
}

// Cancel marks the batch as cancelled and finished, invoking Finally if the
// batch had not already finished.
func (b *Batch) Cancel(ctx context.Context) (BatchState, error) {
	if b == nil || b.store == nil {
		return BatchState{}, ErrNilBatchStore
	}
	if ctx == nil {
		ctx = context.Background()
	}

	var (
		runFinally []func(BatchState)
		snapshot   BatchState
	)

	b.mu.Lock()
	state, err := b.store.Get(ctx, b.id)
	if err != nil {
		b.mu.Unlock()
		return BatchState{}, err
	}
	if state.Finished() {
		b.mu.Unlock()
		return state, nil
	}

	state.Cancelled = true
	fin := b.now()
	state.FinishedAt = &fin
	if !b.finishedFired {
		b.finishedFired = true
		runFinally = b.onFinally
	}

	if err := b.store.Update(ctx, state); err != nil {
		b.mu.Unlock()
		return BatchState{}, err
	}
	snapshot = state.Clone()
	b.mu.Unlock()

	for _, fn := range runFinally {
		fn(snapshot)
	}
	return snapshot, nil
}

// OnJobComplete is a convenience adapter for queue.WithOnComplete that calls
// RecordSuccess when job belongs to this batch.
func (b *Batch) OnJobComplete(ctx context.Context, job queue.Job) {
	if b == nil || BatchIDFromJob(job) != b.id {
		return
	}
	_, _ = b.RecordSuccess(ctx)
}

// OnJobError is a convenience adapter for queue.WithOnError that calls
// RecordFailure when job belongs to this batch and has exhausted its attempts.
func (b *Batch) OnJobError(ctx context.Context, job queue.Job, err error) {
	if b == nil || BatchIDFromJob(job) != b.id {
		return
	}
	if job.MaxAttempts > 0 && job.Attempts < job.MaxAttempts {
		return
	}
	_, _ = b.RecordFailure(ctx, err)
}

// BatchIDFromJob extracts the batch ID from a queue.Job's metadata, if present.
func BatchIDFromJob(job queue.Job) string {
	if job.Metadata == nil {
		return ""
	}
	return job.Metadata[MetaBatchID]
}
