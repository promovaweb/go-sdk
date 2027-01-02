// Package prompts implementa gerenciamento de templates de prompt versionados,
// experimentos A/B determinísticos, playbooks operacionais (SOPs) sob demanda e
// personas por canal para agentes de IA multi-tenant.
//
// Todas as operações de Service são fail-closed em relação ao tenant através de
// core/tenant.Require(ctx). Quando um ator autenticado está presente em
// core/identity, ele é registrado automaticamente em CreatedBy nas novas versões.
package prompts
