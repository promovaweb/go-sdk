package herdrcore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/jsonrpc"
	"github.com/promovaweb/go-sdk/connectors/herdr/internal/transport"
)

const (
	// DefaultEventBuffer is the default bounded queue size for live event
	// subscriptions.
	DefaultEventBuffer = 64

	// DefaultReconnectInitialBackoff is the initial wait before reconnecting a
	// dropped event subscription when WithReconnect(true) is enabled.
	DefaultReconnectInitialBackoff = 200 * time.Millisecond

	// DefaultReconnectMaxBackoff caps exponential backoff between event
	// subscription reconnect attempts.
	DefaultReconnectMaxBackoff = 5 * time.Second

	// DefaultEventIdleTimeout is the maximum silence tolerated on a live
	// events.subscribe stream before treating the connection as lost (3x the
	// core's 15s heartbeat interval).
	DefaultEventIdleTimeout = 45 * time.Second
)

// ErrIteratorReused is yielded when a single-use [EventsService.Subscribe]
// iterator is ranged over more than once.
var ErrIteratorReused = errors.New("herdrcore: event iterator cannot be reused")

// EventKind identifies the envelope kind of an item yielded by
// [EventsService.Subscribe]. It is an open string type.
type EventKind string

const (
	// EventKindSnapshot carries the initial (or post-reconnect) terminal snapshot.
	EventKindSnapshot EventKind = "snapshot"
	// EventKindChange carries a single ordered `event` notification from the core.
	EventKindChange EventKind = "event"
	// EventKindHeartbeat carries a periodic `heartbeat` notification with the
	// core's current sequence number.
	EventKindHeartbeat EventKind = "heartbeat"
	// EventKindMissed carries a `missed` notification with a fresh snapshot
	// when the subscriber fell behind or a remote machine reconnected.
	EventKindMissed EventKind = "missed"
	// EventKindDropped reports local event loss under OverflowDropNewest when
	// events were discarded at the tail of the stream with no subsequent event
	// queued to carry DroppedBefore.
	EventKindDropped EventKind = "dropped"
	// EventKindUnknown preserves any future notification method unknown to this SDK.
	EventKindUnknown EventKind = "unknown"
)

// EventType identifies the `type` field inside an `event` notification. It is
// an open string type so new event types added by newer herdr-core versions are
// preserved verbatim without failing to decode.
type EventType string

const (
	// EventTypeCreated fires when a new terminal is created (or updated after
	// a remote machine reconnects).
	EventTypeCreated EventType = "created"
	// EventTypeLost fires when a kept terminal's program is lost while waiting
	// for recovery.
	EventTypeLost EventType = "lost"
	// EventTypeRestarted fires when a kept terminal restarts with a fresh shell.
	EventTypeRestarted EventType = "restarted"
	// EventTypeKeep fires when a terminal's keep setting changes.
	EventTypeKeep EventType = "keep"
	// EventTypeFinished fires when a terminal finishes.
	EventTypeFinished EventType = "finished"
	// EventTypeRemoved fires when a terminal is removed.
	EventTypeRemoved EventType = "removed"
	// EventTypeStatus fires when a terminal's OSC 7501 status changes.
	EventTypeStatus EventType = "status"
	// EventTypeTurn fires when a terminal's turn counter advances.
	EventTypeTurn EventType = "turn"
	// EventTypeTitle fires when a terminal's title changes.
	EventTypeTitle EventType = "title"
	// EventTypeLabels fires when a terminal's labels change.
	EventTypeLabels EventType = "labels"
	// EventTypeSize fires when a terminal's grid size changes.
	EventTypeSize EventType = "size"
	// EventTypeForeground fires when a terminal's foreground process changes.
	EventTypeForeground EventType = "foreground"
	// EventTypeDoc fires when a watched document changes.
	EventTypeDoc EventType = "doc"
)

// OverflowPolicy controls how [EventsService.Subscribe] handles a slow
// consumer when the local event queue is full.
type OverflowPolicy int

const (
	// OverflowBlock pauses reading from the dedicated subscription socket when
	// the local buffer is full. Because the subscription uses its own
	// connection, ordinary RPC calls on the Client are never blocked, and
	// herdr-core can detect the slow subscriber and send a `missed` snapshot.
	OverflowBlock OverflowPolicy = iota
	// OverflowDropOldest drops the oldest non-snapshot event in the buffer to
	// make room for the newest event, setting PossibleLoss and DroppedBefore on
	// the next delivered event. Snapshot and missed events are never dropped.
	OverflowDropOldest
	// OverflowDropNewest drops incoming non-snapshot events while the buffer is
	// full, setting PossibleLoss and DroppedBefore on the next delivered event.
	// Snapshot and missed events are never dropped.
	OverflowDropNewest
)

// SubscribeParams configures the server-side filter for `events.subscribe`.
// Nil or empty fields are omitted from the wire request.
type SubscribeParams struct {
	// Terminal restricts events to this terminal address or name.
	Terminal *string `json:"terminal,omitempty"`
	// ChildrenOf restricts events to children of this terminal.
	ChildrenOf *string `json:"children_of,omitempty"`
	// Labels restricts events to terminals carrying all of these labels.
	Labels map[string]string `json:"labels,omitempty"`
	// Docs subscribes to document change events by name or "prefix*".
	Docs []string `json:"docs,omitempty"`
}

