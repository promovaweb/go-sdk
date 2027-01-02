package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	amqp091 "github.com/rabbitmq/amqp091-go"
)

const (
	// DefaultExchange is the default AMQP direct exchange name.
	DefaultExchange = "gosdk.jobs"

	// DefaultQueueName is the default main work queue name.
	DefaultQueueName = "gosdk.jobs.main"

	// DefaultDeadLetterQueue is the default dead-letter queue name.
	DefaultDeadLetterQueue = "gosdk.jobs.dlq"

	// DefaultRetryQueue is the default delayed retry queue name.
	DefaultRetryQueue = "gosdk.jobs.retry"

	defaultMaxAttempts = 3
)

var (
	// ErrNilChannel is returned by New when given a nil Channel.
	ErrNilChannel = errors.New("rabbitmq: nil channel")

	// ErrEmptyURL is returned by Dial when the AMQP URL is empty.
	ErrEmptyURL = errors.New("rabbitmq: url is required")
)

// Option configures a Store.
type Option func(*Store)

// WithExchange sets the AMQP direct exchange name (default "gosdk.jobs").
func WithExchange(name string) Option {
	return func(s *Store) {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			s.exchange = trimmed
		}
	}
}

// WithQueueName sets the main queue name (default "gosdk.jobs.main").
func WithQueueName(name string) Option {
	return func(s *Store) {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			s.queueName = trimmed
		}
	}
}

// WithDeadLetterQueue sets the dead-letter queue name (default "gosdk.jobs.dlq").
func WithDeadLetterQueue(name string) Option {
	return func(s *Store) {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			s.dlqName = trimmed
		}
	}
}

// WithRetryQueue sets the retry queue name (default "gosdk.jobs.retry").
func WithRetryQueue(name string) Option {
	return func(s *Store) {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			s.retryQueue = trimmed
		}
	}
}

