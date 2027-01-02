# `core/sharelinks` — Links Públicos Assinados e Controlados

O módulo `core/sharelinks` (`github.com/promovaweb/go-sdk/core/sharelinks`, pacote `sharelinks`) fornece compartilhamento público controlado sem necessidade de login para aplicações multi-tenant em Go.

## Visão Geral

Em sistemas SaaS e ERPs, é comum compartilhar propostas, faturas, relatórios, pedidos ou formulários com pessoas externas. O `core/sharelinks` resolve esse fluxo com:

- **Token opaco exibido uma única vez:** gerado com `crypto/rand` e salvo apenas como hash SHA-256 hexadecimal (`TokenHash`).
- **Comparação em tempo constante:** via `crypto/subtle.ConstantTimeCompare`, tanto para o token quanto para o hash salted da senha.
- **Escopos explícitos (`Scope`):** `read`, `comment`, `accept` e `download`.
- **Controles de ciclo de vida:** senha opcional, `MaxViews` (`0` = ilimitado), `ExpiresAt` e revogação imediata (`Revoke`).
- **Auditoria e eventos:** cada tentativa de resolução grava um `AccessLog` e publica `sharelinks.accessed` no `runtime/events` quando configurado via `WithEventBus`.
- **Persistência multi-banco:** `MemoryStore` thread-safe, `SQLStore` (`*sql.DB`, zero CGO, placeholders `?` e `$1` com `WithPostgresPlaceholders()`) e `Migrations() fs.FS`.

## Dependências

- `github.com/promovaweb/go-sdk/core/identity v0.39.0`
- `github.com/promovaweb/go-sdk/core/tenant v0.39.0`
- `github.com/promovaweb/go-sdk/runtime/events v0.39.0`

Zero dependências externas e zero CGO.

## Modelo Multi-Tenant (*Fail-Closed*)

As operações administrativas exigem tenant válido no `context.Context` via `tenant.Require(ctx)`:

- `Create(ctx, CreateInput) (ShareLink, string, error)`
- `Revoke(ctx, id string) error`
- `ListByResource(ctx, resourceType, resourceID string) ([]ShareLink, error)`
- `ListAccessLogs(ctx, linkID string) ([]AccessLog, error)`
- `PruneExpired(ctx) (int64, error)`

A operação pública `Resolve(ctx, plainToken string, in ResolveInput) (ShareLink, error)` não exige tenant no contexto: ela localiza o link pelo `TokenHash`, valida revogação, expiração, senha e `MaxViews`, incrementa `ViewCount` atomicamente e registra o `AccessLog` no tenant proprietário do link.

## Integração HTTP

O middleware `RequireShareLink(svc, requiredScope, tokenExtractor)` extrai o token da requisição (por padrão via query `?token=...`), lê a senha opcional do header `X-Share-Password`, resolve o link via `svc.Resolve`, verifica o escopo e injeta o `ShareLink` no contexto com `WithShareLink`.

Os códigos HTTP retornados em caso de falha são:

- `404 Not Found`: token inexistente.
- `401 Unauthorized`: token ausente, senha obrigatória não enviada ou senha inválida.
- `410 Gone`: link revogado, expirado ou com `MaxViews` atingido.
- `403 Forbidden`: escopo do link diferente de `requiredScope`.

Nos handlers protegidos, recupere o link validado com `ShareLinkFromContext(r.Context())`.

## Tabelas SQL (`Migrations() fs.FS`)

O arquivo embutido `migrations/0001_create_sharelinks_tables.sql` define duas tabelas:

- `share_links`: registro principal com `UNIQUE (token_hash)` e índices compostos por `(tenant_id, resource_type, resource_id, created_at)` e `(tenant_id, expires_at)`.
- `share_link_access_logs`: trilha de auditoria com índice composto por `(tenant_id, link_id, accessed_at)`.

## Erros Sentinela

- `ErrNotFound`
- `ErrRevoked`
- `ErrExpired`
- `ErrMaxViewsReached`
- `ErrPasswordRequired`
- `ErrInvalidPassword`
- `ErrScopeMismatch`
- `ErrInvalidInput`
- `ErrNilDB`

## Testes

```bash
go test -race -v ./...
```

Consulte também o [README do módulo](../../core/sharelinks/README.md) para exemplos completos em Go.
