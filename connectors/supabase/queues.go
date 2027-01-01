package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

// pgmqPublicProfile is the PostgreSQL schema exposed by Supabase Queues via
// PostgREST when "Expose Queues via PostgREST" is enabled on the project.
const pgmqPublicProfile = "pgmq_public"

// QueueMessage represents a message returned by pgmq_public.read or
// pgmq_public.pop, with its payload decoded into T.
//
// Consumers must be prepared for duplicate delivery (at-least-once semantics)
// when using [ReadQueueMessages] or [QueuesClient.Read]: if processing takes
// longer than the visibility timeout (VT), the message becomes visible again
// and ReadCt increments on the next read.
type QueueMessage[T any] struct {
	// MsgID is the unique monotonically increasing message identifier.
	MsgID int64 `json:"msg_id"`
	// ReadCt is the number of times this message has been read.
	ReadCt int64 `json:"read_ct"`
	// EnqueuedAt is the timestamp when the message was enqueued.
	EnqueuedAt time.Time `json:"enqueued_at"`
	// VT is the visibility timeout timestamp until which the message is hidden
	// from other consumers.
	VT time.Time `json:"vt"`
	// Message is the typed JSON payload stored in the queue.
	Message T `json:"message"`
	// Extra preserves unknown JSON fields returned by PostgREST across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes QueueMessage while preserving unknown fields in Extra.
func (m *QueueMessage[T]) UnmarshalJSON(data []byte) error {
	type alias QueueMessage[T]
	var a alias
	if err := unmarshalWithExtra(data, &a, &m.Extra); err != nil {
		return err
	}
	extra := m.Extra
	*m = QueueMessage[T](a)
	m.Extra = extra
	return nil
}

// MarshalJSON encodes QueueMessage merged with any unknown fields in Extra.
func (m QueueMessage[T]) MarshalJSON() ([]byte, error) {
	type alias QueueMessage[T]
	return marshalWithExtra(alias(m), m.Extra)
}

// pgmqSendRequest is the RPC body for pgmq_public.send.
type pgmqSendRequest struct {
	// QueueName is the target queue name.
	QueueName string `json:"queue_name"`
	// Message is the JSON-serializable payload.
	Message any `json:"message"`
	// SleepSeconds is the optional initial visibility delay in seconds.
	SleepSeconds int `json:"sleep_seconds"`
}

// pgmqSendBatchRequest is the RPC body for pgmq_public.send_batch.
type pgmqSendBatchRequest struct {
	// QueueName is the target queue name.
	QueueName string `json:"queue_name"`
	// Messages is the slice of JSON-serializable payloads.
	Messages any `json:"messages"`
	// SleepSeconds is the optional initial visibility delay in seconds.
	SleepSeconds int `json:"sleep_seconds"`
}

// pgmqReadRequest is the RPC body for pgmq_public.read.
type pgmqReadRequest struct {
	// QueueName is the source queue name.
	QueueName string `json:"queue_name"`
	// SleepSeconds is the visibility timeout in seconds during which read
	// messages are hidden from other consumers.
	SleepSeconds int `json:"sleep_seconds"`
	// N is the maximum number of messages to read.
	N int `json:"n"`
}

// pgmqPopRequest is the RPC body for pgmq_public.pop.
type pgmqPopRequest struct {
	// QueueName is the source queue name.
	QueueName string `json:"queue_name"`
}

// pgmqMessageIDRequest is the RPC body for pgmq_public.archive and pgmq_public.delete.
type pgmqMessageIDRequest struct {
	// QueueName is the target queue name.
	QueueName string `json:"queue_name"`
	// MessageID is the identifier of the message to archive or delete.
	MessageID int64 `json:"message_id"`
}

// pgmqHeaders returns the PostgREST profile headers required for pgmq_public RPC calls.
func pgmqHeaders() http.Header {
	h := make(http.Header, 2)
	h.Set("Content-Profile", pgmqPublicProfile)
	h.Set("Accept-Profile", pgmqPublicProfile)
	return h
}

// validateQueueName validates that queueName is non-empty.
func validateQueueName(queueName string) error {
	if strings.TrimSpace(queueName) == "" {
		return errors.New("supabase: queue name must not be empty")
	}
	return nil
}

// Send enqueues a single message into queueName via POST /rest/v1/rpc/send and
// returns the assigned message ID. sleepSeconds delays visibility before the
// message can be read (0 makes it immediately visible).
//
// Send is never retried automatically after failure because retrying could
// enqueue duplicate messages.
func (q *QueuesClient) Send(ctx context.Context, queueName string, message any, sleepSeconds int) (int64, *Response, error) {
	return SendQueueMessage(ctx, q, queueName, message, sleepSeconds)
}

// SendQueueMessage enqueues a typed message of type T into queueName via
// POST /rest/v1/rpc/send and returns the assigned message ID.
//
// SendQueueMessage is never retried automatically after failure because
// retrying could enqueue duplicate messages.
func SendQueueMessage[T any](ctx context.Context, q *QueuesClient, queueName string, message T, sleepSeconds int) (int64, *Response, error) {
	if q == nil {
		return 0, nil, errors.New("supabase: queues client must not be nil")
	}
	if err := validateQueueName(queueName); err != nil {
		return 0, nil, err
	}
	if sleepSeconds < 0 {
		return 0, nil, errors.New("supabase: sleep seconds must be non-negative")
	}
	var msgID int64
	resp, err := q.tr.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"rest", "v1", "rpc", "send"},
		headers:       pgmqHeaders(),
		body:          pgmqSendRequest{QueueName: queueName, Message: message, SleepSeconds: sleepSeconds},
		sideEffecting: true,
	}, &msgID)
	if err != nil {
		return 0, resp, err
	}
	return msgID, resp, nil
}