// SubscribeOption configures local behavior of [EventsService.Subscribe].
type SubscribeOption func(*subscribeConfig) error

// subscribeConfig holds validated local options for one subscription.
type subscribeConfig struct {
	// reconnect enables automatic reconnection on read-side disconnects.
	reconnect bool
	// initialBackoff is the starting reconnect delay.
	initialBackoff time.Duration
	// maxBackoff caps the reconnect delay.
	maxBackoff time.Duration
	// bufferSize bounds the internal event queue.
	bufferSize int
	// overflow selects the slow-consumer policy.
	overflow OverflowPolicy
	// onDrop is called (non-blocking) when local overflow drops an event.
	onDrop func(Event)
	// idleTimeout bounds silence on a live subscription before treating the
	// connection as lost (default DefaultEventIdleTimeout; 0 disables it).
	idleTimeout time.Duration
}

// WithReconnect enables or disables automatic reconnection when a live event
// subscription drops mid-stream (default false). Reconnection applies only to
// this read-only subscription and never retries state-changing calls. After
// reconnecting, a fresh [EventKindSnapshot] is yielded with Reconnected and
// PossibleLoss set to true so consumers know intermediate events may have been
// missed and sequence numbers may have reset.
func WithReconnect(enabled bool) SubscribeOption {
	return func(c *subscribeConfig) error {
		c.reconnect = enabled
		return nil
	}
}

// WithReconnectBackoff configures the initial and maximum backoff delays used
// when [WithReconnect](true) is enabled.
func WithReconnectBackoff(initial, maxDelay time.Duration) SubscribeOption {
	return func(c *subscribeConfig) error {
		if initial <= 0 || maxDelay <= 0 {
			return fmt.Errorf("%w: reconnect backoff durations must be positive", ErrInvalidParams)
		}
		if initial > maxDelay {
			return fmt.Errorf("%w: initial backoff %v exceeds max backoff %v", ErrInvalidParams, initial, maxDelay)
		}
		c.initialBackoff = initial
		c.maxBackoff = maxDelay
		return nil
	}
}

// WithEventBuffer sets the local queue capacity between the socket reader and
// the iterator consumer (default [DefaultEventBuffer]).
func WithEventBuffer(size int) SubscribeOption {
	return func(c *subscribeConfig) error {
		if size <= 0 {
			return fmt.Errorf("%w: event buffer size must be positive", ErrInvalidParams)
		}
		c.bufferSize = size
		return nil
	}
}

// WithSlowConsumerPolicy selects how the subscription reacts when the local
// event buffer fills up (default [OverflowBlock]).
func WithSlowConsumerPolicy(policy OverflowPolicy) SubscribeOption {
	return func(c *subscribeConfig) error {
		switch policy {
		case OverflowBlock, OverflowDropOldest, OverflowDropNewest:
			c.overflow = policy
			return nil
		default:
			return fmt.Errorf("%w: unknown overflow policy %d", ErrInvalidParams, policy)
		}
	}
}

// WithOnEventDropped registers an optional callback invoked when local
// overflow drops an event under [OverflowDropOldest] or [OverflowDropNewest].
func WithOnEventDropped(fn func(Event)) SubscribeOption {
	return func(c *subscribeConfig) error {
		c.onDrop = fn
		return nil
	}
}

// WithEventIdleTimeout sets the maximum duration without any incoming message
// (including heartbeats, which herdr-core sends every 15 s) before treating
// the subscription connection as lost (default [DefaultEventIdleTimeout], 45 s).
// Passing 0 disables the idle timeout. When [WithReconnect](true) is enabled,
// an idle timeout triggers a reconnect.
func WithEventIdleTimeout(d time.Duration) SubscribeOption {
	return func(c *subscribeConfig) error {
		if d < 0 {
			return fmt.Errorf("%w: event idle timeout must not be negative", ErrInvalidParams)
		}
		c.idleTimeout = d
		return nil
	}
}

// SnapshotEvent holds the terminal list returned by the initial
// `events.subscribe` response, a `missed` notification, or a reconnect.
type SnapshotEvent struct {
	// Seq is the core sequence number at which this snapshot was taken.
	Seq uint64 `json:"seq"`
	// Terminals holds the matching terminals at Seq (empty for doc-only subscriptions).
	Terminals []Terminal `json:"terminals"`
	// Reconnected reports whether this snapshot came from an automatic reconnect.
	Reconnected bool `json:"reconnected,omitempty"`
}

// LostEvent is the typed payload for `lost` events on kept terminals.
type LostEvent struct {
	// Reason explains why the terminal program was lost.
	Reason *TerminalReason `json:"reason,omitempty"`
	// ExitCode is the exit code, if any.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the terminating signal number, if any.
	Signal *int32 `json:"signal,omitempty"`
	// FinishedMS is nil while the kept terminal remains live awaiting recovery.
	FinishedMS *uint64 `json:"finished_ms,omitempty"`
}

// KeepEvent is the typed payload for `keep` events.
type KeepEvent struct {
	// Keep reports the terminal's updated keep flag.
	Keep bool `json:"keep"`
}

// FinishedEvent is the typed payload for `finished` events.
type FinishedEvent struct {
	// Reason explains why the terminal ended.
	Reason *TerminalReason `json:"reason,omitempty"`
	// ExitCode is the exit code, if the program exited normally.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the terminating signal number, if ended by signal.
	Signal *int32 `json:"signal,omitempty"`
	// FinishedMS is the finish timestamp in milliseconds since Unix epoch.
	FinishedMS *uint64 `json:"finished_ms,omitempty"`
}

