// Package approvals implements a persistent, fail-closed multi-tenant
// human-in-the-loop (HITL) approval inbox for AI agent tool executions.
//
// It provides:
//   - Configurable per-tenant/agent/tool policies (auto_approve, require_approval,
//     deny) with wildcard matching such as "stripe_*", "asaas_create_*", and "*".
//   - A durable approval request lifecycle (pending -> approved/rejected/expired
//     -> executed/failed) with editable arguments before human approval.
//   - Thread-safe MemoryStore, zero-CGO SQLStore (*sql.DB with ? and $1
//     placeholder modes), and embedded SQL migrations via Migrations().
//   - Real-time domain events published to runtime/events.
//   - ApprovalGate helper ready to plug into ai/agents tool execution flows.
package approvals
