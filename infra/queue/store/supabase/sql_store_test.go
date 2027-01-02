package supabase

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

// inMemoryPGMQDriver implements database/sql/driver to simulate PostgreSQL + pgmq
// completely offline with zero CGO.
type inMemoryPGMQDriver struct {
	mu       sync.Mutex
	now      func() time.Time
	nextID   int64
	created  map[string]bool
	queues   map[string][]*fakePGMQMessage
	archives map[string][]*fakePGMQMessage
}

func newInMemoryPGMQDB(t *testing.T, now func() time.Time) (*sql.DB, *inMemoryPGMQDriver) {
	t.Helper()
	drv := &inMemoryPGMQDriver{
		now:      now,
		created:  make(map[string]bool),
		queues:   make(map[string][]*fakePGMQMessage),
		archives: make(map[string][]*fakePGMQMessage),
	}
	db := sql.OpenDB(&pgmqConnector{drv: drv})
	t.Cleanup(func() { _ = db.Close() })
	return db, drv
}

type pgmqConnector struct {
	drv *inMemoryPGMQDriver
}

func (c *pgmqConnector) Connect(_ context.Context) (driver.Conn, error) {
	return &pgmqConn{drv: c.drv}, nil
}

func (c *pgmqConnector) Driver() driver.Driver {
	return pgmqDriverStub{}
}

type pgmqDriverStub struct{}

func (pgmqDriverStub) Open(string) (driver.Conn, error) {
	return nil, errors.New("use sql.OpenDB")
}

type pgmqConn struct {
	drv *inMemoryPGMQDriver
}

func (c *pgmqConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not supported") }
func (c *pgmqConn) Close() error                        { return nil }
func (c *pgmqConn) Begin() (driver.Tx, error)           { return nil, errors.New("not supported") }

func (c *pgmqConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	q := strings.TrimSpace(query)
	if strings.HasPrefix(q, "SELECT pgmq.create(") {
		queueName := asString(args[0].Value)
		c.drv.mu.Lock()
		c.drv.created[queueName] = true
		c.drv.mu.Unlock()
		return driver.RowsAffected(1), nil
	}
	return nil, fmt.Errorf("unexpected ExecContext query: %s", q)
}

func (c *pgmqConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q := strings.TrimSpace(query)
	c.drv.mu.Lock()
	defer c.drv.mu.Unlock()

	switch {
	case strings.HasPrefix(q, "SELECT pgmq.send("):
		queueName := asString(args[0].Value)
		payload := asBytes(args[1].Value)
		delaySec := asInt64(args[2].Value)
		c.drv.nextID++
		id := c.drv.nextID
		now := c.drv.now().UTC()
		c.drv.queues[queueName] = append(c.drv.queues[queueName], &fakePGMQMessage{
			MsgID:      id,
			EnqueuedAt: now,
			VT:         now.Add(time.Duration(delaySec) * time.Second),
			Message:    append([]byte(nil), payload...),
		})
		return &memRows{cols: []string{"send"}, data: [][]driver.Value{{id}}}, nil

	case strings.Contains(q, "FROM pgmq.read("):
		queueName := asString(args[0].Value)
		vtSec := asInt64(args[1].Value)
		limit := int(asInt64(args[2].Value))
		now := c.drv.now().UTC()
		var rows [][]driver.Value
		for _, msg := range c.drv.queues[queueName] {
			if len(rows) >= limit {
				break
			}
			if !msg.VT.After(now) {
				msg.ReadCt++
				msg.VT = now.Add(time.Duration(vtSec) * time.Second)
				rows = append(rows, []driver.Value{
					msg.MsgID,
					msg.ReadCt,
					msg.EnqueuedAt,
					msg.VT,
					append([]byte(nil), msg.Message...),
				})
			}
		}
		return &memRows{
			cols: []string{"msg_id", "read_ct", "enqueued_at", "vt", "message"},
			data: rows,
		}, nil

	case strings.HasPrefix(q, "SELECT pgmq.delete("):
		queueName := asString(args[0].Value)
		msgID := asInt64(args[1].Value)
		deleted := c.drv.removeLocked(queueName, msgID) != nil
		return &memRows{cols: []string{"delete"}, data: [][]driver.Value{{deleted}}}, nil

	case strings.HasPrefix(q, "SELECT pgmq.archive("):
		queueName := asString(args[0].Value)
		msgID := asInt64(args[1].Value)
		msg := c.drv.removeLocked(queueName, msgID)
		archived := msg != nil
		if msg != nil {
			c.drv.archives[queueName] = append(c.drv.archives[queueName], msg)
		}
		return &memRows{cols: []string{"archive"}, data: [][]driver.Value{{archived}}}, nil

	case strings.HasPrefix(q, "SELECT message FROM pgmq.a_"):
		rest := strings.TrimPrefix(q, "SELECT message FROM pgmq.a_")
		queueName := strings.Fields(rest)[0]
		var rows [][]driver.Value
		for _, msg := range c.drv.archives[queueName] {
			rows = append(rows, []driver.Value{append([]byte(nil), msg.Message...)})
		}
		return &memRows{cols: []string{"message"}, data: rows}, nil

	case strings.HasPrefix(q, "SELECT message FROM pgmq.q_"):
		rest := strings.TrimPrefix(q, "SELECT message FROM pgmq.q_")
		queueName := strings.Fields(rest)[0]
		var rows [][]driver.Value
		for _, msg := range c.drv.queues[queueName] {
			rows = append(rows, []driver.Value{append([]byte(nil), msg.Message...)})
		}
		return &memRows{cols: []string{"message"}, data: rows}, nil
	}

	return nil, fmt.Errorf("unexpected QueryContext query: %s", q)
}

func (d *inMemoryPGMQDriver) removeLocked(queueName string, msgID int64) *fakePGMQMessage {
	list := d.queues[queueName]
	for i, m := range list {
		if m.MsgID == msgID {
			d.queues[queueName] = append(list[:i], list[i+1:]...)
			return m
		}
	}
	return nil
}

type memRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *memRows) Columns() []string { return r.cols }
func (r *memRows) Close() error      { return nil }
func (r *memRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return fmt.Sprint(x)
	}
}

