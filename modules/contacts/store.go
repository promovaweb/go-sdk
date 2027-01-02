package contacts

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// MemoryStore é uma implementação em memória thread-safe de Store,
// com isolamento estrito por TenantID e unicidade de e-mail e telefone por tenant.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}

type tenantBucket struct {
	byID    map[string]Contact
	byEmail map[string]string
	byPhone map[string]string
}

// NewMemoryStore cria uma nova instância de MemoryStore pronta para uso.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]*tenantBucket),
	}
}

func (m *MemoryStore) bucketLocked(tenantID string) *tenantBucket {
	b, ok := m.tenants[tenantID]
	if !ok {
		b = &tenantBucket{
			byID:    make(map[string]Contact),
			byEmail: make(map[string]string),
			byPhone: make(map[string]string),
		}
		m.tenants[tenantID] = b
	}
	return b
}

// Create persiste um novo contato garantindo unicidade de e-mail e telefone no tenant.
func (m *MemoryStore) Create(_ context.Context, contact Contact) (Contact, error) {
	if strings.TrimSpace(contact.TenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}
	if strings.TrimSpace(contact.ID) == "" {
		return Contact{}, ErrInvalidContactID
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	b := m.bucketLocked(contact.TenantID)
	if contact.Email != "" {
		if _, exists := b.byEmail[contact.Email]; exists {
			return Contact{}, ErrDuplicateEmail
		}
	}
	if contact.Phone != "" {
		if _, exists := b.byPhone[contact.Phone]; exists {
			return Contact{}, ErrDuplicatePhone
		}
	}

	stored := contact.Clone()
	b.byID[stored.ID] = stored
	if stored.Email != "" {
		b.byEmail[stored.Email] = stored.ID
	}
	if stored.Phone != "" {
		b.byPhone[stored.Phone] = stored.ID
	}
	return stored.Clone(), nil
}

// Get retorna um contato pelo ID dentro do tenant informado.
func (m *MemoryStore) Get(_ context.Context, tenantID, id string) (Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return Contact{}, ErrNotFound
	}
	c, ok := b.byID[id]
	if !ok {
		return Contact{}, ErrNotFound
	}
	return c.Clone(), nil
}

// FindByEmail busca um contato pelo e-mail normalizado no tenant informado.
func (m *MemoryStore) FindByEmail(_ context.Context, tenantID, email string) (Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return Contact{}, ErrNotFound
	}
	id, ok := b.byEmail[NormalizeEmail(email)]
	if !ok {
		return Contact{}, ErrNotFound
	}
	return b.byID[id].Clone(), nil
}

// FindByPhone busca um contato pelo telefone normalizado no tenant informado.
func (m *MemoryStore) FindByPhone(_ context.Context, tenantID, phone string) (Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return Contact{}, ErrNotFound
	}
	id, ok := b.byPhone[NormalizePhone(phone)]
	if !ok {
		return Contact{}, ErrNotFound
	}
	return b.byID[id].Clone(), nil
}

// FindByHandle busca um contato pelo handle normalizado no tenant informado.
func (m *MemoryStore) FindByHandle(_ context.Context, tenantID, handle string) (Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}
	target := NormalizeHandle(handle)

	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return Contact{}, ErrNotFound
	}
	for _, c := range b.byID {
		if c.Handle == target {
			return c.Clone(), nil
		}
	}
	return Contact{}, ErrNotFound
}

// Update atualiza um contato existente e seus índices únicos no tenant.
func (m *MemoryStore) Update(_ context.Context, contact Contact) (Contact, error) {
	if strings.TrimSpace(contact.TenantID) == "" {
		return Contact{}, tenant.ErrMissingTenant
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.tenants[contact.TenantID]
	if !ok {
		return Contact{}, ErrNotFound
	}
	prev, ok := b.byID[contact.ID]
	if !ok {
		return Contact{}, ErrNotFound
	}

	if contact.Email != "" {
		if ownerID, exists := b.byEmail[contact.Email]; exists && ownerID != contact.ID {
			return Contact{}, ErrDuplicateEmail
		}
	}
	if contact.Phone != "" {
		if ownerID, exists := b.byPhone[contact.Phone]; exists && ownerID != contact.ID {
			return Contact{}, ErrDuplicatePhone
		}
	}

	if prev.Email != "" && prev.Email != contact.Email {
		delete(b.byEmail, prev.Email)
	}
	if prev.Phone != "" && prev.Phone != contact.Phone {
		delete(b.byPhone, prev.Phone)
	}

	stored := contact.Clone()
	b.byID[stored.ID] = stored
	if stored.Email != "" {
		b.byEmail[stored.Email] = stored.ID
	}
	if stored.Phone != "" {
		b.byPhone[stored.Phone] = stored.ID
	}
	return stored.Clone(), nil
}

// Delete remove um contato e limpa seus índices únicos no tenant.
func (m *MemoryStore) Delete(_ context.Context, tenantID, id string) error {
	if strings.TrimSpace(tenantID) == "" {
		return tenant.ErrMissingTenant
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return ErrNotFound
	}
	prev, ok := b.byID[id]
	if !ok {
		return ErrNotFound
	}
	delete(b.byID, id)
	if prev.Email != "" {
		delete(b.byEmail, prev.Email)
	}
	if prev.Phone != "" {
		delete(b.byPhone, prev.Phone)
	}
	return nil
}

// List retorna os contatos do tenant filtrados por Query, OwnerID, Tag e paginados por Offset/Limit.
func (m *MemoryStore) List(_ context.Context, tenantID string, filter Filter) ([]Contact, error) {
	if strings.TrimSpace(tenantID) == "" {
		return nil, tenant.ErrMissingTenant
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	b, ok := m.tenants[tenantID]
	if !ok {
		return []Contact{}, nil
	}

	query := strings.ToLower(strings.TrimSpace(filter.Query))
	ownerID := strings.TrimSpace(filter.OwnerID)
	tag := strings.ToLower(strings.TrimSpace(filter.Tag))

	matched := make([]Contact, 0, len(b.byID))
	for _, c := range b.byID {
		if ownerID != "" && c.OwnerID != ownerID {
			continue
		}
		if tag != "" && !hasTagFold(c.Tags, tag) {
			continue
		}
		if query != "" && !matchesQuery(c, query) {
			continue
		}
		matched = append(matched, c.Clone())
	}

	slices.SortFunc(matched, func(a, b Contact) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(matched) {
			return []Contact{}, nil
		}
		matched = matched[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(matched) {
		matched = matched[:filter.Limit]
	}

	return matched, nil
}

func hasTagFold(tags []string, targetLower string) bool {
	for _, t := range tags {
		if strings.ToLower(t) == targetLower {
			return true
		}
	}
	return false
}

func matchesQuery(c Contact, queryLower string) bool {
	return strings.Contains(strings.ToLower(c.Name), queryLower) ||
		strings.Contains(strings.ToLower(c.Email), queryLower) ||
		strings.Contains(strings.ToLower(c.Phone), queryLower) ||
		strings.Contains(strings.ToLower(c.Handle), queryLower) ||
		strings.Contains(strings.ToLower(c.Company), queryLower)
}