// RemovedEvent is the typed payload for `removed` events.
type RemovedEvent struct{}

// StatusEvent is the typed payload for `status` events.
type StatusEvent struct {
	// Status is the root OSC 7501 status record (nil when cleared).
	Status *Status `json:"status,omitempty"`
	// Records maps additional OSC 7501 record IDs to their latest status.
	Records map[string]Status `json:"records,omitempty"`
	// Reported indicates whether the program ever reported a 7501 status.
	Reported *bool `json:"reported,omitempty"`
	// StatusMS is when the effective state last changed (epoch ms, or nil).
	StatusMS *uint64 `json:"status_ms,omitempty"`
}

// TurnEvent is the typed payload for `turn` events.
type TurnEvent struct {
	// Turn is the updated turn counter after a turn ended.
	Turn uint64 `json:"turn"`
	// State is the status word the turn ended on.
	State StatusState `json:"state"`
}

// TitleEvent is the typed payload for `title` events.
type TitleEvent struct {
	// Title is the terminal's new title.
	Title string `json:"title"`
}

// LabelsEvent is the typed payload for `labels` events.
type LabelsEvent struct {
	// Labels holds the terminal's complete current label set.
	Labels map[string]string `json:"labels"`
	// Record is populated with the full Terminal when a label change causes
	// the terminal to newly match the subscription's label filter.
	Record *Terminal `json:"record,omitempty"`
}

// SizeEvent is the typed payload for `size` events.
type SizeEvent struct {
	// Cols is the updated terminal width in columns.
	Cols uint16 `json:"cols"`
	// Rows is the updated terminal height in rows.
	Rows uint16 `json:"rows"`
}

// DocEvent is the typed payload for `doc` events. The event carries no value;
// call doc.get to read the updated document.
type DocEvent struct {
	// Name is the document name.
	Name string `json:"name"`
	// Version is the document's new version number.
	Version uint64 `json:"version"`
}

// Event is one item yielded by [EventsService.Subscribe].
//
// Inspect Kind first:
//   - [EventKindSnapshot]: Snapshot is non-nil. Check Reconnected and PossibleLoss.
//   - [EventKindMissed]: Snapshot is non-nil and PossibleLoss is true.
//   - [EventKindHeartbeat]: Seq holds the current sequence number.
//   - [EventKindChange]: Type identifies the change, the matching typed field
//     is populated for known types, and RawData always preserves the raw JSON
//     payload (including for unknown future event types).
//   - [EventKindUnknown]: Method and RawData preserve an unrecognized
//     notification method without failing the stream.
type Event struct {
	// Kind classifies the event envelope.
	Kind EventKind `json:"kind"`
	// Seq is the core sequence number for this event or snapshot.
	Seq uint64 `json:"seq"`
	// Method is the raw JSON-RPC notification method name when applicable.
	Method string `json:"method,omitempty"`
	// Type is the event type for EventKindChange (open string).
	Type EventType `json:"type,omitempty"`
	// Terminal is the terminal address (for example "t7" or "vps/t7"), absent on doc events.
	Terminal *string `json:"terminal,omitempty"`
	// Machine is the remote machine name for events originating on an added machine.
	Machine *string `json:"machine,omitempty"`
	// PossibleLoss is true on `missed` notifications, post-reconnect snapshots,
	// or whenever local overflow dropped events before this item.
	PossibleLoss bool `json:"possible_loss,omitempty"`
	// DroppedBefore reports how many events were dropped locally due to a slow
	// consumer immediately before this event.
	DroppedBefore uint64 `json:"dropped_before,omitempty"`
	// Reconnected is true when this snapshot was obtained after an automatic reconnect.
	Reconnected bool `json:"reconnected,omitempty"`

	// Snapshot holds the terminal snapshot for EventKindSnapshot and EventKindMissed.
	Snapshot *SnapshotEvent `json:"snapshot,omitempty"`
	// Created holds the terminal record for EventTypeCreated.
	Created *Terminal `json:"created,omitempty"`
	// Lost holds details for EventTypeLost.
	Lost *LostEvent `json:"lost,omitempty"`
	// Restarted holds the terminal record for EventTypeRestarted.
	Restarted *Terminal `json:"restarted,omitempty"`
	// Keep holds details for EventTypeKeep.
	Keep *KeepEvent `json:"keep,omitempty"`
	// Finished holds details for EventTypeFinished.
	Finished *FinishedEvent `json:"finished,omitempty"`
	// Removed is non-nil for EventTypeRemoved.
	Removed *RemovedEvent `json:"removed,omitempty"`
	// Status holds details for EventTypeStatus.
	Status *StatusEvent `json:"status,omitempty"`
	// Turn holds details for EventTypeTurn.
	Turn *TurnEvent `json:"turn,omitempty"`
	// Title holds details for EventTypeTitle.
	Title *TitleEvent `json:"title,omitempty"`
	// Labels holds details for EventTypeLabels.
	Labels *LabelsEvent `json:"labels,omitempty"`
	// Size holds details for EventTypeSize.
	Size *SizeEvent `json:"size,omitempty"`
	// Foreground holds the foreground process for EventTypeForeground when non-null.
	Foreground *Foreground `json:"foreground,omitempty"`
	// ForegroundCleared is true for EventTypeForeground when the core sent null.
	ForegroundCleared bool `json:"foreground_cleared,omitempty"`
	// Doc holds details for EventTypeDoc.
	Doc *DocEvent `json:"doc,omitempty"`
	// RawData preserves the raw JSON data payload for EventKindChange and EventKindUnknown.
	RawData json.RawMessage `json:"raw_data,omitempty"`
}

