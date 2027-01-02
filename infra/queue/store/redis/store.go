package redis

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

const defaultMaxAttempts = 3

var (
	_ queue.Queue = (*Store)(nil)

	fallbackSeq atomic.Uint64
)

// Option configures a Store.
type Option func(*Store)

// WithKeyPrefix sets the Redis key prefix used for ready, delayed, inflight,
// and dead-letter keys. Empty or whitespace-only values are ignored.
func WithKeyPrefix(prefix string) Option {
	return func(s *Store) {
		if trimmed := strings.TrimSpace(prefix); trimmed != "" {
			s.prefix = strings.TrimSuffix(trimmed, ":")
		}
	}
}

// WithClock overrides the clock function used for timestamps and delayed job
// scheduling checks. Useful for deterministic offline tests.
func WithClock(fn func() time.Time) Option {
	return func(s *Store) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithDefaultMaxAttempts sets the default MaxAttempts applied when Enqueue
// receives a job with MaxAttempts == 0. Non-positive values are ignored.
func WithDefaultMaxAttempts(n int) Option {
	return func(s *Store) {
		if n > 0 {
			s.defaultMaxAttempts = n
		}
	}
}

// WithIDGenerator overrides the function used to generate job IDs when Enqueue
// receives a job with an empty ID.
func WithIDGenerator(fn func() string) Option {
	return func(s *Store) {
		if fn != nil {
			s.newID = fn
		}
	}
}

// Store implements queue.Queue on top of Redis using four keys under a
// configurable prefix:
//   - <prefix>:ready    (LIST) — FIFO queue of jobs ready to execute
//   - <prefix>:delayed  (ZSET) — scheduled jobs scored by RunAt UnixNano
//   - <prefix>:inflight (HASH) — in-flight jobs mapped by job ID -> JSON
//   - <prefix>:dead     (LIST) — dead-letter queue of exhausted jobs
type Store struct {
	cmd                Commander
	closer             io.Closer
	prefix             string
	now                func() time.Time
	defaultMaxAttempts int
	newID              func() string
}

// New creates a Store backed by cmd with the provided options.
func New(cmd Commander, opts ...Option) (*Store, error) {
	if cmd == nil {
		return nil, ErrNilCommander
	}
	s := &Store{
		cmd:                cmd,
		prefix:             DefaultKeyPrefix,
		now:                time.Now,
		defaultMaxAttempts: defaultMaxAttempts,
		newID:              generateJobID,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

// Dial connects to a Redis-compatible server using cfg and returns a ready Store.
// Calling Close on the returned Store closes the underlying RESPClient.
func Dial(ctx context.Context, cfg Config, opts ...Option) (*Store, error) {
	client, err := DialClientContext(ctx, cfg)
	if err != nil {
		return nil, err
	}

	allOpts := make([]Option, 0, len(opts)+1)
	if strings.TrimSpace(cfg.KeyPrefix) != "" {
		allOpts = append(allOpts, WithKeyPrefix(cfg.KeyPrefix))
	}
	allOpts = append(allOpts, opts...)

	store, err := New(client, allOpts...)
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	store.closer = client
	return store, nil
}

// Close closes the underlying client if the Store was created via Dial.
func (s *Store) Close() error {
	if s.closer != nil {
		return s.closer.Close()
	}
	return nil
}

func (s *Store) readyKey() string    { return s.prefix + ":ready" }
func (s *Store) delayedKey() string  { return s.prefix + ":delayed" }
func (s *Store) inflightKey() string { return s.prefix + ":inflight" }
func (s *Store) deadKey() string     { return s.prefix + ":dead" }

// Enqueue validates, applies defaults, and persists a job into Redis.
// Jobs with RunAt <= now are pushed to <prefix>:ready; future jobs are added to
// <prefix>:delayed scored by RunAt.UnixNano().
func (s *Store) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return queue.Job{}, err
		}
	}

	cloned := job.Clone()
	cloned.Type = strings.TrimSpace(cloned.Type)
	if err := cloned.Validate(); err != nil {
		return queue.Job{}, err
	}

	now := s.now().UTC()
	if strings.TrimSpace(cloned.ID) == "" {
		cloned.ID = s.newID()
	}
	if cloned.MaxAttempts == 0 {
		cloned.MaxAttempts = s.defaultMaxAttempts
	}
	if cloned.CreatedAt.IsZero() {
		cloned.CreatedAt = now
	}
	if cloned.RunAt.IsZero() {
		cloned.RunAt = now
	}

	raw, err := json.Marshal(cloned)
	if err != nil {
		return queue.Job{}, fmt.Errorf("redis: marshal job: %w", err)
	}

	if !cloned.RunAt.After(now) {
		if _, err := s.cmd.Do(ctx, "RPUSH", s.readyKey(), string(raw)); err != nil {
			return queue.Job{}, err
		}
	} else {
		score := strconv.FormatInt(cloned.RunAt.UnixNano(), 10)
		if _, err := s.cmd.Do(ctx, "ZADD", s.delayedKey(), score, string(raw)); err != nil {
			return queue.Job{}, err
		}
	}

	return cloned.Clone(), nil
}

