package events

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	defaultReplaySize = 256
	defaultBufferSize = 64
)

// BusOption configures a Bus created with NewBus.
type BusOption func(*busConfig)

type busConfig struct {
	replaySize int
	bufferSize int
	clock      func() time.Time
	idGen      func() string
}

// WithReplaySize sets the per-tenant ring buffer capacity used for Last-Event-ID
// replay. A value of 0 disables replay retention.
func WithReplaySize(size int) BusOption {
	return func(c *busConfig) {
		if size >= 0 {
			c.replaySize = size
		}
	}
}

// WithDefaultBufferSize sets the default channel buffer size for subscriptions.
func WithDefaultBufferSize(size int) BusOption {
	return func(c *busConfig) {
		if size > 0 {
			c.bufferSize = size
		}
	}
}

// WithClock overrides the clock used to stamp published events.
func WithClock(fn func() time.Time) BusOption {
	return func(c *busConfig) {
		if fn != nil {
			c.clock = fn
		}
	}
}

// WithIDGenerator overrides the function used to generate event IDs.
func WithIDGenerator(fn func() string) BusOption {
	return func(c *busConfig) {
		if fn != nil {
			c.idGen = fn
		}
	}
}

// PublishOption customizes a single Publish call.
type PublishOption func(*publishConfig)

type publishConfig struct {
	id        string
	eventType string
	metadata  map[string]string
}

// WithEventID sets an explicit event ID instead of using the bus generator.
func WithEventID(id string) PublishOption {
	return func(c *publishConfig) {
		c.id = id
	}
}

// WithEventType sets the Event.Type field (used as the SSE "event:" name).
func WithEventType(eventType string) PublishOption {
	return func(c *publishConfig) {
		c.eventType = eventType
	}
}

// WithMetadata attaches metadata key-value pairs to the published event.
func WithMetadata(meta map[string]string) PublishOption {
	return func(c *publishConfig) {
		if meta != nil {
			c.metadata = maps.Clone(meta)
		}
	}
}

// SubscribeOption customizes a Subscribe call.
type SubscribeOption func(*subscribeConfig)

type subscribeConfig struct {
	bufferSize  int
	lastEventID string
}

// WithBufferSize sets the channel buffer size for a subscription.
func WithBufferSize(size int) SubscribeOption {
	return func(c *subscribeConfig) {
		if size > 0 {
			c.bufferSize = size
		}
	}
}

// WithLastEventID requests replay of matching tenant events published after id.
func WithLastEventID(id string) SubscribeOption {
	return func(c *subscribeConfig) {
		c.lastEventID = id
	}
}

// replayRing is a fixed-capacity ring buffer for a single tenant.
type replayRing struct {
	items []Event
	head  int
	count int
}

func newReplayRing(capacity int) *replayRing {
	return &replayRing{
		items: make([]Event, capacity),
	}
}

func (r *replayRing) push(ev Event) {
	if len(r.items) == 0 {
		return
	}
	idx := (r.head + r.count) % len(r.items)
	r.items[idx] = ev
	if r.count < len(r.items) {
		r.count++
	} else {
		r.head = (r.head + 1) % len(r.items)
	}
}

// after returns all events strictly after lastEventID in chronological order.
// If lastEventID is empty or not present in the ring, it returns nil.
func (r *replayRing) after(lastEventID string) []Event {
	if r == nil || lastEventID == "" || r.count == 0 {
		return nil
	}
	foundIdx := -1
	for i := 0; i < r.count; i++ {
		pos := (r.head + i) % len(r.items)
		if r.items[pos].ID == lastEventID {
			foundIdx = i
			break
		}
	}
	if foundIdx < 0 || foundIdx == r.count-1 {
		return nil
	}
	out := make([]Event, 0, r.count-foundIdx-1)
	for i := foundIdx + 1; i < r.count; i++ {
		pos := (r.head + i) % len(r.items)
		out = append(out, r.items[pos].clone())
	}
	return out
}

// Subscription represents an active tenant-scoped subscription on a Bus.
type Subscription struct {
	bus      *Bus
	id       uint64
	tenantID string
	pattern  string
	ch       chan Event
	dropped  atomic.Int64
	closed   atomic.Bool
	cancel   context.CancelFunc
}

// Events returns the read-only channel that delivers matching events.
func (s *Subscription) Events() <-chan Event {
	return s.ch
}

// Dropped returns the number of events dropped for this subscription because
// its buffer was full when Publish was called.
func (s *Subscription) Dropped() int64 {
	return s.dropped.Load()
}

// Close unsubscribes from the bus and closes the Events channel.
// Close is safe to call multiple times.
func (s *Subscription) Close() {
	if !s.closed.CompareAndSwap(false, true) {
		return
	}
	if s.cancel != nil {
		s.cancel()
	}
	s.bus.removeSubscription(s)
}

// Bus is a thread-safe, fail-closed multi-tenant in-memory event bus.
type Bus struct {
	cfg     busConfig
	seq     atomic.Uint64
	subSeq  atomic.Uint64
	dropped atomic.Int64

	mu     sync.RWMutex
	closed bool
	subs   map[string]map[uint64]*Subscription
	replay map[string]*replayRing
}

// NewBus creates a new multi-tenant event Bus.
func NewBus(opts ...BusOption) *Bus {
	b := &Bus{
		cfg: busConfig{
			replaySize: defaultReplaySize,
			bufferSize: defaultBufferSize,
			clock:      func() time.Time { return time.Now().UTC() },
		},
		subs:   make(map[string]map[uint64]*Subscription),
		replay: make(map[string]*replayRing),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&b.cfg)
		}
	}
	if b.cfg.idGen == nil {
		b.cfg.idGen = func() string {
			return fmt.Sprintf("evt-%d", b.seq.Add(1))
		}
	}
	return b
}

