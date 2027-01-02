# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/assistants`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 40 tipo(s), 25 função(ões), 29 método(s), 2 constante(s), 11 variável(is)

## Pacote `assistants`

```go
import "github.com/promovaweb/go-sdk/ai/assistants"
```

Package assistants builds proactive scheduled routines, event-driven reactive
assistants, multi-agent teams (Supervisor + Specialists and Maker-Checker with
structured handoff), and deterministic or pluggable complexity-based model
routing on top of ai, ai/agents, core/tenant, core/identity, runtime/events,
infra/scheduler, and infra/notify.

Every execution boundary enforces fail-closed multi-tenant isolation via
core/tenant.Require.

### Constantes

- `DefaultMaxRevisions` = `2`: DefaultMaxRevisions is the default number of revision rounds after the initial draft.
- `DefaultMinScore` = `80`: DefaultMinScore is the default passing score (0..100) in Maker-Checker mode.

### Variáveis e Erros

- `ErrDuplicateRoutine`: ErrDuplicateRoutine indicates that a scheduled routine ID is already registered for the tenant.
- `ErrDuplicateTrigger`: ErrDuplicateTrigger indicates that an event trigger ID is already registered for the tenant.
- `ErrInvalidConfig`: ErrInvalidConfig indicates that a routine, trigger, team, or router configuration is invalid.
- `ErrNilBus`: ErrNilBus indicates that a nil *events.Bus was passed.
- `ErrNilProvider`: ErrNilProvider indicates that a required ai.Provider is nil.
- `ErrNilRunner`: ErrNilRunner indicates that a nil *agents.Runner was passed.
- `ErrNilScheduler`: ErrNilScheduler indicates that a nil *scheduler.Scheduler was passed.
- `ErrNoSpecialists`: ErrNoSpecialists indicates that Supervisor execution has no matching specialists available.
- `ErrQualityThresholdNotMet`: ErrQualityThresholdNotMet indicates that Maker-Checker exhausted MaxRevisions below MinScore.
- `ErrRoutineNotFound`: ErrRoutineNotFound indicates that a scheduled routine ID was not found for the tenant.
- `ErrTriggerNotFound`: ErrTriggerNotFound indicates that an event trigger ID was not found for the tenant.

### Funções

```go
func ContentHashSHA256(content string) string
```

- **Parâmetros:** `content string`
- **Retornos:** `string`

ContentHashSHA256 computes a normalized SHA-256 hex digest of content after
trimming leading and trailing whitespace.

```go
func DefaultReasoningKeywords() []string
```

- **Retornos:** `[]string`

DefaultReasoningKeywords returns the default PT-BR and EN keywords indicative
of complex reasoning or multi-step synthesis.

### Tipos

#### `type AgentTeam` (struct)

```go
type AgentTeam struct {
	runner *agents.Runner
	clock  func() time.Time

	mu          sync.RWMutex
	specialists map[string]map[string]Specialist // tenantID -> specialistID -> Specialist
}
```

AgentTeam orchestrates multi-agent collaboration patterns (Supervisor + Parallel
Specialists and Maker-Checker with structured human handoff) with strict
per-tenant isolation.

**Construtores:**

```go
func NewAgentTeam(runner *agents.Runner, opts ...TeamOption) (*AgentTeam, error)
```

- **Parâmetros:** `runner *agents.Runner`, `opts ...TeamOption`
- **Retornos:** `*AgentTeam`, `error`

NewAgentTeam creates a multi-tenant AgentTeam backed by runner.

**Métodos:**

```go
func (t *AgentTeam) ListSpecialists(ctx context.Context) ([]Specialist, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Specialist`, `error`

ListSpecialists returns all registered specialists for the tenant in ctx, sorted by ID.

```go
func (t *AgentTeam) RegisterSpecialist(ctx context.Context, spec Specialist) error
```

- **Parâmetros:** `ctx context.Context`, `spec Specialist`
- **Retornos:** `error`

RegisterSpecialist registers or updates a Specialist in the namespace of the
tenant present in ctx (fail-closed via tenant.Require).

```go
func (t *AgentTeam) RunMakerChecker(ctx context.Context, req MakerCheckerRequest) (MakerCheckerResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req MakerCheckerRequest`
- **Retornos:** `MakerCheckerResult`, `error`

RunMakerChecker executes an iterative Maker -> Checker review loop up to
MaxRevisions. If the score reaches MinScore, the draft is approved. Otherwise,
when HandoffOnFailure is true (or the Maker/Checker requests human handoff),
a structured HandoffSummary ready for modules/chat or modules/tickets is returned.

```go
func (t *AgentTeam) RunSupervisor(ctx context.Context, req SupervisorRequest) (SupervisorResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req SupervisorRequest`
- **Retornos:** `SupervisorResult`, `error`

RunSupervisor coordinates parallel specialist executions for Objective and
consolidates their answers into a unified response.

#### `type ChangeDetector` (named)

```go
type ChangeDetector func(ctx context.Context, previous *ScheduledState, current agents.RunResult) (changed bool, digest string, err error)
```

ChangeDetector reports whether current RunResult constitutes a meaningful
novelty compared to the previous result and hash for a scheduled routine.
When previous is nil, the routine is running for the first time.

