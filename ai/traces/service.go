package traces

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// ServiceOption configura um Service.
type ServiceOption func(*Service)

// WithServiceClock define o relogio usado pelo Service para carimbar registros.
func WithServiceClock(clock func() time.Time) ServiceOption {
	return func(s *Service) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// Service orquestra gravacao e consulta multi-tenant fail-closed de traces e
// auditoria de chamadas de ferramentas.
type Service struct {
	store Store
	clock func() time.Time
}

// NewService cria um Service usando o Store informado (ou MemoryStore se nil).
func NewService(store Store, opts ...ServiceOption) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		clock: func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}

func resolveActorID(ctx context.Context, current string) string {
	if current != "" {
		return current
	}
	if meta, ok := TraceMetaFromContext(ctx); ok && meta.ActorID != "" {
		return meta.ActorID
	}
	if actor, ok := identity.FromContext(ctx); ok && actor.ID != "" {
		return actor.ID
	}
	return ""
}

// RecordTrace valida o tenant no contexto (fail-closed) e persiste o TraceRecord.
func (s *Service) RecordTrace(ctx context.Context, rec TraceRecord) (TraceRecord, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TraceRecord{}, err
	}
	rec.TenantID = tenantID
	if rec.ID == "" {
		rec.ID = newID("trc")
	}
	rec.ActorID = resolveActorID(ctx, rec.ActorID)
	if rec.AgentID == "" {
		if meta, ok := TraceMetaFromContext(ctx); ok && meta.AgentID != "" {
			rec.AgentID = meta.AgentID
		}
	}
	if rec.SessionID == "" {
		if meta, ok := TraceMetaFromContext(ctx); ok && meta.SessionID != "" {
			rec.SessionID = meta.SessionID
		}
	}
	if rec.Status == "" {
		rec.Status = StatusOK
	}
	if rec.TotalTokens == 0 && (rec.InputTokens > 0 || rec.OutputTokens > 0) {
		rec.TotalTokens = rec.InputTokens + rec.OutputTokens
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = s.clock()
	}
	if err := s.store.SaveTrace(ctx, rec); err != nil {
		return TraceRecord{}, err
	}
	return rec.Clone(), nil
}

// GetTrace recupera um TraceRecord por ID dentro do tenant do contexto.
func (s *Service) GetTrace(ctx context.Context, id string) (TraceRecord, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TraceRecord{}, err
	}
	return s.store.GetTrace(ctx, tenantID, id)
}

// ListTraces lista traces do tenant do contexto conforme o filtro.
func (s *Service) ListTraces(ctx context.Context, filter TraceFilter) ([]TraceRecord, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListTraces(ctx, tenantID, filter)
}

// RecordToolCall valida o tenant no contexto e persiste o ToolCallLog.
func (s *Service) RecordToolCall(ctx context.Context, log ToolCallLog) (ToolCallLog, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ToolCallLog{}, err
	}
	log.TenantID = tenantID
	if log.ID == "" {
		log.ID = newID("tcl")
	}
	log.ActorID = resolveActorID(ctx, log.ActorID)
	if log.AgentID == "" {
		if meta, ok := TraceMetaFromContext(ctx); ok && meta.AgentID != "" {
			log.AgentID = meta.AgentID
		}
	}
	if log.Status == "" {
		log.Status = StatusOK
	}
	if log.CreatedAt.IsZero() {
		log.CreatedAt = s.clock()
	}
	if err := s.store.SaveToolCall(ctx, log); err != nil {
		return ToolCallLog{}, err
	}
	return log, nil
}

// ListToolCalls lista chamadas de ferramentas do tenant do contexto conforme o filtro.
func (s *Service) ListToolCalls(ctx context.Context, filter ToolCallFilter) ([]ToolCallLog, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListToolCalls(ctx, tenantID, filter)
}

