# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/agents`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 30 tipo(s), 19 função(ões), 18 método(s), 4 constante(s), 11 variável(is)

## Pacote `agents`

```go
import "github.com/promovaweb/go-sdk/ai/agents"
```

Package agents fornece um motor de agentes de IA para o go-sdk com suporte a
prompts de sistema, ferramentas customizadas, servidores MCP em memoria via
runtime/mcp (Catalog e CallTool), busca em bases de conhecimento (RAG com
citacoes), controle de permissoes fail-closed, auditoria de consumo e
memoria de sessao isolada por tenant.

### Constantes

- `DefaultMaxSessionMessages` = `50`: DefaultMaxSessionMessages e o limite padrao de mensagens retidas por sessao.
- `DefaultMaxSteps` = `8`: DefaultMaxSteps e o limite padrao de iteracoes do loop de ferramentas.
- `HandoffToolName` = `"handoff_to_human"`: HandoffToolName e o nome da ferramenta automatica de transferencia para
- `SearchKnowledgeToolName` = `"search_knowledge"`: SearchKnowledgeToolName e o nome da ferramenta automatica de busca em bases

### Variáveis e Erros

- `ErrAgentInactive`: Erros sentinela retornados pelo pacote agents.
- `ErrAgentNotFound`: Erros sentinela retornados pelo pacote agents.
- `ErrBudgetExceeded`: Erros sentinela retornados pelo pacote agents.
- `ErrInvalidAgent`: Erros sentinela retornados pelo pacote agents.
- `ErrInvalidTool`: Erros sentinela retornados pelo pacote agents.
- `ErrMaxStepsExceeded`: Erros sentinela retornados pelo pacote agents.
- `ErrNilMCPServer`: Erros sentinela retornados pelo pacote agents.
- `ErrNilProvider`: Erros sentinela retornados pelo pacote agents.
- `ErrPermissionDenied`: Erros sentinela retornados pelo pacote agents.
- `ErrToolNotAllowed`: Erros sentinela retornados pelo pacote agents.
- `ErrToolNotFound`: Erros sentinela retornados pelo pacote agents.

### Funções

```go
func EstimateTokens(messages ...ai.Message) int64
```

- **Parâmetros:** `messages ...ai.Message`
- **Retornos:** `int64`

EstimateTokens estima o total de tokens de uma lista de mensagens usando
heuristica deterministica (~4 caracteres por token + overhead minimo por mensagem).

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o sistema de arquivos embutido contendo as migrations SQL
das tabelas agent_definitions, agent_sessions e agent_messages.

### Tipos

#### `type AgentDefinition` (struct)

```go
type AgentDefinition struct {
	ID                string            `json:"id"`
	TenantID          string            `json:"tenant_id"`
	Name              string            `json:"name"`
	Description       string            `json:"description,omitempty"`
	SystemPrompt      string            `json:"system_prompt,omitempty"`
	Model             string            `json:"model,omitempty"`
	ProviderName      string            `json:"provider_name,omitempty"`
	Temperature       *float64          `json:"temperature,omitempty"`
	MaxSteps          int               `json:"max_steps,omitempty"`
	MaxCostMicroCents int64             `json:"max_cost_micro_cents,omitempty"`
	MaxTokens         int64             `json:"max_tokens,omitempty"`
	KnowledgeBaseIDs  []string          `json:"knowledge_base_ids,omitempty"`
	AllowedTools      []string          `json:"allowed_tools,omitempty"`
	FallbackToHuman   bool              `json:"fallback_to_human,omitempty"`
	Metadata          map[string]string `json:"metadata,omitempty"`
	Active            bool              `json:"active"`
}
```