// WithClock overrides the clock function used for timestamps and retry TTL calculation.
func WithClock(fn func() time.Time) Option {
	return func(s *Store) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithDefaultMaxAttempts sets the default MaxAttempts applied when Enqueue
// receives a job with MaxAttempts == 0 (default 3).
func WithDefaultMaxAttempts(n int) Option {
	return func(s *Store) {
		if n > 0 {
			s.defaultMaxAttempts = n
		}
	}
}

type inflightEntry struct {
	job         queue.Job
	deliveryTag uint64
}

// Store implements queue.Queue backed by RabbitMQ (AMQP 0-9-1).
// All operations serialize access to the underlying AMQP Channel so a single
// Store instance is safe for concurrent use by queue.WorkerPool.
type Store struct {
	ch                 Channel
	exchange           string
	queueName          string
	dlqName            string
	retryQueue         string
	now                func() time.Time
	defaultMaxAttempts int

	mu       sync.Mutex
	seq      uint64
	inflight map[string]inflightEntry
}

var _ queue.Queue = (*Store)(nil)

// New creates a new RabbitMQ-backed queue Store using ch and the provided options.
func New(ch Channel, opts ...Option) (*Store, error) {
	if ch == nil {
		return nil, ErrNilChannel
	}

	s := &Store{
		ch:                 ch,
		exchange:           DefaultExchange,
		queueName:          DefaultQueueName,
		dlqName:            DefaultDeadLetterQueue,
		retryQueue:         DefaultRetryQueue,
		now:                time.Now,
		defaultMaxAttempts: defaultMaxAttempts,
		inflight:           make(map[string]inflightEntry),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

// EnsureTopology declares the direct exchange, the dead-letter queue, the main
// queue (with x-dead-letter-exchange pointing to the DLQ), the retry queue
// (with x-dead-letter-exchange routing expired messages back to the main queue),
// and all corresponding bindings.
func (s *Store) EnsureTopology(ctx context.Context) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.ch.ExchangeDeclare(s.exchange, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("rabbitmq: declare exchange %q: %w", s.exchange, err)
	}

	if _, err := s.ch.QueueDeclare(s.dlqName, true, false, false, false, nil); err != nil {
		return fmt.Errorf("rabbitmq: declare dlq %q: %w", s.dlqName, err)
	}
	if err := s.ch.QueueBind(s.dlqName, s.dlqName, s.exchange, false, nil); err != nil {
		return fmt.Errorf("rabbitmq: bind dlq %q: %w", s.dlqName, err)
	}

	mainArgs := amqp091.Table{
		"x-dead-letter-exchange":    s.exchange,
		"x-dead-letter-routing-key": s.dlqName,
	}
	if _, err := s.ch.QueueDeclare(s.queueName, true, false, false, false, mainArgs); err != nil {
		return fmt.Errorf("rabbitmq: declare main queue %q: %w", s.queueName, err)
	}
	if err := s.ch.QueueBind(s.queueName, s.queueName, s.exchange, false, nil); err != nil {
		return fmt.Errorf("rabbitmq: bind main queue %q: %w", s.queueName, err)
	}

	retryArgs := amqp091.Table{
		"x-dead-letter-exchange":    s.exchange,
		"x-dead-letter-routing-key": s.queueName,
	}
	if _, err := s.ch.QueueDeclare(s.retryQueue, true, false, false, false, retryArgs); err != nil {
		return fmt.Errorf("rabbitmq: declare retry queue %q: %w", s.retryQueue, err)
	}
	if err := s.ch.QueueBind(s.retryQueue, s.retryQueue, s.exchange, false, nil); err != nil {
		return fmt.Errorf("rabbitmq: bind retry queue %q: %w", s.retryQueue, err)
	}

	return nil
}

// Enqueue validates the job, applies default fields, and publishes it as a
// persistent JSON message. If job.RunAt is in the future relative to the store
// clock, the message is routed to the retry queue with per-message Expiration.
func (s *Store) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return queue.Job{}, err
	}

	cloned := job.Clone()
	cloned.Type = strings.TrimSpace(cloned.Type)
	if err := cloned.Validate(); err != nil {
		return queue.Job{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	if strings.TrimSpace(cloned.ID) == "" {
		s.seq++
		cloned.ID = fmt.Sprintf("job_%d", s.seq)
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

	body, err := json.Marshal(cloned)
	if err != nil {
		return queue.Job{}, fmt.Errorf("rabbitmq: marshal job %q: %w", cloned.ID, err)
	}

	pub := amqp091.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp091.Persistent,
		MessageId:    cloned.ID,
		Type:         cloned.Type,
		Timestamp:    now,
		Body:         body,
	}

	routingKey := s.queueName
	if cloned.RunAt.After(now) {
		routingKey = s.retryQueue
		pub.Expiration = formatExpiration(cloned.RunAt.Sub(now))
	}

	if err := s.ch.PublishWithContext(ctx, s.exchange, routingKey, false, false, pub); err != nil {
		return queue.Job{}, fmt.Errorf("rabbitmq: publish job %q: %w", cloned.ID, err)
	}

	return cloned.Clone(), nil
}

// Dequeue fetches a single message from the main queue with manual acknowledgement,
// increments Attempts, tracks its delivery tag in-flight, and returns the job.
// Returns (nil, queue.ErrEmpty) when no message is available.
func (s *Store) Dequeue(ctx context.Context) (*queue.Job, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delivery, ok, err := s.ch.Get(s.queueName, false)
	if err != nil {
		return nil, fmt.Errorf("rabbitmq: get from %q: %w", s.queueName, err)
	}
	if !ok {
		return nil, queue.ErrEmpty
	}

	var job queue.Job
	if err := json.Unmarshal(delivery.Body, &job); err != nil {
		_ = s.ch.Nack(delivery.DeliveryTag, false, false)
		return nil, fmt.Errorf("rabbitmq: unmarshal delivery %d: %w", delivery.DeliveryTag, err)
	}

	job.Attempts++
	s.inflight[job.ID] = inflightEntry{
		job:         job.Clone(),
		deliveryTag: delivery.DeliveryTag,
	}

	out := job.Clone()
	return &out, nil
}

// Ack acknowledges an in-flight job on the AMQP channel and removes it from tracking.
func (s *Store) Ack(ctx context.Context, jobID string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.inflight[jobID]
	if !ok {
		return fmt.Errorf("%w: %s", queue.ErrJobNotFound, jobID)
	}

	if err := s.ch.Ack(entry.deliveryTag, false); err != nil {
		return fmt.Errorf("rabbitmq: ack job %q: %w", jobID, err)
	}
	delete(s.inflight, jobID)
	return nil
}

// Nack handles a failed in-flight job. When Attempts has reached MaxAttempts
// (or cause wraps queue.ErrUnknownHandler), the updated job is published to
// the dead-letter queue; otherwise it is published to the retry queue with an
// Expiration computed from retryAt - now. The original delivery is acknowledged
// only after the replacement message is published.
func (s *Store) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.inflight[jobID]
	if !ok {
		return fmt.Errorf("%w: %s", queue.ErrJobNotFound, jobID)
	}

	now := s.now()
	job := entry.job.Clone()
	if cause != nil {
		job.LastError = cause.Error()
	}

	sendToDLQ := job.Attempts >= job.MaxAttempts || errors.Is(cause, queue.ErrUnknownHandler)
	if !sendToDLQ {
		if retryAt.IsZero() {
			retryAt = now
		}
		job.RunAt = retryAt
	}

	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("rabbitmq: marshal job %q: %w", jobID, err)
	}

	pub := amqp091.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp091.Persistent,
		MessageId:    job.ID,
		Type:         job.Type,
		Timestamp:    now,
		Body:         body,
	}

	routingKey := s.dlqName
	if !sendToDLQ {
		routingKey = s.retryQueue
		pub.Expiration = formatExpiration(job.RunAt.Sub(now))
	}

	if err := s.ch.PublishWithContext(ctx, s.exchange, routingKey, false, false, pub); err != nil {
		return fmt.Errorf("rabbitmq: republish job %q to %q: %w", jobID, routingKey, err)
	}

	if err := s.ch.Ack(entry.deliveryTag, false); err != nil {
		return fmt.Errorf("rabbitmq: ack original delivery for job %q: %w", jobID, err)
	}
	delete(s.inflight, jobID)
	return nil
}