#### `type CheckerEvaluator` (named)

```go
type CheckerEvaluator func(ctx context.Context, req MakerCheckerRequest, draft string, round int) (ReviewEvaluation, agents.RunResult, error)
```

CheckerEvaluator parses or computes a ReviewEvaluation for a Maker draft.

#### `type Classification` (struct)

```go
type Classification struct {
	Tier    ComplexityTier `json:"tier"`
	Score   int            `json:"score"`
	Reasons []string       `json:"reasons,omitempty"`
}
```

Classification explains why a ChatRequest was routed to TierFast or TierStrong.

**Campos:**

- `Tier` (`ComplexityTier`) — tag ``json:"tier"``
- `Score` (`int`) — tag ``json:"score"``
- `Reasons` (`[]string`) — tag ``json:"reasons,omitempty"``

#### `type ClassifierFunc` (named)

```go
type ClassifierFunc func(ctx context.Context, req ai.ChatRequest) Classification
```

ClassifierFunc classifies an incoming ai.ChatRequest into a ComplexityTier.

**Construtores:**

```go
func NewHeuristicClassifier(cfg HeuristicConfig) ClassifierFunc
```

- **Parâmetros:** `cfg HeuristicConfig`
- **Retornos:** `ClassifierFunc`

NewHeuristicClassifier builds a deterministic, zero-latency ClassifierFunc from cfg.

#### `type ComplexityRouter` (struct)

```go
type ComplexityRouter struct {
	name             string
	fast             ai.Provider
	strong           ai.Provider
	fastModel        string
	strongModel      string
	classifier       ClassifierFunc
	fallbackToStrong bool
	decisionHook     DecisionHook

	fastCalls     atomic.Int64
	strongCalls   atomic.Int64
	fallbackCalls atomic.Int64
}
```

ComplexityRouter implements ai.Provider and ai.StreamProvider, dynamically
routing each request between a fast/economical provider (TierFast) and a
frontier reasoning provider (TierStrong).

**Construtores:**

```go
func NewComplexityRouter(fast, strong ai.Provider, opts ...RouterOption) (*ComplexityRouter, error)
```

- **Parâmetros:** `fast ai.Provider`, `strong ai.Provider`, `opts ...RouterOption`
- **Retornos:** `*ComplexityRouter`, `error`

NewComplexityRouter creates a ComplexityRouter backed by fast and strong providers.
Both fast and strong must be non-nil (they may point to the same ai.Provider
when WithFastModel and WithStrongModel differentiate models on one provider).

**Métodos:**

```go
func (r *ComplexityRouter) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat classifies req into TierFast or TierStrong, annotates request metadata,
overrides the target model when configured, and delegates to the chosen provider.

```go
func (r *ComplexityRouter) Classify(ctx context.Context, req ai.ChatRequest) Classification
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `Classification`

Classify evaluates req without invoking any underlying model provider.

```go
func (r *ComplexityRouter) Name() string
```

- **Retornos:** `string`

Name returns the provider identifier of the ComplexityRouter.

```go
func (r *ComplexityRouter) Stats() RouterStats
```

- **Retornos:** `RouterStats`

Stats returns a snapshot of TierFast, TierStrong, and fallback call counters.

```go
func (r *ComplexityRouter) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream classifies req and delegates streaming to the selected TierFast or TierStrong
provider if it implements ai.StreamProvider; otherwise it falls back to emitting
a single-chunk stream via Chat.

#### `type ComplexityTier` (named)

```go
type ComplexityTier string
```

ComplexityTier represents the complexity tier assigned to an ai.ChatRequest.

**Métodos:**

```go
func (t ComplexityTier) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether t is TierFast or TierStrong.

#### `type DecisionHook` (named)

```go
type DecisionHook func(ctx context.Context, decision Classification, providerName, model string)
```

DecisionHook is called after ComplexityRouter classifies a ChatRequest or Stream request.

#### `type EventAssistant` (struct)

```go
type EventAssistant struct {
	runner   *agents.Runner
	bus      *events.Bus
	clock    func() time.Time
	onResult EventResultHandler
	onError  EventErrorHandler

	processed atomic.Int64
	filtered  atomic.Int64
	failed    atomic.Int64

	mu       sync.RWMutex
	closed   bool
	triggers map[string]map[string]*activeTrigger // tenantID -> triggerID -> activeTrigger
	wg       sync.WaitGroup
}
```

EventAssistant subscribes AI agents to topics on runtime/events.Bus with
per-tenant isolation, optional FilterFunc predicates, and PromptBuilder transformations.

**Construtores:**

```go
func NewEventAssistant(runner *agents.Runner, bus *events.Bus, opts ...EventAssistantOption) (*EventAssistant, error)
```

- **Parâmetros:** `runner *agents.Runner`, `bus *events.Bus`, `opts ...EventAssistantOption`
- **Retornos:** `*EventAssistant`, `error`

NewEventAssistant creates an EventAssistant bound to runner and bus.

**Métodos:**

```go
func (a *EventAssistant) Close()
```

Close unsubscribes all active triggers across tenants and waits for in-flight
event executions to finish cleanly.