func asBytes(v any) []byte {
	switch x := v.(type) {
	case []byte:
		return x
	case string:
		return []byte(x)
	default:
		return []byte(fmt.Sprint(x))
	}
}

func asInt64(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	default:
		return 0
	}
}

func TestNewSQLStoreValidation(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	db, _ := newInMemoryPGMQDB(t, time.Now)

	badNames := []string{
		"",
		"jobs; DROP TABLE users--",
		"jobs-hyphen",
		"jobs.dot",
		"jobs space",
		"jobs'quote",
	}
	for _, name := range badNames {
		if _, err := NewSQLStore(db, WithQueueName(name)); !errors.Is(err, ErrInvalidQueueName) {
			t.Fatalf("expected ErrInvalidQueueName for %q, got %v", name, err)
		}
	}

	if _, err := NewSQLStore(db, WithQueueName("valid_jobs"), WithDeadLetterQueue("bad;dlq")); !errors.Is(err, ErrInvalidQueueName) {
		t.Fatalf("expected ErrInvalidQueueName for invalid DLQ, got %v", err)
	}
}

func TestSQLStoreLifecycleAndArchiveDeadLetters(t *testing.T) {
	var mu sync.Mutex
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		mu.Lock()
		now = now.Add(d)
		mu.Unlock()
	}

	db, drv := newInMemoryPGMQDB(t, clock)
	store, err := NewSQLStore(
		db,
		WithQueueName("orders_queue"),
		WithVisibilityTimeout(20*time.Second),
		WithClock(clock),
	)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	if err := store.EnsureQueue(t.Context()); err != nil {
		t.Fatalf("EnsureQueue: %v", err)
	}
	drv.mu.Lock()
	created := drv.created["orders_queue"]
	drv.mu.Unlock()
	if !created {
		t.Fatal("expected orders_queue to be created by EnsureQueue")
	}

	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected queue.ErrEmpty, got %v", err)
	}

	// Enqueue + Dequeue + Ack.
	j1, err := store.Enqueue(t.Context(), queue.Job{
		Type:        "order.confirm",
		Payload:     json.RawMessage(`{"order_id":42}`),
		MaxAttempts: 2,
	})
	if err != nil {
		t.Fatalf("Enqueue j1: %v", err)
	}
	claimed, err := store.Dequeue(t.Context())
	if err != nil || claimed.ID != j1.ID || claimed.Attempts != 1 {
		t.Fatalf("Dequeue j1: job=%+v err=%v", claimed, err)
	}
	if err := store.Ack(t.Context(), j1.ID); err != nil {
		t.Fatalf("Ack j1: %v", err)
	}
	if err := store.Ack(t.Context(), j1.ID); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}

	// Enqueue + Retry + Exhaust -> Archive -> DeadLetters.
	j2, err := store.Enqueue(t.Context(), queue.Job{
		ID:          "order_fail",
		Type:        "order.sync",
		MaxAttempts: 2,
	})
	if err != nil {
		t.Fatalf("Enqueue j2: %v", err)
	}

	c1, err := store.Dequeue(t.Context())
	if err != nil || c1.Attempts != 1 {
		t.Fatalf("Dequeue j2 attempt 1: job=%+v err=%v", c1, err)
	}
	if err := store.Nack(t.Context(), j2.ID, clock().Add(10*time.Second), errors.New("erp offline")); err != nil {
		t.Fatalf("Nack 1: %v", err)
	}

	// Still delayed before 10s.
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before retryAt, got %v", err)
	}

	advance(10 * time.Second)
	c2, err := store.Dequeue(t.Context())
	if err != nil || c2.Attempts != 2 || c2.LastError != "erp offline" {
		t.Fatalf("Dequeue j2 attempt 2: job=%+v err=%v", c2, err)
	}
	if err := store.Nack(t.Context(), j2.ID, clock(), errors.New("permanent 422")); err != nil {
		t.Fatalf("Nack 2: %v", err)
	}

	dls, err := store.DeadLetters(t.Context())
	if err != nil {
		t.Fatalf("DeadLetters: %v", err)
	}
	if len(dls) != 1 || dls[0].ID != "order_fail" || dls[0].LastError != "permanent 422" || dls[0].Attempts != 2 {
		t.Fatalf("unexpected DeadLetters: %+v", dls)
	}
}

