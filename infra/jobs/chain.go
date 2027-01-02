package jobs

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/promovaweb/go-sdk/infra/queue"
)

var chainSeq atomic.Uint64

// ChainRunner executes a single Job step within a Chain.
type ChainRunner func(ctx context.Context, job Job) error

// ChainFailureFunc is invoked when a Chain step fails, receiving the zero-based
// step index and the error returned by that step.
type ChainFailureFunc func(stepIndex int, err error)

// Chain executes or dispatches a sequence of Jobs in strict order.
// If step i fails, subsequent steps are aborted and the optional OnFailure
// callback is invoked with (i, err).
type Chain struct {
	id          string
	jobs        []Job
	queueName   string
	maxAttempts int
	metadata    map[string]string
	onFailure   ChainFailureFunc
}

// NewChain creates a new Chain containing the provided jobs in strict order.
func NewChain(jobs ...Job) *Chain {
	copied := make([]Job, len(jobs))
	copy(copied, jobs)
	return &Chain{
		id:   fmt.Sprintf("chain_%d", chainSeq.Add(1)),
		jobs: copied,
	}
}

// ID returns the unique identifier generated for this Chain.
func (c *Chain) ID() string {
	if c == nil {
		return ""
	}
	return c.id
}

// Jobs returns a copy of the jobs configured in this Chain.
func (c *Chain) Jobs() []Job {
	if c == nil {
		return nil
	}
	out := make([]Job, len(c.jobs))
	copy(out, c.jobs)
	return out
}

// OnFailure registers a callback invoked if any step in the Chain fails.
func (c *Chain) OnFailure(fn ChainFailureFunc) *Chain {
	c.onFailure = fn
	return c
}

// OnQueue sets the logical queue name applied when dispatching the Chain.
func (c *Chain) OnQueue(name string) *Chain {
	c.queueName = strings.TrimSpace(name)
	return c
}

// MaxAttempts sets the max attempts applied to each job when dispatching the Chain.
func (c *Chain) MaxAttempts(n int) *Chain {
	c.maxAttempts = n
	return c
}

// WithMetadata attaches a key-value metadata pair to every job dispatched by the Chain.
func (c *Chain) WithMetadata(k, v string) *Chain {
	k = strings.TrimSpace(k)
	if k == "" {
		return c
	}
	if c.metadata == nil {
		c.metadata = make(map[string]string)
	}
	c.metadata[k] = v
	return c
}

// Run executes each job in the Chain sequentially using runner.
// If ctx is cancelled or runner returns an error at step i, remaining steps are
// skipped, OnFailure(i, err) is called when configured, and err is returned.
func (c *Chain) Run(ctx context.Context, runner ChainRunner) error {
	if c == nil || len(c.jobs) == 0 {
		return ErrEmptyChain
	}
	if runner == nil {
		return ErrNilRunner
	}
	if ctx == nil {
		ctx = context.Background()
	}

	for i, job := range c.jobs {
		if err := ctx.Err(); err != nil {
			c.notifyFailure(i, err)
			return err
		}
		if isNilJob(job) {
			c.notifyFailure(i, ErrNilJob)
			return ErrNilJob
		}
		if err := runner(ctx, job); err != nil {
			c.notifyFailure(i, err)
			return err
		}
	}
	return nil
}

// Dispatch enqueues each job in the Chain in strict order using dispatcher,
// tagging each job with MetaChainID and MetaChainStep metadata.
// If dispatching step i fails, remaining steps are aborted, OnFailure(i, err)
// is called when configured, and the jobs dispatched so far are returned alongside err.
func (c *Chain) Dispatch(ctx context.Context, dispatcher *Dispatcher) ([]queue.Job, error) {
	if c == nil || len(c.jobs) == 0 {
		return nil, ErrEmptyChain
	}
	if dispatcher == nil {
		return nil, ErrNilDispatcher
	}
	if ctx == nil {
		ctx = context.Background()
	}

	dispatched := make([]queue.Job, 0, len(c.jobs))
	baseMeta := maps.Clone(c.metadata)

	for i, job := range c.jobs {
		if err := ctx.Err(); err != nil {
			c.notifyFailure(i, err)
			return dispatched, err
		}

		pending := dispatcher.Dispatch(ctx, job)
		if c.queueName != "" {
			pending.OnQueue(c.queueName)
		}
		if c.maxAttempts > 0 {
			pending.MaxAttempts(c.maxAttempts)
		}
		for k, v := range baseMeta {
			pending.WithMetadata(k, v)
		}
		pending.WithMetadata(MetaChainID, c.id)
		pending.WithMetadata(MetaChainStep, strconv.Itoa(i))

		qJob, err := pending.Send()
		if err != nil {
			c.notifyFailure(i, err)
			return dispatched, err
		}
		dispatched = append(dispatched, qJob)
	}

	return dispatched, nil
}

func (c *Chain) notifyFailure(stepIndex int, err error) {
	if c.onFailure != nil {
		c.onFailure(stepIndex, err)
	}
}
