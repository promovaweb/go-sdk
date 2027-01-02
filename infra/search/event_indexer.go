package search

import (
	"context"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// EventOperation describes whether a mapped domain event should upsert or delete
// an entry in the search index.
type EventOperation string

const (
	// EventOpIgnore skips index changes for the event.
	EventOpIgnore EventOperation = "ignore"
	// EventOpUpsert inserts or updates the mapped Document in the search index.
	EventOpUpsert EventOperation = "upsert"
	// EventOpDelete removes the mapped Document ID or (EntityType, EntityID) from the index.
	EventOpDelete EventOperation = "delete"
)

// EventAction is returned by an EventMapperFunc to instruct EventIndexer how
// to synchronize a domain event with the search index.
type EventAction struct {
	Operation  EventOperation
	Document   Document
	ID         string
	EntityType string
	EntityID   string
}

// UpsertAction builds an EventAction that indexes or updates doc.
func UpsertAction(doc Document) EventAction {
	return EventAction{
		Operation: EventOpUpsert,
		Document:  doc,
	}
}

// DeleteEntityAction builds an EventAction that removes (entityType, entityID) from the index.
func DeleteEntityAction(entityType, entityID string) EventAction {
	return EventAction{
		Operation:  EventOpDelete,
		EntityType: entityType,
		EntityID:   entityID,
	}
}

// DeleteIDAction builds an EventAction that removes a specific document ID from the index.
func DeleteIDAction(id string) EventAction {
	return EventAction{
		Operation: EventOpDelete,
		ID:        id,
	}
}

// IgnoreAction builds an EventAction that leaves the search index untouched.
func IgnoreAction() EventAction {
	return EventAction{
		Operation: EventOpIgnore,
	}
}

// EventMapperFunc translates a runtime/events.Event into an EventAction.
type EventMapperFunc func(ctx context.Context, ev events.Event) (EventAction, error)

// EventIndexerOption configures an EventIndexer.
type EventIndexerOption func(*EventIndexer)

// WithEventErrorHandler registers a callback invoked whenever mapping or indexing an event fails.
func WithEventErrorHandler(fn func(ev events.Event, err error)) EventIndexerOption {
	return func(ei *EventIndexer) {
		ei.onError = fn
	}
}

// WithEventBufferSize sets the per-tenant subscription channel capacity used by AttachTenant.
func WithEventBufferSize(size int) EventIndexerOption {
	return func(ei *EventIndexer) {
		if size > 0 {
			ei.bufferSize = size
		}
	}
}

type mapperEntry struct {
	pattern string
	mapper  EventMapperFunc
}

// EventIndexer synchronizes domain events from runtime/events.Bus into a search Service.
type EventIndexer struct {
	service    *Service
	onError    func(ev events.Event, err error)
	bufferSize int

	mu      sync.RWMutex
	mappers []mapperEntry
	subs    []*events.Subscription
	wg      sync.WaitGroup
}

// NewEventIndexer constructs an EventIndexer writing to service.
func NewEventIndexer(service *Service, opts ...EventIndexerOption) *EventIndexer {
	if service == nil {
		service = NewService(nil)
	}
	ei := &EventIndexer{
		service:    service,
		bufferSize: 128,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(ei)
		}
	}
	return ei
}

// RegisterEventMapper registers an EventMapperFunc for a topic or wildcard pattern
// (such as "crm.deal.created", "tickets.ticket.*", or "trash.item.deleted").
func (ei *EventIndexer) RegisterEventMapper(topic string, mapper EventMapperFunc) {
	pattern := strings.TrimSpace(topic)
	if pattern == "" || mapper == nil {
		return
	}
	ei.mu.Lock()
	defer ei.mu.Unlock()

	for i := range ei.mappers {
		if ei.mappers[i].pattern == pattern {
			ei.mappers[i].mapper = mapper
			return
		}
	}
	ei.mappers = append(ei.mappers, mapperEntry{
		pattern: pattern,
		mapper:  mapper,
	})
}

