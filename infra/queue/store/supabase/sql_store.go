package supabase

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

// SQLStore implements queue.Queue directly over PostgreSQL using the pgmq
// extension functions (pgmq.create, pgmq.send, pgmq.read, pgmq.delete,
// pgmq.archive) on a standard *sql.DB connection.
type SQLStore struct {
	db                 *sql.DB
	queueName          string
	dlqName            string
	visibilityTimeout  time.Duration
	defaultMaxAttempts int
	now                func() time.Time

	seq atomic.Uint64

	mu              sync.Mutex
	inflight        map[string]inflightEntry
	deadLettersByID map[string]queue.Job
}

var _ queue.Queue = (*SQLStore)(nil)

// NewSQLStore creates a new Postgres pgmq-backed store over db.
// The queue name (and optional dead-letter queue name) is strictly validated
// against [a-zA-Z0-9_] to prevent SQL injection.
func NewSQLStore(db *sql.DB, opts ...Option) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}

	o := defaultStoreOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}

	if err := ValidateQueueName(o.queueName); err != nil {
		return nil, err
	}
	if o.dlqName != "" {
		if err := ValidateQueueName(o.dlqName); err != nil {
			return nil, fmt.Errorf("dead-letter queue: %w", err)
		}
	}

	return &SQLStore{
		db:                 db,
		queueName:          o.queueName,
		dlqName:            o.dlqName,
		visibilityTimeout:  o.visibilityTimeout,
		defaultMaxAttempts: o.defaultMaxAttempts,
		now:                o.now,
		inflight:           make(map[string]inflightEntry),
		deadLettersByID:    make(map[string]queue.Job),
	}, nil
}

// EnsureQueue creates the pgmq queue (and the configured dead-letter queue, if
// any) by executing pgmq.create($1).
func (s *SQLStore) EnsureQueue(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, err := s.db.ExecContext(ctx, `SELECT pgmq.create($1)`, s.queueName); err != nil {
		return fmt.Errorf("supabase queue: ensure queue %q: %w", s.queueName, err)
	}
	if s.dlqName != "" {
		if _, err := s.db.ExecContext(ctx, `SELECT pgmq.create($1)`, s.dlqName); err != nil {
			return fmt.Errorf("supabase queue: ensure dlq %q: %w", s.dlqName, err)
		}
	}
	return nil
}

// Enqueue publishes a job to the pgmq queue via pgmq.send($1, $2::jsonb, $3).
func (s *SQLStore) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	prepared, delaySeconds, err := prepareJob(job, s.now(), s.seq.Add(1), s.defaultMaxAttempts)
	if err != nil {
		return queue.Job{}, err
	}

	payload, err := json.Marshal(prepared)
	if err != nil {
		return queue.Job{}, fmt.Errorf("supabase queue: marshal job: %w", err)
	}

	var msgID int64
	if err := s.db.QueryRowContext(ctx, `SELECT pgmq.send($1, $2::jsonb, $3)`, s.queueName, string(payload), delaySeconds).Scan(&msgID); err != nil {
		return queue.Job{}, fmt.Errorf("supabase queue: pgmq.send: %w", err)
	}

	return prepared.Clone(), nil
}

// Dequeue claims the next ready job via pgmq.read($1, $2, $3).
// Returns (nil, queue.ErrEmpty) when no message is ready.
func (s *SQLStore) Dequeue(ctx context.Context) (*queue.Job, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	vtSeconds := visibilitySeconds(s.visibilityTimeout)
	row := s.db.QueryRowContext(
		ctx,
		`SELECT msg_id, read_ct, enqueued_at, vt, message FROM pgmq.read($1, $2, $3)`,
		s.queueName,
		vtSeconds,
		1,
	)

	var (
		msgID      int64
		readCt     int64
		enqueuedAt time.Time
		vt         time.Time
		rawMsg     []byte
	)
	if err := row.Scan(&msgID, &readCt, &enqueuedAt, &vt, &rawMsg); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, queue.ErrEmpty
		}
		return nil, fmt.Errorf("supabase queue: pgmq.read: %w", err)
	}

	var job queue.Job
	if err := json.Unmarshal(rawMsg, &job); err != nil {
		return nil, fmt.Errorf("supabase queue: decode message payload: %w", err)
	}

	stored := normalizeClaimedJob(job, msgID, readCt, s.defaultMaxAttempts).Clone()

	s.mu.Lock()
	s.inflight[stored.ID] = inflightEntry{
		msgID: msgID,
		job:   stored,
	}
	s.mu.Unlock()

	out := stored.Clone()
	return &out, nil
}

// Ack confirms completion of an in-flight job via pgmq.delete($1, $2::bigint).
func (s *SQLStore) Ack(ctx context.Context, jobID string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	s.mu.Lock()
	entry, ok := s.inflight[jobID]
	s.mu.Unlock()
	if !ok {
		return queue.ErrJobNotFound
	}

	var deleted bool
	if err := s.db.QueryRowContext(ctx, `SELECT pgmq.delete($1, $2::bigint)`, s.queueName, entry.msgID).Scan(&deleted); err != nil {
		return fmt.Errorf("supabase queue: pgmq.delete: %w", err)
	}

	s.mu.Lock()
	delete(s.inflight, jobID)
	s.mu.Unlock()
	return nil
}

