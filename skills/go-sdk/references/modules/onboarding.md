# `modules/onboarding` — Referência Rápida

Módulo isolado `github.com/promovaweb/go-sdk/modules/onboarding` (pacote `onboarding`, Go `1.27`, zero CGO) para checklists dinâmicos de onboarding orientados a regras e Setup Wizards passo a passo com isolamento multi-tenant *fail-closed*.

## Dependências

- `github.com/promovaweb/go-sdk/core/identity v0.40.0`
- `github.com/promovaweb/go-sdk/core/tenant v0.40.0`
- `github.com/promovaweb/go-sdk/runtime/events v0.40.0`

## Tipos Principais

- **Sujeito polimórfico:** `SubjectKind` (`user`, `account`, `tenant`, `custom`) e `Subject{Kind, ID}`.
- **Onboarding por Regras:**
  - `RuleEvaluator func(ctx context.Context, subject Subject, attrs map[string]any) (bool, error)`
  - `StepCondition func(subject Subject, attrs map[string]any) bool`
  - `StepDef{Key, Title, Description, Group string, Weight int64, Required bool, Order int, ActionURL string, Condition StepCondition, Evaluator RuleEvaluator}`
  - `FlowDef{Key, Title, Description string, Steps []StepDef}`
  - `StepProgress` e `FlowProgress{FlowKey, Subject, Percent, TotalWeight, CompletedWeight int64, CompletedSteps, PendingSteps, SkippedSteps []StepProgress, NextRecommendedStep *StepProgress, IsComplete bool, DismissedAt *time.Time}`
- **Setup Wizard Passo a Passo:**
  - `WizardField{Key, Label, Type string, Required bool, Placeholder, HelpText string, DefaultValue any, Options []WizardFieldOption}`
  - `WizardStepDef{Key, Title, Description string, Fields []WizardField, Skippable bool, Validator func(ctx, stepAnswers, allAnswers) error, NextStep func(allAnswers) string}`
  - `WizardDef{Key, Title, Description string, Steps []WizardStepDef, OnComplete func(ctx, session) error}`
  - `WizardSession{ID, TenantID, WizardKey string, Subject Subject, CurrentStepKey string, CompletedSteps, SkippedSteps []string, Answers map[string]any, Status string, StartedAt, UpdatedAt time.Time, CompletedAt *time.Time}`
  - `WizardReviewSummary` e `WizardReviewStep`

## Erros Sentinela

- `ErrNotFound`, `ErrInvalidInput`, `ErrNilDB`
- `ErrStepNotSkippable`, `ErrWizardIncomplete`, `ErrWizardNotActive`, `ErrNoPreviousStep`
- `tenant.ErrMissingTenant` (*fail-closed* quando o contexto não traz tenant)

## Persistência e Migrations

- `NewMemoryStore()`: store em memória thread-safe.
- `NewSQLStore(db *sql.DB, opts ...SQLStoreOption)`: placeholders `?` por padrão; adicione `WithPostgresPlaceholders()` para PostgreSQL (`$1, $2, ...`).
- `Migrations() fs.FS`: embute `0001_create_onboarding_tables.sql` com `onboarding_step_states`, `onboarding_flow_dismissals` e `onboarding_wizard_sessions` (`tenant_id TEXT NOT NULL` e índices compostos).

## Operações do `Service`

```go
svc := onboarding.NewService(
    onboarding.NewMemoryStore(),
    onboarding.WithEventBus(bus),
    onboarding.WithClock(time.Now),
)
```

- **Fluxos Dinâmicos:**
  - `RegisterFlow(def FlowDef) error` / `GetFlowDef(flowKey string) (FlowDef, error)`
  - `CompleteStep(ctx, flowKey, subject, stepKey, metadata...) error`
  - `SkipStep(ctx, flowKey, subject, stepKey, metadata...) error`
  - `ResetStep(ctx, flowKey, subject, stepKey) error`
  - `DismissFlow(ctx, flowKey, subject) error`
  - `GetProgress(ctx, flowKey, subject, attrs) (FlowProgress, error)`
- **Setup Wizard:**
  - `RegisterWizard(def WizardDef) error` / `GetWizardDef(wizardKey string) (WizardDef, error)`
  - `StartWizard(ctx, wizardKey, subject, initialAnswers...) (WizardSession, error)`
  - `GetWizard(ctx, sessionID) (WizardSession, error)`
  - `SaveDraft(ctx, sessionID, draftAnswers) (WizardSession, error)`
  - `SubmitStep(ctx, sessionID, stepAnswers) (WizardSession, error)`
  - `PreviousStep(ctx, sessionID) (WizardSession, error)`
  - `SkipWizardStep(ctx, sessionID) (WizardSession, error)`
  - `GetReviewSummary(ctx, sessionID) (WizardReviewSummary, error)`
  - `CompleteWizard(ctx, sessionID) (WizardSession, error)` (idempotente — nunca executa `OnComplete` duas vezes)

## Eventos `runtime/events`

- `onboarding.step.completed` (`EventStepCompleted`)
- `onboarding.flow.completed` (`EventFlowCompleted`)
- `onboarding.wizard.step_submitted` (`EventWizardStepSubmitted`)
- `onboarding.wizard.completed` (`EventWizardCompleted`)

## Regras de Uso

1. Sempre injete tenant no `context.Context` (`tenant.WithTenant` / `tenant.MustWithTenant`) antes de chamar métodos do `Service`.
2. Use `Weight int64` positivo nas etapas do `FlowDef` para refletir o esforço real de ativação no `Percent` (`0..100`).
3. Em `WizardStepDef.NextStep`, retorne uma `StepKey` válida do mesmo wizard para saltar etapas irrelevantes ou `""` para encerrar o fluxo de etapas.
4. `CompleteWizard` pode ser chamado com segurança em retries HTTP: após `Status == "completed"`, ele retorna a sessão existente sem reexecutar `OnComplete`.

## Validação Offline

```bash
go test -race -v ./modules/onboarding/...
```

Cobre 100% offline:

- Combinação de conclusões manuais e `RuleEvaluator` em tempo real com pesos ponderados (`Weight int64`).
- Etapas condicionais (`StepCondition`), `SkipStep`, `ResetStep` e `DismissFlow`.
- Setup Wizard completo com rascunho (`SaveDraft`), navegação (`SubmitStep` / `PreviousStep` / `SkipWizardStep`), ramificação condicional (`NextStep`), revisão (`GetReviewSummary`) e conclusão idempotente (`CompleteWizard`).
- `Migrations() fs.FS`, `SQLStore` (`?` e `$1`), eventos `runtime/events`, isolamento multi-tenant *fail-closed* e concorrência sob `-race`.
