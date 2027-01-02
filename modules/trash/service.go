package trash

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Option configures a Service.
type Option func(*Service)

// WithEventBus attaches a runtime/events bus for emitting trash lifecycle events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock overrides the clock used for DeletedAt, PurgeAfter, and RestoredAt.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// WithDefaultRetention configures the default retention duration before purge.
func WithDefaultRetention(d time.Duration) Option {
	return func(s *Service) {
		if d > 0 {
			s.defaultRetention = d
		}
	}
}

// Service provides multi-tenant fail-closed soft-delete, restore, and purge operations.
type Service struct {
	store            Store
	bus              *events.Bus
	clock            func() time.Time
	defaultRetention time.Duration

	mu        sync.RWMutex
	restorers map[string]RestoreHandler
	purgers   map[string]PurgeHandler
}

// NewService creates a new trash Service backed by store.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store:            store,
		clock:            time.Now,
		defaultRetention: DefaultRetention,
		restorers:        make(map[string]RestoreHandler),
		purgers:          make(map[string]PurgeHandler),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// RegisterRestorer registers a polymorphic RestoreHandler for entityType.
func (s *Service) RegisterRestorer(entityType string, fn RestoreHandler) {
	et := strings.TrimSpace(entityType)
	if et == "" || fn == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.restorers[et] = fn
}

// RegisterPurger registers a polymorphic PurgeHandler for entityType.
func (s *Service) RegisterPurger(entityType string, fn PurgeHandler) {
	et := strings.TrimSpace(entityType)
	if et == "" || fn == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purgers[et] = fn
}

// MoveToTrash stores a snapshot of an entity in the trash bin and emits trash.item.deleted.
func (s *Service) MoveToTrash(ctx context.Context, input MoveInput) (TrashItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TrashItem{}, err
	}
	entityType := strings.TrimSpace(input.EntityType)
	entityID := strings.TrimSpace(input.EntityID)
	displayName := strings.TrimSpace(input.DisplayName)
	if entityType == "" || entityID == "" || displayName == "" {
		return TrashItem{}, ErrInvalidInput
	}

	deletedBy := strings.TrimSpace(input.DeletedBy)
	if deletedBy == "" {
		if p, ok := identity.FromContext(ctx); ok && strings.TrimSpace(p.ID) != "" {
			deletedBy = p.ID
		} else {
			deletedBy = "system"
		}
	}

	id := strings.TrimSpace(input.ID)
	if id == "" {
		id = newID("tr_")
	}

	now := s.clock().UTC()
	retention := input.Retention
	if retention <= 0 {
		retention = s.defaultRetention
	}

	item := TrashItem{
		ID:          id,
		TenantID:    tenantID,
		EntityType:  entityType,
		EntityID:    entityID,
		DisplayName: displayName,
		PayloadJSON: append(json.RawMessage(nil), input.PayloadJSON...),
		Metadata:    cloneMetadata(input.Metadata),
		DeletedBy:   deletedBy,
		Reason:      strings.TrimSpace(input.Reason),
		DeletedAt:   now,
		PurgeAfter:  now.Add(retention),
	}

	if err := s.store.Put(ctx, item); err != nil {
		return TrashItem{}, err
	}
	s.emit(ctx, EventItemDeleted, item)
	return cloneItem(item), nil
}

// Get retrieves a trash item by id within the current tenant.
func (s *Service) Get(ctx context.Context, id string) (TrashItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TrashItem{}, err
	}
	return s.store.Get(ctx, tenantID, strings.TrimSpace(id))
}

// List returns trash items matching filter within the current tenant.
func (s *Service) List(ctx context.Context, filter ListFilter) ([]TrashItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.List(ctx, tenantID, filter)
}

// Restore executes any registered RestoreHandler for the item's entity type.
// If the handler returns an error, the item is NOT marked as restored.
// On success, the item is marked restored and trash.item.restored is emitted.
func (s *Service) Restore(ctx context.Context, id, restoredBy string) (TrashItem, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TrashItem{}, err
	}
	id = strings.TrimSpace(id)
	item, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return TrashItem{}, err
	}
	if item.IsRestored() {
		return TrashItem{}, ErrAlreadyRestored
	}

	s.mu.RLock()
	handler := s.restorers[item.EntityType]
	s.mu.RUnlock()
	if handler != nil {
		if err := handler(ctx, cloneItem(item)); err != nil {
			return TrashItem{}, fmt.Errorf("trash: restore handler failed: %w", err)
		}
	}

	actor := strings.TrimSpace(restoredBy)
	if actor == "" {
		if p, ok := identity.FromContext(ctx); ok && strings.TrimSpace(p.ID) != "" {
			actor = p.ID
		} else {
			actor = "system"
		}
	}

	updated, err := s.store.MarkRestored(ctx, tenantID, id, actor, s.clock().UTC())
	if err != nil {
		return TrashItem{}, err
	}
	s.emit(ctx, EventItemRestored, updated)
	return updated, nil
}

// Purge executes any registered PurgeHandler, permanently deletes the item,
// and emits trash.item.purged.
func (s *Service) Purge(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	id = strings.TrimSpace(id)
	item, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return err
	}

	s.mu.RLock()
	handler := s.purgers[item.EntityType]
	s.mu.RUnlock()
	if handler != nil {
		if err := handler(ctx, cloneItem(item)); err != nil {
			return fmt.Errorf("trash: purge handler failed: %w", err)
		}
	}

	if err := s.store.Delete(ctx, tenantID, id); err != nil {
		return err
	}
	s.emit(ctx, EventItemPurged, item)
	return nil
}

// PurgeExpired permanently removes all unrestored items whose PurgeAfter has elapsed.
func (s *Service) PurgeExpired(ctx context.Context) (int64, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	expired, err := s.store.ListExpired(ctx, tenantID, s.clock().UTC())
	if err != nil {
		return 0, err
	}

	var count int64
	for _, item := range expired {
		s.mu.RLock()
		handler := s.purgers[item.EntityType]
		s.mu.RUnlock()
		if handler != nil {
			if err := handler(ctx, cloneItem(item)); err != nil {
				return count, fmt.Errorf("trash: purge handler failed for %s: %w", item.ID, err)
			}
		}
		if err := s.store.Delete(ctx, tenantID, item.ID); err != nil {
			return count, err
		}
		s.emit(ctx, EventItemPurged, item)
		count++
	}
	return count, nil
}

func (s *Service) emit(ctx context.Context, eventType string, item TrashItem) {
	if s.bus == nil {
		return
	}
	payload, err := json.Marshal(item)
	if err != nil {
		return
	}
	_, _ = s.bus.Publish(ctx, eventType, json.RawMessage(payload))
}

func newID(prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
	}
	return prefix + hex.EncodeToString(b[:])
}