```go
func (a *EventAssistant) HandleEvent(ctx context.Context, triggerID string, ev events.Event) (EventExecutionReport, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `triggerID string`, `ev events.Event`
- **Retornos:** `EventExecutionReport`, `bool`, `error`

HandleEvent processes a single event synchronously against a registered trigger
for the tenant in ctx (fail-closed). It returns (report, handled, error), where
handled is false when FilterFunc rejects the event or the topic does not match.

```go
func (a *EventAssistant) ListTriggers(ctx context.Context) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]string`, `error`

ListTriggers returns the IDs of all active triggers registered for the tenant in ctx.

```go
func (a *EventAssistant) Stats() (processed, filtered, failed int64)
```

- **Retornos:** `processed int64`, `filtered int64`, `failed int64`

Stats returns atomic counters of processed, filtered-out, and failed events.

```go
func (a *EventAssistant) Subscribe(ctx context.Context, trigger EventTrigger) error
```

- **Parâmetros:** `ctx context.Context`, `trigger EventTrigger`
- **Retornos:** `error`

Subscribe registers a tenant-scoped reactive trigger on runtime/events.Bus
(fail-closed via tenant.Require) and starts an asynchronous consumer loop tied
to ctx and the EventAssistant lifecycle.

```go
func (a *EventAssistant) Unsubscribe(ctx context.Context, triggerID string) error
```

- **Parâmetros:** `ctx context.Context`, `triggerID string`
- **Retornos:** `error`

Unsubscribe stops and removes a registered trigger for the tenant in ctx.

#### `type EventAssistantOption` (named)

```go
type EventAssistantOption func(*EventAssistant)
```

EventAssistantOption configures an EventAssistant.

**Construtores:**

```go
func WithEventClock(clock func() time.Time) EventAssistantOption
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `EventAssistantOption`

WithEventClock overrides the clock used to timestamp reactive execution reports.

```go
func WithEventErrorHandler(fn EventErrorHandler) EventAssistantOption
```

- **Parâmetros:** `fn EventErrorHandler`
- **Retornos:** `EventAssistantOption`

WithEventErrorHandler sets a global error callback invoked whenever a trigger fails.

```go
func WithEventResultHandler(fn EventResultHandler) EventAssistantOption
```

- **Parâmetros:** `fn EventResultHandler`
- **Retornos:** `EventAssistantOption`

WithEventResultHandler sets a global result callback invoked whenever a trigger succeeds.

#### `type EventErrorHandler` (named)

```go
type EventErrorHandler func(ctx context.Context, triggerID string, ev events.Event, err error)
```

EventErrorHandler is invoked when prompt building, event validation, or agent execution fails.

#### `type EventExecutionReport` (struct)

```go
type EventExecutionReport struct {
	TenantID   string            `json:"tenant_id"`
	TriggerID  string            `json:"trigger_id"`
	Event      events.Event      `json:"event"`
	Request    agents.RunRequest `json:"request"`
	Result     agents.RunResult  `json:"result"`
	ExecutedAt time.Time         `json:"executed_at"`
}
```

EventExecutionReport summarizes a single reactive agent execution triggered by an Event.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `TriggerID` (`string`) — tag ``json:"trigger_id"``
- `Event` (`events.Event`) — tag ``json:"event"``
- `Request` (`agents.RunRequest`) — tag ``json:"request"``
- `Result` (`agents.RunResult`) — tag ``json:"result"``
- `ExecutedAt` (`time.Time`) — tag ``json:"executed_at"``

#### `type EventResultHandler` (named)

```go
type EventResultHandler func(ctx context.Context, report EventExecutionReport)
```

EventResultHandler is invoked after an event-triggered agent execution succeeds.

#### `type EventTrigger` (struct)

```go
type EventTrigger struct {
	ID               string
	TopicPattern     string
	AgentID          string
	Filter           FilterFunc
	BuildRequest     PromptBuilder
	Actor            *identity.Actor
	PublishReplyTo   string
	SubscribeOptions []events.SubscribeOption
	OnResult         EventResultHandler
	OnError          EventErrorHandler
}
```

EventTrigger configures how an EventAssistant reacts to matching domain events.

**Campos:**

- `ID` (`string`)
- `TopicPattern` (`string`)
- `AgentID` (`string`)
- `Filter` (`FilterFunc`)
- `BuildRequest` (`PromptBuilder`)
- `Actor` (`*identity.Actor`)
- `PublishReplyTo` (`string`)
- `SubscribeOptions` (`[]events.SubscribeOption`)
- `OnResult` (`EventResultHandler`)
- `OnError` (`EventErrorHandler`)

**Métodos:**

```go
func (t EventTrigger) Clone() EventTrigger
```

- **Retornos:** `EventTrigger`

Clone returns a defensive copy of EventTrigger.

#### `type FilterFunc` (named)

```go
type FilterFunc func(ctx context.Context, ev events.Event) bool
```

FilterFunc decides whether a domain event received on runtime/events.Bus
should trigger the reactive agent execution.

#### `type HandoffSummary` (struct)

