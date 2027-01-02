// Package assistants builds proactive scheduled routines, event-driven reactive
// assistants, multi-agent teams (Supervisor + Specialists and Maker-Checker with
// structured handoff), and deterministic or pluggable complexity-based model
// routing on top of ai, ai/agents, core/tenant, core/identity, runtime/events,
// infra/scheduler, and infra/notify.
//
// Every execution boundary enforces fail-closed multi-tenant isolation via
// core/tenant.Require.
package assistants
