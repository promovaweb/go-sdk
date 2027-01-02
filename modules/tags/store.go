package tags

import (
	"cmp"
	"context"
	"slices"
	"sync"
)

// Store defines the persistence contract for multi-tenant tags and polymorphic
// subject associations. All operations are strictly scoped to tenantID.
type Store interface {
	FindBySlug(ctx context.Context, tenantID, tagType, slug string) (Tag, bool, error)
	Get(ctx context.Context, tenantID, tagID string) (Tag, bool, error)
	Create(ctx context.Context, tag Tag) (Tag, error)
	List(ctx context.Context, tenantID, tagType string) ([]Tag, error)
	Delete(ctx context.Context, tenantID, tagID string) error
	Attach(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
	Detach(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
	Sync(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
	TagsForSubject(ctx context.Context, tenantID string, subject Subject) ([]Tag, error)
	SubjectsWithTag(ctx context.Context, tenantID, tagID, subjectType string) ([]string, error)
}

type slugKey struct {
	tagType string
	slug    string
}

type tenantBucket struct {
	tags       map[string]Tag
	bySlug     map[slugKey]string
	subjectTag map[Subject]map[string]struct{}
	tagSubject map[string]map[Subject]struct{}
}

func newTenantBucket() *tenantBucket {
	return &tenantBucket{
		tags:       make(map[string]Tag),
		bySlug:     make(map[slugKey]string),
		subjectTag: make(map[Subject]map[string]struct{}),
		tagSubject: make(map[string]map[Subject]struct{}),
	}
}

// MemoryStore is a thread-safe in-memory Store isolated by TenantID.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}

// NewMemoryStore creates an empty thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]*tenantBucket),
	}
}

func (m *MemoryStore) bucket(tenantID string) *tenantBucket {
	b, ok := m.tenants[tenantID]
	if !ok {
		b = newTenantBucket()
		m.tenants[tenantID] = b
	}
	return b
}

// FindBySlug looks up a tag by (tenantID, tagType, slug).
func (m *MemoryStore) FindBySlug(_ context.Context, tenantID, tagType, slug string) (Tag, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return Tag{}, false, nil
	}
	id, ok := b.bySlug[slugKey{tagType: tagType, slug: slug}]
	if !ok {
		return Tag{}, false, nil
	}
	tag, ok := b.tags[id]
	return tag, ok, nil
}

// Get retrieves a tag by ID within tenantID.
func (m *MemoryStore) Get(_ context.Context, tenantID, tagID string) (Tag, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return Tag{}, false, nil
	}
	tag, ok := b.tags[tagID]
	return tag, ok, nil
}

// Create stores a new tag for tag.TenantID. If a tag with the same
// (TenantID, Type, Slug) already exists, it returns the existing tag
// to preserve idempotency under concurrent calls.
func (m *MemoryStore) Create(_ context.Context, tag Tag) (Tag, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	b := m.bucket(tag.TenantID)
	key := slugKey{tagType: tag.Type, slug: tag.Slug}
	if existingID, ok := b.bySlug[key]; ok {
		return b.tags[existingID], nil
	}

	b.tags[tag.ID] = tag
	b.bySlug[key] = tag.ID
	return tag, nil
}

// List returns tags for tenantID. When tagType is non-empty, only tags of that
// type are returned. Results are deterministically ordered by Order, Name, ID.
func (m *MemoryStore) List(_ context.Context, tenantID, tagType string) ([]Tag, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}

	out := make([]Tag, 0, len(b.tags))
	for _, tag := range b.tags {
		if tagType != "" && tag.Type != tagType {
			continue
		}
		out = append(out, tag)
	}
	sortTags(out)
	return out, nil
}

// Delete removes a tag and all of its subject associations within tenantID.
func (m *MemoryStore) Delete(_ context.Context, tenantID, tagID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return ErrNotFound
	}
	tag, ok := b.tags[tagID]
	if !ok {
		return ErrNotFound
	}

	delete(b.tags, tagID)
	delete(b.bySlug, slugKey{tagType: tag.Type, slug: tag.Slug})

	if subjects, ok := b.tagSubject[tagID]; ok {
		for subj := range subjects {
			if tagSet, exists := b.subjectTag[subj]; exists {
				delete(tagSet, tagID)
				if len(tagSet) == 0 {
					delete(b.subjectTag, subj)
				}
			}
		}
		delete(b.tagSubject, tagID)
	}
	return nil
}

