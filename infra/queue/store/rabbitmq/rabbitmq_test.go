package rabbitmq_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	"github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq"
	amqp091 "github.com/rabbitmq/amqp091-go"
)

type fakeExchange struct {
	name    string
	kind    string
	durable bool
}

type fakeQueue struct {
	name    string
	durable bool
	args    amqp091.Table
	msgs    []fakeMessage
}

type fakeBinding struct {
	queue    string
	key      string
	exchange string
}

type fakeMessage struct {
	pub       amqp091.Publishing
	expiresAt time.Time
	hasExpiry bool
}

type unackedDelivery struct {
	queueName string
	msg       fakeMessage
}

// fakeChannel is an in-memory AMQP 0-9-1 broker channel for deterministic
// offline testing, supporting direct exchanges, bindings, per-message TTL
// expiration with dead-letter routing, and manual Ack/Nack.
type fakeChannel struct {
	mu        sync.Mutex
	now       func() time.Time
	exchanges map[string]fakeExchange
	queues    map[string]*fakeQueue
	bindings  map[string][]fakeBinding // key: exchange + "\x00" + routingKey
	unacked   map[uint64]unackedDelivery
	nextTag   uint64
	ackedTags []uint64
	published []publishedRecord
	closed    bool
}

type publishedRecord struct {
	exchange string
	key      string
	msg      amqp091.Publishing
}

func newFakeChannel(clock func() time.Time) *fakeChannel {
	if clock == nil {
		clock = time.Now
	}
	return &fakeChannel{
		now:       clock,
		exchanges: make(map[string]fakeExchange),
		queues:    make(map[string]*fakeQueue),
		bindings:  make(map[string][]fakeBinding),
		unacked:   make(map[uint64]unackedDelivery),
	}
}

func (f *fakeChannel) ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.exchanges[name] = fakeExchange{name: name, kind: kind, durable: durable}
	return nil
}

func (f *fakeChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	q, ok := f.queues[name]
	if !ok {
		copiedArgs := make(amqp091.Table, len(args))
		for k, v := range args {
			copiedArgs[k] = v
		}
		q = &fakeQueue{name: name, durable: durable, args: copiedArgs}
		f.queues[name] = q
	}
	return amqp091.Queue{Name: q.name, Messages: len(q.msgs)}, nil
}

func (f *fakeChannel) QueueBind(name, key, exchange string, noWait bool, args amqp091.Table) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	bk := exchange + "\x00" + key
	for _, b := range f.bindings[bk] {
		if b.queue == name {
			return nil
		}
	}
	f.bindings[bk] = append(f.bindings[bk], fakeBinding{
		queue:    name,
		key:      key,
		exchange: exchange,
	})
	return nil
}

func (f *fakeChannel) PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	f.published = append(f.published, publishedRecord{
		exchange: exchange,
		key:      key,
		msg:      msg,
	})

	fm := fakeMessage{pub: msg}
	if msg.Expiration != "" {
		ms, err := strconv.ParseInt(msg.Expiration, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid expiration %q: %w", msg.Expiration, err)
		}
		fm.hasExpiry = true
		fm.expiresAt = f.now().Add(time.Duration(ms) * time.Millisecond)
	}

	f.routeLocked(exchange, key, fm)
	f.processExpirationsLocked()
	return nil
}

func (f *fakeChannel) routeLocked(exchange, key string, fm fakeMessage) {
	bk := exchange + "\x00" + key
	for _, b := range f.bindings[bk] {
		if q, ok := f.queues[b.queue]; ok {
			q.msgs = append(q.msgs, fm)
		}
	}
}

func (f *fakeChannel) processExpirationsLocked() {
	now := f.now()
	for _, q := range f.queues {
		dlx, _ := q.args["x-dead-letter-exchange"].(string)
		dlrk, _ := q.args["x-dead-letter-routing-key"].(string)
		if dlx == "" || len(q.msgs) == 0 {
			continue
		}

		remaining := q.msgs[:0]
		var expired []fakeMessage
		for _, m := range q.msgs {
			if m.hasExpiry && !m.expiresAt.After(now) {
				expired = append(expired, m)
			} else {
				remaining = append(remaining, m)
			}
		}
		q.msgs = remaining

		for _, m := range expired {
			m.hasExpiry = false
			m.expiresAt = time.Time{}
			m.pub.Expiration = ""
			f.routeLocked(dlx, dlrk, m)
		}
	}
}