AgentDefinition descreve a configuracao de um agente de IA isolado por tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `SystemPrompt` (`string`) — tag ``json:"system_prompt,omitempty"``
- `Model` (`string`) — tag ``json:"model,omitempty"``
- `ProviderName` (`string`) — tag ``json:"provider_name,omitempty"``
- `Temperature` (`*float64`) — tag ``json:"temperature,omitempty"``
- `MaxSteps` (`int`) — tag ``json:"max_steps,omitempty"``
- `MaxCostMicroCents` (`int64`) — tag ``json:"max_cost_micro_cents,omitempty"``
- `MaxTokens` (`int64`) — tag ``json:"max_tokens,omitempty"``
- `KnowledgeBaseIDs` (`[]string`) — tag ``json:"knowledge_base_ids,omitempty"``
- `AllowedTools` (`[]string`) — tag ``json:"allowed_tools,omitempty"``
- `FallbackToHuman` (`bool`) — tag ``json:"fallback_to_human,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``

**Métodos:**

```go
func (d AgentDefinition) Clone() AgentDefinition
```

- **Retornos:** `AgentDefinition`

Clone retorna uma copia defensiva da definicao do agente.

#### `type AttachmentKind` (named)

```go
type AttachmentKind string
```

AttachmentKind identifica o tipo de anexo multimodal enviado na entrada.

#### `type AttachmentProcessor` (interface)

```go
type AttachmentProcessor interface {
	Process(ctx context.Context, att InputAttachment) ([]ai.Part, error)
}
```

AttachmentProcessor converte um InputAttachment em uma ou mais ai.Part
(por exemplo: transcricao de audio para ai.TextPart, extracao de texto de PDF
para ai.TextPart, ou encaminhamento de imagem via ai.ImageURLPart).

**Métodos da interface:**

- `Process` (`func(ctx context.Context, att InputAttachment) ([]ai.Part, error)`)

#### `type AttachmentProcessorFunc` (named)

```go
type AttachmentProcessorFunc func(ctx context.Context, att InputAttachment) ([]ai.Part, error)
```

AttachmentProcessorFunc adapta uma funcao comum para a interface AttachmentProcessor.

**Métodos:**

```go
func (fn AttachmentProcessorFunc) Process(ctx context.Context, att InputAttachment) ([]ai.Part, error)
```

- **Parâmetros:** `ctx context.Context`, `att InputAttachment`
- **Retornos:** `[]ai.Part`, `error`

Process executa a funcao adaptada.

#### `type BudgetCheckRequest` (struct)

```go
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
```

