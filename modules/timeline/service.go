package timeline

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// Option configures a Service instance.
type Option func(*Service)

// WithClock overrides the clock function used to stamp CreatedAt and default OccurredAt.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithIDGenerator overrides the ID generator used when Item.ID is empty.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.newID = fn
		}
	}
}

// Service manages multi-tenant timeline items with fail-closed tenant enforcement
// and automatic actor capture from context.
type Service struct {
	store Store
	now   func() time.Time
	newID func() string
}

// NewService creates a Service backed by store.
func NewService(store Store, opts ...Option) *Service {
	svc := &Service{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
		newID: defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

// Append validates, enriches, and persists a new timeline item for the tenant in ctx.
func (s *Service) Append(ctx context.Context, item Item) (Item, error) {
	if s.store == nil {
		return Item{}, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Item{}, tenant.ErrMissingTenant
	}

	item = item.Clone()
	item.SubjectType = strings.TrimSpace(item.SubjectType)
	item.SubjectID = strings.TrimSpace(item.SubjectID)
	item.Kind = strings.TrimSpace(item.Kind)
	item.Title = strings.TrimSpace(item.Title)

	if item.SubjectType == "" || item.SubjectID == "" {
		return Item{}, ErrEmptySubject
	}
	if item.Kind == "" {
		return Item{}, ErrEmptyKind
	}
	if item.Title == "" {
		return Item{}, ErrEmptyTitle
	}

	item.TenantID = tenantID
	if strings.TrimSpace(item.ID) == "" {
		item.ID = s.newID()
	}

	now := s.now().UTC()
	item.CreatedAt = now
	if item.OccurredAt.IsZero() {
		item.OccurredAt = now
	} else {
		item.OccurredAt = item.OccurredAt.UTC()
	}

	if item.ActorID == "" && item.ActorType == "" {
		actor, _ := identity.FromContext(ctx)
		item.ActorID = actor.ID
		item.ActorType = actor.Type
	}

	if err := s.store.Append(ctx, item); err != nil {
		return Item{}, err
	}
	return item.Clone(), nil
}

// Get retrieves a timeline item by ID within the tenant in ctx.
func (s *Service) Get(ctx context.Context, id string) (Item, error) {
	if s.store == nil {
		return Item{}, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Item{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(id) == "" {
		return Item{}, ErrEmptyID
	}
	return s.store.Get(ctx, tenantID, id)
}

// List returns timeline items for the tenant in ctx matching opts.
func (s *Service) List(ctx context.Context, opts ListOptions) ([]Item, error) {
	if s.store == nil {
		return nil, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return nil, tenant.ErrMissingTenant
	}
	return s.store.List(ctx, tenantID, opts)
}

// Pin marks an existing timeline item as pinned within the tenant in ctx.
func (s *Service) Pin(ctx context.Context, id string) (Item, error) {
	return s.mutate(ctx, id, func(item *Item) {
		item.Pinned = true
	})
}

// Unpin removes the pinned flag from an existing timeline item within the tenant in ctx.
func (s *Service) Unpin(ctx context.Context, id string) (Item, error) {
	return s.mutate(ctx, id, func(item *Item) {
		item.Pinned = false
	})
}

// Archive marks an existing timeline item as archived within the tenant in ctx.
func (s *Service) Archive(ctx context.Context, id string) (Item, error) {
	return s.mutate(ctx, id, func(item *Item) {
		item.Archived = true
	})
}

// Delete removes a timeline item by ID within the tenant in ctx.
func (s *Service) Delete(ctx context.Context, id string) error {
	if s.store == nil {
		return ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return tenant.ErrMissingTenant
	}
	if strings.TrimSpace(id) == "" {
		return ErrEmptyID
	}
	return s.store.Delete(ctx, tenantID, id)
}

func (s *Service) mutate(ctx context.Context, id string, fn func(*Item)) (Item, error) {
	if s.store == nil {
		return Item{}, ErrNilStore
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return Item{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(id) == "" {
		return Item{}, ErrEmptyID
	}

	item, err := s.store.Get(ctx, tenantID, id)
	if err != nil {
		return Item{}, err
	}
	fn(&item)
	if err := s.store.Update(ctx, item); err != nil {
		return Item{}, err
	}
	return item.Clone(), nil
}

func defaultIDGenerator() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return "tl_" + hex.EncodeToString(b[:])
}