func (f *fakeChannel) Get(queueName string, autoAck bool) (amqp091.Delivery, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.processExpirationsLocked()

	q, ok := f.queues[queueName]
	if !ok {
		return amqp091.Delivery{}, false, fmt.Errorf("queue %q not declared", queueName)
	}
	if len(q.msgs) == 0 {
		return amqp091.Delivery{}, false, nil
	}

	fm := q.msgs[0]
	q.msgs = q.msgs[1:]

	f.nextTag++
	tag := f.nextTag

	if !autoAck {
		f.unacked[tag] = unackedDelivery{queueName: queueName, msg: fm}
	}

	return amqp091.Delivery{
		DeliveryTag:  tag,
		ContentType:  fm.pub.ContentType,
		DeliveryMode: fm.pub.DeliveryMode,
		MessageId:    fm.pub.MessageId,
		Type:         fm.pub.Type,
		Timestamp:    fm.pub.Timestamp,
		Body:         fm.pub.Body,
	}, true, nil
}

func (f *fakeChannel) Ack(tag uint64, multiple bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, ok := f.unacked[tag]; !ok {
		return fmt.Errorf("unknown delivery tag %d", tag)
	}
	delete(f.unacked, tag)
	f.ackedTags = append(f.ackedTags, tag)
	return nil
}

func (f *fakeChannel) Nack(tag uint64, multiple, requeue bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	u, ok := f.unacked[tag]
	if !ok {
		return fmt.Errorf("unknown delivery tag %d", tag)
	}
	delete(f.unacked, tag)

	q, exists := f.queues[u.queueName]
	if !exists {
		return nil
	}

	if requeue {
		q.msgs = append([]fakeMessage{u.msg}, q.msgs...)
		return nil
	}

	dlx, _ := q.args["x-dead-letter-exchange"].(string)
	dlrk, _ := q.args["x-dead-letter-routing-key"].(string)
	if dlx != "" {
		f.routeLocked(dlx, dlrk, u.msg)
	}
	return nil
}

func (f *fakeChannel) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func TestNewAndOptions(t *testing.T) {
	if _, err := rabbitmq.New(nil); !errors.Is(err, rabbitmq.ErrNilChannel) {
		t.Fatalf("expected ErrNilChannel, got %v", err)
	}
	if ch := rabbitmq.NewAMQPChannel(nil); ch != nil {
		t.Fatalf("expected nil Channel for nil *amqp091.Channel, got %v", ch)
	}
	if _, _, err := rabbitmq.Dial("   "); !errors.Is(err, rabbitmq.ErrEmptyURL) {
		t.Fatalf("expected ErrEmptyURL, got %v", err)
	}
}

