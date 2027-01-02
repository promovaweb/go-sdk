package sharelinks

import (
	"context"
	"crypto/subtle"
	"sort"
	"sync"
	"time"
)

// Store define o contrato de persistência para ShareLink e AccessLog.
type Store interface {
	Create(ctx context.Context, link ShareLink) error
	GetByID(ctx context.Context, tenantID, id string) (ShareLink, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (ShareLink, error)
	IncrementViewCount(ctx context.Context, id string, maxViews int64) (ShareLink, error)
	Revoke(ctx context.Context, tenantID, id string, revokedAt time.Time) error
	ListByResource(ctx context.Context, tenantID, resourceType, resourceID string) ([]ShareLink, error)
	AppendAccessLog(ctx context.Context, log AccessLog) error
	ListAccessLogs(ctx context.Context, tenantID, linkID string) ([]AccessLog, error)
	PruneExpired(ctx context.Context, tenantID string, before time.Time) (int64, error)
}

// MemoryStore é uma implementação em memória thread-safe de Store.
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]ShareLink
	logs  map[string][]AccessLog
}

// NewMemoryStore cria um MemoryStore vazio pronto para uso.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		links: make(map[string]ShareLink),
		logs:  make(map[string][]AccessLog),
	}
}

func cloneLink(l ShareLink) ShareLink {
	l.ExpiresAt = CloneTime(l.ExpiresAt)
	l.RevokedAt = CloneTime(l.RevokedAt)
	l.Metadata = CloneMetadata(l.Metadata)
	l.CreatedAt = l.CreatedAt.UTC()
	return l
}

// Create persiste um novo ShareLink em memória.
func (m *MemoryStore) Create(_ context.Context, link ShareLink) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if link.ID == "" || link.TenantID == "" || link.TokenHash == "" {
		return ErrInvalidInput
	}
	for _, existing := range m.links {
		if subtle.ConstantTimeCompare([]byte(existing.TokenHash), []byte(link.TokenHash)) == 1 {
			return ErrInvalidInput
		}
	}
	m.links[link.ID] = cloneLink(link)
	return nil
}

// GetByID busca um link pelo ID dentro do tenant informado.
func (m *MemoryStore) GetByID(_ context.Context, tenantID, id string) (ShareLink, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	link, ok := m.links[id]
	if !ok || link.TenantID != tenantID {
		return ShareLink{}, ErrNotFound
	}
	return cloneLink(link), nil
}

// GetByTokenHash localiza um link comparando hashes em tempo constante.
func (m *MemoryStore) GetByTokenHash(_ context.Context, tokenHash string) (ShareLink, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var found ShareLink
	var ok bool
	for _, link := range m.links {
		if subtle.ConstantTimeCompare([]byte(link.TokenHash), []byte(tokenHash)) == 1 {
			found = link
			ok = true
		}
	}
	if !ok {
		return ShareLink{}, ErrNotFound
	}
	return cloneLink(found), nil
}

// IncrementViewCount incrementa atomicamente ViewCount respeitando maxViews (0 = ilimitado).
func (m *MemoryStore) IncrementViewCount(_ context.Context, id string, maxViews int64) (ShareLink, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	link, ok := m.links[id]
	if !ok {
		return ShareLink{}, ErrNotFound
	}
	if maxViews > 0 && link.ViewCount >= maxViews {
		return cloneLink(link), ErrMaxViewsReached
	}
	link.ViewCount++
	m.links[id] = link
	return cloneLink(link), nil
}

// Revoke marca um link como revogado no tenant informado.
func (m *MemoryStore) Revoke(_ context.Context, tenantID, id string, revokedAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	link, ok := m.links[id]
	if !ok || link.TenantID != tenantID {
		return ErrNotFound
	}
	if link.RevokedAt != nil {
		return ErrRevoked
	}
	ts := revokedAt.UTC()
	link.RevokedAt = &ts
	m.links[id] = link
	return nil
}

// ListByResource lista os links de um recurso dentro do tenant ordenados por criação.
func (m *MemoryStore) ListByResource(_ context.Context, tenantID, resourceType, resourceID string) ([]ShareLink, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []ShareLink
	for _, link := range m.links {
		if link.TenantID == tenantID && link.ResourceType == resourceType && link.ResourceID == resourceID {
			out = append(out, cloneLink(link))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

// AppendAccessLog adiciona um registro de auditoria ao link.
func (m *MemoryStore) AppendAccessLog(_ context.Context, log AccessLog) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	log.AccessedAt = log.AccessedAt.UTC()
	m.logs[log.LinkID] = append(m.logs[log.LinkID], log)
	return nil
}

// ListAccessLogs retorna os logs de acesso de um link dentro do tenant.
func (m *MemoryStore) ListAccessLogs(_ context.Context, tenantID, linkID string) ([]AccessLog, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := m.logs[linkID]
	var out []AccessLog
	for _, item := range items {
		if item.TenantID == tenantID {
			out = append(out, item)
		}
	}
	return out, nil
}

// PruneExpired remove links expirados antes de `before` dentro do tenant (e seus logs).
func (m *MemoryStore) PruneExpired(_ context.Context, tenantID string, before time.Time) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var removed int64
	cutoff := before.UTC()
	for id, link := range m.links {
		if link.TenantID == tenantID && link.ExpiresAt != nil && link.ExpiresAt.Before(cutoff) {
			delete(m.links, id)
			delete(m.logs, id)
			removed++
		}
	}
	return removed, nil
}