// GetUsageSummary agrega metricas de uso, custos em int64 micro-cents,
// latencia media/P95, taxa de erro (bps inteiros) e agrupamentos por modelo,
// agente e ator para o tenant do contexto.
func (s *Service) GetUsageSummary(ctx context.Context, filter SummaryFilter) (UsageSummary, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return UsageSummary{}, err
	}
	records, err := s.store.ListTraces(ctx, tenantID, TraceFilter{
		ActorID:  filter.ActorID,
		AgentID:  filter.AgentID,
		Provider: filter.Provider,
		Model:    filter.Model,
		Since:    filter.Since,
		Until:    filter.Until,
	})
	if err != nil {
		return UsageSummary{}, err
	}

	var summary UsageSummary
	if len(records) == 0 {
		return summary, nil
	}

	latencies := make([]time.Duration, 0, len(records))
	var totalLatency time.Duration

	byModel := make(map[string]*ModelBreakdown)
	byAgent := make(map[string]*AgentBreakdown)
	byActor := make(map[string]*ActorBreakdown)

	for _, rec := range records {
		summary.TotalCalls++
		if rec.Status == StatusError {
			summary.ErrorCalls++
		}
		summary.TotalInputTokens += rec.InputTokens
		summary.TotalOutputTokens += rec.OutputTokens
		summary.TotalTokens += rec.TotalTokens
		summary.TotalCostMicroCents += rec.CostMicroCents
		totalLatency += rec.Latency
		latencies = append(latencies, rec.Latency)

		mKey := rec.Provider + "\x00" + rec.Model
		mb := byModel[mKey]
		if mb == nil {
			mb = &ModelBreakdown{Provider: rec.Provider, Model: rec.Model}
			byModel[mKey] = mb
		}
		mb.Calls++
		if rec.Status == StatusError {
			mb.ErrorCalls++
		}
		mb.InputTokens += rec.InputTokens
		mb.OutputTokens += rec.OutputTokens
		mb.TotalTokens += rec.TotalTokens
		mb.CostMicroCents += rec.CostMicroCents

		ab := byAgent[rec.AgentID]
		if ab == nil {
			ab = &AgentBreakdown{AgentID: rec.AgentID}
			byAgent[rec.AgentID] = ab
		}
		ab.Calls++
		if rec.Status == StatusError {
			ab.ErrorCalls++
		}
		ab.TotalTokens += rec.TotalTokens
		ab.CostMicroCents += rec.CostMicroCents

		ac := byActor[rec.ActorID]
		if ac == nil {
			ac = &ActorBreakdown{ActorID: rec.ActorID}
			byActor[rec.ActorID] = ac
		}
		ac.Calls++
		if rec.Status == StatusError {
			ac.ErrorCalls++
		}
		ac.TotalTokens += rec.TotalTokens
		ac.CostMicroCents += rec.CostMicroCents
	}

	summary.ErrorRateBps = (summary.ErrorCalls * 10_000) / summary.TotalCalls
	summary.AvgLatency = totalLatency / time.Duration(summary.TotalCalls)

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p95Idx := (len(latencies)*95 + 99) / 100 - 1
	if p95Idx < 0 {
		p95Idx = 0
	}
	if p95Idx >= len(latencies) {
		p95Idx = len(latencies) - 1
	}
	summary.P95Latency = latencies[p95Idx]

	summary.ByModel = make([]ModelBreakdown, 0, len(byModel))
	for _, mb := range byModel {
		summary.ByModel = append(summary.ByModel, *mb)
	}
	sort.Slice(summary.ByModel, func(i, j int) bool {
		if summary.ByModel[i].CostMicroCents != summary.ByModel[j].CostMicroCents {
			return summary.ByModel[i].CostMicroCents > summary.ByModel[j].CostMicroCents
		}
		return summary.ByModel[i].Provider+summary.ByModel[i].Model < summary.ByModel[j].Provider+summary.ByModel[j].Model
	})

	summary.ByAgent = make([]AgentBreakdown, 0, len(byAgent))
	for _, ab := range byAgent {
		summary.ByAgent = append(summary.ByAgent, *ab)
	}
	sort.Slice(summary.ByAgent, func(i, j int) bool {
		if summary.ByAgent[i].CostMicroCents != summary.ByAgent[j].CostMicroCents {
			return summary.ByAgent[i].CostMicroCents > summary.ByAgent[j].CostMicroCents
		}
		return summary.ByAgent[i].AgentID < summary.ByAgent[j].AgentID
	})

	summary.ByActor = make([]ActorBreakdown, 0, len(byActor))
	for _, ac := range byActor {
		summary.ByActor = append(summary.ByActor, *ac)
	}
	sort.Slice(summary.ByActor, func(i, j int) bool {
		if summary.ByActor[i].CostMicroCents != summary.ByActor[j].CostMicroCents {
			return summary.ByActor[i].CostMicroCents > summary.ByActor[j].CostMicroCents
		}
		return summary.ByActor[i].ActorID < summary.ByActor[j].ActorID
	})

	return summary, nil
}