// SendBatch enqueues multiple messages into queueName via
// POST /rest/v1/rpc/send_batch and returns their assigned message IDs.
//
// SendBatch is never retried automatically after failure because retrying
// could enqueue duplicate messages.
func (q *QueuesClient) SendBatch(ctx context.Context, queueName string, messages []any, sleepSeconds int) ([]int64, *Response, error) {
	return SendQueueBatch(ctx, q, queueName, messages, sleepSeconds)
}

// SendQueueBatch enqueues a batch of typed messages of type T into queueName
// via POST /rest/v1/rpc/send_batch and returns their assigned message IDs.
//
// SendQueueBatch is never retried automatically after failure because retrying
// could enqueue duplicate messages.
func SendQueueBatch[T any](ctx context.Context, q *QueuesClient, queueName string, messages []T, sleepSeconds int) ([]int64, *Response, error) {
	if q == nil {
		return nil, nil, errors.New("supabase: queues client must not be nil")
	}
	if err := validateQueueName(queueName); err != nil {
		return nil, nil, err
	}
	if len(messages) == 0 {
		return nil, nil, errors.New("supabase: messages batch must not be empty")
	}
	if sleepSeconds < 0 {
		return nil, nil, errors.New("supabase: sleep seconds must be non-negative")
	}
	var ids []int64
	resp, err := q.tr.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"rest", "v1", "rpc", "send_batch"},
		headers:       pgmqHeaders(),
		body:          pgmqSendBatchRequest{QueueName: queueName, Messages: messages, SleepSeconds: sleepSeconds},
		sideEffecting: true,
	}, &ids)
	if err != nil {
		return nil, resp, err
	}
	return ids, resp, nil
}

// Read reads up to qty messages from queueName via POST /rest/v1/rpc/read and
// hides them from other consumers for vtSeconds seconds (visibility timeout).
//
// Read is never retried automatically because each call mutates queue state by
// hiding returned messages and incrementing read_ct.
func (q *QueuesClient) Read(ctx context.Context, queueName string, vtSeconds int, qty int) ([]QueueMessage[json.RawMessage], *Response, error) {
	return ReadQueueMessages[json.RawMessage](ctx, q, queueName, vtSeconds, qty)
}