BudgetCheckRequest contem o estado atual de consumo para validacao de orcamento
por execucao ou por tenant antes e durante o loop do agente.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `AgentID` (`string`) — tag ``json:"agent_id"``
- `SessionID` (`string`) — tag ``json:"session_id,omitempty"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Step` (`int`) — tag ``json:"step"``
- `Usage` (`ai.Usage`) — tag ``json:"usage"``
- `MaxCostMicroCents` (`int64`) — tag ``json:"max_cost_micro_cents,omitempty"``
- `MaxTokens` (`int64`) — tag ``json:"max_tokens,omitempty"``

#### `type BudgetChecker` (named)

```go
type BudgetChecker func(ctx context.Context, req BudgetCheckRequest) error
```

BudgetChecker valida limites de orcamento externos (ex.: modules/billing ou
modules/credits) antes e durante os passos do agente. Retornar erro bloqueia
a execucao imediatamente.

#### `type ContextCompactor` (interface)

```go
type ContextCompactor interface {
	Compact(ctx context.Context, messages []ai.Message) (ai.Message, error)
}
```

ContextCompactor resume um bloco de mensagens antigas de uma sessao em uma
unica mensagem consolidada para manter o historico dentro da janela de contexto.

**Métodos da interface:**

- `Compact` (`func(ctx context.Context, messages []ai.Message) (ai.Message, error)`)

#### `type DefaultAttachmentProcessor` (struct)

```go
type DefaultAttachmentProcessor struct{}
```

DefaultAttachmentProcessor fornece processamento padrao seguro para anexos:
imagens com URL viram ai.ImageURLPart; audios com Data viram ai.AudioPart;
arquivos/PDFs com Data textual viram ai.TextPart.

**Métodos:**

```go
func (DefaultAttachmentProcessor) Process(ctx context.Context, att InputAttachment) ([]ai.Part, error)
```

- **Parâmetros:** `ctx context.Context`, `att InputAttachment`
- **Retornos:** `[]ai.Part`, `error`

Process converte o anexo em partes multimodais padrao do pacote ai.

#### `type InputAttachment` (struct)

```go
type InputAttachment struct {
	Kind     AttachmentKind `json:"kind"`
	Name     string         `json:"name,omitempty"`
	MIMEType string         `json:"mime_type,omitempty"`
	URL      string         `json:"url,omitempty"`
	Data     []byte         `json:"data,omitempty"`
}
```

InputAttachment representa um anexo multimodal (imagem, audio, PDF ou arquivo)
enviado junto ao RunRequest antes de chamar o modelo.

**Campos:**

- `Kind` (`AttachmentKind`) — tag ``json:"kind"``
- `Name` (`string`) — tag ``json:"name,omitempty"``
- `MIMEType` (`string`) — tag ``json:"mime_type,omitempty"``
- `URL` (`string`) — tag ``json:"url,omitempty"``
- `Data` (`[]byte`) — tag ``json:"data,omitempty"``

**Métodos:**

```go
func (a InputAttachment) Clone() InputAttachment
```

- **Retornos:** `InputAttachment`

Clone retorna uma copia defensiva do anexo.

#### `type KnowledgeHit` (struct)

```go
type KnowledgeHit struct {
	DocumentID string  `json:"document_id"`
	Title      string  `json:"title,omitempty"`
	Snippet    string  `json:"snippet,omitempty"`
	Score      float64 `json:"score,omitempty"`
}
```

KnowledgeHit representa um trecho citado retornado por uma base de conhecimento.

**Campos:**

- `DocumentID` (`string`) — tag ``json:"document_id"``
- `Title` (`string`) — tag ``json:"title,omitempty"``
- `Snippet` (`string`) — tag ``json:"snippet,omitempty"``
- `Score` (`float64`) — tag ``json:"score,omitempty"``

#### `type KnowledgeResult` (struct)

```go
type KnowledgeResult struct {
	Answer     string         `json:"answer,omitempty"`
	Citations  []KnowledgeHit `json:"citations,omitempty"`
	TokensUsed int64          `json:"tokens_used,omitempty"`
}
```

KnowledgeResult representa a resposta consolidada de uma busca RAG.

**Campos:**

- `Answer` (`string`) — tag ``json:"answer,omitempty"``
- `Citations` (`[]KnowledgeHit`) — tag ``json:"citations,omitempty"``
- `TokensUsed` (`int64`) — tag ``json:"tokens_used,omitempty"``

#### `type KnowledgeSearcher` (named)

```go
type KnowledgeSearcher func(ctx context.Context, baseIDs []string, question string) (KnowledgeResult, error)
```

KnowledgeSearcher consulta uma ou mais bases de conhecimento para responder
a uma pergunta com citacoes.

#### `type MemorySessionStore` (struct)

```go
type MemorySessionStore struct {
	mu          sync.RWMutex
	maxMessages int
	sessions    map[sessionKey][]ai.Message
}
```

MemorySessionStore e uma implementacao thread-safe em memoria de SessionStore
com isolamento estrito por TenantID e SessionID e limite configuravel de mensagens.

**Construtores:**

```go
func NewMemorySessionStore(maxMessages int) *MemorySessionStore
```

- **Parâmetros:** `maxMessages int`
- **Retornos:** `*MemorySessionStore`

NewMemorySessionStore cria um MemorySessionStore retendo no maximo maxMessages
mensagens por sessao. Se maxMessages <= 0, utiliza DefaultMaxSessionMessages.

**Métodos:**

```go
func (s *MemorySessionStore) Append(ctx context.Context, tenantID, sessionID string, msgs ...ai.Message) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `sessionID string`, `msgs ...ai.Message`
- **Retornos:** `error`

