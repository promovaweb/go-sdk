package slug

import (
	"context"
	"sync"
	"time"
)

// HistoryEntry registra uma mudança de slug para suporte a redirects HTTP 301.
type HistoryEntry struct {
	TenantID    string
	EntityType  string
	EntityID    string
	OldSlug     string
	CurrentSlug string
	CreatedAt   time.Time
}

// HistoryStore armazena e resolve o histórico de slugs renomeados.
type HistoryStore interface {
	RecordChange(ctx context.Context, entry HistoryEntry) error
	ResolveCurrent(ctx context.Context, tenantID, entityType, slug string) (currentSlug string, redirected bool, err error)
	ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]HistoryEntry, error)
}

type historyKey struct {
	tenantID   string
	entityType string
	slug       string
}

type entityKey struct {
	tenantID   string
	entityType string
	entityID   string
}

// MemoryHistoryStore é uma implementação thread-safe em memória de HistoryStore.
type MemoryHistoryStore struct {
	mu        sync.RWMutex
	redirects map[historyKey]string
	byEntity  map[entityKey][]HistoryEntry
}

// NewMemoryHistoryStore cria uma nova instância de MemoryHistoryStore.
func NewMemoryHistoryStore() *MemoryHistoryStore {
	return &MemoryHistoryStore{
		redirects: make(map[historyKey]string),
		byEntity:  make(map[entityKey][]HistoryEntry),
	}
}

// RecordChange registra a alteração de OldSlug para CurrentSlug.
func (s *MemoryHistoryStore) RecordChange(ctx context.Context, entry HistoryEntry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if entry.OldSlug == "" || entry.CurrentSlug == "" {
		return ErrEmptySlug
	}
	if entry.OldSlug == entry.CurrentSlug {
		return nil
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	k := historyKey{
		tenantID:   entry.TenantID,
		entityType: entry.EntityType,
		slug:       entry.OldSlug,
	}
	s.redirects[k] = entry.CurrentSlug

	ek := entityKey{
		tenantID:   entry.TenantID,
		entityType: entry.EntityType,
		entityID:   entry.EntityID,
	}
	s.byEntity[ek] = append(s.byEntity[ek], entry)
	return nil
}

// ResolveCurrent resolve um slug possivelmente antigo para o slug atual,
// acompanhando cadeias de renomeações (ex.: A -> B -> C resolve A -> C).
func (s *MemoryHistoryStore) ResolveCurrent(ctx context.Context, tenantID, entityType, slug string) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	if slug == "" {
		return "", false, ErrEmptySlug
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	current := slug
	visited := map[string]struct{}{current: {}}

	for {
		next, ok := s.redirects[historyKey{
			tenantID:   tenantID,
			entityType: entityType,
			slug:       current,
		}]
		if !ok {
			break
		}
		if _, seen := visited[next]; seen {
			break
		}
		visited[next] = struct{}{}
		current = next
	}

	return current, current != slug, nil
}

// ListByEntity retorna uma cópia do histórico de mudanças de uma entidade.
func (s *MemoryHistoryStore) ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]HistoryEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	entries := s.byEntity[entityKey{
		tenantID:   tenantID,
		entityType: entityType,
		entityID:   entityID,
	}]
	out := make([]HistoryEntry, len(entries))
	copy(out, entries)
	return out, nil
}