// DeadLetters inspects all messages currently sitting in the dead-letter queue
// and safely requeues them (via individual Nack with requeue=true) so no
// dead-lettered jobs are lost.
func (s *Store) DeadLetters(ctx context.Context) ([]queue.Job, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var (
		jobs []queue.Job
		tags []uint64
	)

	requeueAll := func() error {
		var errs []error
		for i := len(tags) - 1; i >= 0; i-- {
			if err := s.ch.Nack(tags[i], false, true); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}

	for {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				_ = requeueAll()
				return nil, err
			}
		}

		delivery, ok, err := s.ch.Get(s.dlqName, false)
		if err != nil {
			_ = requeueAll()
			return nil, fmt.Errorf("rabbitmq: get from dlq %q: %w", s.dlqName, err)
		}
		if !ok {
			break
		}

		tags = append(tags, delivery.DeliveryTag)

		var job queue.Job
		if err := json.Unmarshal(delivery.Body, &job); err != nil {
			_ = requeueAll()
			return nil, fmt.Errorf("rabbitmq: unmarshal dlq delivery %d: %w", delivery.DeliveryTag, err)
		}
		jobs = append(jobs, job.Clone())
	}

	if err := requeueAll(); err != nil {
		return nil, fmt.Errorf("rabbitmq: requeue dlq deliveries: %w", err)
	}

	return jobs, nil
}

// InFlight returns the number of jobs currently claimed and awaiting Ack or Nack.
func (s *Store) InFlight() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.inflight)
}

func formatExpiration(d time.Duration) string {
	if d <= 0 {
		return "0"
	}
	ms := d.Milliseconds()
	if ms == 0 {
		ms = 1
	}
	return strconv.FormatInt(ms, 10)
}
