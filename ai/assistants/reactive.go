package assistants

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// FilterFunc decides whether a domain event received on runtime/events.Bus
// should trigger the reactive agent execution.
type FilterFunc func(ctx context.Context, ev events.Event) bool

// PromptBuilder transforms a matching domain event into an agents.RunRequest.
// If RunRequest.AgentID is left empty, EventTrigger.AgentID is used automatically.
type PromptBuilder func(ctx context.Context, ev events.Event) (agents.RunRequest, error)

// EventResultHandler is invoked after an event-triggered agent execution succeeds.
type EventResultHandler func(ctx context.Context, report EventExecutionReport)

// EventErrorHandler is invoked when prompt building, event validation, or agent execution fails.
type EventErrorHandler func(ctx context.Context, triggerID string, ev events.Event, err error)

// EventTrigger configures how an EventAssistant reacts to matching domain events.
type EventTrigger struct {
	ID               string
	TopicPattern     string
	AgentID          string
	Filter           FilterFunc
	BuildRequest     PromptBuilder
	Actor            *identity.Actor
	PublishReplyTo   string
	SubscribeOptions []events.SubscribeOption
	OnResult         EventResultHandler
	OnError          EventErrorHandler
}

// Clone returns a defensive copy of EventTrigger.
func (t EventTrigger) Clone() EventTrigger {
	cp := t
	if t.Actor != nil {
		actorCopy := t.Actor.Clone()
		cp.Actor = &actorCopy
	}
	cp.SubscribeOptions = slices.Clone(t.SubscribeOptions)
	return cp
}

// EventExecutionReport summarizes a single reactive agent execution triggered by an Event.
type EventExecutionReport struct {
	TenantID   string           `json:"tenant_id"`
	TriggerID  string           `json:"trigger_id"`
	Event      events.Event     `json:"event"`
	Request    agents.RunRequest `json:"request"`
	Result     agents.RunResult `json:"result"`
	ExecutedAt time.Time        `json:"executed_at"`
}

// EventAssistantOption configures an EventAssistant.
type EventAssistantOption func(*EventAssistant)

// WithEventClock overrides the clock used to timestamp reactive execution reports.
func WithEventClock(clock func() time.Time) EventAssistantOption {
	return func(a *EventAssistant) {
		if clock != nil {
			a.clock = clock
		}
	}
}

// WithEventErrorHandler sets a global error callback invoked whenever a trigger fails.
func WithEventErrorHandler(fn EventErrorHandler) EventAssistantOption {
	return func(a *EventAssistant) {
		a.onError = fn
	}
}

// WithEventResultHandler sets a global result callback invoked whenever a trigger succeeds.
func WithEventResultHandler(fn EventResultHandler) EventAssistantOption {
	return func(a *EventAssistant) {
		a.onResult = fn
	}
}

type activeTrigger struct {
	tenantID string
	trigger  EventTrigger
	sub      *events.Subscription
	cancel   context.CancelFunc
	done     chan struct{}
}

// EventAssistant subscribes AI agents to topics on runtime/events.Bus with
// per-tenant isolation, optional FilterFunc predicates, and PromptBuilder transformations.
type EventAssistant struct {
	runner   *agents.Runner
	bus      *events.Bus
	clock    func() time.Time
	onResult EventResultHandler
	onError  EventErrorHandler

	processed atomic.Int64
	filtered  atomic.Int64
	failed    atomic.Int64

	mu       sync.RWMutex
	closed   bool
	triggers map[string]map[string]*activeTrigger // tenantID -> triggerID -> activeTrigger
	wg       sync.WaitGroup
}

// NewEventAssistant creates an EventAssistant bound to runner and bus.
func NewEventAssistant(runner *agents.Runner, bus *events.Bus, opts ...EventAssistantOption) (*EventAssistant, error) {
	if runner == nil {
		return nil, ErrNilRunner
	}
	if bus == nil {
		return nil, ErrNilBus
	}
	ea := &EventAssistant{
		runner:   runner,
		bus:      bus,
		clock:    func() time.Time { return time.Now().UTC() },
		triggers: make(map[string]map[string]*activeTrigger),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(ea)
		}
	}
	return ea, nil
}

// DefaultPromptBuilder returns a PromptBuilder that formats the incoming event
// topic, ID, and JSON payload into an agents.RunRequest for agentID.
func DefaultPromptBuilder(agentID, instruction string) PromptBuilder {
	return func(_ context.Context, ev events.Event) (agents.RunRequest, error) {
		var sb strings.Builder
		if strings.TrimSpace(instruction) != "" {
			sb.WriteString(strings.TrimSpace(instruction))
			sb.WriteString("\n\n")
		}
		sb.WriteString("Evento recebido: ")
		sb.WriteString(ev.Topic)
		if ev.ID != "" {
			sb.WriteString(" (id=")
			sb.WriteString(ev.ID)
			sb.WriteString(")")
		}
		if len(ev.Payload) > 0 {
			sb.WriteString("\nPayload JSON:\n")
			sb.Write(ev.Payload)
		}
		extra := maps.Clone(ev.Metadata)
		if extra == nil {
			extra = make(map[string]string, 2)
		}
		extra["event_id"] = ev.ID
		extra["event_topic"] = ev.Topic
		return agents.RunRequest{
			AgentID:      agentID,
			Input:        sb.String(),
			ExtraContext: extra,
		}, nil
	}
}

