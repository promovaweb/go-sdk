package agents

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/promovaweb/go-sdk/ai"
	"github.com/promovaweb/go-sdk/core/identity"
)

const (
	// DefaultMaxSteps e o limite padrao de iteracoes do loop de ferramentas.
	DefaultMaxSteps = 8

	// DefaultMaxSessionMessages e o limite padrao de mensagens retidas por sessao.
	DefaultMaxSessionMessages = 50

	// SearchKnowledgeToolName e o nome da ferramenta automatica de busca em bases
	// de conhecimento quando KnowledgeBaseIDs nao esta vazio.
	SearchKnowledgeToolName = "search_knowledge"

	// HandoffToolName e o nome da ferramenta automatica de transferencia para
	// atendimento humano quando FallbackToHuman esta habilitado.
	HandoffToolName = "handoff_to_human"
)

// Erros sentinela retornados pelo pacote agents.
var (
	ErrNilProvider      = errors.New("agents: provider is nil")
	ErrAgentNotFound    = errors.New("agents: agent not found")
	ErrAgentInactive    = errors.New("agents: agent is inactive")
	ErrInvalidAgent     = errors.New("agents: invalid agent definition")
	ErrInvalidTool      = errors.New("agents: invalid tool registration")
	ErrNilMCPServer     = errors.New("agents: mcp server is nil")
	ErrToolNotFound     = errors.New("agents: tool not found")
	ErrToolNotAllowed   = errors.New("agents: tool not allowed for agent")
	ErrPermissionDenied = errors.New("agents: permission denied for tool")
	ErrMaxStepsExceeded = errors.New("agents: max steps exceeded")
	ErrBudgetExceeded   = errors.New("agents: budget exceeded")
)

