package forms

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Store defines the multi-tenant persistence contract for modules/forms.
type Store interface {
	CreateForm(ctx context.Context, form Form) error
	GetForm(ctx context.Context, tenantID, formID string) (Form, error)
	GetFormBySlug(ctx context.Context, tenantID, slug string) (Form, error)
	UpdateForm(ctx context.Context, form Form) error
	ListForms(ctx context.Context, tenantID string, filter ListFormsFilter) ([]Form, error)

	CreateSubmission(ctx context.Context, sub Submission) error
	GetSubmission(ctx context.Context, tenantID, submissionID string) (Submission, error)
	GetSubmissionByKey(ctx context.Context, tenantID, formID, submissionKey string) (Submission, error)
	UpdateSubmissionStatus(ctx context.Context, tenantID, submissionID string, status SubmissionStatus) error
	ListSubmissions(ctx context.Context, tenantID, formID string, filter ListSubmissionsFilter) ([]Submission, error)
	CountNonSpamSubmissions(ctx context.Context, tenantID, formID string) (int64, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store for offline tests and prototyping.
type MemoryStore struct {
	mu          sync.RWMutex
	forms       map[string]map[string]Form
	submissions map[string]map[string]Submission
}

// NewMemoryStore creates an initialized MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		forms:       make(map[string]map[string]Form),
		submissions: make(map[string]map[string]Submission),
	}
}

// CreateForm stores a new form, enforcing slug uniqueness within the tenant.
func (m *MemoryStore) CreateForm(_ context.Context, form Form) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.forms[form.TenantID] == nil {
		m.forms[form.TenantID] = make(map[string]Form)
	}
	for _, existing := range m.forms[form.TenantID] {
		if strings.EqualFold(existing.Slug, form.Slug) {
			return fmt.Errorf("%w: duplicate slug %q", ErrValidation, form.Slug)
		}
	}
	m.forms[form.TenantID][form.ID] = form.Clone()
	return nil
}

// GetForm retrieves a form by ID within the tenant.
func (m *MemoryStore) GetForm(_ context.Context, tenantID, formID string) (Form, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	f, ok := m.forms[tenantID][formID]
	if !ok {
		return Form{}, ErrNotFound
	}
	return f.Clone(), nil
}

// GetFormBySlug retrieves a form by slug within the tenant.
func (m *MemoryStore) GetFormBySlug(_ context.Context, tenantID, slug string) (Form, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, f := range m.forms[tenantID] {
		if strings.EqualFold(f.Slug, slug) {
			return f.Clone(), nil
		}
	}
	return Form{}, ErrNotFound
}

// UpdateForm updates an existing form within the tenant, enforcing slug uniqueness.
func (m *MemoryStore) UpdateForm(_ context.Context, form Form) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.forms[form.TenantID]
	if _, ok := bucket[form.ID]; !ok {
		return ErrNotFound
	}
	for id, existing := range bucket {
		if id != form.ID && strings.EqualFold(existing.Slug, form.Slug) {
			return fmt.Errorf("%w: duplicate slug %q", ErrValidation, form.Slug)
		}
	}
	bucket[form.ID] = form.Clone()
	return nil
}

// ListForms lists forms belonging to tenantID ordered chronologically.
func (m *MemoryStore) ListForms(_ context.Context, tenantID string, filter ListFormsFilter) ([]Form, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.forms[tenantID]
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	out := make([]Form, 0, len(bucket))
	for _, f := range bucket {
		if filter.Status != "" && f.Status != filter.Status {
			continue
		}
		if q != "" &&
			!strings.Contains(strings.ToLower(f.Slug), q) &&
			!strings.Contains(strings.ToLower(f.Title), q) &&
			!strings.Contains(strings.ToLower(f.Description), q) {
			continue
		}
		out = append(out, f.Clone())
	}

	slices.SortFunc(out, func(a, b Form) int {
		if a.CreatedAt.Before(b.CreatedAt) {
			return -1
		}
		if a.CreatedAt.After(b.CreatedAt) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []Form{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

// CreateSubmission saves a submission, rejecting duplicate non-empty SubmissionKey for the same form.
func (m *MemoryStore) CreateSubmission(_ context.Context, sub Submission) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.submissions[sub.TenantID] == nil {
		m.submissions[sub.TenantID] = make(map[string]Submission)
	}
	if sub.SubmissionKey != "" {
		for _, existing := range m.submissions[sub.TenantID] {
			if existing.FormID == sub.FormID && existing.SubmissionKey == sub.SubmissionKey {
				return ErrDuplicateSubmission
			}
		}
	}
	m.submissions[sub.TenantID][sub.ID] = sub.Clone()
	return nil
}

// GetSubmission retrieves a single submission by ID within the tenant.
func (m *MemoryStore) GetSubmission(_ context.Context, tenantID, submissionID string) (Submission, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sub, ok := m.submissions[tenantID][submissionID]
	if !ok {
		return Submission{}, ErrNotFound
	}
	return sub.Clone(), nil
}

// GetSubmissionByKey retrieves a submission matching (tenantID, formID, submissionKey).
func (m *MemoryStore) GetSubmissionByKey(_ context.Context, tenantID, formID, submissionKey string) (Submission, error) {
	if submissionKey == "" {
		return Submission{}, ErrNotFound
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, sub := range m.submissions[tenantID] {
		if sub.FormID == formID && sub.SubmissionKey == submissionKey {
			return sub.Clone(), nil
		}
	}
	return Submission{}, ErrNotFound
}

// UpdateSubmissionStatus updates the moderation status of an existing submission.
func (m *MemoryStore) UpdateSubmissionStatus(_ context.Context, tenantID, submissionID string, status SubmissionStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	sub, ok := m.submissions[tenantID][submissionID]
	if !ok {
		return ErrNotFound
	}
	sub.Status = status
	m.submissions[tenantID][submissionID] = sub
	return nil
}

// ListSubmissions lists submissions for a form ordered by creation time.
func (m *MemoryStore) ListSubmissions(_ context.Context, tenantID, formID string, filter ListSubmissionsFilter) ([]Submission, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.submissions[tenantID]
	out := make([]Submission, 0, len(bucket))
	for _, sub := range bucket {
		if sub.FormID != formID {
			continue
		}
		if filter.Status != "" {
			if sub.Status != filter.Status {
				continue
			}
		} else if !filter.IncludeSpam && sub.Status == SubmissionStatusSpam {
			continue
		}
		out = append(out, sub.Clone())
	}

	slices.SortFunc(out, func(a, b Submission) int {
		if a.CreatedAt.Before(b.CreatedAt) {
			return -1
		}
		if a.CreatedAt.After(b.CreatedAt) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []Submission{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

// CountNonSpamSubmissions counts non-spam submissions for a form within the tenant.
func (m *MemoryStore) CountNonSpamSubmissions(_ context.Context, tenantID, formID string) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var count int64
	for _, sub := range m.submissions[tenantID] {
		if sub.FormID == formID && sub.Status != SubmissionStatusSpam {
			count++
		}
	}
	return count, nil
}