```go
type HandoffSummary struct {
	TenantID              string            `json:"tenant_id"`
	Reason                string            `json:"reason"`
	RecommendedQueue      string            `json:"recommended_queue,omitempty"`
	Priority              string            `json:"priority"`
	Objective             string            `json:"objective"`
	LastDraft             string            `json:"last_draft"`
	LastScore             int               `json:"last_score"`
	MinScore              int               `json:"min_score"`
	Attempts              int               `json:"attempts"`
	CheckerFeedback       string            `json:"checker_feedback,omitempty"`
	PolicyViolations      []string          `json:"policy_violations,omitempty"`
	SuggestedInternalNote string            `json:"suggested_internal_note"`
	Metadata              map[string]string `json:"metadata,omitempty"`
	CreatedAt             time.Time         `json:"created_at"`
}
```

HandoffSummary is a structured human-escalation payload ready to be attached as
an internal note, ticket draft, or chat assignment in modules/chat and modules/tickets.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Reason` (`string`) — tag ``json:"reason"``
- `RecommendedQueue` (`string`) — tag ``json:"recommended_queue,omitempty"``
- `Priority` (`string`) — tag ``json:"priority"``
- `Objective` (`string`) — tag ``json:"objective"``
- `LastDraft` (`string`) — tag ``json:"last_draft"``
- `LastScore` (`int`) — tag ``json:"last_score"``
- `MinScore` (`int`) — tag ``json:"min_score"``
- `Attempts` (`int`) — tag ``json:"attempts"``
- `CheckerFeedback` (`string`) — tag ``json:"checker_feedback,omitempty"``
- `PolicyViolations` (`[]string`) — tag ``json:"policy_violations,omitempty"``
- `SuggestedInternalNote` (`string`) — tag ``json:"suggested_internal_note"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type HeuristicConfig` (struct)

```go
type HeuristicConfig struct {
	// MaxFastMessages triggers TierStrong points when len(req.Messages) exceeds this threshold.
	// Defaults to 10.
	MaxFastMessages int

	// MaxFastInputChars triggers TierStrong points when total message rune count exceeds this threshold.
	// Defaults to 3500.
	MaxFastInputChars int

	// MaxFastTools triggers TierStrong points when len(req.Tools) exceeds this threshold.
	// Defaults to 3.
	MaxFastTools int

	// StrongScoreThreshold is the cumulative heuristic score that upgrades a request to TierStrong.
	// Defaults to 2.
	StrongScoreThreshold int

	// StrongOnJSONSchema upgrades requests with a non-empty JSONSchema (+1 score by default, or immediate if StrongScoreThreshold <= 1).
	StrongOnJSONSchema bool

	// StrongOnMultimodal upgrades requests containing image/audio attachments (+2 score).
	StrongOnMultimodal bool

	// ReasoningKeywords lists case-insensitive phrases (PT-BR and EN) that indicate analytical,
	// architectural, debugging, legal/financial, or step-by-step reasoning tasks.
	ReasoningKeywords []string
}
```

HeuristicConfig tunes the deterministic complexity classifier.

**Campos:**

- `MaxFastMessages` (`int`): MaxFastMessages triggers TierStrong points when len(req.Messages) exceeds this threshold.
- `MaxFastInputChars` (`int`): MaxFastInputChars triggers TierStrong points when total message rune count exceeds this threshold.
- `MaxFastTools` (`int`): MaxFastTools triggers TierStrong points when len(req.Tools) exceeds this threshold.
- `StrongScoreThreshold` (`int`): StrongScoreThreshold is the cumulative heuristic score that upgrades a request to TierStrong.
- `StrongOnJSONSchema` (`bool`): StrongOnJSONSchema upgrades requests with a non-empty JSONSchema (+1 score by default, or immediate if StrongScoreThreshold <= 1).
- `StrongOnMultimodal` (`bool`): StrongOnMultimodal upgrades requests containing image/audio attachments (+2 score).
- `ReasoningKeywords` (`[]string`): ReasoningKeywords lists case-insensitive phrases (PT-BR and EN) that indicate analytical,

**Construtores:**

```go
func DefaultHeuristicConfig() HeuristicConfig
```

- **Retornos:** `HeuristicConfig`

DefaultHeuristicConfig returns balanced deterministic thresholds for TierFast vs TierStrong.

#### `type MakerCheckerRequest` (struct)

```go
type MakerCheckerRequest struct {
	MakerAgentID     string
	CheckerAgentID   string
	SessionID        string
	Input            string
	Rubric           string
	Policies         []string
	MinScore         int
	MaxRevisions     int
	HandoffOnFailure bool
	RecommendedQueue string
	Priority         string
	ExtraContext     map[string]string
	Metadata         map[string]string
	Evaluator        CheckerEvaluator
}
```

MakerCheckerRequest configures a Maker-Checker quality loop on AgentTeam.

**Campos:**

- `MakerAgentID` (`string`)
- `CheckerAgentID` (`string`)
- `SessionID` (`string`)
- `Input` (`string`)
- `Rubric` (`string`)
- `Policies` (`[]string`)
- `MinScore` (`int`)
- `MaxRevisions` (`int`)
- `HandoffOnFailure` (`bool`)
- `RecommendedQueue` (`string`)
- `Priority` (`string`)
- `ExtraContext` (`map[string]string`)
- `Metadata` (`map[string]string`)
- `Evaluator` (`CheckerEvaluator`)

#### `type MakerCheckerResult` (struct)