// Nack reports a failed attempt for an in-flight job.
// When attempts are exhausted (or cause is queue.ErrUnknownHandler), the job is
// moved to DeadLetterQueue (pgmq.send + pgmq.delete) or archived (pgmq.archive).
// Otherwise, it is rescheduled via pgmq.send + pgmq.delete.
func (s *SQLStore) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error {
	if ctx == nil {
		ctx = context.Background()
	}

	s.mu.Lock()
	entry, ok := s.inflight[jobID]
	s.mu.Unlock()
	if !ok {
		return queue.ErrJobNotFound
	}

	job := entry.job.Clone()
	if cause != nil {
		job.LastError = cause.Error()
	}

	maxAttempts := job.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = s.defaultMaxAttempts
	}

	dead := errors.Is(cause, queue.ErrUnknownHandler) || job.Attempts >= maxAttempts
	if dead {
		if s.dlqName != "" {
			payload, err := json.Marshal(job)
			if err != nil {
				return fmt.Errorf("supabase queue: marshal dlq job: %w", err)
			}
			var dlqMsgID int64
			if err := s.db.QueryRowContext(ctx, `SELECT pgmq.send($1, $2::jsonb, $3)`, s.dlqName, string(payload), 0).Scan(&dlqMsgID); err != nil {
				return fmt.Errorf("supabase queue: pgmq.send dlq: %w", err)
			}
			var deleted bool
			if err := s.db.QueryRowContext(ctx, `SELECT pgmq.delete($1, $2::bigint)`, s.queueName, entry.msgID).Scan(&deleted); err != nil {
				return fmt.Errorf("supabase queue: pgmq.delete: %w", err)
			}
		} else {
			var archived bool
			if err := s.db.QueryRowContext(ctx, `SELECT pgmq.archive($1, $2::bigint)`, s.queueName, entry.msgID).Scan(&archived); err != nil {
				return fmt.Errorf("supabase queue: pgmq.archive: %w", err)
			}
		}

		s.mu.Lock()
		delete(s.inflight, jobID)
		s.deadLettersByID[job.ID] = job.Clone()
		s.mu.Unlock()
		return nil
	}

	now := s.now().UTC()
	if !retryAt.IsZero() {
		job.RunAt = retryAt.UTC()
	} else {
		job.RunAt = now
	}
	sleepSeconds := computeDelaySeconds(now, job.RunAt)

	payload, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("supabase queue: marshal retry job: %w", err)
	}
	var newMsgID int64
	if err := s.db.QueryRowContext(ctx, `SELECT pgmq.send($1, $2::jsonb, $3)`, s.queueName, string(payload), sleepSeconds).Scan(&newMsgID); err != nil {
		return fmt.Errorf("supabase queue: pgmq.send retry: %w", err)
	}
	var deleted bool
	if err := s.db.QueryRowContext(ctx, `SELECT pgmq.delete($1, $2::bigint)`, s.queueName, entry.msgID).Scan(&deleted); err != nil {
		return fmt.Errorf("supabase queue: pgmq.delete old message: %w", err)
	}

	s.mu.Lock()
	delete(s.inflight, jobID)
	s.mu.Unlock()
	return nil
}

// DeadLetters returns jobs stored in the pgmq archive table (pgmq.a_<queue>)
// or in the dedicated dead-letter queue table (pgmq.q_<dlq>).
func (s *SQLStore) DeadLetters(ctx context.Context) ([]queue.Job, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var query string
	if s.dlqName != "" {
		query = fmt.Sprintf(`SELECT message FROM pgmq.q_%s ORDER BY msg_id ASC`, s.dlqName)
	} else {
		query = fmt.Sprintf(`SELECT message FROM pgmq.a_%s ORDER BY msg_id ASC`, s.queueName)
	}

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("supabase queue: query dead letters: %w", err)
	}
	defer rows.Close()

	s.mu.Lock()
	known := make(map[string]queue.Job, len(s.deadLettersByID))
	for id, j := range s.deadLettersByID {
		known[id] = j.Clone()
	}
	s.mu.Unlock()

	var out []queue.Job
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("supabase queue: scan dead letter: %w", err)
		}
		var job queue.Job
		if err := json.Unmarshal(raw, &job); err != nil {
			return nil, fmt.Errorf("supabase queue: decode dead letter: %w", err)
		}
		if enriched, ok := known[job.ID]; ok {
			if enriched.LastError != "" {
				job.LastError = enriched.LastError
			}
			if enriched.Attempts > job.Attempts {
				job.Attempts = enriched.Attempts
			}
		}
		out = append(out, job.Clone())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("supabase queue: iterate dead letters: %w", err)
	}
	return out, nil
}
