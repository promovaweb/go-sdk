package memory

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Store define o contrato de persistencia multi-tenant para itens de memoria
// e registros de correcao.
type Store interface {
	Save(ctx context.Context, item MemoryItem) (MemoryItem, error)
	Get(ctx context.Context, tenantID, id string) (MemoryItem, error)
	Update(ctx context.Context, item MemoryItem) (MemoryItem, error)
	Delete(ctx context.Context, tenantID, id string) error
	DeleteBySubject(ctx context.Context, tenantID string, subject Subject) (int64, error)
	List(ctx context.Context, tenantID string, filter RecallFilter, now time.Time) ([]MemoryItem, error)
	PruneExpired(ctx context.Context, tenantID string, now time.Time) (int64, error)
	SaveCorrection(ctx context.Context, rec CorrectionRecord) (CorrectionRecord, error)
	ListCorrections(ctx context.Context, tenantID, agentID string, limit int) ([]CorrectionRecord, error)
}

// MemoryStore e uma implementacao thread-safe em RAM de Store, isolada
// estritamente por TenantID.
type MemoryStore struct {
	mu          sync.RWMutex
	items       map[string]map[string]MemoryItem
	corrections map[string][]CorrectionRecord
}

// NewMemoryStore cria um MemoryStore vazio pronto para uso.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		items:       make(map[string]map[string]MemoryItem),
		corrections: make(map[string][]CorrectionRecord),
	}
}

