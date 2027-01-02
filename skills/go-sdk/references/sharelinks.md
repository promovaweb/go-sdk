# `core/sharelinks`

Módulo isolado para links públicos assinados e controlados com escopo, senha opcional, expiração, limite de visualizações, revogação e auditoria de acessos.

- **Import:** `github.com/promovaweb/go-sdk/core/sharelinks`
- **Pacote:** `sharelinks`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events` (zero CGO, zero deps externas)

## Quando usar

Use quando precisar compartilhar propostas, faturas, relatórios, pedidos ou formulários com pessoas externas sem exigir login.

## Escopos (`Scope`)

- `ScopeRead` (`"read"`)
- `ScopeComment` (`"comment"`)
- `ScopeAccept` (`"accept"`)
- `ScopeDownload` (`"download"`)

## API principal

- `NewMemoryStore() *MemoryStore` — store thread-safe em memória.
- `NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)` — suporta `?` (SQLite/MySQL) e `$1` via `WithPostgresPlaceholders()`.
- `Migrations() fs.FS` — expõe `0001_create_sharelinks_tables.sql`.
- `NewService(store Store, opts ...ServiceOption) *Service` — aceita `WithEventBus(bus)` e `WithClock(now)`.
- `Create(ctx, CreateInput) (ShareLink, string, error)` — *fail-closed* via `tenant.Require(ctx)`; devolve `plainToken` apenas uma vez.
- `Resolve(ctx, plainToken, ResolveInput) (ShareLink, error)` — público; valida hash em tempo constante, revogação, expiração, senha e `MaxViews`, incrementa `ViewCount`, grava `AccessLog` e publica `sharelinks.accessed`.
- `Revoke(ctx, id)`, `ListByResource(ctx, resourceType, resourceID)`, `ListAccessLogs(ctx, linkID)`, `PruneExpired(ctx)` — *fail-closed* por tenant.
- `WithShareLink(ctx, link)` / `ShareLinkFromContext(ctx)` — helpers de contexto.
- `RequireShareLink(svc, requiredScope, tokenExtractor)` — middleware HTTP (`?token=...` por padrão, senha em `X-Share-Password`).

## Erros sentinela

`ErrNotFound`, `ErrRevoked`, `ErrExpired`, `ErrMaxViewsReached`, `ErrPasswordRequired`, `ErrInvalidPassword`, `ErrScopeMismatch`, `ErrInvalidInput`, `ErrNilDB`.

## Regras de segurança

1. Nunca persista `plainToken` em banco ou logs; armazene apenas `TokenHash` (SHA-256 hex).
2. Sempre valide `tenant.Require(ctx)` nas operações administrativas.
3. Em PostgreSQL, passe `WithPostgresPlaceholders()` ao `NewSQLStore`.
4. Para testes, use `WithClock` e `go test -race ./...`.