func TestSQLStoreDedicatedDLQAndWorkerPool(t *testing.T) {
	db, drv := newInMemoryPGMQDB(t, time.Now)
	store, err := NewSQLStore(
		db,
		WithQueueName("events_main"),
		WithDeadLetterQueue("events_main_dlq"),
		WithDefaultMaxAttempts(2),
	)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	if err := store.EnsureQueue(t.Context()); err != nil {
		t.Fatalf("EnsureQueue: %v", err)
	}
	drv.mu.Lock()
	bothCreated := drv.created["events_main"] && drv.created["events_main_dlq"]
	drv.mu.Unlock()
	if !bothCreated {
		t.Fatal("expected both main queue and DLQ to be created")
	}

	var doneCount atomic.Int32
	var dlqSeen atomic.Int32
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	checkStop := func() {
		if doneCount.Load() >= 1 && dlqSeen.Load() >= 1 {
			cancel()
		}
	}

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(2),
		queue.WithPollInterval(10*time.Millisecond),
		queue.WithBaseBackoff(10*time.Millisecond),
		queue.WithOnComplete(func(_ queue.Job) {
			doneCount.Add(1)
			checkStop()
		}),
		queue.WithOnError(func(_ queue.Job, err error) {
			if errors.Is(err, queue.ErrUnknownHandler) {
				dlqSeen.Add(1)
				checkStop()
			}
		}),
	)

	if err := pool.Register("webhook.deliver", func(_ context.Context, _ queue.Job) error {
		return nil
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if _, err := store.Enqueue(t.Context(), queue.Job{Type: "webhook.deliver"}); err != nil {
		t.Fatalf("Enqueue ok job: %v", err)
	}
	if _, err := store.Enqueue(t.Context(), queue.Job{ID: "bad_type_job", Type: "missing.handler"}); err != nil {
		t.Fatalf("Enqueue missing handler job: %v", err)
	}

	if err := pool.Run(ctx); err != nil {
		t.Fatalf("pool.Run: %v", err)
	}

	dls, err := store.DeadLetters(t.Context())
	if err != nil {
		t.Fatalf("DeadLetters: %v", err)
	}
	if len(dls) != 1 || dls[0].ID != "bad_type_job" {
		t.Fatalf("expected bad_type_job in DLQ, got %+v", dls)
	}
}