// isCritical reports whether e must never be dropped by slow-consumer
// overflow policies.
func (e Event) isCritical() bool {
	return e.Kind == EventKindSnapshot || e.Kind == EventKindMissed
}

// subscribeWireResult matches the SubscribeResult schema from herdr-core.
type subscribeWireResult struct {
	// Channel is non-nil only in framed mode; plain subscriptions leave it nil.
	Channel *uint32 `json:"channel,omitempty"`
	// Seq is the sequence number of the initial snapshot.
	Seq uint64 `json:"seq"`
	// Terminals holds matching terminals at Seq.
	Terminals []Terminal `json:"terminals"`
}

// wireEventParams matches the `event` notification params from herdr-core.
type wireEventParams struct {
	// Seq is the monotonic event sequence number.
	Seq uint64 `json:"seq"`
	// Type is the event type name.
	Type EventType `json:"type"`
	// Terminal is the terminal address, omitted on doc events.
	Terminal *string `json:"terminal,omitempty"`
	// Machine is the remote machine name, when applicable.
	Machine *string `json:"machine,omitempty"`
	// Data holds the raw JSON event payload.
	Data json.RawMessage `json:"data"`
}

// wireHeartbeatParams matches the `heartbeat` notification params.
type wireHeartbeatParams struct {
	// Seq is the core's current sequence number.
	Seq uint64 `json:"seq"`
}

// wireMissedParams matches the `missed` notification params.
type wireMissedParams struct {
	// Seq is the sequence number of the fresh snapshot.
	Seq uint64 `json:"seq"`
	// Terminals holds the matching terminals at Seq.
	Terminals []Terminal `json:"terminals"`
}

// EventsService exposes live event subscriptions (`events.subscribe`).
type EventsService struct {
	// client is the parent SDK client.
	client *Client
}

// Subscribe opens a dedicated plain-mode JSON-RPC connection to herdr-core,
// executes `events.subscribe` with params, and yields the initial snapshot
// followed by ordered change, heartbeat, and missed events as an [iter.Seq2].
//
// Because Subscribe uses its own connection, it never blocks or interferes with
// ordinary RPC calls on the same [Client]. Breaking out of the range loop or
// canceling ctx immediately closes the dedicated connection and stops all
// background goroutines before Subscribe returns.
//
// The returned iterator is single-use; ranging over it a second time yields
// [ErrIteratorReused].
func (s *EventsService) Subscribe(ctx context.Context, params SubscribeParams, opts ...SubscribeOption) iter.Seq2[Event, error] {
	var used atomic.Bool
	return func(yield func(Event, error) bool) {
		if !used.CompareAndSwap(false, true) {
			yield(Event{}, ErrIteratorReused)
			return
		}
		if ctx == nil {
			yield(Event{}, fmt.Errorf("%w: context must not be nil", ErrInvalidParams))
			return
		}

		cfg := subscribeConfig{
			initialBackoff: DefaultReconnectInitialBackoff,
			maxBackoff:     DefaultReconnectMaxBackoff,
			bufferSize:     DefaultEventBuffer,
			overflow:       OverflowBlock,
			idleTimeout:    DefaultEventIdleTimeout,
		}
		for _, opt := range opts {
			if opt == nil {
				yield(Event{}, errors.New("herdrcore: subscribe option must not be nil"))
				return
			}
			if err := opt(&cfg); err != nil {
				yield(Event{}, err)
				return
			}
		}

		subCtx, cancelSub := s.client.linkCloseContext(ctx)
		defer cancelSub()

		q := newEventQueue(cfg.bufferSize, cfg.overflow, cfg.onDrop)

		var wg sync.WaitGroup
		wg.Go(func() {
			s.runSubscriptionLoop(subCtx, params, cfg, q)
		})

		defer func() {
			cancelSub()
			q.Close(nil)
			wg.Wait()
		}()

		for {
			ev, err, ok := q.Pop(subCtx)
			if !ok {
				if err != nil {
					if s.client.closeCtx.Err() != nil {
						yield(Event{}, ErrClosed)
					} else {
						yield(Event{}, err)
					}
				} else if ctx.Err() != nil {
					yield(Event{}, ctx.Err())
				} else if s.client.closeCtx.Err() != nil {
					yield(Event{}, ErrClosed)
				}
				return
			}
			if !yield(ev, nil) {
				return
			}
		}
	}
}

// runSubscriptionLoop manages the dedicated connection lifecycle, reading
// notifications and optionally reconnecting on transient read-side drops.
func (s *EventsService) runSubscriptionLoop(ctx context.Context, params SubscribeParams, cfg subscribeConfig, q *eventQueue) {
	defer q.Close(nil)

	connectedOnce := false
	backoff := cfg.initialBackoff

	for {
		if ctx.Err() != nil {
			return
		}

		err := s.runOneSubscription(ctx, params, cfg, connectedOnce, q)
		if err == nil || ctx.Err() != nil {
			return
		}

		if !cfg.reconnect || !isReconnectableEventError(err, connectedOnce) {
			q.Close(err)
			return
		}
		connectedOnce = true

		// Wait with bounded exponential backoff + jitter before reconnecting.
		delay := jitteredBackoff(backoff, cfg.maxBackoff)
		waitFn := waitReconnectBackoff
		if s.client.cfg.backoffWait != nil {
			waitFn = s.client.cfg.backoffWait
		}
		if !waitFn(ctx, delay) {
			return
		}
		backoff = min(backoff*2, cfg.maxBackoff)
	}
}

