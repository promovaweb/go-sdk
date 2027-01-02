# `modules/onboarding` — Onboarding Dinâmico por Regras e Setup Wizard

O módulo `github.com/promovaweb/go-sdk/modules/onboarding` (pacote `onboarding`) unifica checklists dinâmicos de ativação orientados a regras e assistentes passo a passo (*Setup Wizards*) com isolamento multi-tenant *fail-closed*.

## Visão Geral

Ele entrega dois subsistemas integrados sobre `core/tenant`, `core/identity` e `runtime/events`:

1. **Onboarding Dinâmico por Regras (`FlowDef` / `StepDef`):**
   - Sujeitos polimórficos (`SubjectKind`: `user`, `account`, `tenant`, `custom`).
   - Cálculo de porcentagem ponderada (`Percent int64` de `0` a `100`) com base no `Weight int64` de cada etapa aplicável.
   - Visibilidade condicional por etapa (`StepCondition`) de acordo com atributos de runtime (plano, papel, feature flag).
   - Combinação transparente de marcações manuais (`CompleteStep`, `SkipStep`, `ResetStep`) com avaliadores dinâmicos em tempo real (`RuleEvaluator`).
   - Recomendação automática da próxima ação (`NextRecommendedStep`) e dispensa visual do fluxo (`DismissFlow`).
