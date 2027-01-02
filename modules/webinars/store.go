package webinars

import (
	"context"
	"slices"
	"strings"
	"sync"
)

// Store define o contrato de persistência multi-tenant do módulo webinars.
type Store interface {
	CreateSeries(ctx context.Context, s Series) error
	GetSeries(ctx context.Context, tenantID, seriesID string) (Series, error)
	ListSeries(ctx context.Context, tenantID string) ([]Series, error)

	CreateWebinar(ctx context.Context, w Webinar) error
	GetWebinar(ctx context.Context, tenantID, webinarID string) (Webinar, error)
	GetWebinarBySlug(ctx context.Context, tenantID, slug string) (Webinar, error)
	UpdateWebinar(ctx context.Context, w Webinar) error
	ListWebinars(ctx context.Context, tenantID string, filter ListWebinarsFilter) ([]Webinar, error)

	CreateRegistration(ctx context.Context, r Registration) error
	GetRegistration(ctx context.Context, tenantID, registrationID string) (Registration, error)
	GetRegistrationByEmail(ctx context.Context, tenantID, webinarID, email string) (Registration, error)
	UpdateRegistration(ctx context.Context, r Registration) error
	ListRegistrations(ctx context.Context, tenantID, webinarID string, status RegistrationStatus) ([]Registration, error)

	CreateFeedback(ctx context.Context, f Feedback) error
	ListFeedbacks(ctx context.Context, tenantID, webinarID string) ([]Feedback, error)

	HasReminderDispatch(ctx context.Context, tenantID, webinarID, reminderKey string) (bool, error)
	RecordReminderDispatch(ctx context.Context, d ReminderDispatch) error
}

// MemoryStore é uma implementação em memória thread-safe de Store para testes offline.
type MemoryStore struct {
	mu            sync.RWMutex
	series        map[string]map[string]Series
	webinars      map[string]map[string]Webinar
	registrations map[string]map[string]Registration
	feedbacks     map[string]map[string][]Feedback
	reminders     map[string]ReminderDispatch
}

// NewMemoryStore cria uma nova instância de MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		series:        make(map[string]map[string]Series),
		webinars:      make(map[string]map[string]Webinar),
		registrations: make(map[string]map[string]Registration),
		feedbacks:     make(map[string]map[string][]Feedback),
		reminders:     make(map[string]ReminderDispatch),
	}
}

func (m *MemoryStore) CreateSeries(_ context.Context, s Series) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.series[s.TenantID] == nil {
		m.series[s.TenantID] = make(map[string]Series)
	}
	for _, existing := range m.series[s.TenantID] {
		if strings.EqualFold(existing.Slug, s.Slug) {
			return ErrDuplicateSlug
		}
	}
	m.series[s.TenantID][s.ID] = s.Clone()
	return nil
}

func (m *MemoryStore) GetSeries(_ context.Context, tenantID, seriesID string) (Series, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.series[tenantID][seriesID]
	if !ok {
		return Series{}, ErrNotFound
	}
	return s.Clone(), nil
}

func (m *MemoryStore) ListSeries(_ context.Context, tenantID string) ([]Series, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.series[tenantID]
	out := make([]Series, 0, len(bucket))
	for _, s := range bucket {
		out = append(out, s.Clone())
	}
	slices.SortFunc(out, func(a, b Series) int {
		if a.CreatedAt.Before(b.CreatedAt) {
			return -1
		}
		if a.CreatedAt.After(b.CreatedAt) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out, nil
}

func (m *MemoryStore) CreateWebinar(_ context.Context, w Webinar) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.webinars[w.TenantID] == nil {
		m.webinars[w.TenantID] = make(map[string]Webinar)
	}
	for _, existing := range m.webinars[w.TenantID] {
		if strings.EqualFold(existing.Slug, w.Slug) {
			return ErrDuplicateSlug
		}
	}
	m.webinars[w.TenantID][w.ID] = w.Clone()
	return nil
}

func (m *MemoryStore) GetWebinar(_ context.Context, tenantID, webinarID string) (Webinar, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	w, ok := m.webinars[tenantID][webinarID]
	if !ok {
		return Webinar{}, ErrNotFound
	}
	return w.Clone(), nil
}

func (m *MemoryStore) GetWebinarBySlug(_ context.Context, tenantID, slug string) (Webinar, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, w := range m.webinars[tenantID] {
		if strings.EqualFold(w.Slug, slug) {
			return w.Clone(), nil
		}
	}
	return Webinar{}, ErrNotFound
}

func (m *MemoryStore) UpdateWebinar(_ context.Context, w Webinar) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.webinars[w.TenantID][w.ID]; !ok {
		return ErrNotFound
	}
	m.webinars[w.TenantID][w.ID] = w.Clone()
	return nil
}

