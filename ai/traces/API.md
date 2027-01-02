# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/traces`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 21 tipo(s), 16 função(ões), 23 método(s), 0 constante(s), 4 variável(is)

## Pacote `traces`

```go
import "github.com/promovaweb/go-sdk/ai/traces"
```

Package traces fornece observabilidade multi-tenant fail-closed para
chamadas de modelos de linguagem, streaming com medicao de TTFT, tabela de
precos e estimativa de custos em aritmética inteira (int64 micro-cents),
auditoria de chamadas de ferramentas e agregacoes para dashboards.

Todos os custos e valores monetarios sao representados exclusivamente em
int64 (micro-cents: 1 USD = 100 cents = 100_000_000 micro-cents), sem uso
de float64.

O modulo depende apenas da biblioteca padrao do Go e dos pacotes internos
ai, core/identity e core/tenant, sem dependencias externas e sem CGO.

### Variáveis e Erros

- `ErrInvalidInput`: Erros sentinela retornados pelo pacote traces.
- `ErrNilDB`: Erros sentinela retornados pelo pacote traces.
- `ErrNilProvider`: Erros sentinela retornados pelo pacote traces.
- `ErrNotFound`: Erros sentinela retornados pelo pacote traces.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido contendo as migrations SQL
das tabelas ai_traces e ai_tool_call_logs.

```go
func WithTraceMeta(ctx context.Context, meta TraceMeta) context.Context
```

- **Parâmetros:** `ctx context.Context`, `meta TraceMeta`
- **Retornos:** `context.Context`

WithTraceMeta anexa metadados de rastreamento ao contexto.

### Tipos

#### `type ActorBreakdown` (struct)

```go
type ActorBreakdown struct {
	ActorID        string `json:"actor_id"`
	Calls          int64  `json:"calls"`
	ErrorCalls     int64  `json:"error_calls"`
	TotalTokens    int64  `json:"total_tokens"`
	CostMicroCents int64  `json:"cost_micro_cents"`
}
```

ActorBreakdown agrupa metricas de uso e custo por ActorID.

**Campos:**

- `ActorID` (`string`) — tag ``json:"actor_id"``
- `Calls` (`int64`) — tag ``json:"calls"``
- `ErrorCalls` (`int64`) — tag ``json:"error_calls"``
- `TotalTokens` (`int64`) — tag ``json:"total_tokens"``
- `CostMicroCents` (`int64`) — tag ``json:"cost_micro_cents"``

#### `type AgentBreakdown` (struct)

```go
type AgentBreakdown struct {
	AgentID        string `json:"agent_id"`
	Calls          int64  `json:"calls"`
	ErrorCalls     int64  `json:"error_calls"`
	TotalTokens    int64  `json:"total_tokens"`
	CostMicroCents int64  `json:"cost_micro_cents"`
}
```

AgentBreakdown agrupa metricas de uso e custo por AgentID.

**Campos:**