// waitReconnectBackoff waits for delay or until ctx is canceled, returning
// true when the delay elapsed and false when ctx was canceled first.
func waitReconnectBackoff(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// runOneSubscription opens one dedicated plain-mode connection, performs hello
// and events.subscribe, emits the snapshot, and streams notifications directly
// from conn.ReadMessage so OverflowBlock applies real backpressure to the
// socket without an intermediate drop buffer.
func (s *EventsService) runOneSubscription(ctx context.Context, params SubscribeParams, cfg subscribeConfig, reconnected bool, q *eventQueue) error {
	// Apply the client's default timeout to the entire opening handshake
	// (dial + hello + events.subscribe) when ctx has no deadline. Once the
	// snapshot arrives, the live stream does not inherit this opening deadline.
	openCtx := ctx
	var cancelOpen context.CancelFunc
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && s.client.cfg.timeout > 0 {
		openCtx, cancelOpen = context.WithTimeout(ctx, s.client.cfg.timeout)
		defer cancelOpen()
	}

	conn, err := s.client.dialTransport(openCtx)
	if err != nil {
		if ctx.Err() == nil && s.client.closeCtx.Err() == nil && openCtx.Err() != nil {
			return fmt.Errorf("%w: open subscription timed out: %w", ErrConnectionLost, openCtx.Err())
		}
		return err
	}
	if trackErr := s.client.trackCloser(conn); trackErr != nil {
		_ = conn.Close()
		return trackErr
	}
	defer func() {
		s.client.untrackCloser(conn)
		_ = conn.Close()
	}()

	// Close conn immediately when ctx is canceled so ReadMessage unblocks at once.
	stopClose := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stopClose()

	// Abort the opening handshake if openCtx expires before the snapshot arrives.
	stopOpenClose := context.AfterFunc(openCtx, func() {
		_ = conn.Close()
	})

	var nextID int64
	if s.client.cfg.autoHello {
		nextID++
		gen := ProtocolGeneration
		var helloOut HelloResult
		_, hErr := s.callPlainSync(openCtx, conn, nextID, "hello", helloRequest{Generation: &gen}, &helloOut, func(_ json.RawMessage) error {
			if helloOut.Generation == 0 && helloOut.Version == "" {
				return errors.New("missing generation and version in hello result")
			}
			return nil
		})
		if hErr != nil {
			stopOpenClose()
			if ctx.Err() == nil && s.client.closeCtx.Err() == nil && openCtx.Err() != nil {
				return fmt.Errorf("%w: hello timed out: %w", ErrConnectionLost, openCtx.Err())
			}
			return hErr
		}
		if helloOut.Generation != ProtocolGeneration {
			stopOpenClose()
			return &ProtocolVersionError{
				FoundGeneration:    helloOut.Generation,
				RequiredGeneration: ProtocolGeneration,
				ServerVersion:      helloOut.Version,
			}
		}
		if len(helloOut.Methods) > 0 && !slices.Contains(helloOut.Methods, "events.subscribe") {
			stopOpenClose()
			return &ProtocolVersionError{
				FoundGeneration:    helloOut.Generation,
				RequiredGeneration: ProtocolGeneration,
				ServerVersion:      helloOut.Version,
				Method:             "events.subscribe",
			}
		}
	}

	nextID++
	var subRes subscribeWireResult
	earlyNotifs, subErr := s.callPlainSync(openCtx, conn, nextID, "events.subscribe", params, &subRes, func(raw json.RawMessage) error {
		if kErr := requireJSONKey(raw, "seq"); kErr != nil {
			return kErr
		}
		return requireJSONKey(raw, "terminals")
	})
	openTimedOut := errors.Is(openCtx.Err(), context.DeadlineExceeded)
	stopOpenClose()
	if cancelOpen != nil {
		cancelOpen()
	}
	if subErr != nil {
		if ctx.Err() == nil && s.client.closeCtx.Err() == nil && openTimedOut {
			return fmt.Errorf("%w: events.subscribe timed out: %w", ErrConnectionLost, context.DeadlineExceeded)
		}
		return subErr
	}

	lastSeq := subRes.Seq
	snapEvent := Event{
		Kind:         EventKindSnapshot,
		Seq:          subRes.Seq,
		Reconnected:  reconnected,
		PossibleLoss: reconnected,
		Snapshot: &SnapshotEvent{
			Seq:         subRes.Seq,
			Terminals:   subRes.Terminals,
			Reconnected: reconnected,
		},
	}
	if !q.Push(ctx, snapEvent) {
		return nil
	}

	for _, notif := range earlyNotifs {
		ev, keep, decErr := decodeSubscriptionNotification(notif, &lastSeq)
		if decErr != nil {
			return decErr
		}
		if !keep {
			continue
		}
		if !q.Push(ctx, ev) {
			return nil
		}
	}

	var idleTimedOut atomic.Bool
	var idleTimer *time.Timer
	if cfg.idleTimeout > 0 {
		idleTimer = time.AfterFunc(cfg.idleTimeout, func() {
			idleTimedOut.Store(true)
			_ = conn.Close()
		})
		defer idleTimer.Stop()
	}

	for {
		if ctx.Err() != nil {
			return nil
		}
		msg, rErr := conn.ReadMessage()
		if rErr != nil {
			if ctx.Err() != nil {
				return nil
			}
			if idleTimedOut.Load() {
				return fmt.Errorf("%w: no event or heartbeat received within %v", ErrConnectionLost, cfg.idleTimeout)
			}
			if errors.Is(rErr, transport.ErrMessageTooLarge) {
				return fmt.Errorf("%w: %w", ErrMessageTooLarge, rErr)
			}
			return ErrConnectionLost
		}
		if idleTimer != nil {
			idleTimer.Reset(cfg.idleTimeout)
		}

		notif, ok, pErr := parsePlainNotification(msg)
		if pErr != nil {
			return pErr
		}
		if !ok {
			continue
		}

		ev, keep, decErr := decodeSubscriptionNotification(notif, &lastSeq)
		if decErr != nil {
			return decErr
		}
		if !keep {
			continue
		}
		if !q.Push(ctx, ev) {
			return nil
		}
	}
}

// callPlainSync executes one synchronous JSON-RPC 2.0 request on a dedicated
// plain-mode transport.Conn before streaming begins. Any server notifications
// arriving before the matching response id are preserved and returned so they
// are never misread as the response.
func (s *EventsService) callPlainSync(
	ctx context.Context,
	conn transport.Conn,
	id int64,
	method string,
	params, out any,
	validate func(raw json.RawMessage) error,
) ([]jsonrpc.Notification, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int64  `json:"id"`
		Method  string `json:"method"`
		Params  any    `json:"params,omitempty"`
	}{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return nil, fmt.Errorf("herdrcore: marshal %s: %w", method, err)
	}
	if writeErr := conn.WriteMessage(payload); writeErr != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(writeErr, transport.ErrMessageTooLarge) {
			return nil, fmt.Errorf("%w: %w", ErrMessageTooLarge, writeErr)
		}
		return nil, fmt.Errorf("%w: %s", ErrConnectionLost, method)
	}

	var earlyNotifs []jsonrpc.Notification
	for {
		raw, rErr := conn.ReadMessage()
		if rErr != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if errors.Is(rErr, transport.ErrMessageTooLarge) {
				return nil, fmt.Errorf("%w: %w", ErrMessageTooLarge, rErr)
			}
			return nil, fmt.Errorf("%w: %s", ErrConnectionLost, method)
		}

		var env struct {
			ID     json.RawMessage   `json:"id"`
			Method string            `json:"method"`
			Params json.RawMessage   `json:"params"`
			Result json.RawMessage   `json:"result"`
			Error  *jsonrpc.RPCError `json:"error"`
		}
		if uErr := json.Unmarshal(raw, &env); uErr != nil {
			return nil, fmt.Errorf("%w: decode %s response: %w", ErrInvalidResponse, method, uErr)
		}
		if env.Method != "" && len(bytes.TrimSpace(env.ID)) == 0 {
			earlyNotifs = append(earlyNotifs, jsonrpc.Notification{
				Method: env.Method,
				Params: env.Params,
			})
			continue
		}
		if !matchesRPCID(env.ID, id) {
			continue
		}
		if env.Error != nil {
			return nil, s.client.translateCallError(method, env.Error, false)
		}
		trimmed := bytes.TrimSpace(env.Result)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			return nil, fmt.Errorf("%w: %s returned null or empty result", ErrInvalidResponse, method)
		}
		if out != nil {
			if uErr := json.Unmarshal(trimmed, out); uErr != nil {
				return nil, fmt.Errorf("%w: decode %s result: %w", ErrInvalidResponse, method, uErr)
			}
		}
		if validate != nil {
			if vErr := validate(trimmed); vErr != nil {
				return nil, fmt.Errorf("%w: %s: %w", ErrInvalidResponse, method, vErr)
			}
		}
		return earlyNotifs, nil
	}
}