// HandleEvent processes a single events.Event synchronously under the event's TenantID.
// This can be called directly in tests, custom hooks, or outbox consumers, and is
// invoked automatically for active Bus subscriptions created via Attach / AttachTenant.
func (ei *EventIndexer) HandleEvent(ctx context.Context, ev events.Event) error {
	tenantCtx, err := tenant.WithTenant(ctx, strings.TrimSpace(ev.TenantID))
	if err != nil {
		ei.reportError(ev, err)
		return err
	}

	ei.mu.RLock()
	matched := make([]EventMapperFunc, 0, 2)
	for _, entry := range ei.mappers {
		if events.MatchPattern(entry.pattern, ev.Topic) {
			matched = append(matched, entry.mapper)
		}
	}
	ei.mu.RUnlock()

	var firstErr error
	for _, mapper := range matched {
		action, err := mapper(tenantCtx, ev)
		if err != nil {
			ei.reportError(ev, err)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}

		if applyErr := ei.applyAction(tenantCtx, ev, action); applyErr != nil {
			ei.reportError(ev, applyErr)
			if firstErr == nil {
				firstErr = applyErr
			}
		}
	}
	return firstErr
}

func (ei *EventIndexer) applyAction(tenantCtx context.Context, ev events.Event, action EventAction) error {
	switch action.Operation {
	case EventOpIgnore, "":
		return nil

	case EventOpUpsert:
		doc := action.Document
		if strings.TrimSpace(doc.TenantID) == "" {
			doc.TenantID = ev.TenantID
		}
		if doc.UpdatedAt.IsZero() && !ev.Timestamp.IsZero() {
			doc.UpdatedAt = ev.Timestamp.UTC()
		}
		_, err := ei.service.IndexDocument(tenantCtx, doc)
		return err

	case EventOpDelete:
		entityType := strings.TrimSpace(action.EntityType)
		entityID := strings.TrimSpace(action.EntityID)
		if entityType == "" {
			entityType = strings.TrimSpace(action.Document.EntityType)
		}
		if entityID == "" {
			entityID = strings.TrimSpace(action.Document.EntityID)
		}
		if entityType != "" && entityID != "" {
			return ei.service.DeleteByEntity(tenantCtx, entityType, entityID)
		}
		id := strings.TrimSpace(action.ID)
		if id == "" {
			id = strings.TrimSpace(action.Document.ID)
		}
		if id == "" {
			return ErrInvalidDocument
		}
		if err := ei.service.Delete(tenantCtx, id); err != nil && err != ErrNotFound {
			return err
		}
		return nil

	default:
		return nil
	}
}

// Attach subscribes the EventIndexer to bus for one or more tenant IDs.
// Because runtime/events.Bus is fail-closed and strictly partitioned per tenant,
// pass every tenant ID whose events should be auto-indexed in background goroutines
// (or call AttachTenant dynamically when onboarding new tenants).
func (ei *EventIndexer) Attach(bus *events.Bus, tenantIDs ...string) error {
	if bus == nil {
		return nil
	}
	for _, tid := range tenantIDs {
		tid = strings.TrimSpace(tid)
		if tid == "" {
			continue
		}
		ctx, err := tenant.WithTenant(context.Background(), tid)
		if err != nil {
			return err
		}
		if err := ei.AttachTenant(ctx, bus); err != nil {
			return err
		}
	}
	return nil
}

// AttachTenant subscribes to wildcard "*" on bus for the tenant present in ctx
// and processes all matching registered topic mappers asynchronously.
func (ei *EventIndexer) AttachTenant(ctx context.Context, bus *events.Bus) error {
	if bus == nil {
		return nil
	}
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}

	sub, err := bus.Subscribe(ctx, "*", events.WithBufferSize(ei.bufferSize))
	if err != nil {
		return err
	}

	ei.mu.Lock()
	ei.subs = append(ei.subs, sub)
	ei.wg.Add(1)
	ei.mu.Unlock()

	go func() {
		defer ei.wg.Done()
		for ev := range sub.Events() {
			_ = ei.HandleEvent(context.Background(), ev)
		}
	}()

	return nil
}

// Close unsubscribes all active Bus subscriptions and waits for in-flight
// background event handlers to finish.
func (ei *EventIndexer) Close() {
	ei.mu.Lock()
	subs := ei.subs
	ei.subs = nil
	ei.mu.Unlock()

	for _, sub := range subs {
		sub.Close()
	}
	ei.wg.Wait()
}

func (ei *EventIndexer) reportError(ev events.Event, err error) {
	if ei.onError != nil && err != nil {
		ei.onError(ev, err)
	}
}