// Subscribe registers a tenant-scoped reactive trigger on runtime/events.Bus
// (fail-closed via tenant.Require) and starts an asynchronous consumer loop tied
// to ctx and the EventAssistant lifecycle.
func (a *EventAssistant) Subscribe(ctx context.Context, trigger EventTrigger) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}

	trigger.ID = strings.TrimSpace(trigger.ID)
	trigger.TopicPattern = strings.TrimSpace(trigger.TopicPattern)
	trigger.AgentID = strings.TrimSpace(trigger.AgentID)

	if trigger.ID == "" {
		return fmt.Errorf("%w: trigger ID is required", ErrInvalidConfig)
	}
	if trigger.TopicPattern == "" {
		return fmt.Errorf("%w: topic pattern is required", ErrInvalidConfig)
	}
	if trigger.BuildRequest == nil && trigger.AgentID == "" {
		return fmt.Errorf("%w: agent ID or BuildRequest is required", ErrInvalidConfig)
	}
	if trigger.AgentID != "" {
		if _, err := a.runner.GetAgent(ctx, trigger.AgentID); err != nil {
			return err
		}
	}

	cloned := trigger.Clone()
	if cloned.BuildRequest == nil {
		cloned.BuildRequest = DefaultPromptBuilder(cloned.AgentID, "")
	}

	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return events.ErrBusClosed
	}
	byTenant := a.triggers[tenantID]
	if byTenant == nil {
		byTenant = make(map[string]*activeTrigger)
		a.triggers[tenantID] = byTenant
	}
	if _, exists := byTenant[cloned.ID]; exists {
		a.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrDuplicateTrigger, cloned.ID)
	}

	workerCtx, cancel := context.WithCancel(ctx)
	sub, subErr := a.bus.Subscribe(workerCtx, cloned.TopicPattern, cloned.SubscribeOptions...)
	if subErr != nil {
		cancel()
		if len(byTenant) == 0 {
			delete(a.triggers, tenantID)
		}
		a.mu.Unlock()
		return subErr
	}

	at := &activeTrigger{
		tenantID: tenantID,
		trigger:  cloned,
		sub:      sub,
		cancel:   cancel,
		done:     make(chan struct{}),
	}
	byTenant[cloned.ID] = at
	a.wg.Add(1)
	a.mu.Unlock()

	go a.consumeLoop(workerCtx, at)
	return nil
}

// HandleEvent processes a single event synchronously against a registered trigger
// for the tenant in ctx (fail-closed). It returns (report, handled, error), where
// handled is false when FilterFunc rejects the event or the topic does not match.
func (a *EventAssistant) HandleEvent(ctx context.Context, triggerID string, ev events.Event) (EventExecutionReport, bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return EventExecutionReport{}, false, err
	}
	triggerID = strings.TrimSpace(triggerID)

	a.mu.RLock()
	var at *activeTrigger
	if byTenant := a.triggers[tenantID]; byTenant != nil {
		at = byTenant[triggerID]
	}
	a.mu.RUnlock()

	if at == nil {
		return EventExecutionReport{}, false, fmt.Errorf("%w: %s", ErrTriggerNotFound, triggerID)
	}
	return a.processEvent(ctx, tenantID, at.trigger, ev)
}

// Unsubscribe stops and removes a registered trigger for the tenant in ctx.
func (a *EventAssistant) Unsubscribe(ctx context.Context, triggerID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	triggerID = strings.TrimSpace(triggerID)

	a.mu.Lock()
	var at *activeTrigger
	if byTenant := a.triggers[tenantID]; byTenant != nil {
		at = byTenant[triggerID]
		if at != nil {
			delete(byTenant, triggerID)
			if len(byTenant) == 0 {
				delete(a.triggers, tenantID)
			}
		}
	}
	a.mu.Unlock()

	if at == nil {
		return fmt.Errorf("%w: %s", ErrTriggerNotFound, triggerID)
	}

	at.sub.Close()
	at.cancel()
	<-at.done
	return nil
}

// ListTriggers returns the IDs of all active triggers registered for the tenant in ctx.
func (a *EventAssistant) ListTriggers(ctx context.Context) ([]string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	a.mu.RLock()
	defer a.mu.RUnlock()

	byTenant := a.triggers[tenantID]
	if len(byTenant) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(byTenant))
	for id := range byTenant {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}

// Stats returns atomic counters of processed, filtered-out, and failed events.
func (a *EventAssistant) Stats() (processed, filtered, failed int64) {
	return a.processed.Load(), a.filtered.Load(), a.failed.Load()
}