// parsePlainNotification decodes one line-delimited JSON-RPC notification.
func parsePlainNotification(msg []byte) (jsonrpc.Notification, bool, error) {
	trimmed := bytes.TrimSpace(msg)
	if len(trimmed) == 0 {
		return jsonrpc.Notification{}, false, nil
	}
	var raw struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return jsonrpc.Notification{}, false, fmt.Errorf("%w: decode notification: %w", ErrInvalidResponse, err)
	}
	if raw.Method == "" {
		return jsonrpc.Notification{}, false, nil
	}
	return jsonrpc.Notification{
		Method: raw.Method,
		Params: raw.Params,
	}, true, nil
}

// decodeSubscriptionNotification parses a single JSON-RPC notification from an
// events.subscribe stream and enforces sequence ordering against *lastSeq.
func decodeSubscriptionNotification(notif jsonrpc.Notification, lastSeq *uint64) (Event, bool, error) {
	switch notif.Method {
	case "event":
		var p wireEventParams
		if err := json.Unmarshal(notif.Params, &p); err != nil {
			return Event{}, false, fmt.Errorf("%w: decode event notification: %w", ErrInvalidResponse, err)
		}
		// Ignore events whose seq is not strictly above the last snapshot or event.
		if p.Seq <= *lastSeq {
			return Event{}, false, nil
		}
		*lastSeq = p.Seq
		ev, err := buildTypedChangeEvent(p)
		if err != nil {
			return Event{}, false, err
		}
		return ev, true, nil

	case "heartbeat":
		var p wireHeartbeatParams
		if err := json.Unmarshal(notif.Params, &p); err != nil {
			return Event{}, false, fmt.Errorf("%w: decode heartbeat notification: %w", ErrInvalidResponse, err)
		}
		return Event{
			Kind:   EventKindHeartbeat,
			Method: notif.Method,
			Seq:    p.Seq,
		}, true, nil

	case "missed":
		var p wireMissedParams
		if err := json.Unmarshal(notif.Params, &p); err != nil {
			return Event{}, false, fmt.Errorf("%w: decode missed notification: %w", ErrInvalidResponse, err)
		}
		*lastSeq = p.Seq
		return Event{
			Kind:         EventKindMissed,
			Method:       notif.Method,
			Seq:          p.Seq,
			PossibleLoss: true,
			Snapshot: &SnapshotEvent{
				Seq:       p.Seq,
				Terminals: p.Terminals,
			},
		}, true, nil

	default:
		// Preserve unknown future notification methods verbatim.
		return Event{
			Kind:    EventKindUnknown,
			Method:  notif.Method,
			RawData: append(json.RawMessage(nil), notif.Params...),
		}, true, nil
	}
}

