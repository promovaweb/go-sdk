// Package onboarding fornece dois motores complementares para ativação e configuração
// guiada em aplicações SaaS, CLIs e portais web, com isolamento multi-tenant fail-closed:
//
//   - Onboarding Dinâmico por Regras (FlowDef / StepDef): checklists de ativação para
//     sujeitos polimórficos (user, account, tenant ou custom), combinando etapas
//     concluídas ou puladas manualmente com avaliadores automáticos em tempo real
//     (RuleEvaluator), visibilidade condicional (StepCondition), pesos ponderados
//     (Weight int64) e dispensa de fluxo (DismissFlow).
//   - Motor de Setup Wizard Passo a Passo (WizardDef / WizardSession): jornadas
//     declarativas com campos tipados (WizardField), validação por etapa (Validator),
//     ramificação condicional (NextStep), salvamento de rascunho (SaveDraft),
//     navegação bidirecional (SubmitStep / PreviousStep / SkipWizardStep), resumo
//     consolidado (GetReviewSummary) e conclusão idempotente (CompleteWizard).
//
// Todas as operações exigem um tenant válido no context.Context via core/tenant,
// registram o ator autenticado via core/identity quando disponível e publicam
// eventos em runtime/events (onboarding.step.completed, onboarding.flow.completed,
// onboarding.wizard.step_submitted e onboarding.wizard.completed).
//
// A persistência inclui MemoryStore (thread-safe em memória) e SQLStore (sobre
// *sql.DB, zero CGO, compatível com SQLite/MySQL usando ? e PostgreSQL usando $1
// via WithPostgresPlaceholders), acompanhados de Migrations() fs.FS embutido.
package onboarding