// Close unsubscribes all active triggers across tenants and waits for in-flight
// event executions to finish cleanly.
func (a *EventAssistant) Close() {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		a.wg.Wait()
		return
	}
	a.closed = true
	var all []*activeTrigger
	for _, byTenant := range a.triggers {
		for _, at := range byTenant {
			all = append(all, at)
		}
	}
	a.triggers = make(map[string]map[string]*activeTrigger)
	a.mu.Unlock()

	for _, at := range all {
		at.sub.Close()
		at.cancel()
	}
	a.wg.Wait()
}

func (a *EventAssistant) consumeLoop(ctx context.Context, at *activeTrigger) {
	defer func() {
		close(at.done)
		a.wg.Done()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-at.sub.Events():
			if !ok {
				return
			}
			tenantCtx, err := tenant.WithTenant(ctx, at.tenantID)
			if err != nil {
				a.failed.Add(1)
				a.reportError(ctx, at.trigger, ev, err)
				continue
			}
			_, _, _ = a.processEvent(tenantCtx, at.tenantID, at.trigger, ev)
		}
	}
}

func (a *EventAssistant) processEvent(
	ctx context.Context,
	tenantID string,
	trig EventTrigger,
	ev events.Event,
) (EventExecutionReport, bool, error) {
	// Enforce strict tenant match between subscription tenant and incoming event.
	if ev.TenantID != "" && ev.TenantID != tenantID {
		err := fmt.Errorf("%w: event tenant %q mismatches subscription tenant %q", tenant.ErrInvalidTenant, ev.TenantID, tenantID)
		a.failed.Add(1)
		a.reportError(ctx, trig, ev, err)
		return EventExecutionReport{}, false, err
	}
	if !events.MatchPattern(trig.TopicPattern, ev.Topic) {
		a.filtered.Add(1)
		return EventExecutionReport{}, false, nil
	}

	runCtx := ctx
	if trig.Actor != nil {
		actor := trig.Actor.Clone()
		if actor.TenantID == "" {
			actor.TenantID = tenantID
		}
		runCtx = identity.WithActor(runCtx, actor)
	} else if _, hasActor := identity.FromContext(runCtx); !hasActor {
		runCtx = identity.WithActor(runCtx, identity.Actor{
			ID:       "event-trigger:" + trig.ID,
			Type:     identity.TypeSystem,
			TenantID: tenantID,
		})
	}

	if trig.Filter != nil && !trig.Filter(runCtx, ev) {
		a.filtered.Add(1)
		return EventExecutionReport{}, false, nil
	}

	req, err := trig.BuildRequest(runCtx, ev)
	if err != nil {
		a.failed.Add(1)
		a.reportError(runCtx, trig, ev, err)
		return EventExecutionReport{}, false, err
	}
	if strings.TrimSpace(req.AgentID) == "" {
		req.AgentID = trig.AgentID
	}
	if strings.TrimSpace(req.AgentID) == "" {
		err := fmt.Errorf("%w: empty agent_id produced for trigger %q", ErrInvalidConfig, trig.ID)
		a.failed.Add(1)
		a.reportError(runCtx, trig, ev, err)
		return EventExecutionReport{}, false, err
	}

	res, err := a.runner.Run(runCtx, req)
	if err != nil {
		a.failed.Add(1)
		a.reportError(runCtx, trig, ev, err)
		return EventExecutionReport{}, true, err
	}

	a.processed.Add(1)
	report := EventExecutionReport{
		TenantID:   tenantID,
		TriggerID:  trig.ID,
		Event:      ev,
		Request:    req,
		Result:     res,
		ExecutedAt: a.clock(),
	}

	if strings.TrimSpace(trig.PublishReplyTo) != "" {
		replyPayload := map[string]any{
			"trigger_id":       trig.ID,
			"source_event_id":  ev.ID,
			"source_topic":     ev.Topic,
			"agent_id":         req.AgentID,
			"session_id":       req.SessionID,
			"content":          res.Content,
			"handoff":          res.HandoffRequested,
			"handoff_reason":   res.HandoffReason,
			"cost_micro_cents": res.TotalUsage.CostMicroCents,
		}
		if _, pubErr := a.bus.Publish(runCtx, strings.TrimSpace(trig.PublishReplyTo), replyPayload); pubErr != nil {
			a.failed.Add(1)
			a.reportError(runCtx, trig, ev, pubErr)
			return report, true, pubErr
		}
	}

	if trig.OnResult != nil {
		trig.OnResult(runCtx, report)
	}
	if a.onResult != nil {
		a.onResult(runCtx, report)
	}
	return report, true, nil
}

func (a *EventAssistant) reportError(ctx context.Context, trig EventTrigger, ev events.Event, err error) {
	if trig.OnError != nil {
		trig.OnError(ctx, trig.ID, ev, err)
	}
	if a.onError != nil {
		a.onError(ctx, trig.ID, ev, err)
	}
}