// Publish publishes a new event to topic for the tenant present in ctx.
// It is fail-closed: if ctx has no valid tenant, tenant.Require returns an error.
// Slow subscribers never block Publish; undeliverable events increment the
// subscription and bus dropped counters.
func (b *Bus) Publish(ctx context.Context, topic string, payload any, opts ...PublishOption) (Event, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Event{}, err
	}
	if err := validateTopic(topic); err != nil {
		return Event{}, err
	}

	rawPayload, err := encodePayload(payload)
	if err != nil {
		return Event{}, fmt.Errorf("events: encode payload: %w", err)
	}

	var pcfg publishConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&pcfg)
		}
	}

	id := pcfg.id
	if id == "" {
		id = b.cfg.idGen()
	}

	ev := Event{
		ID:        id,
		TenantID:  tenantID,
		Topic:     topic,
		Type:      pcfg.eventType,
		Payload:   rawPayload,
		Timestamp: b.cfg.clock(),
		Metadata:  pcfg.metadata,
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return Event{}, ErrBusClosed
	}

	if b.cfg.replaySize > 0 {
		ring := b.replay[tenantID]
		if ring == nil {
			ring = newReplayRing(b.cfg.replaySize)
			b.replay[tenantID] = ring
		}
		ring.push(ev.clone())
	}

	tenantSubs := b.subs[tenantID]
	for _, sub := range tenantSubs {
		if !MatchPattern(sub.pattern, topic) {
			continue
		}
		select {
		case sub.ch <- ev.clone():
		default:
			sub.dropped.Add(1)
			b.dropped.Add(1)
		}
	}
	b.mu.Unlock()

	return ev.clone(), nil
}

// Subscribe registers a tenant-scoped subscription for events matching pattern.
// It is fail-closed: if ctx has no valid tenant, tenant.Require returns an error.
// When ctx is cancelled, the subscription is automatically closed.
func (b *Bus) Subscribe(ctx context.Context, pattern string, opts ...SubscribeOption) (*Subscription, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := validatePattern(pattern); err != nil {
		return nil, err
	}

	scfg := subscribeConfig{
		bufferSize: b.cfg.bufferSize,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&scfg)
		}
	}

	subCtx, cancel := context.WithCancel(ctx)
	sub := &Subscription{
		bus:      b,
		id:       b.subSeq.Add(1),
		tenantID: tenantID,
		pattern:  pattern,
		ch:       make(chan Event, scfg.bufferSize),
		cancel:   cancel,
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		cancel()
		return nil, ErrBusClosed
	}

	// Enqueue matching replay events atomically before registering for live
	// delivery so ordering is preserved without duplicates or gaps.
	if scfg.lastEventID != "" {
		if ring := b.replay[tenantID]; ring != nil {
			for _, ev := range ring.after(scfg.lastEventID) {
				if !MatchPattern(pattern, ev.Topic) {
					continue
				}
				select {
				case sub.ch <- ev:
				default:
					sub.dropped.Add(1)
					b.dropped.Add(1)
				}
			}
		}
	}

	if b.subs[tenantID] == nil {
		b.subs[tenantID] = make(map[uint64]*Subscription)
	}
	b.subs[tenantID][sub.id] = sub
	b.mu.Unlock()

	go func() {
		<-subCtx.Done()
		sub.Close()
	}()

	return sub, nil
}

// Replay returns matching events from the tenant's replay ring buffer that
// occurred after lastEventID. It is fail-closed via tenant.Require(ctx).
func (b *Bus) Replay(ctx context.Context, pattern, lastEventID string) ([]Event, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if err := validatePattern(pattern); err != nil {
		return nil, err
	}

	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.closed {
		return nil, ErrBusClosed
	}

	ring := b.replay[tenantID]
	if ring == nil {
		return nil, nil
	}

	candidates := ring.after(lastEventID)
	if len(candidates) == 0 {
		return nil, nil
	}

	out := make([]Event, 0, len(candidates))
	for _, ev := range candidates {
		if MatchPattern(pattern, ev.Topic) {
			out = append(out, ev)
		}
	}
	return out, nil
}

// Dropped returns the total number of events dropped across all subscriptions.
func (b *Bus) Dropped() int64 {
	return b.dropped.Load()
}

// Close closes the bus and all active subscriptions.
func (b *Bus) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	var toClose []*Subscription
	for _, tenantSubs := range b.subs {
		for _, sub := range tenantSubs {
			toClose = append(toClose, sub)
		}
	}
	b.subs = make(map[string]map[uint64]*Subscription)
	b.mu.Unlock()

	for _, sub := range toClose {
		if sub.closed.CompareAndSwap(false, true) {
			if sub.cancel != nil {
				sub.cancel()
			}
			close(sub.ch)
		}
	}
}

func (b *Bus) removeSubscription(sub *Subscription) {
	b.mu.Lock()
	defer b.mu.Unlock()

	tenantSubs := b.subs[sub.tenantID]
	if tenantSubs == nil {
		return
	}
	if _, exists := tenantSubs[sub.id]; !exists {
		return
	}
	delete(tenantSubs, sub.id)
	if len(tenantSubs) == 0 {
		delete(b.subs, sub.tenantID)
	}
	close(sub.ch)
}

func encodePayload(payload any) (json.RawMessage, error) {
	switch v := payload.(type) {
	case nil:
		return nil, nil
	case json.RawMessage:
		if len(v) == 0 {
			return nil, nil
		}
		cp := make(json.RawMessage, len(v))
		copy(cp, v)
		return cp, nil
	case []byte:
		if len(v) == 0 {
			return nil, nil
		}
		cp := make(json.RawMessage, len(v))
		copy(cp, v)
		return cp, nil
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(b), nil
	}
}
