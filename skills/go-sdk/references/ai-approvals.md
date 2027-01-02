# Referência Rápida: `ai/approvals`

Módulo: `github.com/promovaweb/go-sdk/ai/approvals` (pacote `approvals`).
Função: Inbox persistente de aprovações humanas (*human-in-the-loop*, HITL) para ações sensíveis de agentes de IA, multi-tenant *fail-closed*.

## Quando Usar

Use `ai/approvals` sempre que um agente de IA precisar:
- bloquear ferramentas perigosas por política (`deny`);
- liberar ferramentas seguras automaticamente (`auto_approve`);
- pausar execuções sensíveis (`require_approval`) até revisão humana;
- permitir que o revisor edite o JSON de argumentos (`EditedArguments`) antes de aprovar;
- emitir eventos em tempo real para UI/SSE via `runtime/events`.

## Dependências

- `core/identity v0.38.0`
- `core/tenant v0.38.0`
- `runtime/events v0.38.0`
- Zero dependências externas, zero `replace`, zero CGO.

## API Essencial

```go
store := approvals.NewMemoryStore()
// ou SQL:
store, err := approvals.NewSQLStore(db) // '?'
store, err := approvals.NewSQLStore(db, approvals.WithPostgresPlaceholders()) // '$1'

svc := approvals.NewService(
	store,
	approvals.WithEventBus(bus),
	approvals.WithClock(time.Now),
	approvals.WithDefaultTTL(24*time.Hour),
	approvals.WithDefaultPolicy(approvals.PolicyRequireApproval),
)

gate := approvals.NewApprovalGate(svc)
```

### Políticas (`ToolPolicy`)

- `PolicyAutoApprove` (`auto_approve`)
- `PolicyRequireApproval` (`require_approval`)
- `PolicyDeny` (`deny`)
- Wildcards suportados: `stripe_*`, `asaas_create_*`, `*`.
- Precedência: agente específico > global; match exato > wildcard; padrão mais longo > mais curto.

### Ciclo de Vida

1. `res, err := gate.CheckOrRequest(ctx, agentID, sessionID, toolName, serverName, summary, args)`
2. `items, err := svc.ListPending(ctx, agentID, limit)`
3. `approved, err := svc.Approve(ctx, id, decidedBy, editedArgs, note)`
4. `rejected, err := svc.Reject(ctx, id, decidedBy, reason)`
5. `n, err := svc.ExpireOverdue(ctx)`
6. `done, err := svc.MarkExecuted(ctx, id, result, execErr)`

Use `approved.EffectiveArguments()` para obter `EditedArguments` quando presente ou `Arguments` no caso contrário.

## Eventos (`runtime/events`)

- `ai.approval.requested`
- `ai.approval.approved`
- `ai.approval.rejected`
- `ai.approval.expired`
- `ai.approval.executed`

## Migrations SQL

`approvals.Migrations() fs.FS` embute `0001_create_approvals_tables.sql` com as tabelas:
- `ai_approval_policies`
- `ai_approval_requests`

Ambas com `tenant_id NOT NULL` e índices compostos compatíveis com SQLite e PostgreSQL.

## Erros Sentinela

- `ErrNotFound`
- `ErrInvalidTransition`
- `ErrDeniedByPolicy`
- `ErrExpired`
- `ErrInvalidInput`
- `ErrNilDB`

## Regras Críticas

- Sempre passe um `ctx` com tenant via `core/tenant` (`tenant.Require(ctx)` é *fail-closed*).
- Nunca edite `go.work`, `catalog.json`, `llms.txt` ou `CHANGELOG.md` de dentro do módulo isolado.
- Valide sempre com `go test -race -v ./...`.
