// Package flags implementa feature flags, rollouts progressivos e segmentação
// multi-tenant fail-closed para aplicações Go.
//
// O módulo é construído sobre core/tenant (isolamento obrigatório por tenant),
// core/identity (rastreamento opcional do ator em eventos de atualização) e
// runtime/events (publicação de flags.updated para invalidação de cache e
// broadcast em tempo real).
//
// A avaliação é sempre explicável e fail-closed:
//
//  1. Se a flag não existir no tenant, retorna Enabled: false e Reason: ReasonNotFound.
//  2. Se Enabled == false (kill switch global), retorna Enabled: false e Reason: ReasonKillSwitch.
//  3. Se houver override explícito para o TenantID, aplica o override (Reason: ReasonTenantOverride).
//  4. Se EntitlementFeature estiver configurada e houver EntitlementChecker, exige aprovação (Reason: ReasonBillingEntitlement).
//  5. Avalia TargetingRules ordenadas por Priority crescente (Reason: ReasonRuleMatch).
//  6. Se RolloutPercent estiver em 0..100, aplica bucketing determinístico por SHA-256 de flagKey + ":" + subjectID (Reason: ReasonRollout).
//  7. Caso contrário, retorna DefaultValue (Reason: ReasonDefault).
package flags