// Dequeue promotes any due jobs from <prefix>:delayed to <prefix>:ready,
// pops the next ready job, increments Attempts, records it in <prefix>:inflight,
// and returns it. When no job is ready, it returns (nil, queue.ErrEmpty).
func (s *Store) Dequeue(ctx context.Context) (*queue.Job, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	if err := s.promoteDelayed(ctx); err != nil {
		return nil, err
	}

	val, err := s.cmd.Do(ctx, "LPOP", s.readyKey())
	if err != nil {
		return nil, err
	}
	if val == nil {
		return nil, queue.ErrEmpty
	}

	raw, err := asString(val)
	if err != nil {
		return nil, fmt.Errorf("redis: decode ready job: %w", err)
	}

	var job queue.Job
	if err := json.Unmarshal([]byte(raw), &job); err != nil {
		return nil, fmt.Errorf("redis: unmarshal job: %w", err)
	}

	job.Attempts++
	updated, err := json.Marshal(job)
	if err != nil {
		return nil, fmt.Errorf("redis: marshal inflight job: %w", err)
	}

	if _, err := s.cmd.Do(ctx, "HSET", s.inflightKey(), job.ID, string(updated)); err != nil {
		return nil, err
	}

	out := job.Clone()
	return &out, nil
}

// Ack marks an in-flight job as completed by removing it from <prefix>:inflight.
// Returns queue.ErrJobNotFound if the job is not currently in flight.
func (s *Store) Ack(ctx context.Context, jobID string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	val, err := s.cmd.Do(ctx, "HDEL", s.inflightKey(), jobID)
	if err != nil {
		return err
	}
	removed, err := asInt64(val)
	if err != nil {
		return fmt.Errorf("redis: decode HDEL reply: %w", err)
	}
	if removed == 0 {
		return fmt.Errorf("%w: %s", queue.ErrJobNotFound, jobID)
	}
	return nil
}

// Nack records a failed attempt for an in-flight job, removing it from
// <prefix>:inflight. When Attempts >= MaxAttempts (or cause wraps
// queue.ErrUnknownHandler), the job is pushed to <prefix>:dead; otherwise it is
// rescheduled to <prefix>:delayed (if retryAt > now) or <prefix>:ready.
func (s *Store) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	val, err := s.cmd.Do(ctx, "HGET", s.inflightKey(), jobID)
	if err != nil {
		return err
	}
	if val == nil {
		return fmt.Errorf("%w: %s", queue.ErrJobNotFound, jobID)
	}

	raw, err := asString(val)
	if err != nil {
		return fmt.Errorf("redis: decode inflight job: %w", err)
	}

	delVal, err := s.cmd.Do(ctx, "HDEL", s.inflightKey(), jobID)
	if err != nil {
		return err
	}
	removed, err := asInt64(delVal)
	if err != nil {
		return fmt.Errorf("redis: decode HDEL reply: %w", err)
	}
	if removed == 0 {
		return fmt.Errorf("%w: %s", queue.ErrJobNotFound, jobID)
	}

	var job queue.Job
	if err := json.Unmarshal([]byte(raw), &job); err != nil {
		return fmt.Errorf("redis: unmarshal inflight job: %w", err)
	}

	if cause != nil {
		job.LastError = cause.Error()
	}

	if job.Attempts >= job.MaxAttempts || errors.Is(cause, queue.ErrUnknownHandler) {
		deadRaw, err := json.Marshal(job)
		if err != nil {
			return fmt.Errorf("redis: marshal dead job: %w", err)
		}
		_, err = s.cmd.Do(ctx, "RPUSH", s.deadKey(), string(deadRaw))
		return err
	}

	now := s.now().UTC()
	if retryAt.IsZero() {
		retryAt = now
	}
	job.RunAt = retryAt

	nextRaw, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("redis: marshal retry job: %w", err)
	}

	if !job.RunAt.After(now) {
		_, err = s.cmd.Do(ctx, "RPUSH", s.readyKey(), string(nextRaw))
		return err
	}

	score := strconv.FormatInt(job.RunAt.UnixNano(), 10)
	_, err = s.cmd.Do(ctx, "ZADD", s.delayedKey(), score, string(nextRaw))
	return err
}