```go
type MakerCheckerResult struct {
	Content    string           `json:"content"`
	Approved   bool             `json:"approved"`
	FinalScore int              `json:"final_score"`
	Rounds     int              `json:"rounds"`
	History    []RevisionRecord `json:"history"`
	Handoff    *HandoffSummary  `json:"handoff,omitempty"`
	TotalUsage ai.Usage         `json:"total_usage"`
	Duration   time.Duration    `json:"duration"`
}
```

MakerCheckerResult holds the final outcome of RunMakerChecker, including revision
history, aggregated usage, and an optional HandoffSummary when escalation occurs.

**Campos:**

- `Content` (`string`) — tag ``json:"content"``
- `Approved` (`bool`) — tag ``json:"approved"``
- `FinalScore` (`int`) — tag ``json:"final_score"``
- `Rounds` (`int`) — tag ``json:"rounds"``
- `History` (`[]RevisionRecord`) — tag ``json:"history"``
- `Handoff` (`*HandoffSummary`) — tag ``json:"handoff,omitempty"``
- `TotalUsage` (`ai.Usage`) — tag ``json:"total_usage"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``

#### `type MemoryStateStore` (struct)

```go
type MemoryStateStore struct {
	mu    sync.RWMutex
	items map[string]map[string]ScheduledState
}
```

MemoryStateStore is a thread-safe in-memory StateStore isolated by tenant.

**Construtores:**

```go
func NewMemoryStateStore() *MemoryStateStore
```

- **Retornos:** `*MemoryStateStore`

NewMemoryStateStore creates an empty in-memory StateStore.

**Métodos:**