// Save persiste um MemoryItem. Se Key nao for vazia e ja existir um registro
// com o mesmo (TenantID, SubjectKind, SubjectID, Kind, Key), atualiza esse
// registro preservando ID e CreatedAt.
func (s *MemoryStore) Save(ctx context.Context, item MemoryItem) (MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return MemoryItem{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.items[item.TenantID]
	if bucket == nil {
		bucket = make(map[string]MemoryItem)
		s.items[item.TenantID] = bucket
	}

	if item.Key != "" {
		for id, existing := range bucket {
			if existing.SubjectKind == item.SubjectKind &&
				existing.SubjectID == item.SubjectID &&
				existing.Kind == item.Kind &&
				existing.Key == item.Key {
				updated := item.Clone()
				updated.ID = id
				updated.CreatedAt = existing.CreatedAt
				bucket[id] = updated
				return updated.Clone(), nil
			}
		}
	}

	cloned := item.Clone()
	bucket[cloned.ID] = cloned
	return cloned.Clone(), nil
}

// Get busca um item por tenantID e id.
func (s *MemoryStore) Get(ctx context.Context, tenantID, id string) (MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return MemoryItem{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	bucket := s.items[tenantID]
	if bucket == nil {
		return MemoryItem{}, ErrNotFound
	}
	item, ok := bucket[id]
	if !ok {
		return MemoryItem{}, ErrNotFound
	}
	return item.Clone(), nil
}

// Update substitui um item existente no tenant preservando CreatedAt.
func (s *MemoryStore) Update(ctx context.Context, item MemoryItem) (MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return MemoryItem{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.items[item.TenantID]
	if bucket == nil {
		return MemoryItem{}, ErrNotFound
	}
	existing, ok := bucket[item.ID]
	if !ok {
		return MemoryItem{}, ErrNotFound
	}
	updated := item.Clone()
	updated.CreatedAt = existing.CreatedAt
	bucket[updated.ID] = updated
	return updated.Clone(), nil
}

// Delete remove um item individual pelo ID dentro do tenant.
func (s *MemoryStore) Delete(ctx context.Context, tenantID, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.items[tenantID]
	if bucket == nil {
		return ErrNotFound
	}
	if _, ok := bucket[id]; !ok {
		return ErrNotFound
	}
	delete(bucket, id)
	return nil
}

// DeleteBySubject remove todos os itens de memoria de um sujeito no tenant (LGPD).
func (s *MemoryStore) DeleteBySubject(ctx context.Context, tenantID string, subject Subject) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.items[tenantID]
	if bucket == nil {
		return 0, nil
	}
	var removed int64
	for id, item := range bucket {
		if item.SubjectKind == subject.Kind && item.SubjectID == subject.ID {
			delete(bucket, id)
			removed++
		}
	}
	return removed, nil
}

// List retorna itens filtrados e ordenados por relevancia, confianca e recencia.
func (s *MemoryStore) List(ctx context.Context, tenantID string, filter RecallFilter, now time.Time) ([]MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	bucket := s.items[tenantID]
	if len(bucket) == 0 {
		return []MemoryItem{}, nil
	}

	candidates := make([]MemoryItem, 0, len(bucket))
	for _, item := range bucket {
		candidates = append(candidates, item.Clone())
	}
	return filterAndSortItems(candidates, filter, now), nil
}

// PruneExpired remove todos os itens expirados do tenant no instante now.
func (s *MemoryStore) PruneExpired(ctx context.Context, tenantID string, now time.Time) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.items[tenantID]
	if bucket == nil {
		return 0, nil
	}
	var removed int64
	for id, item := range bucket {
		if item.IsExpired(now) {
			delete(bucket, id)
			removed++
		}
	}
	return removed, nil
}

// SaveCorrection armazena um registro de correcao isolado por tenant.
func (s *MemoryStore) SaveCorrection(ctx context.Context, rec CorrectionRecord) (CorrectionRecord, error) {
	if err := ctx.Err(); err != nil {
		return CorrectionRecord{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.corrections[rec.TenantID] = append(s.corrections[rec.TenantID], rec)
	return rec, nil
}

// ListCorrections lista correcoes do tenant (opcionalmente filtradas por agentID),
// da mais recente para a mais antiga.
func (s *MemoryStore) ListCorrections(ctx context.Context, tenantID, agentID string, limit int) ([]CorrectionRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	all := s.corrections[tenantID]
	if len(all) == 0 {
		return []CorrectionRecord{}, nil
	}
	out := make([]CorrectionRecord, 0, len(all))
	for _, rec := range all {
		if agentID != "" && rec.AgentID != agentID {
			continue
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// filterAndSortItems aplica filtros de sujeito, tipos, tags, expiracao e busca
// textual case-insensitive, ordenando por pontuacao de busca, confianca e recencia.
func filterAndSortItems(items []MemoryItem, filter RecallFilter, now time.Time) []MemoryItem {
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	type scoredItem struct {
		item  MemoryItem
		score int
	}

	results := make([]scoredItem, 0, len(items))
	for _, item := range items {
		if !filter.IncludeExpired && item.IsExpired(now) {
			continue
		}
		if filter.Subject != nil {
			if item.SubjectKind != filter.Subject.Kind || item.SubjectID != filter.Subject.ID {
				continue
			}
		}
		if len(filter.Kinds) > 0 && !slices.Contains(filter.Kinds, item.Kind) {
			continue
		}
		if len(filter.Tags) > 0 && !hasAllTags(item.Tags, filter.Tags) {
			continue
		}
		score := 0
		if query != "" {
			score = matchScore(item, query)
			if score == 0 {
				continue
			}
		}
		results = append(results, scoredItem{item: item, score: score})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		if results[i].item.Confidence != results[j].item.Confidence {
			return results[i].item.Confidence > results[j].item.Confidence
		}
		if !results[i].item.UpdatedAt.Equal(results[j].item.UpdatedAt) {
			return results[i].item.UpdatedAt.After(results[j].item.UpdatedAt)
		}
		return results[i].item.ID < results[j].item.ID
	})

	limit := len(results)
	if filter.Limit > 0 && filter.Limit < limit {
		limit = filter.Limit
	}
	out := make([]MemoryItem, limit)
	for i := 0; i < limit; i++ {
		out[i] = results[i].item
	}
	return out
}

func hasAllTags(itemTags, required []string) bool {
	for _, req := range required {
		if !slices.Contains(itemTags, req) {
			return false
		}
	}
	return true
}

func matchScore(item MemoryItem, query string) int {
	score := 0
	if strings.Contains(strings.ToLower(item.Key), query) {
		score += 3
	}
	if strings.Contains(strings.ToLower(item.Content), query) {
		score += 2
	}
	for _, tag := range item.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			score += 1
			break
		}
	}
	return score
}