// DeadLetters returns all jobs currently stored in <prefix>:dead.
func (s *Store) DeadLetters(ctx context.Context) ([]queue.Job, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	val, err := s.cmd.Do(ctx, "LRANGE", s.deadKey(), 0, -1)
	if err != nil {
		return nil, err
	}
	if val == nil {
		return []queue.Job{}, nil
	}

	items, err := asSlice(val)
	if err != nil {
		return nil, fmt.Errorf("redis: decode LRANGE reply: %w", err)
	}

	jobs := make([]queue.Job, 0, len(items))
	for _, item := range items {
		raw, err := asString(item)
		if err != nil {
			return nil, fmt.Errorf("redis: decode dead-letter entry: %w", err)
		}
		var job queue.Job
		if err := json.Unmarshal([]byte(raw), &job); err != nil {
			return nil, fmt.Errorf("redis: unmarshal dead-letter job: %w", err)
		}
		jobs = append(jobs, job.Clone())
	}
	return jobs, nil
}

func (s *Store) promoteDelayed(ctx context.Context) error {
	nowScore := strconv.FormatInt(s.now().UnixNano(), 10)
	val, err := s.cmd.Do(ctx, "ZRANGEBYSCORE", s.delayedKey(), "-inf", nowScore)
	if err != nil {
		return err
	}
	if val == nil {
		return nil
	}

	items, err := asSlice(val)
	if err != nil {
		return fmt.Errorf("redis: decode ZRANGEBYSCORE reply: %w", err)
	}

	for _, item := range items {
		member, err := asString(item)
		if err != nil {
			return fmt.Errorf("redis: decode delayed entry: %w", err)
		}
		remVal, err := s.cmd.Do(ctx, "ZREM", s.delayedKey(), member)
		if err != nil {
			return err
		}
		removed, err := asInt64(remVal)
		if err != nil {
			return fmt.Errorf("redis: decode ZREM reply: %w", err)
		}
		if removed > 0 {
			if _, err := s.cmd.Do(ctx, "RPUSH", s.readyKey(), member); err != nil {
				return err
			}
		}
	}
	return nil
}

func generateJobID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "job_" + hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("job_%d_%d", time.Now().UnixNano(), fallbackSeq.Add(1))
}

func asString(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case []byte:
		return string(x), nil
	default:
		return "", fmt.Errorf("unexpected type %T", v)
	}
}

func asInt64(v any) (int64, error) {
	switch x := v.(type) {
	case int64:
		return x, nil
	case int:
		return int64(x), nil
	case uint64:
		return int64(x), nil
	case string:
		return strconv.ParseInt(x, 10, 64)
	default:
		return 0, fmt.Errorf("unexpected integer type %T", v)
	}
}

func asSlice(v any) ([]any, error) {
	switch x := v.(type) {
	case []any:
		return x, nil
	case []string:
		out := make([]any, len(x))
		for i, s := range x {
			out[i] = s
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unexpected slice type %T", v)
	}
}