func TestEnsureTopology(t *testing.T) {
	ch := newFakeChannel(nil)
	store, err := rabbitmq.New(
		ch,
		rabbitmq.WithExchange("custom.ex"),
		rabbitmq.WithQueueName("custom.main"),
		rabbitmq.WithDeadLetterQueue("custom.dlq"),
		rabbitmq.WithRetryQueue("custom.retry"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := store.EnsureTopology(t.Context()); err != nil {
		t.Fatalf("EnsureTopology: %v", err)
	}

	ex, ok := ch.exchanges["custom.ex"]
	if !ok || ex.kind != "direct" || !ex.durable {
		t.Fatalf("unexpected exchange declaration: %+v (ok=%v)", ex, ok)
	}

	mainQ, ok := ch.queues["custom.main"]
	if !ok || !mainQ.durable {
		t.Fatalf("main queue not declared properly: %+v", mainQ)
	}
	if mainQ.args["x-dead-letter-exchange"] != "custom.ex" || mainQ.args["x-dead-letter-routing-key"] != "custom.dlq" {
		t.Fatalf("unexpected main queue DLX args: %+v", mainQ.args)
	}

	retryQ, ok := ch.queues["custom.retry"]
	if !ok || !retryQ.durable {
		t.Fatalf("retry queue not declared properly: %+v", retryQ)
	}
	if retryQ.args["x-dead-letter-exchange"] != "custom.ex" || retryQ.args["x-dead-letter-routing-key"] != "custom.main" {
		t.Fatalf("unexpected retry queue DLX args: %+v", retryQ.args)
	}

	if _, ok := ch.queues["custom.dlq"]; !ok {
		t.Fatalf("dlq not declared")
	}

	for _, rk := range []string{"custom.main", "custom.retry", "custom.dlq"} {
		if len(ch.bindings["custom.ex\x00"+rk]) != 1 {
			t.Fatalf("expected binding for routing key %q", rk)
		}
	}
}

func TestEnqueueImmediateAndScheduled(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	ch := newFakeChannel(clock)
	store, err := rabbitmq.New(
		ch,
		rabbitmq.WithClock(clock),
		rabbitmq.WithDefaultMaxAttempts(4),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := store.EnsureTopology(t.Context()); err != nil {
		t.Fatalf("EnsureTopology: %v", err)
	}

	// Invalid job
	if _, err := store.Enqueue(t.Context(), queue.Job{}); !errors.Is(err, queue.ErrInvalidJob) {
		t.Fatalf("expected ErrInvalidJob, got %v", err)
	}

	// Immediate job
	imm, err := store.Enqueue(t.Context(), queue.Job{
		Type:     "email.send",
		TenantID: "acme",
		Payload:  json.RawMessage(`{"to":"ana@acme.com"}`),
	})
	if err != nil {
		t.Fatalf("Enqueue immediate: %v", err)
	}
	if imm.ID == "" || imm.MaxAttempts != 4 {
		t.Fatalf("unexpected defaults: %+v", imm)
	}
	if len(ch.published) != 1 || ch.published[0].key != rabbitmq.DefaultQueueName {
		t.Fatalf("expected immediate publish to main queue, got %+v", ch.published)
	}
	if ch.published[0].msg.DeliveryMode != amqp091.Persistent {
		t.Fatalf("expected Persistent delivery mode, got %d", ch.published[0].msg.DeliveryMode)
	}
	if ch.published[0].msg.Expiration != "" {
		t.Fatalf("expected empty Expiration for immediate job, got %q", ch.published[0].msg.Expiration)
	}

	// Scheduled job in the future
	sched, err := store.Enqueue(t.Context(), queue.Job{
		ID:    "job_delayed",
		Type:  "invoice.sync",
		RunAt: now.Add(5 * time.Second),
	})
	if err != nil {
		t.Fatalf("Enqueue scheduled: %v", err)
	}
	if len(ch.published) != 2 || ch.published[1].key != rabbitmq.DefaultRetryQueue {
		t.Fatalf("expected scheduled publish to retry queue, got %+v", ch.published[1])
	}
	if ch.published[1].msg.Expiration != "5000" {
		t.Fatalf("expected Expiration 5000, got %q", ch.published[1].msg.Expiration)
	}

	// Dequeue immediate job first
	got, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue immediate: %v", err)
	}
	if got.ID != imm.ID || got.Attempts != 1 {
		t.Fatalf("unexpected dequeued job: %+v", got)
	}
	if err := store.Ack(t.Context(), got.ID); err != nil {
		t.Fatalf("Ack: %v", err)
	}

	// Scheduled job is not yet due
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before scheduled RunAt, got %v", err)
	}

	// Advance clock by 5s -> retry queue TTL expires and routes to main queue
	now = now.Add(5 * time.Second)
	gotSched, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue scheduled: %v", err)
	}
	if gotSched.ID != sched.ID || gotSched.Attempts != 1 {
		t.Fatalf("unexpected scheduled job: %+v", gotSched)
	}
	if err := store.Ack(t.Context(), gotSched.ID); err != nil {
		t.Fatalf("Ack scheduled: %v", err)
	}
}

func TestAckNackNotFound(t *testing.T) {
	ch := newFakeChannel(nil)
	store, err := rabbitmq.New(ch)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := store.EnsureTopology(t.Context()); err != nil {
		t.Fatalf("EnsureTopology: %v", err)
	}

	if err := store.Ack(t.Context(), "missing"); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound on Ack, got %v", err)
	}
	if err := store.Nack(t.Context(), "missing", time.Now(), errors.New("boom")); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound on Nack, got %v", err)
	}
}