```go
func (s *MemoryStateStore) Delete(ctx context.Context, tenantID, routineID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `routineID string`
- **Retornos:** `error`

Delete removes stored state for (tenantID, routineID).

```go
func (s *MemoryStateStore) Get(ctx context.Context, tenantID, routineID string) (*ScheduledState, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `routineID string`
- **Retornos:** `*ScheduledState`, `error`

Get retrieves the last state for (tenantID, routineID), returning (nil, nil) if none exists.

```go
func (s *MemoryStateStore) Put(ctx context.Context, state ScheduledState) error
```

- **Parâmetros:** `ctx context.Context`, `state ScheduledState`
- **Retornos:** `error`

Put stores a defensive copy of state scoped by state.TenantID and state.RoutineID.

#### `type NotificationBuilder` (named)

```go
type NotificationBuilder func(ctx context.Context, routine ScheduledRoutine, report ScheduledRunReport) (*notify.Notification, error)
```

NotificationBuilder builds the notify.Notification dispatched when a scheduled
routine detects a relevant change. Returning a nil *notify.Notification skips
notification delivery even when Changed is true.

#### `type PromptBuilder` (named)

```go
type PromptBuilder func(ctx context.Context, ev events.Event) (agents.RunRequest, error)
```

PromptBuilder transforms a matching domain event into an agents.RunRequest.
If RunRequest.AgentID is left empty, EventTrigger.AgentID is used automatically.

**Construtores:**

```go
func DefaultPromptBuilder(agentID, instruction string) PromptBuilder
```

- **Parâmetros:** `agentID string`, `instruction string`
- **Retornos:** `PromptBuilder`

DefaultPromptBuilder returns a PromptBuilder that formats the incoming event
topic, ID, and JSON payload into an agents.RunRequest for agentID.

#### `type ResultAggregator` (named)

```go
type ResultAggregator func(ctx context.Context, req SupervisorRequest, outputs []SpecialistResult) (string, ai.Usage, error)
```

ResultAggregator consolidates parallel SpecialistResult outputs into a final response.

#### `type ReviewEvaluation` (struct)

```go
type ReviewEvaluation struct {
	Score      int      `json:"score"`
	Approved   bool     `json:"approved"`
	Feedback   string   `json:"feedback"`
	Violations []string `json:"violations,omitempty"`
}
```

ReviewEvaluation represents the structured verdict produced by a Checker agent.

**Campos:**

- `Score` (`int`) — tag ``json:"score"``
- `Approved` (`bool`) — tag ``json:"approved"``
- `Feedback` (`string`) — tag ``json:"feedback"``
- `Violations` (`[]string`) — tag ``json:"violations,omitempty"``

#### `type RevisionRecord` (struct)

```go
type RevisionRecord struct {
	Round         int              `json:"round"`
	Draft         string           `json:"draft"`
	Evaluation    ReviewEvaluation `json:"evaluation"`
	MakerResult   agents.RunResult `json:"maker_result"`
	CheckerResult agents.RunResult `json:"checker_result"`
}
```

RevisionRecord captures one Maker generation and Checker review iteration.

**Campos:**

- `Round` (`int`) — tag ``json:"round"``
- `Draft` (`string`) — tag ``json:"draft"``
- `Evaluation` (`ReviewEvaluation`) — tag ``json:"evaluation"``
- `MakerResult` (`agents.RunResult`) — tag ``json:"maker_result"``
- `CheckerResult` (`agents.RunResult`) — tag ``json:"checker_result"``

#### `type RouterOption` (named)

```go
type RouterOption func(*ComplexityRouter)
```

RouterOption configures a ComplexityRouter.

**Construtores:**

```go
func WithClassifier(fn ClassifierFunc) RouterOption
```

- **Parâmetros:** `fn ClassifierFunc`
- **Retornos:** `RouterOption`

WithClassifier plugs a custom ClassifierFunc into ComplexityRouter.

```go
func WithDecisionHook(fn DecisionHook) RouterOption
```

- **Parâmetros:** `fn DecisionHook`
- **Retornos:** `RouterOption`

WithDecisionHook attaches an observability callback invoked on every routing decision.

```go
func WithFallbackToStrong(enabled bool) RouterOption
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `RouterOption`

WithFallbackToStrong enables automatic fallback to the TierStrong provider if
the TierFast provider returns an error during Chat.

```go
func WithFastModel(model string) RouterOption
```

- **Parâmetros:** `model string`
- **Retornos:** `RouterOption`

WithFastModel overrides ChatRequest.Model when routing to TierFast.

```go
func WithHeuristics(cfg HeuristicConfig) RouterOption
```

- **Parâmetros:** `cfg HeuristicConfig`
- **Retornos:** `RouterOption`

WithHeuristics configures deterministic heuristic thresholds on ComplexityRouter.

```go
func WithRouterName(name string) RouterOption
```

- **Parâmetros:** `name string`
- **Retornos:** `RouterOption`

WithRouterName overrides the Name() reported by ComplexityRouter as an ai.Provider.

```go
func WithStrongModel(model string) RouterOption
```

- **Parâmetros:** `model string`
- **Retornos:** `RouterOption`

WithStrongModel overrides ChatRequest.Model when routing to TierStrong.

#### `type RouterStats` (struct)

```go
type RouterStats struct {
	FastCalls     int64 `json:"fast_calls"`
	StrongCalls   int64 `json:"strong_calls"`
	FallbackCalls int64 `json:"fallback_calls"`
}
```

RouterStats reports atomic routing counters collected by ComplexityRouter.

**Campos:**

- `FastCalls` (`int64`) — tag ``json:"fast_calls"``
- `StrongCalls` (`int64`) — tag ``json:"strong_calls"``
- `FallbackCalls` (`int64`) — tag ``json:"fallback_calls"``

#### `type ScheduledAssistant` (struct)

```go
type ScheduledAssistant struct {
	runner   *agents.Runner
	sched    *scheduler.Scheduler
	notifier *notify.Router
	store    StateStore
	clock    func() time.Time
	onRun    func(ctx context.Context, report ScheduledRunReport, err error)

	mu       sync.RWMutex
	routines map[string]map[string]*registeredRoutine // tenantID -> routineID -> entry
}
```

ScheduledAssistant coordinates cron-scheduled proactive agents with multi-tenant
fail-closed execution, SHA-256 or custom alert-only-on-change deduplication,
and optional notifications via infra/notify.

**Construtores:**

```go
func NewScheduledAssistant(runner *agents.Runner, sched *scheduler.Scheduler, opts ...ScheduledOption) (*ScheduledAssistant, error)
```

- **Parâmetros:** `runner *agents.Runner`, `sched *scheduler.Scheduler`, `opts ...ScheduledOption`
- **Retornos:** `*ScheduledAssistant`, `error`

NewScheduledAssistant creates a ScheduledAssistant bound to runner and sched.

**Métodos:**

```go
func (a *ScheduledAssistant) ListRoutines(ctx context.Context) ([]ScheduledRoutine, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]ScheduledRoutine`, `error`

ListRoutines returns all registered routines for the tenant in ctx, sorted by ID.

```go
func (a *ScheduledAssistant) Pause(ctx context.Context, routineID string) error
```

- **Parâmetros:** `ctx context.Context`, `routineID string`
- **Retornos:** `error`

Pause pauses cron evaluations for routineID in the current tenant.

```go
func (a *ScheduledAssistant) Register(ctx context.Context, routine ScheduledRoutine) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `routine ScheduledRoutine`
- **Retornos:** `string`, `error`

Register registers a cron routine scoped strictly to the tenant present in ctx
(fail-closed via tenant.Require). The underlying scheduler task is registered
under "<tenantID>:<routineID>".

```go
func (a *ScheduledAssistant) ResetState(ctx context.Context, routineID string) error
```

- **Parâmetros:** `ctx context.Context`, `routineID string`
- **Retornos:** `error`

ResetState clears the stored deduplication state for routineID in the current tenant.

```go
func (a *ScheduledAssistant) Resume(ctx context.Context, routineID string) error
```

- **Parâmetros:** `ctx context.Context`, `routineID string`
- **Retornos:** `error`

Resume resumes cron evaluations for routineID in the current tenant.

```go
func (a *ScheduledAssistant) RunNow(ctx context.Context, routineID string) (ScheduledRunReport, error)
```

- **Parâmetros:** `ctx context.Context`, `routineID string`
- **Retornos:** `ScheduledRunReport`, `error`

RunNow executes a registered routine immediately in the context of the tenant
present in ctx (fail-closed), returning the detailed ScheduledRunReport.

#### `type ScheduledOption` (named)

```go
type ScheduledOption func(*ScheduledAssistant)
```

ScheduledOption configures a ScheduledAssistant.

**Construtores:**

```go
func WithNotifyRouter(router *notify.Router) ScheduledOption
```

- **Parâmetros:** `router *notify.Router`
- **Retornos:** `ScheduledOption`

WithNotifyRouter attaches an infra/notify Router used to dispatch alerts when a
routine produces changed output.

```go
func WithOnScheduledRun(fn func(ctx context.Context, report ScheduledRunReport, err error)) ScheduledOption
```

- **Parâmetros:** `fn func(ctx context.Context, report ScheduledRunReport, err error)`
- **Retornos:** `ScheduledOption`

WithOnScheduledRun sets an observer callback invoked after every routine execution.

```go
func WithScheduledClock(clock func() time.Time) ScheduledOption
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `ScheduledOption`

WithScheduledClock overrides the clock used for timestamps in ScheduledAssistant.

```go
func WithStateStore(store StateStore) ScheduledOption
```

- **Parâmetros:** `store StateStore`
- **Retornos:** `ScheduledOption`

WithStateStore overrides the StateStore used for alert-only-on-change deduplication.

#### `type ScheduledRoutine` (struct)

```go
type ScheduledRoutine struct {
	ID                  string
	Name                string
	Cron                string
	AgentID             string
	SessionID           string
	Prompt              string
	PromptFunc          func(ctx context.Context) (string, error)
	ExtraContext        map[string]string
	Actor               *identity.Actor
	SuppressEmpty       bool
	SkipInitialNotify   bool
	ChangeDetector      ChangeDetector
	Recipient           notify.Recipient
	Channels            []string
	Category            string
	Subject             string
	Severity            notify.Severity
	NotificationBuilder NotificationBuilder
	Metadata            map[string]string
	TaskOptions         []scheduler.TaskOption
}
```

ScheduledRoutine defines a periodic proactive agent routine bound to a tenant.

**Campos:**

- `ID` (`string`)
- `Name` (`string`)
- `Cron` (`string`)
- `AgentID` (`string`)
- `SessionID` (`string`)
- `Prompt` (`string`)
- `PromptFunc` (`func(ctx context.Context) (string, error)`)
- `ExtraContext` (`map[string]string`)
- `Actor` (`*identity.Actor`)
- `SuppressEmpty` (`bool`)
- `SkipInitialNotify` (`bool`)
- `ChangeDetector` (`ChangeDetector`)
- `Recipient` (`notify.Recipient`)
- `Channels` (`[]string`)
- `Category` (`string`)
- `Subject` (`string`)
- `Severity` (`notify.Severity`)
- `NotificationBuilder` (`NotificationBuilder`)
- `Metadata` (`map[string]string`)
- `TaskOptions` (`[]scheduler.TaskOption`)

**Métodos:**

```go
func (r ScheduledRoutine) Clone() ScheduledRoutine
```

- **Retornos:** `ScheduledRoutine`

Clone returns a defensive copy of ScheduledRoutine.

#### `type ScheduledRunReport` (struct)

```go
type ScheduledRunReport struct {
	TenantID       string                `json:"tenant_id"`
	RoutineID      string                `json:"routine_id"`
	TaskName       string                `json:"task_name"`
	Result         agents.RunResult      `json:"result"`
	PreviousHash   string                `json:"previous_hash,omitempty"`
	CurrentHash    string                `json:"current_hash"`
	FirstRun       bool                  `json:"first_run"`
	Changed        bool                  `json:"changed"`
	Notified       bool                  `json:"notified"`
	DispatchReport notify.DispatchReport `json:"dispatch_report"`
	ExecutedAt     time.Time             `json:"executed_at"`
}
```

ScheduledRunReport summarizes a single execution of a ScheduledRoutine.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `RoutineID` (`string`) — tag ``json:"routine_id"``
- `TaskName` (`string`) — tag ``json:"task_name"``
- `Result` (`agents.RunResult`) — tag ``json:"result"``
- `PreviousHash` (`string`) — tag ``json:"previous_hash,omitempty"``
- `CurrentHash` (`string`) — tag ``json:"current_hash"``
- `FirstRun` (`bool`) — tag ``json:"first_run"``
- `Changed` (`bool`) — tag ``json:"changed"``
- `Notified` (`bool`) — tag ``json:"notified"``
- `DispatchReport` (`notify.DispatchReport`) — tag ``json:"dispatch_report"``
- `ExecutedAt` (`time.Time`) — tag ``json:"executed_at"``

#### `type ScheduledState` (struct)

```go
type ScheduledState struct {
	TenantID   string           `json:"tenant_id"`
	RoutineID  string           `json:"routine_id"`
	Hash       string           `json:"hash"`
	LastResult agents.RunResult `json:"last_result"`
	UpdatedAt  time.Time        `json:"updated_at"`
	RunCount   int64            `json:"run_count"`
}
```

ScheduledState stores the last observed state of a scheduled routine for a tenant.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `RoutineID` (`string`) — tag ``json:"routine_id"``
- `Hash` (`string`) — tag ``json:"hash"``
- `LastResult` (`agents.RunResult`) — tag ``json:"last_result"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``
- `RunCount` (`int64`) — tag ``json:"run_count"``

**Métodos:**

```go
func (s ScheduledState) Clone() ScheduledState
```

- **Retornos:** `ScheduledState`

Clone returns a defensive copy of ScheduledState.

#### `type Specialist` (struct)

```go
type Specialist struct {
	ID          string            `json:"id"`
	AgentID     string            `json:"agent_id"`
	Role        string            `json:"role"`
	Description string            `json:"description,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}
```

Specialist describes a domain-specialist agent available to an AgentTeam.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `AgentID` (`string`) — tag ``json:"agent_id"``
- `Role` (`string`) — tag ``json:"role"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (s Specialist) Clone() Specialist
```

- **Retornos:** `Specialist`

Clone returns a defensive copy of Specialist.

#### `type SpecialistResult` (struct)

```go
type SpecialistResult struct {
	Index        int              `json:"index"`
	SpecialistID string           `json:"specialist_id"`
	AgentID      string           `json:"agent_id"`
	Role         string           `json:"role"`
	Task         string           `json:"task"`
	Result       agents.RunResult `json:"result"`
	Err          error            `json:"-"`
	Error        string           `json:"error,omitempty"`
}
```

SpecialistResult captures the outcome of a single specialist subtask execution.

**Campos:**

- `Index` (`int`) — tag ``json:"index"``
- `SpecialistID` (`string`) — tag ``json:"specialist_id"``
- `AgentID` (`string`) — tag ``json:"agent_id"``
- `Role` (`string`) — tag ``json:"role"``
- `Task` (`string`) — tag ``json:"task"``
- `Result` (`agents.RunResult`) — tag ``json:"result"``
- `Err` (`error`) — tag ``json:"-"``
- `Error` (`string`) — tag ``json:"error,omitempty"``

#### `type StateStore` (interface)

```go
type StateStore interface {
	Get(ctx context.Context, tenantID, routineID string) (*ScheduledState, error)
	Put(ctx context.Context, state ScheduledState) error
	Delete(ctx context.Context, tenantID, routineID string) error
}
```

StateStore persists deduplication hashes and previous outputs for ScheduledAssistant.

**Métodos da interface:**

- `Get` (`func(ctx context.Context, tenantID, routineID string) (*ScheduledState, error)`)
- `Put` (`func(ctx context.Context, state ScheduledState) error`)
- `Delete` (`func(ctx context.Context, tenantID, routineID string) error`)

#### `type Subtask` (struct)

```go
type Subtask struct {
	SpecialistID string            `json:"specialist_id"`
	Task         string            `json:"task"`
	ExtraContext map[string]string `json:"extra_context,omitempty"`
}
```

Subtask represents a unit of work delegated to a Specialist during RunSupervisor.

**Campos:**

- `SpecialistID` (`string`) — tag ``json:"specialist_id"``
- `Task` (`string`) — tag ``json:"task"``
- `ExtraContext` (`map[string]string`) — tag ``json:"extra_context,omitempty"``

#### `type SupervisorRequest` (struct)

```go
type SupervisorRequest struct {
	SupervisorAgentID string
	SessionID         string
	Objective         string
	Subtasks          []Subtask
	SpecialistIDs     []string
	ExtraContext      map[string]string
	Planner           TaskPlanner
	Aggregator        ResultAggregator
	MaxConcurrency    int
	FailFast          bool
}
```

SupervisorRequest configures a Supervisor + Specialists execution on AgentTeam.

**Campos:**

- `SupervisorAgentID` (`string`)
- `SessionID` (`string`)
- `Objective` (`string`)
- `Subtasks` (`[]Subtask`)
- `SpecialistIDs` (`[]string`)
- `ExtraContext` (`map[string]string`)
- `Planner` (`TaskPlanner`)
- `Aggregator` (`ResultAggregator`)
- `MaxConcurrency` (`int`)
- `FailFast` (`bool`)

#### `type SupervisorResult` (struct)

```go
type SupervisorResult struct {
	Content           string                `json:"content"`
	Subtasks          []Subtask             `json:"subtasks"`
	SpecialistResults []SpecialistResult    `json:"specialist_results"`
	Citations         []agents.KnowledgeHit `json:"citations,omitempty"`
	TotalUsage        ai.Usage              `json:"total_usage"`
	Duration          time.Duration         `json:"duration"`
}
```

SupervisorResult consolidates the final synthesized response, individual specialist
results, citations, aggregated token/cost usage, and wall-clock duration.

**Campos:**

- `Content` (`string`) — tag ``json:"content"``
- `Subtasks` (`[]Subtask`) — tag ``json:"subtasks"``
- `SpecialistResults` (`[]SpecialistResult`) — tag ``json:"specialist_results"``
- `Citations` (`[]agents.KnowledgeHit`) — tag ``json:"citations,omitempty"``
- `TotalUsage` (`ai.Usage`) — tag ``json:"total_usage"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``

#### `type TaskPlanner` (named)

```go
type TaskPlanner func(ctx context.Context, req SupervisorRequest, specialists []Specialist) ([]Subtask, ai.Usage, error)
```

TaskPlanner decomposes an objective into parallel Subtask assignments.

#### `type TeamOption` (named)

```go
type TeamOption func(*AgentTeam)
```

TeamOption configures an AgentTeam.

**Construtores:**

```go
func WithTeamClock(clock func() time.Time) TeamOption
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `TeamOption`

WithTeamClock overrides the clock used for timing and HandoffSummary timestamps.