- `AgentID` (`string`) — tag ``json:"agent_id"``
- `Calls` (`int64`) — tag ``json:"calls"``
- `ErrorCalls` (`int64`) — tag ``json:"error_calls"``
- `TotalTokens` (`int64`) — tag ``json:"total_tokens"``
- `CostMicroCents` (`int64`) — tag ``json:"cost_micro_cents"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu        sync.RWMutex
	traces    map[string]map[string]TraceRecord // tenantID -> id -> record
	toolCalls map[string][]ToolCallLog          // tenantID -> logs
}
```

MemoryStore implementa Store em memoria, thread-safe e isolado por TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria um novo MemoryStore vazio.

**Métodos:**

```go
func (s *MemoryStore) GetTrace(_ context.Context, tenantID, id string) (TraceRecord, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `TraceRecord`, `error`

GetTrace busca um TraceRecord por ID dentro do tenant especificado.

```go
func (s *MemoryStore) ListToolCalls(_ context.Context, tenantID string, filter ToolCallFilter) ([]ToolCallLog, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ToolCallFilter`
- **Retornos:** `[]ToolCallLog`, `error`

ListToolCalls retorna logs de chamadas de ferramentas filtrados e ordenados por CreatedAt DESC.

```go
func (s *MemoryStore) ListTraces(_ context.Context, tenantID string, filter TraceFilter) ([]TraceRecord, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter TraceFilter`
- **Retornos:** `[]TraceRecord`, `error`

ListTraces retorna traces do tenant filtrados e ordenados por CreatedAt DESC.

```go
func (s *MemoryStore) SaveToolCall(_ context.Context, log ToolCallLog) error
```

- **Parâmetros:** `_ context.Context`, `log ToolCallLog`
- **Retornos:** `error`

SaveToolCall grava um ToolCallLog dentro do tenant especificado.

```go
func (s *MemoryStore) SaveTrace(_ context.Context, rec TraceRecord) error
```

- **Parâmetros:** `_ context.Context`, `rec TraceRecord`
- **Retornos:** `error`

SaveTrace grava ou substitui um TraceRecord dentro do tenant especificado.

#### `type ModelBreakdown` (struct)

```go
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
```

ModelBreakdown agrupa metricas de uso e custo por provedor e modelo.

**Campos:**

- `Provider` (`string`) — tag ``json:"provider"``
- `Model` (`string`) — tag ``json:"model"``
- `Calls` (`int64`) — tag ``json:"calls"``
- `ErrorCalls` (`int64`) — tag ``json:"error_calls"``
- `InputTokens` (`int64`) — tag ``json:"input_tokens"``
- `OutputTokens` (`int64`) — tag ``json:"output_tokens"``
- `TotalTokens` (`int64`) — tag ``json:"total_tokens"``
- `CostMicroCents` (`int64`) — tag ``json:"cost_micro_cents"``

#### `type ModelPrice` (struct)

```go
type ModelPrice struct {
	Provider         string `json:"provider"`
	Model            string `json:"model"`
	InputPer1M       int64  `json:"input_per_1m"`
	OutputPer1M      int64  `json:"output_per_1m"`
	CachedInputPer1M int64  `json:"cached_input_per_1m"`
}
```

ModelPrice define o preco de um modelo em micro-cents inteiros por 1 milhao
de tokens (1 USD = 100 cents = 100_000_000 micro-cents).

**Campos:**

- `Provider` (`string`) — tag ``json:"provider"``
- `Model` (`string`) — tag ``json:"model"``
- `InputPer1M` (`int64`) — tag ``json:"input_per_1m"``
- `OutputPer1M` (`int64`) — tag ``json:"output_per_1m"``
- `CachedInputPer1M` (`int64`) — tag ``json:"cached_input_per_1m"``

#### `type PricingTable` (struct)

```go
type PricingTable struct {
	mu     sync.RWMutex
	prices map[string]ModelPrice
}
```

PricingTable mantem um catalogo thread-safe de precos por (Provider, Model).

**Construtores:**

```go
func DefaultPricingTable() *PricingTable
```

- **Retornos:** `*PricingTable`

DefaultPricingTable retorna uma tabela pre-populada com referencias iniciais
para provedores comuns (OpenAI, Anthropic, Gemini e Ollama com custo zero).
Os valores estao em micro-cents por 1 milhao de tokens (int64).

```go
func NewPricingTable() *PricingTable
```

- **Retornos:** `*PricingTable`

NewPricingTable cria uma tabela de precos vazia.

**Métodos:**

```go
func (pt *PricingTable) EstimateCost(provider, model string, inputTokens, outputTokens, cachedInputTokens int64) int64
```

- **Parâmetros:** `provider string`, `model string`, `inputTokens int64`, `outputTokens int64`, `cachedInputTokens int64`
- **Retornos:** `int64`

EstimateCost calcula o custo estimado em micro-cents inteiros (int64) usando
exclusivamente aritmetica inteira, sem float64.
Tokens de entrada em cache sao cobrados pela tarifa CachedInputPer1M e
descontados de inputTokens quando cachedInputTokens <= inputTokens.

```go
func (pt *PricingTable) Lookup(provider, model string) (ModelPrice, bool)
```

- **Parâmetros:** `provider string`, `model string`
- **Retornos:** `ModelPrice`, `bool`

Lookup busca o preco exato de (provider, model). Para provedores locais
como "ollama", retorna custo zero mesmo se o modelo nao estiver listado.

```go
func (pt *PricingTable) Set(price ModelPrice)
```

- **Parâmetros:** `price ModelPrice`

Set adiciona ou atualiza o preco de um modelo na tabela.

#### `type ProviderOption` (named)

```go
type ProviderOption func(*TracedProvider)
```

ProviderOption configura o comportamento de TracedProvider.

**Construtores:**

```go
func WithClock(clock func() time.Time) ProviderOption
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `ProviderOption`

WithClock define o relogio usado para medir latencia, TTFT e CreatedAt.

```go
func WithOnTrace(fn func(context.Context, TraceRecord)) ProviderOption
```

- **Parâmetros:** `fn func(context.Context, TraceRecord)`
- **Retornos:** `ProviderOption`

WithOnTrace registra um callback opcional invocado apos a gravacao do trace.

```go
func WithPreviewMaxChars(max int) ProviderOption
```

- **Parâmetros:** `max int`
- **Retornos:** `ProviderOption`

WithPreviewMaxChars define o limite maximo de caracteres (runes) dos previews.

```go
func WithPricingTable(table *PricingTable) ProviderOption
```

- **Parâmetros:** `table *PricingTable`
- **Retornos:** `ProviderOption`

WithPricingTable define a tabela de precos usada para estimar CostMicroCents.

```go
func WithRedactor(fn func(string) string) ProviderOption
```

- **Parâmetros:** `fn func(string) string`
- **Retornos:** `ProviderOption`

WithRedactor define uma funcao aplicada aos previews de prompt e resposta
antes de gravar o TraceRecord.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implementa Store sobre *sql.DB sem CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore cria um SQLStore sobre o *sql.DB informado.

**Métodos:**

```go
func (s *SQLStore) GetTrace(ctx context.Context, tenantID, id string) (TraceRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `TraceRecord`, `error`

GetTrace busca um TraceRecord por ID e TenantID na tabela ai_traces.

```go
func (s *SQLStore) ListToolCalls(ctx context.Context, tenantID string, filter ToolCallFilter) ([]ToolCallLog, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ToolCallFilter`
- **Retornos:** `[]ToolCallLog`, `error`

ListToolCalls lista registros de ai_tool_call_logs filtrados pelo tenant.

```go
func (s *SQLStore) ListTraces(ctx context.Context, tenantID string, filter TraceFilter) ([]TraceRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter TraceFilter`
- **Retornos:** `[]TraceRecord`, `error`

ListTraces lista registros de ai_traces filtrados pelo tenant.

```go
func (s *SQLStore) SaveToolCall(ctx context.Context, log ToolCallLog) error
```

- **Parâmetros:** `ctx context.Context`, `log ToolCallLog`
- **Retornos:** `error`

SaveToolCall insere um ToolCallLog na tabela ai_tool_call_logs.

```go
func (s *SQLStore) SaveTrace(ctx context.Context, rec TraceRecord) error
```

- **Parâmetros:** `ctx context.Context`, `rec TraceRecord`
- **Retornos:** `error`

SaveTrace insere um TraceRecord na tabela ai_traces.

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configura o comportamento de SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders habilita placeholders numerados ($1, $2, ...)
compativeis com PostgreSQL. O padrao usa placeholders "?".

#### `type Service` (struct)

```go
type Service struct {
	store Store
	clock func() time.Time
}
```

Service orquestra gravacao e consulta multi-tenant fail-closed de traces e
auditoria de chamadas de ferramentas.

**Construtores:**

```go
func NewService(store Store, opts ...ServiceOption) *Service
```

- **Parâmetros:** `store Store`, `opts ...ServiceOption`
- **Retornos:** `*Service`

NewService cria um Service usando o Store informado (ou MemoryStore se nil).

**Métodos:**

```go
func (s *Service) GetTrace(ctx context.Context, id string) (TraceRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `TraceRecord`, `error`

GetTrace recupera um TraceRecord por ID dentro do tenant do contexto.

```go
func (s *Service) GetUsageSummary(ctx context.Context, filter SummaryFilter) (UsageSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `filter SummaryFilter`
- **Retornos:** `UsageSummary`, `error`

GetUsageSummary agrega metricas de uso, custos em int64 micro-cents,
latencia media/P95, taxa de erro (bps inteiros) e agrupamentos por modelo,
agente e ator para o tenant do contexto.

```go
func (s *Service) ListToolCalls(ctx context.Context, filter ToolCallFilter) ([]ToolCallLog, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ToolCallFilter`
- **Retornos:** `[]ToolCallLog`, `error`

ListToolCalls lista chamadas de ferramentas do tenant do contexto conforme o filtro.

```go
func (s *Service) ListTraces(ctx context.Context, filter TraceFilter) ([]TraceRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `filter TraceFilter`
- **Retornos:** `[]TraceRecord`, `error`

ListTraces lista traces do tenant do contexto conforme o filtro.

```go
func (s *Service) RecordToolCall(ctx context.Context, log ToolCallLog) (ToolCallLog, error)
```

- **Parâmetros:** `ctx context.Context`, `log ToolCallLog`
- **Retornos:** `ToolCallLog`, `error`

RecordToolCall valida o tenant no contexto e persiste o ToolCallLog.

```go
func (s *Service) RecordTrace(ctx context.Context, rec TraceRecord) (TraceRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `rec TraceRecord`
- **Retornos:** `TraceRecord`, `error`

RecordTrace valida o tenant no contexto (fail-closed) e persiste o TraceRecord.

#### `type ServiceOption` (named)

```go
type ServiceOption func(*Service)
```

ServiceOption configura um Service.

**Construtores:**

```go
func WithServiceClock(clock func() time.Time) ServiceOption
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `ServiceOption`

WithServiceClock define o relogio usado pelo Service para carimbar registros.

#### `type Store` (interface)

```go
type Store interface {
	SaveTrace(ctx context.Context, rec TraceRecord) error
	GetTrace(ctx context.Context, tenantID, id string) (TraceRecord, error)
	ListTraces(ctx context.Context, tenantID string, filter TraceFilter) ([]TraceRecord, error)
	SaveToolCall(ctx context.Context, log ToolCallLog) error
	ListToolCalls(ctx context.Context, tenantID string, filter ToolCallFilter) ([]ToolCallLog, error)
}
```

Store define o contrato de persistencia multi-tenant de traces e logs de tools.

**Métodos da interface:**

- `SaveTrace` (`func(ctx context.Context, rec TraceRecord) error`)
- `GetTrace` (`func(ctx context.Context, tenantID, id string) (TraceRecord, error)`)
- `ListTraces` (`func(ctx context.Context, tenantID string, filter TraceFilter) ([]TraceRecord, error)`)
- `SaveToolCall` (`func(ctx context.Context, log ToolCallLog) error`)
- `ListToolCalls` (`func(ctx context.Context, tenantID string, filter ToolCallFilter) ([]ToolCallLog, error)`)

#### `type SummaryFilter` (struct)

```go
type SummaryFilter struct {
	ActorID  string
	AgentID  string
	Provider string
	Model    string
	Since    time.Time
	Until    time.Time
}
```

SummaryFilter define o recorte para GetUsageSummary.

**Campos:**

- `ActorID` (`string`)
- `AgentID` (`string`)
- `Provider` (`string`)
- `Model` (`string`)
- `Since` (`time.Time`)
- `Until` (`time.Time`)

#### `type ToolCallFilter` (struct)

```go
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
```

ToolCallFilter define criterios de listagem para ToolCallLog dentro do tenant.

**Campos:**

- `TraceID` (`string`)
- `ActorID` (`string`)
- `AgentID` (`string`)
- `Connector` (`string`)
- `ToolName` (`string`)
- `Status` (`TraceStatus`)
- `Since` (`time.Time`)
- `Until` (`time.Time`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type ToolCallLog` (struct)

```go
type ToolCallLog struct {
	ID              string        `json:"id"`
	TenantID        string        `json:"tenant_id"`
	TraceID         string        `json:"trace_id,omitempty"`
	ActorID         string        `json:"actor_id,omitempty"`
	AgentID         string        `json:"agent_id,omitempty"`
	Connector       string        `json:"connector"`
	ToolName        string        `json:"tool_name"`
	Status          TraceStatus   `json:"status"`
	Duration        time.Duration `json:"duration"`
	RequestRedacted string        `json:"request_redacted,omitempty"`
	ResponsePreview string        `json:"response_preview,omitempty"`
	ErrorMessage    string        `json:"error_message,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
}
```

ToolCallLog representa a auditoria de uma chamada a tool MCP ou conector externo.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `TraceID` (`string`) — tag ``json:"trace_id,omitempty"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `AgentID` (`string`) — tag ``json:"agent_id,omitempty"``
- `Connector` (`string`) — tag ``json:"connector"``
- `ToolName` (`string`) — tag ``json:"tool_name"``
- `Status` (`TraceStatus`) — tag ``json:"status"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``
- `RequestRedacted` (`string`) — tag ``json:"request_redacted,omitempty"``
- `ResponsePreview` (`string`) — tag ``json:"response_preview,omitempty"``
- `ErrorMessage` (`string`) — tag ``json:"error_message,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type TraceFilter` (struct)

```go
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
```

TraceFilter define criterios de listagem para TraceRecord dentro do tenant.

**Campos:**

- `ActorID` (`string`)
- `AgentID` (`string`)
- `SessionID` (`string`)
- `Provider` (`string`)
- `Model` (`string`)
- `Status` (`TraceStatus`)
- `Since` (`time.Time`)
- `Until` (`time.Time`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type TraceMeta` (struct)

```go
type TraceMeta struct {
	ActorID   string
	AgentID   string
	SessionID string
	Metadata  map[string]string
}
```

TraceMeta transporta metadados de rastreamento via context.Context.

**Campos:**

- `ActorID` (`string`)
- `AgentID` (`string`)
- `SessionID` (`string`)
- `Metadata` (`map[string]string`)

**Construtores:**

```go
func TraceMetaFromContext(ctx context.Context) (TraceMeta, bool)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `TraceMeta`, `bool`

TraceMetaFromContext extrai metadados de rastreamento do contexto.

#### `type TraceRecord` (struct)

```go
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
```

TraceRecord representa o registro completo de uma chamada a um provedor de IA.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `AgentID` (`string`) — tag ``json:"agent_id,omitempty"``
- `SessionID` (`string`) — tag ``json:"session_id,omitempty"``
- `Provider` (`string`) — tag ``json:"provider"``
- `Model` (`string`) — tag ``json:"model"``
- `Status` (`TraceStatus`) — tag ``json:"status"``
- `InputTokens` (`int64`) — tag ``json:"input_tokens"``
- `OutputTokens` (`int64`) — tag ``json:"output_tokens"``
- `CachedInputTokens` (`int64`) — tag ``json:"cached_input_tokens"``
- `TotalTokens` (`int64`) — tag ``json:"total_tokens"``
- `CostMicroCents` (`int64`) — tag ``json:"cost_micro_cents"``
- `TTFT` (`time.Duration`) — tag ``json:"ttft"``
- `Latency` (`time.Duration`) — tag ``json:"latency"``
- `ToolCalls` (`int`) — tag ``json:"tool_calls"``
- `PromptPreview` (`string`) — tag ``json:"prompt_preview,omitempty"``
- `ResponsePreview` (`string`) — tag ``json:"response_preview,omitempty"``
- `ErrorMessage` (`string`) — tag ``json:"error_message,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (r TraceRecord) Clone() TraceRecord
```

- **Retornos:** `TraceRecord`

Clone retorna uma copia defensiva do TraceRecord.

#### `type TraceStatus` (named)

```go
type TraceStatus string
```

TraceStatus indica o resultado de uma chamada de modelo ou ferramenta.

#### `type TracedProvider` (struct)

```go
type TracedProvider struct {
	inner           ai.Provider
	service         *Service
	pricing         *PricingTable
	redactor        func(string) string
	previewMaxChars int
	clock           func() time.Time
	onTrace         func(context.Context, TraceRecord)
}
```

TracedProvider envolve um ai.Provider (e opcionalmente ai.StreamProvider)
registrando automaticamente latencia, TTFT em streaming, tokens, custo em
micro-cents inteiros e previews truncados/redigidos no Service.

**Construtores:**

```go
func NewTracedProvider(inner ai.Provider, service *Service, opts ...ProviderOption) (*TracedProvider, error)
```

- **Parâmetros:** `inner ai.Provider`, `service *Service`, `opts ...ProviderOption`
- **Retornos:** `*TracedProvider`, `error`

NewTracedProvider cria um middleware TracedProvider sobre inner.

**Métodos:**

```go
func (p *TracedProvider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa a chamada no provedor encapsulado e grava o TraceRecord.

```go
func (p *TracedProvider) Name() string
```

- **Retornos:** `string`

Name retorna o nome do provedor encapsulado.

```go
func (p *TracedProvider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream executa streaming no provedor encapsulado, mede o TTFT real no primeiro
chunk e grava o TraceRecord quando o canal e encerrado.

#### `type UsageSummary` (struct)

```go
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
```

UsageSummary consolida metricas de observabilidade e custos para dashboards.
ErrorRateBps expressa a taxa de erro em basis points inteiros (0 a 10000).
TotalCostMicroCents expressa o custo total em micro-cents inteiros (int64).

**Campos:**

- `TotalCalls` (`int64`) — tag ``json:"total_calls"``
- `ErrorCalls` (`int64`) — tag ``json:"error_calls"``
- `ErrorRateBps` (`int64`) — tag ``json:"error_rate_bps"``
- `TotalInputTokens` (`int64`) — tag ``json:"total_input_tokens"``
- `TotalOutputTokens` (`int64`) — tag ``json:"total_output_tokens"``
- `TotalTokens` (`int64`) — tag ``json:"total_tokens"``
- `TotalCostMicroCents` (`int64`) — tag ``json:"total_cost_micro_cents"``
- `AvgLatency` (`time.Duration`) — tag ``json:"avg_latency"``
- `P95Latency` (`time.Duration`) — tag ``json:"p95_latency"``
- `ByModel` (`[]ModelBreakdown`) — tag ``json:"by_model,omitempty"``
- `ByAgent` (`[]AgentBreakdown`) — tag ``json:"by_agent,omitempty"``
- `ByActor` (`[]ActorBreakdown`) — tag ``json:"by_actor,omitempty"``