func TestNackRetryAndDeadLetters(t *testing.T) {
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	ch := newFakeChannel(clock)
	store, err := rabbitmq.New(ch, rabbitmq.WithClock(clock))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := store.EnsureTopology(t.Context()); err != nil {
		t.Fatalf("EnsureTopology: %v", err)
	}

	job, err := store.Enqueue(t.Context(), queue.Job{
		ID:          "job_retry_dlq",
		Type:        "webhook.deliver",
		MaxAttempts: 2,
	})
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	// Attempt 1 -> fail and reschedule +2s
	claimed1, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue attempt 1: %v", err)
	}
	if claimed1.Attempts != 1 || store.InFlight() != 1 {
		t.Fatalf("unexpected attempt 1 state: attempts=%d inflight=%d", claimed1.Attempts, store.InFlight())
	}
	if err := store.Nack(t.Context(), job.ID, now.Add(2*time.Second), errors.New("timeout")); err != nil {
		t.Fatalf("Nack attempt 1: %v", err)
	}
	if store.InFlight() != 0 {
		t.Fatalf("expected 0 inflight after Nack, got %d", store.InFlight())
	}

	// Verify Expiration on retry publish
	lastPub := ch.published[len(ch.published)-1]
	if lastPub.key != rabbitmq.DefaultRetryQueue || lastPub.msg.Expiration != "2000" {
		t.Fatalf("expected retry publish with Expiration 2000, got key=%q exp=%q", lastPub.key, lastPub.msg.Expiration)
	}

	// Before 2s -> empty
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before retry TTL, got %v", err)
	}

	// Advance 2s -> Attempt 2
	now = now.Add(2 * time.Second)
	claimed2, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue attempt 2: %v", err)
	}
	if claimed2.Attempts != 2 || claimed2.LastError != "timeout" {
		t.Fatalf("unexpected attempt 2 job: %+v", claimed2)
	}

	// Fail attempt 2 -> exhausted -> DLQ
	if err := store.Nack(t.Context(), job.ID, now.Add(4*time.Second), errors.New("permanent failure")); err != nil {
		t.Fatalf("Nack attempt 2: %v", err)
	}

	// Inspect DeadLetters twice to verify non-destructive requeue
	for call := 1; call <= 2; call++ {
		dls, err := store.DeadLetters(t.Context())
		if err != nil {
			t.Fatalf("DeadLetters call %d: %v", call, err)
		}
		if len(dls) != 1 {
			t.Fatalf("DeadLetters call %d: expected 1 job, got %d", call, len(dls))
		}
		if dls[0].ID != job.ID || dls[0].LastError != "permanent failure" || dls[0].Attempts != 2 {
			t.Fatalf("DeadLetters call %d: unexpected job %+v", call, dls[0])
		}
	}
}

func TestDeadLettersOrderAndIsolationFromInFlight(t *testing.T) {
	ch := newFakeChannel(nil)
	store, err := rabbitmq.New(ch)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := store.EnsureTopology(t.Context()); err != nil {
		t.Fatalf("EnsureTopology: %v", err)
	}

	// Put two jobs directly into DLQ via ErrUnknownHandler
	for _, id := range []string{"dlq_1", "dlq_2"} {
		if _, err := store.Enqueue(t.Context(), queue.Job{ID: id, Type: "unknown.job", MaxAttempts: 5}); err != nil {
			t.Fatalf("Enqueue %s: %v", id, err)
		}
		got, err := store.Dequeue(t.Context())
		if err != nil {
			t.Fatalf("Dequeue %s: %v", id, err)
		}
		if err := store.Nack(t.Context(), got.ID, time.Time{}, queue.ErrUnknownHandler); err != nil {
			t.Fatalf("Nack %s: %v", id, err)
		}
	}

	// Keep one job in flight on main queue
	if _, err := store.Enqueue(t.Context(), queue.Job{ID: "active_1", Type: "email.send"}); err != nil {
		t.Fatalf("Enqueue active: %v", err)
	}
	active, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue active: %v", err)
	}

	// Inspect DLQ; must preserve order and NOT disturb active_1
	dls, err := store.DeadLetters(t.Context())
	if err != nil {
		t.Fatalf("DeadLetters: %v", err)
	}
	if len(dls) != 2 || dls[0].ID != "dlq_1" || dls[1].ID != "dlq_2" {
		t.Fatalf("unexpected DLQ order: %+v", dls)
	}

	// Ack active_1 must still succeed
	if err := store.Ack(t.Context(), active.ID); err != nil {
		t.Fatalf("Ack active after DeadLetters: %v", err)
	}
}