// buildTypedChangeEvent constructs a typed Event from a wire `event` payload
// while preserving RawData and accepting unknown future event types cleanly.
func buildTypedChangeEvent(p wireEventParams) (Event, error) {
	rawCopy := append(json.RawMessage(nil), p.Data...)
	ev := Event{
		Kind:     EventKindChange,
		Method:   "event",
		Seq:      p.Seq,
		Type:     p.Type,
		Terminal: p.Terminal,
		Machine:  p.Machine,
		RawData:  rawCopy,
	}

	switch p.Type {
	case EventTypeCreated:
		var t Terminal
		if err := json.Unmarshal(p.Data, &t); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode created event: %w", err)
		}
		ev.Created = &t

	case EventTypeLost:
		var d LostEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode lost event: %w", err)
		}
		ev.Lost = &d

	case EventTypeRestarted:
		var t Terminal
		if err := json.Unmarshal(p.Data, &t); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode restarted event: %w", err)
		}
		ev.Restarted = &t

	case EventTypeKeep:
		var d KeepEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode keep event: %w", err)
		}
		ev.Keep = &d

	case EventTypeFinished:
		var d FinishedEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode finished event: %w", err)
		}
		ev.Finished = &d

	case EventTypeRemoved:
		ev.Removed = &RemovedEvent{}

	case EventTypeStatus:
		var d StatusEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode status event: %w", err)
		}
		ev.Status = &d

	case EventTypeTurn:
		var d TurnEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode turn event: %w", err)
		}
		ev.Turn = &d

	case EventTypeTitle:
		var d TitleEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode title event: %w", err)
		}
		ev.Title = &d

	case EventTypeLabels:
		var d LabelsEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode labels event: %w", err)
		}
		ev.Labels = &d

	case EventTypeSize:
		var d SizeEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode size event: %w", err)
		}
		ev.Size = &d

	case EventTypeForeground:
		trimmed := bytes.TrimSpace(p.Data)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			ev.ForegroundCleared = true
		} else {
			var fg Foreground
			if err := json.Unmarshal(p.Data, &fg); err != nil {
				return Event{}, fmt.Errorf("herdrcore: decode foreground event: %w", err)
			}
			ev.Foreground = &fg
		}

	case EventTypeDoc:
		var d DocEvent
		if err := json.Unmarshal(p.Data, &d); err != nil {
			return Event{}, fmt.Errorf("herdrcore: decode doc event: %w", err)
		}
		ev.Doc = &d

	default:
		// Unknown future event type: Type and RawData are already preserved.
	}

	return ev, nil
}

// isReconnectableEventError decides whether a read-side subscription error
// should trigger a reconnect attempt. Permanent protocol, permission, size,
// decode, and parameter errors stop immediately; only transient connection
// errors reconnect.
func isReconnectableEventError(err error, connectedOnce bool) bool {
	switch {
	case errors.Is(err, ErrConnectionLost), errors.Is(err, ErrUnavailable):
		return true
	case errors.Is(err, ErrClosed),
		errors.Is(err, context.Canceled),
		errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, ErrInvalidParams),
		errors.Is(err, ErrInvalidResponse),
		errors.Is(err, ErrMessageTooLarge),
		errors.Is(err, ErrNotFound),
		errors.Is(err, ErrMachineUnknown),
		errors.Is(err, ErrSocketPermission),
		errors.Is(err, ErrSocketPathTooLong),
		errors.Is(err, ErrUnsupportedPlatform),
		errors.Is(err, ErrUnsupportedGeneration),
		errors.Is(err, ErrMethodNotSupported):
		return false
	case errors.Is(err, ErrCoreNotRunning):
		// Fail fast if the core is not running on initial open; reconnect if
		// the core restarted after a previously established subscription.
		return connectedOnce
	default:
		return false
	}
}

