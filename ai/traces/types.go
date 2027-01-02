package traces

import (
	"context"
	"errors"
	"maps"
	"time"
)

// Erros sentinela retornados pelo pacote traces.
var (
	ErrNotFound     = errors.New("traces: record not found")
	ErrNilProvider  = errors.New("traces: provider is nil")
	ErrNilDB        = errors.New("traces: sql db is nil")
	ErrInvalidInput = errors.New("traces: invalid input")
)

// TraceStatus indica o resultado de uma chamada de modelo ou ferramenta.
type TraceStatus string

const (
	StatusOK    TraceStatus = "ok"
	StatusError TraceStatus = "error"
)

// TraceMeta transporta metadados de rastreamento via context.Context.
type TraceMeta struct {
	ActorID   string
	AgentID   string
	SessionID string
	Metadata  map[string]string
}

type traceMetaKey struct{}

// WithTraceMeta anexa metadados de rastreamento ao contexto.
func WithTraceMeta(ctx context.Context, meta TraceMeta) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	copied := meta
	if len(meta.Metadata) > 0 {
		copied.Metadata = maps.Clone(meta.Metadata)
	}
	return context.WithValue(ctx, traceMetaKey{}, copied)
}

// TraceMetaFromContext extrai metadados de rastreamento do contexto.
func TraceMetaFromContext(ctx context.Context) (TraceMeta, bool) {
	if ctx == nil {
		return TraceMeta{}, false
	}
	meta, ok := ctx.Value(traceMetaKey{}).(TraceMeta)
	if !ok {
		return TraceMeta{}, false
	}
	if len(meta.Metadata) > 0 {
		meta.Metadata = maps.Clone(meta.Metadata)
	}
	return meta, true
}

// TraceRecord representa o registro completo de uma chamada a um provedor de IA.
type TraceRecord struct {
	ID                string            `json:"id"`
	TenantID          string            `json:"tenant_id"`
	ActorID           string            `json:"actor_id,omitempty"`
	AgentID           string            `json:"agent_id,omitempty"`
	SessionID         string            `json:"session_id,omitempty"`
	Provider          string            `json:"provider"`
	Model             string            `json:"model"`
	Status            TraceStatus       `json:"status"`
	InputTokens       int64             `json:"input_tokens"`
	OutputTokens      int64             `json:"output_tokens"`
	CachedInputTokens int64             `json:"cached_input_tokens"`
	TotalTokens       int64             `json:"total_tokens"`
	CostMicroCents    int64             `json:"cost_micro_cents"`
	TTFT              time.Duration     `json:"ttft"`
	Latency           time.Duration     `json:"latency"`
	ToolCalls         int               `json:"tool_calls"`
	PromptPreview     string            `json:"prompt_preview,omitempty"`
	ResponsePreview   string            `json:"response_preview,omitempty"`
	ErrorMessage      string            `json:"error_message,omitempty"`
	Metadata          map[string]string `json:"metadata,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
}

// Clone retorna uma copia defensiva do TraceRecord.
func (r TraceRecord) Clone() TraceRecord {
	if len(r.Metadata) > 0 {
		r.Metadata = maps.Clone(r.Metadata)
	} else {
		r.Metadata = nil
	}
	return r
}

// ToolCallLog representa a auditoria de uma chamada a tool MCP ou conector externo.
type ToolCallLog struct {
	ID              string      `json:"id"`
	TenantID        string      `json:"tenant_id"`
	TraceID         string      `json:"trace_id,omitempty"`
	ActorID         string      `json:"actor_id,omitempty"`
	AgentID         string      `json:"agent_id,omitempty"`
	Connector       string      `json:"connector"`
	ToolName        string      `json:"tool_name"`
	Status          TraceStatus `json:"status"`
	Duration        time.Duration `json:"duration"`
	RequestRedacted string      `json:"request_redacted,omitempty"`
	ResponsePreview string      `json:"response_preview,omitempty"`
	ErrorMessage    string      `json:"error_message,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
}

// TraceFilter define criterios de listagem para TraceRecord dentro do tenant.
type TraceFilter struct {
	ActorID   string
	AgentID   string
	SessionID string
	Provider  string
	Model     string
	Status    TraceStatus
	Since     time.Time
	Until     time.Time
	Limit     int
	Offset    int
}

// ToolCallFilter define criterios de listagem para ToolCallLog dentro do tenant.
type ToolCallFilter struct {
	TraceID   string
	ActorID   string
	AgentID   string
	Connector string
	ToolName  string
	Status    TraceStatus
	Since     time.Time
	Until     time.Time
	Limit     int
	Offset    int
}

// SummaryFilter define o recorte para GetUsageSummary.
type SummaryFilter struct {
	ActorID  string
	AgentID  string
	Provider string
	Model    string
	Since    time.Time
	Until    time.Time
}

// ModelBreakdown agrupa metricas de uso e custo por provedor e modelo.
type ModelBreakdown struct {
	Provider       string `json:"provider"`
	Model          string `json:"model"`
	Calls          int64  `json:"calls"`
	ErrorCalls     int64  `json:"error_calls"`
	InputTokens    int64  `json:"input_tokens"`
	OutputTokens   int64  `json:"output_tokens"`
	TotalTokens    int64  `json:"total_tokens"`
	CostMicroCents int64  `json:"cost_micro_cents"`
}

// AgentBreakdown agrupa metricas de uso e custo por AgentID.
type AgentBreakdown struct {
	AgentID        string `json:"agent_id"`
	Calls          int64  `json:"calls"`
	ErrorCalls     int64  `json:"error_calls"`
	TotalTokens    int64  `json:"total_tokens"`
	CostMicroCents int64  `json:"cost_micro_cents"`
}

// ActorBreakdown agrupa metricas de uso e custo por ActorID.
type ActorBreakdown struct {
	ActorID        string `json:"actor_id"`
	Calls          int64  `json:"calls"`
	ErrorCalls     int64  `json:"error_calls"`
	TotalTokens    int64  `json:"total_tokens"`
	CostMicroCents int64  `json:"cost_micro_cents"`
}

// UsageSummary consolida metricas de observabilidade e custos para dashboards.
// ErrorRateBps expressa a taxa de erro em basis points inteiros (0 a 10000).
// TotalCostMicroCents expressa o custo total em micro-cents inteiros (int64).
type UsageSummary struct {
	TotalCalls          int64            `json:"total_calls"`
	ErrorCalls          int64            `json:"error_calls"`
	ErrorRateBps        int64            `json:"error_rate_bps"`
	TotalInputTokens    int64            `json:"total_input_tokens"`
	TotalOutputTokens   int64            `json:"total_output_tokens"`
	TotalTokens         int64            `json:"total_tokens"`
	TotalCostMicroCents int64            `json:"total_cost_micro_cents"`
	AvgLatency          time.Duration    `json:"avg_latency"`
	P95Latency          time.Duration    `json:"p95_latency"`
	ByModel             []ModelBreakdown `json:"by_model,omitempty"`
	ByAgent             []AgentBreakdown `json:"by_agent,omitempty"`
	ByActor             []ActorBreakdown `json:"by_actor,omitempty"`
}
