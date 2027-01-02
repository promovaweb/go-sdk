package tags

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// Option configures a Service instance.
type Option func(*Service)

// WithClock overrides the clock function used to populate Tag.CreatedAt.
func WithClock(now func() time.Time) Option {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// WithIDGenerator overrides the ID generator used when creating new tags.
func WithIDGenerator(gen func() string) Option {
	return func(s *Service) {
		if gen != nil {
			s.newID = gen
		}
	}
}

// Service manages multi-tenant tags and polymorphic associations.
// Every method enforces fail-closed tenant resolution via tenant.FromContext.
type Service struct {
	store Store
	now   func() time.Time
	newID func() string
}

var fallbackSeq atomic.Uint64

func defaultIDGenerator() string {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return "tag_" + hex.EncodeToString(buf[:])
	}
	return fmt.Sprintf("tag_%d", fallbackSeq.Add(1))
}

// NewService creates a new tags Service backed by store.
// If store is nil, a new MemoryStore is used.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
		newID: defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func requireTenant(ctx context.Context) (string, error) {
	id, ok := tenant.FromContext(ctx)
	if !ok {
		return "", tenant.ErrMissingTenant
	}
	return id, nil
}

// FindOrCreate returns an existing tag matching (tenant, tagType, Slugify(name))
// or creates a new one idempotently.
func (s *Service) FindOrCreate(ctx context.Context, name, tagType string) (Tag, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Tag{}, err
	}

	trimmed := strings.TrimSpace(name)
	slug := Slugify(trimmed)
	if trimmed == "" || slug == "" {
		return Tag{}, ErrInvalidName
	}

	tagType = strings.TrimSpace(tagType)

	if existing, ok, err := s.store.FindBySlug(ctx, tenantID, tagType, slug); err != nil {
		return Tag{}, err
	} else if ok {
		return existing, nil
	}

	tag := Tag{
		ID:        s.newID(),
		TenantID:  tenantID,
		Name:      trimmed,
		Slug:      slug,
		Type:      tagType,
		CreatedAt: s.now(),
	}
	return s.store.Create(ctx, tag)
}

// List returns all tags for the current tenant, optionally filtered by tagType.
func (s *Service) List(ctx context.Context, tagType string) ([]Tag, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.List(ctx, tenantID, strings.TrimSpace(tagType))
}

// Delete removes tagID and all its associations from the current tenant.
func (s *Service) Delete(ctx context.Context, tagID string) error {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(tagID) == "" {
		return ErrInvalidTagID
	}
	return s.store.Delete(ctx, tenantID, tagID)
}

// Attach associates one or more tags with subject in the current tenant.
func (s *Service) Attach(ctx context.Context, subject Subject, tagIDs ...string) error {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return err
	}
	if err := subject.Validate(); err != nil {
		return err
	}
	for _, id := range tagIDs {
		if strings.TrimSpace(id) == "" {
			return ErrInvalidTagID
		}
	}
	return s.store.Attach(ctx, tenantID, subject, tagIDs)
}

// Detach removes one or more tag associations from subject in the current tenant.
func (s *Service) Detach(ctx context.Context, subject Subject, tagIDs ...string) error {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return err
	}
	if err := subject.Validate(); err != nil {
		return err
	}
	for _, id := range tagIDs {
		if strings.TrimSpace(id) == "" {
			return ErrInvalidTagID
		}
	}
	return s.store.Detach(ctx, tenantID, subject, tagIDs)
}

// Sync replaces all tags associated with subject in the current tenant by tagIDs.
func (s *Service) Sync(ctx context.Context, subject Subject, tagIDs ...string) error {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return err
	}
	if err := subject.Validate(); err != nil {
		return err
	}
	for _, id := range tagIDs {
		if strings.TrimSpace(id) == "" {
			return ErrInvalidTagID
		}
	}
	return s.store.Sync(ctx, tenantID, subject, tagIDs)
}

// TagsForSubject returns all tags attached to subject in the current tenant.
func (s *Service) TagsForSubject(ctx context.Context, subject Subject) ([]Tag, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	if err := subject.Validate(); err != nil {
		return nil, err
	}
	return s.store.TagsForSubject(ctx, tenantID, subject)
}

// SubjectsWithTag returns all subject IDs of subjectType that carry tagID in the current tenant.
func (s *Service) SubjectsWithTag(ctx context.Context, tagID, subjectType string) ([]string, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(tagID) == "" {
		return nil, ErrInvalidTagID
	}
	return s.store.SubjectsWithTag(ctx, tenantID, tagID, strings.TrimSpace(subjectType))
}
