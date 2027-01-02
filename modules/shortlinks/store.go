package shortlinks

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// Store define o contrato de persistência multi-tenant para links curtos,
// vínculos de contato e eventos de clique.
type Store interface {
	CreateLink(ctx context.Context, link ShortLink) error
	GetLink(ctx context.Context, tenantID, id string) (ShortLink, error)
	GetLinkBySlug(ctx context.Context, tenantID, domain, slug string) (ShortLink, error)
	SlugExists(ctx context.Context, tenantID, domain, slug, excludeID string) (bool, error)
	UpdateLink(ctx context.Context, link ShortLink) error
	DeleteLink(ctx context.Context, tenantID, id string) error
	ListLinks(ctx context.Context, tenantID string, filter ListFilter) ([]ShortLink, error)
	IncrementClickCount(ctx context.Context, tenantID, linkID string, maxClicks int64) (ShortLink, error)

	CreateContactLink(ctx context.Context, cl ContactLink) error
	GetContactLinkByToken(ctx context.Context, tenantID, shortLinkID, token string) (ContactLink, error)

	RecordClick(ctx context.Context, click ClickEvent) error
	ListLinkClicks(ctx context.Context, tenantID, linkID string, from, to *time.Time) ([]ClickEvent, error)
	ListContactClicks(ctx context.Context, tenantID, contactID string, limit int) ([]ClickEvent, error)
}

type slugKey struct {
	tenantID string
	domain   string
	slug     string
}

type tokenKey struct {
	tenantID    string
	shortLinkID string
	token       string
}

// MemoryStore é uma implementação thread-safe em memória de Store para testes
// rápidos, prototipação e ambientes sem banco externo.
type MemoryStore struct {
	mu           sync.RWMutex
	links        map[string]ShortLink
	bySlug       map[slugKey]string
	contactLinks map[string]ContactLink
	byToken      map[tokenKey]string
	clicks       []ClickEvent
}

// NewMemoryStore cria uma nova instância vazia de MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		links:        make(map[string]ShortLink),
		bySlug:       make(map[slugKey]string),
		contactLinks: make(map[string]ContactLink),
		byToken:      make(map[tokenKey]string),
	}
}

// CreateLink persiste um novo ShortLink garantindo unicidade por (tenantID, domain, slug).
func (m *MemoryStore) CreateLink(_ context.Context, link ShortLink) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	sk := slugKey{tenantID: link.TenantID, domain: link.Domain, slug: link.Slug}
	if _, exists := m.bySlug[sk]; exists {
		return ErrSlugExists
	}
	if _, exists := m.links[link.ID]; exists {
		return ErrSlugExists
	}
	cloned := cloneShortLink(link)
	m.links[cloned.ID] = cloned
	m.bySlug[sk] = cloned.ID
	return nil
}

// GetLink busca um ShortLink pelo ID no tenant informado.
func (m *MemoryStore) GetLink(_ context.Context, tenantID, id string) (ShortLink, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	link, ok := m.links[id]
	if !ok || link.TenantID != tenantID {
		return ShortLink{}, ErrNotFound
	}
	return cloneShortLink(link), nil
}

// GetLinkBySlug busca um ShortLink por (tenantID, domain, slug).
func (m *MemoryStore) GetLinkBySlug(_ context.Context, tenantID, domain, slug string) (ShortLink, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sk := slugKey{tenantID: tenantID, domain: domain, slug: slug}
	id, ok := m.bySlug[sk]
	if !ok {
		return ShortLink{}, ErrNotFound
	}
	link, ok := m.links[id]
	if !ok || link.TenantID != tenantID {
		return ShortLink{}, ErrNotFound
	}
	return cloneShortLink(link), nil
}

// SlugExists verifica se (tenantID, domain, slug) já está ocupado por outro link diferente de excludeID.
func (m *MemoryStore) SlugExists(_ context.Context, tenantID, domain, slug, excludeID string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sk := slugKey{tenantID: tenantID, domain: domain, slug: slug}
	id, ok := m.bySlug[sk]
	if !ok {
		return false, nil
	}
	if excludeID != "" && id == excludeID {
		return false, nil
	}
	return true, nil
}

// UpdateLink atualiza um ShortLink existente preservando o índice único de slug.
func (m *MemoryStore) UpdateLink(_ context.Context, link ShortLink) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	prev, ok := m.links[link.ID]
	if !ok || prev.TenantID != link.TenantID {
		return ErrNotFound
	}

	oldKey := slugKey{tenantID: prev.TenantID, domain: prev.Domain, slug: prev.Slug}
	newKey := slugKey{tenantID: link.TenantID, domain: link.Domain, slug: link.Slug}
	if oldKey != newKey {
		if existingID, taken := m.bySlug[newKey]; taken && existingID != link.ID {
			return ErrSlugExists
		}
		delete(m.bySlug, oldKey)
		m.bySlug[newKey] = link.ID
	}

	// Preserva ClickCount real em caso de atualização concorrente
	link.ClickCount = prev.ClickCount
	m.links[link.ID] = cloneShortLink(link)
	return nil
}