2. **Motor de Setup Wizard Passo a Passo (`WizardDef` / `WizardSession`):**
   - Etapas com campos declarativos (`WizardField`: `text`, `textarea`, `number`, `boolean`, `select`, `multiselect`, `secret`), valores padrão (`DefaultValue`) e obrigatoriedade (`Required`).
   - Validação customizada por etapa (`Validator`), etapas puláveis (`Skippable`) e ramificação condicional (`NextStep`).
   - Retomada automática de sessão em andamento (`StartWizard`), rascunho sem validação bloqueante (`SaveDraft`), retorno pelo histórico real (`PreviousStep`), revisão consolidada (`GetReviewSummary`) e finalização estritamente idempotente (`CompleteWizard`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/onboarding
```

Dependências diretas:

- `github.com/promovaweb/go-sdk/core/identity v0.40.0`
- `github.com/promovaweb/go-sdk/core/tenant v0.40.0`
- `github.com/promovaweb/go-sdk/runtime/events v0.40.0`

## Configuração do Serviço e Persistência

```go
bus := events.NewBus()
store := onboarding.NewMemoryStore()

svc := onboarding.NewService(
    store,
    onboarding.WithEventBus(bus),
    onboarding.WithClock(time.Now),
)
```

Para bancos relacionais via `*sql.DB` (zero CGO):

```go
// SQLite ou MySQL (placeholders "?")
sqlStore, err := onboarding.NewSQLStore(db)

// PostgreSQL (placeholders "$1, $2, ...")
pgStore, err := onboarding.NewSQLStore(db, onboarding.WithPostgresPlaceholders())
```

## Migrations SQL Embutidas

`onboarding.Migrations() fs.FS` expõe `0001_create_onboarding_tables.sql` via `//go:embed migrations/*.sql`:

- `onboarding_step_states`: estado manual ou avaliado por regra de cada etapa `(tenant_id, flow_key, subject_kind, subject_id, step_key)`.
- `onboarding_flow_dismissals`: registro de dispensa do checklist `(tenant_id, flow_key, subject_kind, subject_id)`.
- `onboarding_wizard_sessions`: sessões persistentes do Setup Wizard com `completed_steps_json`, `skipped_steps_json`, `answers_json` e índice composto por `(tenant_id, wizard_key, subject_kind, subject_id, status, updated_at DESC)`.

## Como Funciona o Cálculo de Progresso (`GetProgress`)

Ao chamar `GetProgress(ctx, flowKey, subject, attrs)`:

1. O serviço exige tenant válido via `tenant.Require(ctx)`.
2. Filtra as etapas cujo `Condition(subject, attrs)` retorne `false`.
3. Soma `TotalWeight` das etapas aplicáveis (etapas com `Weight <= 0` recebem peso `1`).
4. Considera concluída toda etapa marcada manualmente como `completed` ou cujo `RuleEvaluator(ctx, subject, attrs)` retorne `true` (persistindo o novo estado e emitindo `onboarding.step.completed` na primeira vez).
5. Calcula `Percent = (CompletedWeight * 100) / TotalWeight` e define `IsComplete = true` quando não restam etapas aplicáveis pendentes (etapas opcionais puladas com `SkipStep` liberam `IsComplete` sem inflar `CompletedWeight`).
6. Define `NextRecommendedStep` apontando para a primeira etapa obrigatória pendente (ou primeira opcional pendente).

## Ciclo de Vida e Idempotência do Setup Wizard

1. **`StartWizard(ctx, wizardKey, subject, initialAnswers...)`**: retorna a sessão `in_progress` existente para o sujeito ou cria uma nova populada com os `DefaultValue` dos campos.
2. **`SaveDraft(ctx, sessionID, draftAnswers)`**: mescla respostas parciais sem avançar `CurrentStepKey`.
3. **`SubmitStep(ctx, sessionID, stepAnswers)`**: valida campos `Required` e `Validator`, atualiza `CompletedSteps`, calcula a próxima etapa (usando `NextStep(allAnswers)` quando definido) e empilha o caminho visitado para `PreviousStep`.
4. **`SkipWizardStep(ctx, sessionID)`**: pula etapas com `Skippable: true`; caso contrário retorna `ErrStepNotSkippable`.
5. **`GetReviewSummary(ctx, sessionID)`**: devolve `WizardReviewSummary` com o status e as respostas de cada etapa ativa no caminho condicional percorrido.
6. **`CompleteWizard(ctx, sessionID)`**: verifica se todas as etapas obrigatórias do caminho ativo foram cumpridas, executa `OnComplete(ctx, session)` exatamente uma vez e marca `Status = "completed"`. Chamadas subsequentes ou concorrentes retornam a sessão concluída sem reexecutar `OnComplete`.

## Eventos Emitidos

| Tópico | Disparo |
| --- | --- |
| `onboarding.step.completed` | Conclusão manual (`CompleteStep`) ou automática (`RuleEvaluator`) de uma etapa. |
| `onboarding.flow.completed` | Transição inédita do fluxo para `IsComplete == true`. |
| `onboarding.wizard.step_submitted` | Submissão válida de etapa em `SubmitStep`. |
| `onboarding.wizard.completed` | Primeira conclusão bem-sucedida em `CompleteWizard`. |

## Erros Sentinela

- `ErrNotFound`: fluxo, etapa, wizard ou sessão inexistente no tenant atual.
- `ErrInvalidInput`: parâmetros obrigatórios ausentes ou inválidos.
- `ErrNilDB`: `*sql.DB` nulo passado para `NewSQLStore`.
- `ErrStepNotSkippable`: tentativa de pular etapa obrigatória no fluxo ou etapa com `Skippable == false` no wizard.
- `ErrWizardIncomplete`: tentativa de finalizar wizard com etapas obrigatórias pendentes no caminho ativo.
- `ErrWizardNotActive`: tentativa de editar sessão já concluída ou abandonada.
- `ErrNoPreviousStep`: tentativa de voltar antes da etapa inicial do wizard.
- `tenant.ErrMissingTenant`: contexto sem tenant válido (*fail-closed*).

## Testes

```bash
go test -race -v ./modules/onboarding/...
```

A suíte valida 100% offline:

- Etapas manuais (`CompleteStep`, `SkipStep`, `ResetStep`), etapas condicionais (`StepCondition`) e avaliadores em tempo real (`RuleEvaluator`).
- Porcentagem ponderada (`Weight int64`) e ocultação com `DismissFlow`.
- Setup Wizard completo (`StartWizard`, retomada, `SaveDraft`, `SubmitStep`, `PreviousStep`, `SkipWizardStep`, `NextStep` condicional, `GetReviewSummary` e `CompleteWizard` idempotente).
- `Migrations() fs.FS`, `SQLStore` com `?` e `$1` (`WithPostgresPlaceholders()`), eventos `runtime/events`, isolamento multi-tenant *fail-closed* e concorrência sob `-race`.

## Referências

- [README do módulo](../../modules/onboarding/README.md)
- [Core Tenant](../core/tenant.md)
- [Core Identity](../core/identity.md)
- [Runtime Events](../runtime/events.md)