func (m *MemoryStore) ListWebinars(_ context.Context, tenantID string, filter ListWebinarsFilter) ([]Webinar, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.webinars[tenantID]
	out := make([]Webinar, 0, len(bucket))
	for _, w := range bucket {
		if filter.SeriesID != "" && w.SeriesID != filter.SeriesID {
			continue
		}
		if filter.Status != "" && w.Status != filter.Status {
			continue
		}
		out = append(out, w.Clone())
	}
	slices.SortFunc(out, func(a, b Webinar) int {
		if a.StartsAt.Before(b.StartsAt) {
			return -1
		}
		if a.StartsAt.After(b.StartsAt) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out, nil
}

func (m *MemoryStore) CreateRegistration(_ context.Context, r Registration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.registrations[r.TenantID] == nil {
		m.registrations[r.TenantID] = make(map[string]Registration)
	}
	for _, existing := range m.registrations[r.TenantID] {
		if existing.WebinarID == r.WebinarID && strings.EqualFold(existing.Email, r.Email) &&
			existing.Status != RegistrationCanceled && existing.Status != RegistrationRefunded {
			return ErrAlreadyRegistered
		}
	}
	m.registrations[r.TenantID][r.ID] = r.Clone()
	return nil
}

func (m *MemoryStore) GetRegistration(_ context.Context, tenantID, registrationID string) (Registration, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	r, ok := m.registrations[tenantID][registrationID]
	if !ok {
		return Registration{}, ErrNotFound
	}
	return r.Clone(), nil
}

func (m *MemoryStore) GetRegistrationByEmail(_ context.Context, tenantID, webinarID, email string) (Registration, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, r := range m.registrations[tenantID] {
		if r.WebinarID == webinarID && strings.EqualFold(r.Email, email) {
			return r.Clone(), nil
		}
	}
	return Registration{}, ErrNotFound
}

func (m *MemoryStore) UpdateRegistration(_ context.Context, r Registration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.registrations[r.TenantID][r.ID]; !ok {
		return ErrNotFound
	}
	m.registrations[r.TenantID][r.ID] = r.Clone()
	return nil
}

func (m *MemoryStore) ListRegistrations(_ context.Context, tenantID, webinarID string, status RegistrationStatus) ([]Registration, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.registrations[tenantID]
	out := make([]Registration, 0, len(bucket))
	for _, r := range bucket {
		if webinarID != "" && r.WebinarID != webinarID {
			continue
		}
		if status != "" && r.Status != status {
			continue
		}
		out = append(out, r.Clone())
	}
	slices.SortFunc(out, func(a, b Registration) int {
		if a.CreatedAt.Before(b.CreatedAt) {
			return -1
		}
		if a.CreatedAt.After(b.CreatedAt) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out, nil
}

func (m *MemoryStore) CreateFeedback(_ context.Context, f Feedback) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.feedbacks[f.TenantID] == nil {
		m.feedbacks[f.TenantID] = make(map[string][]Feedback)
	}
	m.feedbacks[f.TenantID][f.WebinarID] = append(m.feedbacks[f.TenantID][f.WebinarID], f)
	return nil
}

func (m *MemoryStore) ListFeedbacks(_ context.Context, tenantID, webinarID string) ([]Feedback, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	items := m.feedbacks[tenantID][webinarID]
	out := make([]Feedback, len(items))
	copy(out, items)
	return out, nil
}

func reminderDispatchKey(tenantID, webinarID, reminderKey string) string {
	return tenantID + "\x00" + webinarID + "\x00" + reminderKey
}

func (m *MemoryStore) HasReminderDispatch(_ context.Context, tenantID, webinarID, reminderKey string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, ok := m.reminders[reminderDispatchKey(tenantID, webinarID, reminderKey)]
	return ok, nil
}

func (m *MemoryStore) RecordReminderDispatch(_ context.Context, d ReminderDispatch) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.reminders[reminderDispatchKey(d.TenantID, d.WebinarID, d.ReminderKey)] = d
	return nil
}
