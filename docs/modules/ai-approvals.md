# `ai/approvals` — Inbox de Aprovações Persistente / Human-in-the-Loop

O módulo `github.com/promovaweb/go-sdk/ai/approvals` (pacote `approvals`) entrega uma camada persistente de aprovação humana (*human-in-the-loop*, HITL) para execuções de ferramentas sensíveis por agentes de IA no Promovaweb Go SDK.

## Visão Geral

Em operações críticas — como criação de cobranças, estornos, exclusão de registros ou envio de comunicações em massa — o agente não deve executar a chamada diretamente sem supervisão. O `ai/approvals` resolve esse fluxo com:

- **Políticas por tenant, agente e ferramenta (`ToolPolicy`):** `auto_approve`, `require_approval` ou `deny`, com suporte a wildcards (`stripe_*`, `asaas_create_*`, `*`).
- **Fila persistente (`ApprovalRequest`):** prévia legível (`Summary`), argumentos originais (`Arguments`) e argumentos editáveis pelo humano (`EditedArguments`).
- **Ciclo de vida auditável:** `pending` → `approved` / `rejected` / `expired` → `executed` / `failed`.
- **Eventos em tempo real:** publicação automática em `runtime/events` para atualizar dashboards, SSE ou notificações.
- **Zero CGO e multi-tenant *fail-closed*:** `MemoryStore` thread-safe, `SQLStore` sobre `*sql.DB` (`?` e `$1`) e `Migrations() fs.FS`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/ai/approvals
```

Dependências diretas:
- `github.com/promovaweb/go-sdk/core/identity v0.38.0`
- `github.com/promovaweb/go-sdk/core/tenant v0.38.0`
- `github.com/promovaweb/go-sdk/runtime/events v0.38.0`

## Políticas e Precedência

`EvaluatePolicy(ctx, agentID, toolName)` busca todas as políticas do tenant aplicáveis ao agente (incluindo políticas globais com `AgentID == ""`) e escolhe a mais específica:

1. Política específica do agente (`AgentID == agentID`) tem prioridade sobre política global.
2. Correspondência exata (`ToolPattern == toolName`) tem prioridade sobre wildcard.
3. Padrões mais longos vencem padrões mais curtos (ex.: `asaas_create_*` vence `asaas_*`, que vence `*`).
4. Sem política correspondente, retorna o `defaultPolicy` do `Service` (padrão: `PolicyRequireApproval`).

## Operações do `Service`

| Método | Descrição |
| --- | --- |
| `SetPolicy(ctx, p)` | Cria ou atualiza uma `ToolPolicy` no tenant atual. |
| `ListPolicies(ctx, agentID)` | Lista políticas do tenant (e do agente, se informado). |
| `EvaluatePolicy(ctx, agentID, toolName)` | Avalia a decisão mais específica para a tool. |
| `RequestApproval(ctx, req)` | Enfileira uma nova solicitação `pending` e publica `ai.approval.requested`. |
| `Get(ctx, id)` | Busca uma solicitação no tenant atual. |
| `ListPending(ctx, agentID, limit)` | Lista pendências do tenant. |
| `List(ctx, filter)` | Lista solicitações com filtros (`AgentID`, `SessionID`, `ToolName`, `Status`, `Limit`, `Offset`). |
| `Approve(ctx, id, decidedBy, editedArgs, note)` | Aprova uma solicitação `pending` com payload editável opcional e publica `ai.approval.approved`. |
| `Reject(ctx, id, decidedBy, reason)` | Rejeita uma solicitação `pending` e publica `ai.approval.rejected`. |
| `ExpireOverdue(ctx)` | Expira todas as pendências vencidas do tenant e publica `ai.approval.expired`. |
| `MarkExecuted(ctx, id, result, execErr)` | Marca solicitação `approved` como `executed` ou `failed` e publica `ai.approval.executed`. |

## Integração com `ai/agents` via `ApprovalGate`

```go
gate := approvals.NewApprovalGate(svc)
res, err := gate.CheckOrRequest(ctx, agentID, sessionID, toolName, serverName, summary, args)
if errors.Is(err, approvals.ErrDeniedByPolicy) {
	// Bloqueado pela política.
}
if res.Pending {
	// Aguardando aprovação humana via Inbox (res.Request.ID).
}
if res.Allowed {
	// Executar imediatamente com res.Effective.
}
```

## Eventos Publicados (`runtime/events`)

- `ai.approval.requested`
- `ai.approval.approved`
- `ai.approval.rejected`
- `ai.approval.expired`
- `ai.approval.executed`

Todos os eventos são publicados com `tenant_id` do contexto atual e payload igual ao `ApprovalRequest` atualizado.

## Persistência e Migrations

```go
store, err := approvals.NewSQLStore(db) // SQLite / libSQL (?)
// ou:
store, err := approvals.NewSQLStore(db, approvals.WithPostgresPlaceholders()) // PostgreSQL ($1)

mfs := approvals.Migrations() // fs.FS com migrations/0001_create_approvals_tables.sql
```

Tabelas criadas pela migration `0001_create_approvals_tables.sql`:
- `ai_approval_policies`
- `ai_approval_requests`

Ambas exigem `tenant_id NOT NULL` e definem índices compostos para consultas por tenant, status e agente.

## Testes Offline

```bash
go test -race -v ./...
```
