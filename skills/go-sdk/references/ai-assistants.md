# Referência Rápida: `ai/assistants`

Módulo isolado `github.com/promovaweb/go-sdk/ai/assistants` (pacote `assistants`) para assistentes proativos agendados, assistentes reativos orientados a eventos, equipes multiagente (`AgentTeam`) e roteamento de modelos por complexidade (`ComplexityRouter`).

## Dependências Internas

- `github.com/promovaweb/go-sdk/ai`
- `github.com/promovaweb/go-sdk/ai/agents`
- `github.com/promovaweb/go-sdk/core/identity`
- `github.com/promovaweb/go-sdk/core/tenant`
- `github.com/promovaweb/go-sdk/infra/notify`
- `github.com/promovaweb/go-sdk/infra/scheduler`
- `github.com/promovaweb/go-sdk/runtime/events`

Zero `replace` no `go.mod`, zero dependências externas diretas e zero CGO.

## Regras Obrigatórias

- Toda operação de `ScheduledAssistant`, `EventAssistant` e `AgentTeam` é *fail-closed* e exige `tenant.Require(ctx)`.
- `ComplexityRouter` implementa `ai.Provider` e `ai.StreamProvider`, podendo ser injetado diretamente em `agents.NewRunner(router)`.
- Custos e tokens agregados em `SupervisorResult` e `MakerCheckerResult` preservam `ai.Usage` com `CostMicroCents` em `int64` (nunca `float64`).

## 1. Assistente Proativo Agendado (`ScheduledAssistant`)

- Construtor: `NewScheduledAssistant(runner *agents.Runner, sched *scheduler.Scheduler, opts ...ScheduledOption) (*ScheduledAssistant, error)`
- Opções: `WithNotifyRouter(router)`, `WithStateStore(store)`, `WithScheduledClock(fn)`, `WithOnScheduledRun(fn)`
- Métodos:
  - `Register(ctx, ScheduledRoutine) (taskName string, err error)`
  - `RunNow(ctx, routineID string) (ScheduledRunReport, error)`
  - `Pause(ctx, routineID string) error` / `Resume(ctx, routineID string) error`
  - `ResetState(ctx, routineID string) error` / `ListRoutines(ctx) ([]ScheduledRoutine, error)`
- Deduplicação *alert-only-on-change*:
  - Padrão: hash SHA-256 normalizado (`ContentHashSHA256(res.Content)`) salvo em `StateStore` (`NewMemoryStateStore()`).
  - Customizável por `ChangeDetector` e `NotificationBuilder`, além de `SuppressEmpty` e `SkipInitialNotify`.

## 2. Assistente Reativo a Eventos (`EventAssistant`)

- Construtor: `NewEventAssistant(runner *agents.Runner, bus *events.Bus, opts ...EventAssistantOption) (*EventAssistant, error)`
- Opções: `WithEventClock(fn)`, `WithEventResultHandler(fn)`, `WithEventErrorHandler(fn)`
- Métodos:
  - `Subscribe(ctx, EventTrigger) error` (suporta wildcards do `events.Bus`, `FilterFunc`, `PromptBuilder` e `PublishReplyTo`)
  - `HandleEvent(ctx, triggerID string, ev events.Event) (EventExecutionReport, bool, error)`
  - `Unsubscribe(ctx, triggerID string) error`
  - `ListTriggers(ctx) ([]string, error)` / `Stats() (processed, filtered, failed int64)` / `Close()`
- Helper: `DefaultPromptBuilder(agentID, instruction string) PromptBuilder`

## 3. Equipes de Agentes (`AgentTeam`)

- Construtor: `NewAgentTeam(runner *agents.Runner, opts ...TeamOption) (*AgentTeam, error)`
- Especialistas por tenant: `RegisterSpecialist(ctx, Specialist) error`, `ListSpecialists(ctx) ([]Specialist, error)`
- **Supervisor + Especialistas Paralelos:**
  - `RunSupervisor(ctx, SupervisorRequest) (SupervisorResult, error)`
  - Planejamento via `Subtasks`, `Planner`, `SupervisorAgentID` (JSON) ou broadcast; execução concorrente controlada por `MaxConcurrency` e `FailFast`.
- **Maker-Checker + Handoff Humano:**
  - `RunMakerChecker(ctx, MakerCheckerRequest) (MakerCheckerResult, error)`
  - Loop de revisão com score `0..100` (`MinScore`, padrão `80`) e `MaxRevisions`.
  - Quando não atinge `MinScore` e `HandoffOnFailure: true` (ou quando há pedido explícito de handoff), preenche `MakerCheckerResult.Handoff` (`*HandoffSummary`) com `RecommendedQueue`, `Priority`, `PolicyViolations` e `SuggestedInternalNote` pronto para `modules/chat` e `modules/tickets`.

## 4. Roteamento por Complexidade (`ComplexityRouter`)

- Construtor: `NewComplexityRouter(fast, strong ai.Provider, opts ...RouterOption) (*ComplexityRouter, error)`
- Tiers: `TierFast` (`"fast"`) e `TierStrong` (`"strong"`).
- Opções: `WithFastModel`, `WithStrongModel`, `WithClassifier`, `WithHeuristics`, `WithFallbackToStrong`, `WithDecisionHook`, `WithRouterName`.
- Métodos: `Classify(ctx, req) Classification`, `Chat(ctx, req)`, `Stream(ctx, req)`, `Stats() RouterStats`.
- Override por requisição: `req.Metadata["complexity_tier"] = "fast" | "strong"`.

## Erros Sentinela

- `ErrNilRunner`, `ErrNilScheduler`, `ErrNilBus`, `ErrNilProvider`
- `ErrInvalidConfig`
- `ErrDuplicateRoutine`, `ErrRoutineNotFound`
- `ErrDuplicateTrigger`, `ErrTriggerNotFound`
- `ErrNoSpecialists`, `ErrQualityThresholdNotMet`

## Snippet Rápido

```go
router, _ := assistants.NewComplexityRouter(fastProv, strongProv,
    assistants.WithFastModel("gemini-2.5-flash"),
    assistants.WithStrongModel("gemini-2.5-pro"),
)
runner := agents.NewRunner(router)
team, _ := assistants.NewAgentTeam(runner)
```

## Validação

```bash
go vet ./...
go test -race -count=1 -v ./...
```