// ReadQueueMessages reads up to qty typed messages from queueName via
// POST /rest/v1/rpc/read, hiding them from other consumers for vtSeconds
// seconds (visibility timeout).
//
// ReadQueueMessages is never retried automatically because each call hides
// messages and increments read_ct. If a worker fails to call Archive or Delete
// before vtSeconds elapses, the message becomes visible again (at-least-once
// delivery).
func ReadQueueMessages[T any](ctx context.Context, q *QueuesClient, queueName string, vtSeconds int, qty int) ([]QueueMessage[T], *Response, error) {
	if q == nil {
		return nil, nil, errors.New("supabase: queues client must not be nil")
	}
	if err := validateQueueName(queueName); err != nil {
		return nil, nil, err
	}
	if vtSeconds < 0 {
		return nil, nil, errors.New("supabase: visibility timeout must be non-negative")
	}
	if qty < 1 {
		return nil, nil, errors.New("supabase: quantity must be at least 1")
	}
	var msgs []QueueMessage[T]
	resp, err := q.tr.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"rest", "v1", "rpc", "read"},
		headers:       pgmqHeaders(),
		body:          pgmqReadRequest{QueueName: queueName, SleepSeconds: vtSeconds, N: qty},
		sideEffecting: true,
	}, &msgs)
	if err != nil {
		return nil, resp, err
	}
	return msgs, resp, nil
}

// Pop reads and immediately deletes the next available message from queueName
// via POST /rest/v1/rpc/pop (at-most-once delivery). It returns (nil, resp, nil)
// when the queue is empty.
//
// Warning: Pop permanently removes the message on read and is never retried
// automatically.
func (q *QueuesClient) Pop(ctx context.Context, queueName string) (*QueueMessage[json.RawMessage], *Response, error) {
	return PopQueueMessage[json.RawMessage](ctx, q, queueName)
}

// PopQueueMessage reads and immediately deletes the next available typed
// message from queueName via POST /rest/v1/rpc/pop (at-most-once delivery). It
// returns (nil, resp, nil) when the queue is empty.
//
// Warning: PopQueueMessage permanently removes the message on read and is never
// retried automatically.
func PopQueueMessage[T any](ctx context.Context, q *QueuesClient, queueName string) (*QueueMessage[T], *Response, error) {
	if q == nil {
		return nil, nil, errors.New("supabase: queues client must not be nil")
	}
	if err := validateQueueName(queueName); err != nil {
		return nil, nil, err
	}
	var msgs []QueueMessage[T]
	resp, err := q.tr.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"rest", "v1", "rpc", "pop"},
		headers:       pgmqHeaders(),
		body:          pgmqPopRequest{QueueName: queueName},
		sideEffecting: true,
	}, &msgs)
	if err != nil {
		return nil, resp, err
	}
	if len(msgs) == 0 {
		return nil, resp, nil
	}
	return &msgs[0], resp, nil
}

// Archive moves messageID from queueName into its archive table via
// POST /rest/v1/rpc/archive and reports whether a message was archived.
//
// Archive is a write operation and is never retried automatically.
func (q *QueuesClient) Archive(ctx context.Context, queueName string, messageID int64) (bool, *Response, error) {
	if err := validateQueueName(queueName); err != nil {
		return false, nil, err
	}
	if messageID <= 0 {
		return false, nil, errors.New("supabase: message id must be positive")
	}
	var archived bool
	resp, err := q.tr.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"rest", "v1", "rpc", "archive"},
		headers:       pgmqHeaders(),
		body:          pgmqMessageIDRequest{QueueName: queueName, MessageID: messageID},
		sideEffecting: true,
	}, &archived)
	if err != nil {
		return false, resp, err
	}
	return archived, resp, nil
}

// Delete permanently deletes messageID from queueName via
// POST /rest/v1/rpc/delete and reports whether a message was deleted.
//
// Warning: Delete permanently removes the message and is never retried
// automatically.
func (q *QueuesClient) Delete(ctx context.Context, queueName string, messageID int64) (bool, *Response, error) {
	if err := validateQueueName(queueName); err != nil {
		return false, nil, err
	}
	if messageID <= 0 {
		return false, nil, errors.New("supabase: message id must be positive")
	}
	var deleted bool
	resp, err := q.tr.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"rest", "v1", "rpc", "delete"},
		headers:       pgmqHeaders(),
		body:          pgmqMessageIDRequest{QueueName: queueName, MessageID: messageID},
		sideEffecting: true,
	}, &deleted)
	if err != nil {
		return false, resp, err
	}
	return deleted, resp, nil
}