// AgentDefinition descreve a configuracao de um agente de IA isolado por tenant.
type AgentDefinition struct {
	ID               string            `json:"id"`
	TenantID         string            `json:"tenant_id"`
	Name             string            `json:"name"`
	Description      string            `json:"description,omitempty"`
	SystemPrompt     string            `json:"system_prompt,omitempty"`
	Model            string            `json:"model,omitempty"`
	ProviderName     string            `json:"provider_name,omitempty"`
	Temperature      *float64          `json:"temperature,omitempty"`
	MaxSteps          int               `json:"max_steps,omitempty"`
	MaxCostMicroCents int64             `json:"max_cost_micro_cents,omitempty"`
	MaxTokens         int64             `json:"max_tokens,omitempty"`
	KnowledgeBaseIDs  []string          `json:"knowledge_base_ids,omitempty"`
	AllowedTools     []string          `json:"allowed_tools,omitempty"`
	FallbackToHuman  bool              `json:"fallback_to_human,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	Active           bool              `json:"active"`
}

// Clone retorna uma copia defensiva da definicao do agente.
func (d AgentDefinition) Clone() AgentDefinition {
	if d.Temperature != nil {
		temp := *d.Temperature
		d.Temperature = &temp
	}
	d.KnowledgeBaseIDs = slices.Clone(d.KnowledgeBaseIDs)
	d.AllowedTools = slices.Clone(d.AllowedTools)
	d.Metadata = maps.Clone(d.Metadata)
	return d
}

// ToolHandler executa uma ferramenta customizada registrada no Runner.
type ToolHandler func(ctx context.Context, args json.RawMessage) (any, error)

// KnowledgeHit representa um trecho citado retornado por uma base de conhecimento.
type KnowledgeHit struct {
	DocumentID string  `json:"document_id"`
	Title      string  `json:"title,omitempty"`
	Snippet    string  `json:"snippet,omitempty"`
	Score      float64 `json:"score,omitempty"`
}

// KnowledgeResult representa a resposta consolidada de uma busca RAG.
type KnowledgeResult struct {
	Answer     string         `json:"answer,omitempty"`
	Citations  []KnowledgeHit `json:"citations,omitempty"`
	TokensUsed int64          `json:"tokens_used,omitempty"`
}

// KnowledgeSearcher consulta uma ou mais bases de conhecimento para responder
// a uma pergunta com citacoes.
type KnowledgeSearcher func(ctx context.Context, baseIDs []string, question string) (KnowledgeResult, error)

// PermissionChecker valida se um ator pode executar determinada ferramenta.
// Retornar erro bloqueia a execucao (fail-closed).
type PermissionChecker func(ctx context.Context, actor identity.Actor, toolName string) error

// RunUsageRecord registra os metadados e o consumo consolidado de uma execucao.
type RunUsageRecord struct {
	TenantID  string        `json:"tenant_id"`
	AgentID   string        `json:"agent_id"`
	SessionID string        `json:"session_id,omitempty"`
	ActorID   string        `json:"actor_id,omitempty"`
	Model     string        `json:"model,omitempty"`
	Provider  string        `json:"provider,omitempty"`
	Steps     int           `json:"steps"`
	Usage     ai.Usage      `json:"usage"`
	Duration  time.Duration `json:"duration"`
	Timestamp time.Time     `json:"timestamp"`
	Err       error         `json:"-"`
}

// UsageHook e chamado ao final de cada execucao para auditoria ou cobranca.
type UsageHook func(ctx context.Context, rec RunUsageRecord)

// ToolTrace registra cada chamada de ferramenta executada durante o loop do agente.
type ToolTrace struct {
	Step       int           `json:"step"`
	ToolName   string        `json:"tool_name"`
	ServerName string        `json:"server_name,omitempty"`
	Arguments  string        `json:"arguments,omitempty"`
	Result     string        `json:"result,omitempty"`
	Error      string        `json:"error,omitempty"`
	Duration   time.Duration `json:"duration"`
}

// BudgetCheckRequest contem o estado atual de consumo para validacao de orcamento
// por execucao ou por tenant antes e durante o loop do agente.
type BudgetCheckRequest struct {
	TenantID          string   `json:"tenant_id"`
	AgentID           string   `json:"agent_id"`
	SessionID         string   `json:"session_id,omitempty"`
	ActorID           string   `json:"actor_id,omitempty"`
	Step              int      `json:"step"`
	Usage             ai.Usage `json:"usage"`
	MaxCostMicroCents int64    `json:"max_cost_micro_cents,omitempty"`
	MaxTokens         int64    `json:"max_tokens,omitempty"`
}

// BudgetChecker valida limites de orcamento externos (ex.: modules/billing ou
// modules/credits) antes e durante os passos do agente. Retornar erro bloqueia
// a execucao imediatamente.
type BudgetChecker func(ctx context.Context, req BudgetCheckRequest) error

// RunHooks define pontos de extensao de ciclo de vida do Runner, permitindo
// plugar guardrails, traces, approvals e memory sem acoplamento circular.
type RunHooks struct {
	BeforeModel func(ctx context.Context, req *ai.ChatRequest) error
	AfterModel  func(ctx context.Context, resp *ai.ChatResponse) error
	BeforeTool  func(ctx context.Context, tc *ai.ToolCall) error
	AfterTool   func(ctx context.Context, tc ai.ToolCall, result string, err error)
	OnError     func(ctx context.Context, err error)
}

// RunRequest contem os parametros de entrada para executar um agente.
type RunRequest struct {
	AgentID           string            `json:"agent_id"`
	SessionID         string            `json:"session_id,omitempty"`
	Input             string            `json:"input"`
	Attachments       []InputAttachment `json:"attachments,omitempty"`
	ExtraContext      map[string]string `json:"extra_context,omitempty"`
	MaxCostMicroCents int64             `json:"max_cost_micro_cents,omitempty"`
	MaxTokens         int64             `json:"max_tokens,omitempty"`
}

// RunResult consolida a resposta final, citacoes, trilha de ferramentas e uso.
type RunResult struct {
	Content          string         `json:"content"`
	Citations        []KnowledgeHit `json:"citations,omitempty"`
	ToolTrace        []ToolTrace    `json:"tool_trace,omitempty"`
	Steps            int            `json:"steps"`
	TotalUsage       ai.Usage       `json:"total_usage"`
	HandoffRequested bool           `json:"handoff_requested,omitempty"`
	HandoffReason    string         `json:"handoff_reason,omitempty"`
	Duration         time.Duration  `json:"duration"`
}