// jitteredBackoff returns base plus up to 25% positive jitter, capped at maxDelay.
func jitteredBackoff(base, maxDelay time.Duration) time.Duration {
	if base > maxDelay {
		base = maxDelay
	}
	jitter := time.Duration(float64(base) * 0.25 * rand.Float64()) // #nosec G404 -- non-cryptographic backoff jitter
	return min(base+jitter, maxDelay)
}

// eventQueue is a bounded, context-aware FIFO queue supporting explicit
// slow-consumer overflow policies without ever dropping snapshot or missed
// events.
type eventQueue struct {
	// cap is the maximum number of buffered events.
	cap int
	// policy selects how Push reacts when the buffer is full.
	policy OverflowPolicy
	// onDrop is an optional callback invoked when an event is dropped.
	onDrop func(Event)

	// mu guards items, dropped, closed, and closeErr.
	mu sync.Mutex
	// items holds queued events in FIFO order.
	items []Event
	// dropped counts events discarded since the last delivered event.
	dropped uint64
	// closed reports whether Close has been called.
	closed bool
	// closeErr stores the terminal error passed to Close.
	closeErr error

	// notEmpty wakes a blocked Pop when items or dropped counts become available.
	notEmpty chan struct{}
	// notFull wakes a blocked Push when buffer space frees up.
	notFull chan struct{}
}

// newEventQueue creates a bounded eventQueue.
func newEventQueue(capacity int, policy OverflowPolicy, onDrop func(Event)) *eventQueue {
	if capacity <= 0 {
		capacity = DefaultEventBuffer
	}
	return &eventQueue{
		cap:      capacity,
		policy:   policy,
		onDrop:   onDrop,
		items:    make([]Event, 0, capacity),
		notEmpty: make(chan struct{}, 1),
		notFull:  make(chan struct{}, 1),
	}
}

// Push enqueues ev according to q.policy. Returns false if ctx is canceled or
// the queue is closed before ev can be enqueued.
func (q *eventQueue) Push(ctx context.Context, ev Event) bool {
	for {
		q.mu.Lock()
		if q.closed {
			q.mu.Unlock()
			return false
		}

		if len(q.items) < q.cap {
			if q.dropped > 0 {
				ev.DroppedBefore += q.dropped
				ev.PossibleLoss = true
				q.dropped = 0
			}
			q.items = append(q.items, ev)
			q.signalNotEmpty()
			q.mu.Unlock()
			return true
		}

		// Buffer is full.
		if !ev.isCritical() && q.policy == OverflowDropNewest {
			q.dropped++
			onDrop := q.onDrop
			q.signalNotEmpty()
			q.mu.Unlock()
			if onDrop != nil {
				onDrop(ev)
			}
			return true
		}

		if !ev.isCritical() && q.policy == OverflowDropOldest {
			dropIdx := -1
			for i, item := range q.items {
				if !item.isCritical() {
					dropIdx = i
					break
				}
			}
			if dropIdx >= 0 {
				droppedEv := q.items[dropIdx]
				q.items = append(q.items[:dropIdx], q.items[dropIdx+1:]...)
				q.dropped++
				if q.dropped > 0 {
					ev.DroppedBefore += q.dropped
					ev.PossibleLoss = true
					q.dropped = 0
				}
				q.items = append(q.items, ev)
				onDrop := q.onDrop
				q.signalNotEmpty()
				q.mu.Unlock()
				if onDrop != nil {
					onDrop(droppedEv)
				}
				return true
			}
		}

		q.mu.Unlock()

		select {
		case <-ctx.Done():
			return false
		case <-q.notFull:
		}
	}
}

// Pop removes and returns the next queued event. When the queue is closed and
// empty, ok is false and err holds any terminal error passed to Close.
func (q *eventQueue) Pop(ctx context.Context) (Event, error, bool) {
	for {
		q.mu.Lock()
		if len(q.items) > 0 {
			ev := q.items[0]
			copy(q.items, q.items[1:])
			q.items[len(q.items)-1] = Event{}
			q.items = q.items[:len(q.items)-1]
			if len(q.items) > 0 || q.dropped > 0 {
				q.signalNotEmpty()
			}
			q.signalNotFull()
			q.mu.Unlock()
			return ev, nil, true
		}
		if q.dropped > 0 {
			dropped := q.dropped
			q.dropped = 0
			q.mu.Unlock()
			return Event{
				Kind:          EventKindDropped,
				PossibleLoss:  true,
				DroppedBefore: dropped,
			}, nil, true
		}
		if q.closed {
			err := q.closeErr
			q.mu.Unlock()
			return Event{}, err, false
		}
		q.mu.Unlock()

		select {
		case <-ctx.Done():
			return Event{}, nil, false
		case <-q.notEmpty:
		}
	}
}

// Close marks the queue closed with optional terminal err and wakes any
// blocked Push or Pop callers.
func (q *eventQueue) Close(err error) {
	q.mu.Lock()
	if !q.closed {
		q.closed = true
		q.closeErr = err
	} else if q.closeErr == nil && err != nil {
		q.closeErr = err
	}
	q.signalNotEmpty()
	q.signalNotFull()
	q.mu.Unlock()
}

// signalNotEmpty performs a non-blocking wakeup on notEmpty.
func (q *eventQueue) signalNotEmpty() {
	select {
	case q.notEmpty <- struct{}{}:
	default:
	}
}

// signalNotFull performs a non-blocking wakeup on notFull.
func (q *eventQueue) signalNotFull() {
	select {
	case q.notFull <- struct{}{}:
	default:
	}
}