Append adiciona mensagens ao historico da sessao, aplicando o limite maximo
configurado (mantendo as mensagens mais recentes).

```go
func (s *MemorySessionStore) Clear(ctx context.Context, tenantID, sessionID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `sessionID string`
- **Retornos:** `error`

Clear remove todas as mensagens da sessao informada.

```go
func (s *MemorySessionStore) History(ctx context.Context, tenantID, sessionID string) ([]ai.Message, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `sessionID string`
- **Retornos:** `[]ai.Message`, `error`

History retorna uma copia defensiva das mensagens armazenadas para a sessao.

#### `type PermissionChecker` (named)

```go
type PermissionChecker func(ctx context.Context, actor identity.Actor, toolName string) error
```

PermissionChecker valida se um ator pode executar determinada ferramenta.
Retornar erro bloqueia a execucao (fail-closed).

#### `type RunHooks` (struct)

```go
type RunHooks struct {
	BeforeModel func(ctx context.Context, req *ai.ChatRequest) error
	AfterModel  func(ctx context.Context, resp *ai.ChatResponse) error
	BeforeTool  func(ctx context.Context, tc *ai.ToolCall) error
	AfterTool   func(ctx context.Context, tc ai.ToolCall, result string, err error)
	OnError     func(ctx context.Context, err error)
}
```

RunHooks define pontos de extensao de ciclo de vida do Runner, permitindo
plugar guardrails, traces, approvals e memory sem acoplamento circular.

**Campos:**

- `BeforeModel` (`func(ctx context.Context, req *ai.ChatRequest) error`)
- `AfterModel` (`func(ctx context.Context, resp *ai.ChatResponse) error`)
- `BeforeTool` (`func(ctx context.Context, tc *ai.ToolCall) error`)
- `AfterTool` (`func(ctx context.Context, tc ai.ToolCall, result string, err error)`)
- `OnError` (`func(ctx context.Context, err error)`)

#### `type RunRequest` (struct)

```go
type RunRequest struct {
	AgentID           string            `json:"agent_id"`
	SessionID         string            `json:"session_id,omitempty"`
	Input             string            `json:"input"`
	Attachments       []InputAttachment `json:"attachments,omitempty"`
	ExtraContext      map[string]string `json:"extra_context,omitempty"`
	MaxCostMicroCents int64             `json:"max_cost_micro_cents,omitempty"`
	MaxTokens         int64             `json:"max_tokens,omitempty"`
}
```

RunRequest contem os parametros de entrada para executar um agente.

**Campos:**

- `AgentID` (`string`) — tag ``json:"agent_id"``
- `SessionID` (`string`) — tag ``json:"session_id,omitempty"``
- `Input` (`string`) — tag ``json:"input"``
- `Attachments` (`[]InputAttachment`) — tag ``json:"attachments,omitempty"``
- `ExtraContext` (`map[string]string`) — tag ``json:"extra_context,omitempty"``
- `MaxCostMicroCents` (`int64`) — tag ``json:"max_cost_micro_cents,omitempty"``
- `MaxTokens` (`int64`) — tag ``json:"max_tokens,omitempty"``

#### `type RunResult` (struct)

```go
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
```

RunResult consolida a resposta final, citacoes, trilha de ferramentas e uso.

**Campos:**

- `Content` (`string`) — tag ``json:"content"``
- `Citations` (`[]KnowledgeHit`) — tag ``json:"citations,omitempty"``
- `ToolTrace` (`[]ToolTrace`) — tag ``json:"tool_trace,omitempty"``
- `Steps` (`int`) — tag ``json:"steps"``
- `TotalUsage` (`ai.Usage`) — tag ``json:"total_usage"``
- `HandoffRequested` (`bool`) — tag ``json:"handoff_requested,omitempty"``
- `HandoffReason` (`string`) — tag ``json:"handoff_reason,omitempty"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``

#### `type RunUsageRecord` (struct)

```go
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
```

RunUsageRecord registra os metadados e o consumo consolidado de uma execucao.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `AgentID` (`string`) — tag ``json:"agent_id"``
- `SessionID` (`string`) — tag ``json:"session_id,omitempty"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Provider` (`string`) — tag ``json:"provider,omitempty"``
- `Steps` (`int`) — tag ``json:"steps"``
- `Usage` (`ai.Usage`) — tag ``json:"usage"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``
- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``
- `Err` (`error`) — tag ``json:"-"``

#### `type Runner` (struct)

```go
type Runner struct {
	provider            ai.Provider
	knowledgeSearcher   KnowledgeSearcher
	permissionChecker   PermissionChecker
	usageHook           UsageHook
	sessionStore        SessionStore
	clock               func() time.Time
	eventBus            *events.Bus
	compactMaxTokens    int64
	compactKeepRecent   int
	compactor           ContextCompactor
	budgetChecker       BudgetChecker
	attachmentProcessor AttachmentProcessor
	hooks               RunHooks

	mu        sync.RWMutex
	agents    map[string]map[string]AgentDefinition // tenantID -> agentID -> def
	tools     map[string]registeredTool             // toolName -> registeredTool
	toolOrder []string
}
```

Runner orquestra agentes de IA com ferramentas customizadas, servidores MCP
em memoria (runtime/mcp), RAG com citacoes, permissoes fail-closed e sessoes.

**Construtores:**

```go
func NewRunner(provider ai.Provider, opts ...RunnerOption) *Runner
```

- **Parâmetros:** `provider ai.Provider`, `opts ...RunnerOption`
- **Retornos:** `*Runner`

NewRunner cria um novo Runner vinculado ao provedor de IA informado.

**Métodos:**

```go
func (r *Runner) GetAgent(ctx context.Context, id string) (AgentDefinition, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `AgentDefinition`, `error`

GetAgent retorna a definicao do agente no tenant presente em ctx.

```go
func (r *Runner) ListAgents(ctx context.Context) ([]AgentDefinition, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]AgentDefinition`, `error`

ListAgents retorna todos os agentes registrados para o tenant presente em ctx,
ordenados por ID.

```go
func (r *Runner) RegisterAgent(ctx context.Context, def AgentDefinition) error
```

- **Parâmetros:** `ctx context.Context`, `def AgentDefinition`
- **Retornos:** `error`

RegisterAgent registra ou atualiza uma definicao de agente no namespace do
tenant presente em ctx (fail-closed via tenant.Require).

```go
func (r *Runner) RegisterMCPServer(name string, srv *sdkmcp.Server) error
```

- **Parâmetros:** `name string`, `srv *sdkmcp.Server`
- **Retornos:** `error`

RegisterMCPServer descobre automaticamente todas as ferramentas expostas por
um *sdkmcp.Server via Catalog() e as registra para invocacao direta em memoria
via CallTool(...).

```go
func (r *Runner) RegisterTool(def ai.ToolDefinition, fn ToolHandler) error
```

- **Parâmetros:** `def ai.ToolDefinition`, `fn ToolHandler`
- **Retornos:** `error`

RegisterTool registra uma ferramenta customizada para uso pelos agentes.

```go
func (r *Runner) Run(ctx context.Context, req RunRequest) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req RunRequest`
- **Retornos:** `RunResult`, `error`

Run executa o agente informado em um loop multi-turno (Chat -> ToolCalls ->
resposta final), isolado por tenant (fail-closed via tenant.Require).

```go
func (r *Runner) RunStream(ctx context.Context, req RunRequest) (<-chan StreamEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `req RunRequest`
- **Retornos:** `<-chan StreamEvent`, `error`

RunStream executa o agente informado emitindo eventos estruturados em tempo real
('thinking', 'tool_call', 'tool_result', 'delta', 'handoff', 'done', 'error').

Quando o ai.Provider implementa ai.StreamProvider, utiliza streaming nativo
emitindo deltas incrementais; caso contrario faz fallback limpo para Chat
emitindo eventos por passo e o delta final.

Se WithEventBus estiver configurado, cada evento tambem e publicado no
runtime/events.Bus no topico "agent.stream.<kind>".

#### `type RunnerOption` (named)

```go
type RunnerOption func(*Runner)
```

RunnerOption configura dependencias opcionais do Runner.

**Construtores:**

```go
func WithAttachmentProcessor(p AttachmentProcessor) RunnerOption
```

- **Parâmetros:** `p AttachmentProcessor`
- **Retornos:** `RunnerOption`

WithAttachmentProcessor configura o processador multimodal para anexos em
RunRequest.Attachments antes de chamar o modelo.

```go
func WithBudgetChecker(fn BudgetChecker) RunnerOption
```

- **Parâmetros:** `fn BudgetChecker`
- **Retornos:** `RunnerOption`

WithBudgetChecker configura o hook externo de validacao de orcamento
(ex.: modules/billing ou modules/credits) verificado antes e durante o loop.

```go
func WithClock(clock func() time.Time) RunnerOption
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `RunnerOption`

WithClock configura a funcao de relogio utilizada para medir duracao e
timestamps em RunResult e RunUsageRecord.

```go
func WithContextCompaction(maxTokens int64, keepRecent int, compactor ContextCompactor) RunnerOption
```

- **Parâmetros:** `maxTokens int64`, `keepRecent int`, `compactor ContextCompactor`
- **Retornos:** `RunnerOption`

WithContextCompaction habilita a compactacao automatica de historico quando
os tokens estimados da sessao ultrapassarem maxTokens, preservando as
keepRecent mensagens mais recentes.

```go
func WithEventBus(bus *events.Bus) RunnerOption
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `RunnerOption`

WithEventBus conecta um *events.Bus para publicar automaticamente eventos
de streaming em "agent.stream.<kind>" (integracao direta com SSEHandler).

```go
func WithKnowledgeSearcher(fn KnowledgeSearcher) RunnerOption
```

- **Parâmetros:** `fn KnowledgeSearcher`
- **Retornos:** `RunnerOption`

WithKnowledgeSearcher configura o buscador de bases de conhecimento (RAG).
Quando configurado e AgentDefinition.KnowledgeBaseIDs nao esta vazio, a
ferramenta search_knowledge e exposta automaticamente ao modelo.

```go
func WithPermissionChecker(fn PermissionChecker) RunnerOption
```

- **Parâmetros:** `fn PermissionChecker`
- **Retornos:** `RunnerOption`

WithPermissionChecker configura a verificacao fail-closed de permissoes
antes de qualquer execucao de ferramenta.

```go
func WithRunHooks(hooks RunHooks) RunnerOption
```

- **Parâmetros:** `hooks RunHooks`
- **Retornos:** `RunnerOption`

WithRunHooks configura os lifecycle hooks do Runner (BeforeModel, AfterModel,
BeforeTool, AfterTool, OnError).

```go
func WithSessionStore(store SessionStore) RunnerOption
```

- **Parâmetros:** `store SessionStore`
- **Retornos:** `RunnerOption`

WithSessionStore configura o armazenamento de historico por sessao.

```go
func WithUsageHook(fn UsageHook) RunnerOption
```

- **Parâmetros:** `fn UsageHook`
- **Retornos:** `RunnerOption`

WithUsageHook configura o callback de auditoria e contabilidade de consumo
invocado ao final de cada chamada a Run.

#### `type SQLSessionStore` (struct)

```go
type SQLSessionStore struct {
	db                   *sql.DB
	postgresPlaceholders bool
	clock                func() time.Time
	seqCounter           atomic.Int64
}
```

SQLSessionStore implementa SessionStore sobre *sql.DB (database/sql puro,
zero CGO) com isolamento estrito por TenantID e suporte a placeholders
'?' (SQLite/MySQL/D1) ou '$1' (PostgreSQL).

**Construtores:**

```go
func NewSQLSessionStore(db *sql.DB, opts ...SQLStoreOption) *SQLSessionStore
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLSessionStore`

NewSQLSessionStore cria um SQLSessionStore sobre a conexao *sql.DB informada.

**Métodos:**

```go
func (s *SQLSessionStore) Append(ctx context.Context, tenantID, sessionID string, msgs ...ai.Message) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `sessionID string`, `msgs ...ai.Message`
- **Retornos:** `error`

Append persiste mensagens no historico da sessao isolada por tenantID e sessionID.

```go
func (s *SQLSessionStore) Clear(ctx context.Context, tenantID, sessionID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `sessionID string`
- **Retornos:** `error`

Clear remove todas as mensagens e o registro da sessao para o tenantID informado.

```go
func (s *SQLSessionStore) History(ctx context.Context, tenantID, sessionID string) ([]ai.Message, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `sessionID string`
- **Retornos:** `[]ai.Message`, `error`

History retorna as mensagens da sessao em ordem cronologica, isoladas por tenantID.

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLSessionStore)
```

SQLStoreOption configura o comportamento do SQLSessionStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders habilita placeholders posicionais ($1, $2, ...)
para PostgreSQL. Por padrao o SQLSessionStore usa placeholders '?'.

```go
func WithSQLClock(clock func() time.Time) SQLStoreOption
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `SQLStoreOption`

WithSQLClock sobrescreve o relogio usado pelo SQLSessionStore para timestamps.

#### `type SessionStore` (interface)

```go
type SessionStore interface {
	Append(ctx context.Context, tenantID, sessionID string, msgs ...ai.Message) error
	History(ctx context.Context, tenantID, sessionID string) ([]ai.Message, error)
	Clear(ctx context.Context, tenantID, sessionID string) error
}
```

SessionStore define o contrato de persistencia do historico de mensagens
de uma sessao de conversa, isolado por TenantID e SessionID.

**Métodos da interface:**

- `Append` (`func(ctx context.Context, tenantID, sessionID string, msgs ...ai.Message) error`)
- `History` (`func(ctx context.Context, tenantID, sessionID string) ([]ai.Message, error)`)
- `Clear` (`func(ctx context.Context, tenantID, sessionID string) error`)

#### `type StreamEvent` (struct)

```go
type StreamEvent struct {
	Kind          StreamEventKind `json:"kind"`
	TenantID      string          `json:"tenant_id,omitempty"`
	AgentID       string          `json:"agent_id,omitempty"`
	SessionID     string          `json:"session_id,omitempty"`
	Step          int             `json:"step,omitempty"`
	Delta         string          `json:"delta,omitempty"`
	ToolName      string          `json:"tool_name,omitempty"`
	ServerName    string          `json:"server_name,omitempty"`
	Arguments     string          `json:"arguments,omitempty"`
	Result        string          `json:"result,omitempty"`
	HandoffReason string          `json:"handoff_reason,omitempty"`
	Usage         *ai.Usage       `json:"usage,omitempty"`
	RunResult     *RunResult      `json:"run_result,omitempty"`
	Error         string          `json:"error,omitempty"`
	Err           error           `json:"-"`
	Timestamp     time.Time       `json:"timestamp"`
}
```

StreamEvent representa um evento estruturado emitido em tempo real durante a
execucao de um agente via RunStream (e opcionalmente publicado no runtime/events.Bus).

**Campos:**

- `Kind` (`StreamEventKind`) — tag ``json:"kind"``
- `TenantID` (`string`) — tag ``json:"tenant_id,omitempty"``
- `AgentID` (`string`) — tag ``json:"agent_id,omitempty"``
- `SessionID` (`string`) — tag ``json:"session_id,omitempty"``
- `Step` (`int`) — tag ``json:"step,omitempty"``
- `Delta` (`string`) — tag ``json:"delta,omitempty"``
- `ToolName` (`string`) — tag ``json:"tool_name,omitempty"``
- `ServerName` (`string`) — tag ``json:"server_name,omitempty"``
- `Arguments` (`string`) — tag ``json:"arguments,omitempty"``
- `Result` (`string`) — tag ``json:"result,omitempty"``
- `HandoffReason` (`string`) — tag ``json:"handoff_reason,omitempty"``
- `Usage` (`*ai.Usage`) — tag ``json:"usage,omitempty"``
- `RunResult` (`*RunResult`) — tag ``json:"run_result,omitempty"``
- `Error` (`string`) — tag ``json:"error,omitempty"``
- `Err` (`error`) — tag ``json:"-"``
- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``

#### `type StreamEventKind` (named)

```go
type StreamEventKind string
```

StreamEventKind identifica o tipo de evento emitido por Runner.RunStream.

#### `type SummaryCompactor` (struct)

```go
type SummaryCompactor struct {
	Provider ai.Provider
	Model    string
	Prompt   string
	Summary  SummaryFunc
}
```

SummaryCompactor implementa ContextCompactor usando uma funcao de resumo
configuravel ou um ai.Provider. Se ambos forem nil, gera um resumo textual
deterministico preservando o conteudo essencial das mensagens antigas.

**Campos:**

- `Provider` (`ai.Provider`)
- `Model` (`string`)
- `Prompt` (`string`)
- `Summary` (`SummaryFunc`)

**Construtores:**

```go
func NewSummaryCompactor(provider ai.Provider, model string) *SummaryCompactor
```

- **Parâmetros:** `provider ai.Provider`, `model string`
- **Retornos:** `*SummaryCompactor`

NewSummaryCompactor cria um SummaryCompactor baseado em ai.Provider.

```go
func NewSummaryFuncCompactor(fn SummaryFunc) *SummaryCompactor
```

- **Parâmetros:** `fn SummaryFunc`
- **Retornos:** `*SummaryCompactor`

NewSummaryFuncCompactor cria um SummaryCompactor baseado em uma funcao customizada.

**Métodos:**

```go
func (c *SummaryCompactor) Compact(ctx context.Context, messages []ai.Message) (ai.Message, error)
```

- **Parâmetros:** `ctx context.Context`, `messages []ai.Message`
- **Retornos:** `ai.Message`, `error`

Compact consolida as mensagens antigas em uma unica mensagem de sistema.

#### `type SummaryFunc` (named)

```go
type SummaryFunc func(ctx context.Context, messages []ai.Message) (string, error)
```

SummaryFunc e uma funcao customizada de sumarizacao usada pelo SummaryCompactor.

#### `type ToolHandler` (named)

```go
type ToolHandler func(ctx context.Context, args json.RawMessage) (any, error)
```

ToolHandler executa uma ferramenta customizada registrada no Runner.

#### `type ToolTrace` (struct)

```go
type ToolTrace struct {
	Step       int           `json:"step"`
	ToolName   string        `json:"tool_name"`
	ServerName string        `json:"server_name,omitempty"`
	Arguments  string        `json:"arguments,omitempty"`
	Result     string        `json:"result,omitempty"`
	Error      string        `json:"error,omitempty"`
	Duration   time.Duration `json:"duration"`
}
```

ToolTrace registra cada chamada de ferramenta executada durante o loop do agente.

**Campos:**

- `Step` (`int`) — tag ``json:"step"``
- `ToolName` (`string`) — tag ``json:"tool_name"``
- `ServerName` (`string`) — tag ``json:"server_name,omitempty"``
- `Arguments` (`string`) — tag ``json:"arguments,omitempty"``
- `Result` (`string`) — tag ``json:"result,omitempty"``
- `Error` (`string`) — tag ``json:"error,omitempty"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``

#### `type UsageHook` (named)

```go
type UsageHook func(ctx context.Context, rec RunUsageRecord)
```

UsageHook e chamado ao final de cada execucao para auditoria ou cobranca.