// DeleteLink remove um ShortLink do tenant informado.
func (m *MemoryStore) DeleteLink(_ context.Context, tenantID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	prev, ok := m.links[id]
	if !ok || prev.TenantID != tenantID {
		return ErrNotFound
	}
	delete(m.bySlug, slugKey{tenantID: prev.TenantID, domain: prev.Domain, slug: prev.Slug})
	delete(m.links, id)
	return nil
}

// ListLinks lista os ShortLinks de um tenant aplicando filtros opcionais.
func (m *MemoryStore) ListLinks(_ context.Context, tenantID string, filter ListFilter) ([]ShortLink, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	domainFilter := NormalizeDomain(filter.Domain)
	tagFilter := strings.ToLower(strings.TrimSpace(filter.Tag))
	queryFilter := strings.ToLower(strings.TrimSpace(filter.Query))

	var matched []ShortLink
	for _, l := range m.links {
		if l.TenantID != tenantID {
			continue
		}
		if filter.Domain != "" && l.Domain != domainFilter {
			continue
		}
		if filter.Active != nil && l.Active != *filter.Active {
			continue
		}
		if tagFilter != "" && !hasTag(l.Tags, tagFilter) {
			continue
		}
		if queryFilter != "" {
			if !strings.Contains(strings.ToLower(l.Slug), queryFilter) &&
				!strings.Contains(strings.ToLower(l.Title), queryFilter) &&
				!strings.Contains(strings.ToLower(l.DestinationURL), queryFilter) {
				continue
			}
		}
		matched = append(matched, cloneShortLink(l))
	}

	sort.Slice(matched, func(i, j int) bool {
		if matched[i].CreatedAt.Equal(matched[j].CreatedAt) {
			return matched[i].ID < matched[j].ID
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(matched) {
			return nil, nil
		}
		matched = matched[filter.Offset:]
	}
	if filter.Limit > 0 && len(matched) > filter.Limit {
		matched = matched[:filter.Limit]
	}
	return matched, nil
}

func hasTag(tags []string, targetLower string) bool {
	for _, t := range tags {
		if strings.ToLower(strings.TrimSpace(t)) == targetLower {
			return true
		}
	}
	return false
}

// IncrementClickCount incrementa ClickCount atomicamente, respeitando maxClicks quando > 0.
func (m *MemoryStore) IncrementClickCount(_ context.Context, tenantID, linkID string, maxClicks int64) (ShortLink, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	link, ok := m.links[linkID]
	if !ok || link.TenantID != tenantID {
		return ShortLink{}, ErrNotFound
	}
	if maxClicks > 0 && link.ClickCount >= maxClicks {
		return ShortLink{}, ErrMaxClicksReached
	}
	link.ClickCount++
	m.links[linkID] = link
	return cloneShortLink(link), nil
}

// CreateContactLink grava um novo vínculo rastreável por contato.
func (m *MemoryStore) CreateContactLink(_ context.Context, cl ContactLink) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tk := tokenKey{tenantID: cl.TenantID, shortLinkID: cl.ShortLinkID, token: cl.Token}
	if _, exists := m.byToken[tk]; exists {
		return ErrSlugExists
	}
	cloned := cloneContactLink(cl)
	m.contactLinks[cloned.ID] = cloned
	m.byToken[tk] = cloned.ID
	return nil
}

// GetContactLinkByToken localiza um ContactLink pelo token de rastreamento no link e tenant informados.
func (m *MemoryStore) GetContactLinkByToken(_ context.Context, tenantID, shortLinkID, token string) (ContactLink, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tk := tokenKey{tenantID: tenantID, shortLinkID: shortLinkID, token: token}
	id, ok := m.byToken[tk]
	if !ok {
		return ContactLink{}, ErrNotFound
	}
	cl, ok := m.contactLinks[id]
	if !ok || cl.TenantID != tenantID {
		return ContactLink{}, ErrNotFound
	}
	return cloneContactLink(cl), nil
}

// RecordClick adiciona um ClickEvent ao histórico de cliques.
func (m *MemoryStore) RecordClick(_ context.Context, click ClickEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.clicks = append(m.clicks, cloneClickEvent(click))
	return nil
}

// ListLinkClicks retorna os cliques de um ShortLink dentro da janela [from, to] opcional.
func (m *MemoryStore) ListLinkClicks(_ context.Context, tenantID, linkID string, from, to *time.Time) ([]ClickEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var out []ClickEvent
	for _, c := range m.clicks {
		if c.TenantID != tenantID || c.ShortLinkID != linkID {
			continue
		}
		if from != nil && c.ClickedAt.Before(from.UTC()) {
			continue
		}
		if to != nil && c.ClickedAt.After(to.UTC()) {
			continue
		}
		out = append(out, cloneClickEvent(c))
	}
	return out, nil
}

// ListContactClicks retorna os cliques identificados de um ContactID ordenados do mais recente ao mais antigo.
func (m *MemoryStore) ListContactClicks(_ context.Context, tenantID, contactID string, limit int) ([]ClickEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var out []ClickEvent
	for _, c := range m.clicks {
		if c.TenantID != tenantID || c.ContactID != contactID {
			continue
		}
		out = append(out, cloneClickEvent(c))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ClickedAt.Equal(out[j].ClickedAt) {
			return out[i].ID > out[j].ID
		}
		return out[i].ClickedAt.After(out[j].ClickedAt)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
