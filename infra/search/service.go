package search

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// Option configures a Service.
type Option func(*Service)

// WithAccessFilter configures a fine-grained authorization filter evaluated
// on every candidate document before returning hits or computing facets.
func WithAccessFilter(fn AccessFilter) Option {
	return func(s *Service) {
		s.accessFilter = fn
	}
}

// WithClock overrides the clock used to stamp Document.UpdatedAt when omitted.
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// Service provides fail-closed multi-tenant search and document indexing over an Index.
type Service struct {
	index        Index
	accessFilter AccessFilter
	clock        func() time.Time
}

// NewService creates a multi-tenant search Service backed by index.
// When index is nil, a new MemoryIndex is used automatically.
func NewService(index Index, opts ...Option) *Service {
	if index == nil {
		index = NewMemoryIndex()
	}
	s := &Service{
		index: index,
		clock: func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Index returns the underlying Index implementation.
func (s *Service) Index() Index {
	return s.index
}

// IndexDocument upserts a single document scoped strictly to the tenant in ctx.
// If doc.TenantID is already set to a different tenant, ErrInvalidDocument is returned.
func (s *Service) IndexDocument(ctx context.Context, doc Document) (Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, err
	}
	if existingTenant := strings.TrimSpace(doc.TenantID); existingTenant != "" && existingTenant != tenantID {
		return Document{}, ErrInvalidDocument
	}
	doc.TenantID = tenantID

	normalized, err := normalizeDocument(doc, s.clock().UTC())
	if err != nil {
		return Document{}, err
	}
	if err := s.index.Upsert(ctx, normalized); err != nil {
		return Document{}, err
	}
	return normalized.Clone(), nil
}

// Upsert is an alias for IndexDocument returning only error for convenience.
func (s *Service) Upsert(ctx context.Context, doc Document) error {
	_, err := s.IndexDocument(ctx, doc)
	return err
}

// IndexBatch upserts multiple documents within the current tenant in ctx.
func (s *Service) IndexBatch(ctx context.Context, docs []Document) error {
	if _, err := tenant.Require(ctx); err != nil {
		return err
	}
	for _, d := range docs {
		if _, err := s.IndexDocument(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

// Delete removes a document by ID within the tenant in ctx.
func (s *Service) Delete(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	return s.index.Delete(ctx, tenantID, strings.TrimSpace(id))
}

// DeleteByEntity removes any document matching (entityType, entityID) within the tenant in ctx.
func (s *Service) DeleteByEntity(ctx context.Context, entityType, entityID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	return s.index.DeleteByEntity(ctx, tenantID, strings.TrimSpace(entityType), strings.TrimSpace(entityID))
}

// Search executes a fail-closed multi-tenant full-text query, automatically
// propagating the authenticated identity.Actor roles and any configured AccessFilter.
func (s *Service) Search(ctx context.Context, query Query) (SearchResult, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return SearchResult{}, err
	}

	q := query
	actor, hasActor := identity.FromContext(ctx)
	if hasActor {
		actorCopy := actor.Clone()
		q.actor = &actorCopy
		if len(actorCopy.Roles) > 0 {
			merged := slices.Clone(q.ActorRoles)
			for _, r := range actorCopy.Roles {
				if v := strings.TrimSpace(r); v != "" && !slices.Contains(merged, v) {
					merged = append(merged, v)
				}
			}
			q.ActorRoles = merged
		}
	}
	q.accessFilter = s.accessFilter

	return s.index.Search(ctx, tenantID, q)
}