func TestMalformedDeliveryRejected(t *testing.T) {
	ch := newFakeChannel(nil)
	store, err := rabbitmq.New(ch)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := store.EnsureTopology(t.Context()); err != nil {
		t.Fatalf("EnsureTopology: %v", err)
	}

	err = ch.PublishWithContext(t.Context(), rabbitmq.DefaultExchange, rabbitmq.DefaultQueueName, false, false, amqp091.Publishing{
		Body: []byte(`{invalid-json`),
	})
	if err != nil {
		t.Fatalf("raw publish: %v", err)
	}

	if _, err := store.Dequeue(t.Context()); err == nil {
		t.Fatalf("expected error on malformed JSON delivery")
	}
	if len(ch.queues[rabbitmq.DefaultDeadLetterQueue].msgs) != 1 {
		t.Fatalf("expected malformed message dead-lettered to DLQ")
	}
}

func TestWorkerPoolIntegration(t *testing.T) {
	ch := newFakeChannel(time.Now)
	store, err := rabbitmq.New(ch)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := store.EnsureTopology(t.Context()); err != nil {
		t.Fatalf("EnsureTopology: %v", err)
	}

	var (
		completed atomic.Int32
		flakyTry  atomic.Int32
		dlqSeen   atomic.Int32
	)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	checkDone := func() {
		if completed.Load() == 4 && dlqSeen.Load() == 2 {
			cancel()
		}
	}

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(4),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithBaseBackoff(10*time.Millisecond),
		queue.WithOnComplete(func(job queue.Job) {
			completed.Add(1)
			checkDone()
		}),
		queue.WithOnError(func(job queue.Job, err error) {
			if errors.Is(err, queue.ErrUnknownHandler) || job.Attempts >= job.MaxAttempts {
				dlqSeen.Add(1)
				checkDone()
			}
		}),
	)

	if err := pool.Register("ok.job", func(ctx context.Context, job queue.Job) error {
		return nil
	}); err != nil {
		t.Fatalf("Register ok.job: %v", err)
	}
	if err := pool.Register("flaky.job", func(ctx context.Context, job queue.Job) error {
		if flakyTry.Add(1) == 1 {
			return errors.New("temporary glitch")
		}
		return nil
	}); err != nil {
		t.Fatalf("Register flaky.job: %v", err)
	}
	if err := pool.Register("always.fail", func(ctx context.Context, job queue.Job) error {
		return errors.New("hard error")
	}); err != nil {
		t.Fatalf("Register always.fail: %v", err)
	}

	// Enqueue 3 immediate ok jobs, 1 flaky job, 1 always-fail job, 1 unknown job
	for i := range 3 {
		if _, err := store.Enqueue(ctx, queue.Job{
			ID:   fmt.Sprintf("ok_%d", i),
			Type: "ok.job",
		}); err != nil {
			t.Fatalf("Enqueue ok_%d: %v", i, err)
		}
	}
	if _, err := store.Enqueue(ctx, queue.Job{ID: "flaky_1", Type: "flaky.job", MaxAttempts: 3}); err != nil {
		t.Fatalf("Enqueue flaky_1: %v", err)
	}
	if _, err := store.Enqueue(ctx, queue.Job{ID: "fail_1", Type: "always.fail", MaxAttempts: 2}); err != nil {
		t.Fatalf("Enqueue fail_1: %v", err)
	}
	if _, err := store.Enqueue(ctx, queue.Job{ID: "unknown_1", Type: "no.handler", MaxAttempts: 3}); err != nil {
		t.Fatalf("Enqueue unknown_1: %v", err)
	}

	if err := pool.Run(ctx); err != nil {
		t.Fatalf("WorkerPool.Run: %v", err)
	}

	if got := completed.Load(); got != 4 {
		t.Fatalf("expected 4 completed jobs, got %d", got)
	}
	if got := flakyTry.Load(); got != 2 {
		t.Fatalf("expected flaky job to run 2 times, got %d", got)
	}

	dls, err := store.DeadLetters(context.Background())
	if err != nil {
		t.Fatalf("DeadLetters: %v", err)
	}
	if len(dls) != 2 {
		t.Fatalf("expected 2 dead-letter jobs, got %d: %+v", len(dls), dls)
	}
}