// Attach associates tagIDs with subject within tenantID.
// Returns ErrNotFound if any tagID does not exist in tenantID.
func (m *MemoryStore) Attach(_ context.Context, tenantID string, subject Subject, tagIDs []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		if len(tagIDs) == 0 {
			return nil
		}
		return ErrNotFound
	}

	for _, id := range tagIDs {
		if _, exists := b.tags[id]; !exists {
			return ErrNotFound
		}
	}

	if len(tagIDs) == 0 {
		return nil
	}

	tagSet, ok := b.subjectTag[subject]
	if !ok {
		tagSet = make(map[string]struct{}, len(tagIDs))
		b.subjectTag[subject] = tagSet
	}

	for _, id := range tagIDs {
		tagSet[id] = struct{}{}
		subjSet, exists := b.tagSubject[id]
		if !exists {
			subjSet = make(map[Subject]struct{})
			b.tagSubject[id] = subjSet
		}
		subjSet[subject] = struct{}{}
	}
	return nil
}

// Detach removes associations between subject and tagIDs within tenantID.
func (m *MemoryStore) Detach(_ context.Context, tenantID string, subject Subject, tagIDs []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return nil
	}
	tagSet, ok := b.subjectTag[subject]
	if !ok {
		return nil
	}

	for _, id := range tagIDs {
		delete(tagSet, id)
		if subjSet, exists := b.tagSubject[id]; exists {
			delete(subjSet, subject)
			if len(subjSet) == 0 {
				delete(b.tagSubject, id)
			}
		}
	}
	if len(tagSet) == 0 {
		delete(b.subjectTag, subject)
	}
	return nil
}

// Sync replaces all tags associated with subject within tenantID by tagIDs.
// Returns ErrNotFound if any tagID does not exist in tenantID.
func (m *MemoryStore) Sync(_ context.Context, tenantID string, subject Subject, tagIDs []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		if len(tagIDs) == 0 {
			return nil
		}
		return ErrNotFound
	}

	for _, id := range tagIDs {
		if _, exists := b.tags[id]; !exists {
			return ErrNotFound
		}
	}

	// Remove existing associations for subject.
	if oldTags, exists := b.subjectTag[subject]; exists {
		for oldID := range oldTags {
			if subjSet, ok := b.tagSubject[oldID]; ok {
				delete(subjSet, subject)
				if len(subjSet) == 0 {
					delete(b.tagSubject, oldID)
				}
			}
		}
		delete(b.subjectTag, subject)
	}

	if len(tagIDs) == 0 {
		return nil
	}

	newSet := make(map[string]struct{}, len(tagIDs))
	for _, id := range tagIDs {
		newSet[id] = struct{}{}
		subjSet, exists := b.tagSubject[id]
		if !exists {
			subjSet = make(map[Subject]struct{})
			b.tagSubject[id] = subjSet
		}
		subjSet[subject] = struct{}{}
	}
	b.subjectTag[subject] = newSet
	return nil
}

// TagsForSubject returns all tags attached to subject within tenantID.
func (m *MemoryStore) TagsForSubject(_ context.Context, tenantID string, subject Subject) ([]Tag, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	tagSet, ok := b.subjectTag[subject]
	if !ok {
		return nil, nil
	}

	out := make([]Tag, 0, len(tagSet))
	for id := range tagSet {
		if tag, exists := b.tags[id]; exists {
			out = append(out, tag)
		}
	}
	sortTags(out)
	return out, nil
}

// SubjectsWithTag returns the IDs of all subjects of subjectType that have
// tagID attached within tenantID. When subjectType is empty, all subject types
// matching tagID are returned.
func (m *MemoryStore) SubjectsWithTag(_ context.Context, tenantID, tagID, subjectType string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	subjSet, ok := b.tagSubject[tagID]
	if !ok {
		return nil, nil
	}

	out := make([]string, 0, len(subjSet))
	for subj := range subjSet {
		if subjectType != "" && subj.Type != subjectType {
			continue
		}
		out = append(out, subj.ID)
	}
	slices.Sort(out)
	return out, nil
}

func sortTags(items []Tag) {
	slices.SortFunc(items, func(a, b Tag) int {
		if c := cmp.Compare(a.Order, b.Order); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
}
