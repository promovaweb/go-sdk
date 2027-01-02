package traces

import (
	"context"
	"sort"
	"sync"
)

// Store define o contrato de persistencia multi-tenant de traces e logs de tools.
type Store interface {
	SaveTrace(ctx context.Context, rec TraceRecord) error
	GetTrace(ctx context.Context, tenantID, id string) (TraceRecord, error)
	ListTraces(ctx context.Context, tenantID string, filter TraceFilter) ([]TraceRecord, error)
	SaveToolCall(ctx context.Context, log ToolCallLog) error
	ListToolCalls(ctx context.Context, tenantID string, filter ToolCallFilter) ([]ToolCallLog, error)
}

// MemoryStore implementa Store em memoria, thread-safe e isolado por TenantID.
type MemoryStore struct {
	mu        sync.RWMutex
	traces    map[string]map[string]TraceRecord // tenantID -> id -> record
	toolCalls map[string][]ToolCallLog          // tenantID -> logs
}

// NewMemoryStore cria um novo MemoryStore vazio.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		traces:    make(map[string]map[string]TraceRecord),
		toolCalls: make(map[string][]ToolCallLog),
	}
}

// SaveTrace grava ou substitui um TraceRecord dentro do tenant especificado.
func (s *MemoryStore) SaveTrace(_ context.Context, rec TraceRecord) error {
	if rec.TenantID == "" || rec.ID == "" {
		return ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	bucket := s.traces[rec.TenantID]
	if bucket == nil {
		bucket = make(map[string]TraceRecord)
		s.traces[rec.TenantID] = bucket
	}
	bucket[rec.ID] = rec.Clone()
	return nil
}

// GetTrace busca um TraceRecord por ID dentro do tenant especificado.
func (s *MemoryStore) GetTrace(_ context.Context, tenantID, id string) (TraceRecord, error) {
	if tenantID == "" || id == "" {
		return TraceRecord{}, ErrInvalidInput
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	bucket := s.traces[tenantID]
	if bucket == nil {
		return TraceRecord{}, ErrNotFound
	}
	rec, ok := bucket[id]
	if !ok {
		return TraceRecord{}, ErrNotFound
	}
	return rec.Clone(), nil
}

// ListTraces retorna traces do tenant filtrados e ordenados por CreatedAt DESC.
func (s *MemoryStore) ListTraces(_ context.Context, tenantID string, filter TraceFilter) ([]TraceRecord, error) {
	if tenantID == "" {
		return nil, ErrInvalidInput
	}
	s.mu.RLock()
	bucket := s.traces[tenantID]
	out := make([]TraceRecord, 0, len(bucket))
	for _, rec := range bucket {
		if !matchTraceFilter(rec, filter) {
			continue
		}
		out = append(out, rec.Clone())
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []TraceRecord{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

// SaveToolCall grava um ToolCallLog dentro do tenant especificado.
func (s *MemoryStore) SaveToolCall(_ context.Context, log ToolCallLog) error {
	if log.TenantID == "" || log.ID == "" {
		return ErrInvalidInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.toolCalls[log.TenantID] = append(s.toolCalls[log.TenantID], log)
	return nil
}

// ListToolCalls retorna logs de chamadas de ferramentas filtrados e ordenados por CreatedAt DESC.
func (s *MemoryStore) ListToolCalls(_ context.Context, tenantID string, filter ToolCallFilter) ([]ToolCallLog, error) {
	if tenantID == "" {
		return nil, ErrInvalidInput
	}
	s.mu.RLock()
	src := s.toolCalls[tenantID]
	out := make([]ToolCallLog, 0, len(src))
	for _, item := range src {
		if !matchToolCallFilter(item, filter) {
			continue
		}
		out = append(out, item)
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []ToolCallLog{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func matchTraceFilter(rec TraceRecord, f TraceFilter) bool {
	if f.ActorID != "" && rec.ActorID != f.ActorID {
		return false
	}
	if f.AgentID != "" && rec.AgentID != f.AgentID {
		return false
	}
	if f.SessionID != "" && rec.SessionID != f.SessionID {
		return false
	}
	if f.Provider != "" && rec.Provider != f.Provider {
		return false
	}
	if f.Model != "" && rec.Model != f.Model {
		return false
	}
	if f.Status != "" && rec.Status != f.Status {
		return false
	}
	if !f.Since.IsZero() && rec.CreatedAt.Before(f.Since) {
		return false
	}
	if !f.Until.IsZero() && rec.CreatedAt.After(f.Until) {
		return false
	}
	return true
}

func matchToolCallFilter(log ToolCallLog, f ToolCallFilter) bool {
	if f.TraceID != "" && log.TraceID != f.TraceID {
		return false
	}
	if f.ActorID != "" && log.ActorID != f.ActorID {
		return false
	}
	if f.AgentID != "" && log.AgentID != f.AgentID {
		return false
	}
	if f.Connector != "" && log.Connector != f.Connector {
		return false
	}
	if f.ToolName != "" && log.ToolName != f.ToolName {
		return false
	}
	if f.Status != "" && log.Status != f.Status {
		return false
	}
	if !f.Since.IsZero() && log.CreatedAt.Before(f.Since) {
		return false
	}
	if !f.Until.IsZero() && log.CreatedAt.After(f.Until) {
		return false
	}
	return true
}
