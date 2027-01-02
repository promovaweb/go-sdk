package knowledge

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// Store define a persistência multi-tenant para bases, documentos e logs de consulta.
type Store interface {
	SaveBase(ctx context.Context, base KnowledgeBase) error
	GetBase(ctx context.Context, id string) (KnowledgeBase, error)
	ListBases(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error)
	DeleteBase(ctx context.Context, id string) error

	SaveDocument(ctx context.Context, doc Document) error
	GetDocument(ctx context.Context, baseID, docID string) (Document, error)
	FindDocumentBySHA256(ctx context.Context, baseID, sha256Hex string) (Document, bool, error)
	ListDocuments(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error)
	DeleteDocument(ctx context.Context, baseID, docID string) error

	SaveQueryLog(ctx context.Context, log QueryLog) error
	GetQueryLog(ctx context.Context, id string) (QueryLog, error)
	UpdateQueryLogHelpful(ctx context.Context, id string, helpful bool) error
	ListQueryLogs(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error)
}

// MemoryStore implementa Store em memória de forma thread-safe e fail-closed por tenant.
type MemoryStore struct {
	mu    sync.RWMutex
	bases map[string]map[string]KnowledgeBase // tenantID -> baseID -> KnowledgeBase
	docs  map[string]map[string]Document      // tenantID -> docID -> Document
	logs  map[string]map[string]QueryLog      // tenantID -> logID -> QueryLog
}

// NewMemoryStore cria um MemoryStore pronto para uso concorrente.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bases: make(map[string]map[string]KnowledgeBase),
		docs:  make(map[string]map[string]Document),
		logs:  make(map[string]map[string]QueryLog),
	}
}

func (s *MemoryStore) SaveBase(ctx context.Context, base KnowledgeBase) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	cp := base.Clone()
	cp.TenantID = tenantID

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bases[tenantID] == nil {
		s.bases[tenantID] = make(map[string]KnowledgeBase)
	}
	s.bases[tenantID][cp.ID] = cp
	return nil
}

func (s *MemoryStore) GetBase(ctx context.Context, id string) (KnowledgeBase, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return KnowledgeBase{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	byTenant := s.bases[tenantID]
	if byTenant == nil {
		return KnowledgeBase{}, ErrNotFound
	}
	base, ok := byTenant[id]
	if !ok {
		return KnowledgeBase{}, ErrNotFound
	}
	return base.Clone(), nil
}

func (s *MemoryStore) ListBases(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	byTenant := s.bases[tenantID]
	out := make([]KnowledgeBase, 0, len(byTenant))
	for _, b := range byTenant {
		if filter.Visibility != "" && b.Visibility != filter.Visibility {
			continue
		}
		if filter.AccountID != "" && b.AccountID != filter.AccountID {
			continue
		}
		if filter.ActiveOnly && !b.Active {
			continue
		}
		out = append(out, b.Clone())
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return applyPage(out, filter.Offset, filter.Limit), nil
}

func (s *MemoryStore) DeleteBase(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	byTenant := s.bases[tenantID]
	if byTenant == nil {
		return ErrNotFound
	}
	if _, ok := byTenant[id]; !ok {
		return ErrNotFound
	}
	delete(byTenant, id)
	if byDocs := s.docs[tenantID]; byDocs != nil {
		for docID, doc := range byDocs {
			if doc.BaseID == id {
				delete(byDocs, docID)
			}
		}
	}
	return nil
}

func (s *MemoryStore) SaveDocument(ctx context.Context, doc Document) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	cp := doc.Clone()
	cp.TenantID = tenantID

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.docs[tenantID] == nil {
		s.docs[tenantID] = make(map[string]Document)
	}
	s.docs[tenantID][cp.ID] = cp
	return nil
}

func (s *MemoryStore) GetDocument(ctx context.Context, baseID, docID string) (Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	byTenant := s.docs[tenantID]
	if byTenant == nil {
		return Document{}, ErrNotFound
	}
	doc, ok := byTenant[docID]
	if !ok || (baseID != "" && doc.BaseID != baseID) {
		return Document{}, ErrNotFound
	}
	return doc.Clone(), nil
}

func (s *MemoryStore) FindDocumentBySHA256(ctx context.Context, baseID, sha256Hex string) (Document, bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, false, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	byTenant := s.docs[tenantID]
	for _, doc := range byTenant {
		if doc.BaseID == baseID && doc.SHA256 == sha256Hex && doc.Status == StatusIndexed {
			return doc.Clone(), true, nil
		}
	}
	return Document{}, false, nil
}

func (s *MemoryStore) ListDocuments(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	byTenant := s.docs[tenantID]
	out := make([]Document, 0, len(byTenant))
	for _, doc := range byTenant {
		if baseID != "" && doc.BaseID != baseID {
			continue
		}
		if filter.Status != "" && doc.Status != filter.Status {
			continue
		}
		if filter.Tag != "" && !slices.Contains(doc.Tags, filter.Tag) {
			continue
		}
		out = append(out, doc.Clone())
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return applyPage(out, filter.Offset, filter.Limit), nil
}

func (s *MemoryStore) DeleteDocument(ctx context.Context, baseID, docID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	byTenant := s.docs[tenantID]
	if byTenant == nil {
		return ErrNotFound
	}
	doc, ok := byTenant[docID]
	if !ok || (baseID != "" && doc.BaseID != baseID) {
		return ErrNotFound
	}
	delete(byTenant, docID)
	return nil
}

func (s *MemoryStore) SaveQueryLog(ctx context.Context, log QueryLog) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	cp := log.Clone()
	cp.TenantID = tenantID

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.logs[tenantID] == nil {
		s.logs[tenantID] = make(map[string]QueryLog)
	}
	s.logs[tenantID][cp.ID] = cp
	return nil
}

func (s *MemoryStore) GetQueryLog(ctx context.Context, id string) (QueryLog, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return QueryLog{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	byTenant := s.logs[tenantID]
	if byTenant == nil {
		return QueryLog{}, ErrNotFound
	}
	log, ok := byTenant[id]
	if !ok {
		return QueryLog{}, ErrNotFound
	}
	return log.Clone(), nil
}

func (s *MemoryStore) UpdateQueryLogHelpful(ctx context.Context, id string, helpful bool) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	byTenant := s.logs[tenantID]
	if byTenant == nil {
		return ErrNotFound
	}
	log, ok := byTenant[id]
	if !ok {
		return ErrNotFound
	}
	v := helpful
	log.Helpful = &v
	byTenant[id] = log
	return nil
}

func (s *MemoryStore) ListQueryLogs(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	byTenant := s.logs[tenantID]
	out := make([]QueryLog, 0, len(byTenant))
	for _, l := range byTenant {
		if filter.BaseID != "" && l.BaseID != filter.BaseID {
			continue
		}
		if filter.ActorID != "" && l.ActorID != filter.ActorID {
			continue
		}
		if filter.AgentID != "" && strings.TrimSpace(l.AgentID) != filter.AgentID {
			continue
		}
		if !filter.Since.IsZero() && l.CreatedAt.Before(filter.Since) {
			continue
		}
		if !filter.Until.IsZero() && l.CreatedAt.After(filter.Until) {
			continue
		}
		out = append(out, l.Clone())
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return applyPage(out, filter.Offset, filter.Limit), nil
}

func applyPage[T any](items []T, offset, limit int) []T {
	if offset > 0 {
		if offset >= len(items) {
			return []T{}
		}
		items = items[offset:]
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items
}
