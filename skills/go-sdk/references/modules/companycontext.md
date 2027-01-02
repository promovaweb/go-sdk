# `modules/companycontext` — Referência Rápida

Módulo isolado `github.com/promovaweb/go-sdk/modules/companycontext` (pacote `companycontext`, Go `1.27`, zero CGO) para gerenciar o contexto institucional da empresa multi-tenant *fail-closed* para agentes de IA e equipes de atendimento.

## Dependências

- `github.com/promovaweb/go-sdk/core/identity v0.39.0`
- `github.com/promovaweb/go-sdk/core/tenant v0.39.0`
- `github.com/promovaweb/go-sdk/runtime/events v0.39.0`

## Tipos Principais

- `CompanyProfile`: `TenantID`, `Name`, `LegalName`, `Segment`, `Description`, `Website`, `SupportEmail`, `SupportPhone`, `BusinessHoursSummary`, `ToneOfVoice`, `WritingRules []string`, `ForbiddenClaims []string`, `UpdatedAt`.
- `PolicyCategory`: `troca_garantia`, `pagamento`, `entrega`, `suporte`, `privacidade`, `comercial`, `custom`.
- `BusinessPolicy`: `ID`, `TenantID`, `Category`, `Title`, `ContentMarkdown`, `Priority`, `Active`, `Tags`, `CreatedAt`, `UpdatedAt`.
- `OwnerType`: `user`, `team`, `agent`, `channel`.
- `OwnershipRule`: `ID`, `TenantID`, `Topic`, `Keywords`, `OwnerType`, `OwnerID`, `OwnerName`, `EscalationNote`, `Priority`, `Active`, `CreatedAt`, `UpdatedAt`.
- `StandardReply`: `ID`, `TenantID`, `Slug`, `Category`, `Title`, `TemplateBody`, `Channel` (`all`, `whatsapp`, `email`, `ticket`), `Tags`, `CreatedAt`, `UpdatedAt`.
- `ContextOptions`: `Channel`, `Categories`, `IncludeOwnership`, `MaxChars`.
- Erros sentinela: `ErrNotFound`, `ErrInvalidInput`, `ErrNilDB`.

## Persistência e Migrations

- `NewMemoryStore()`: store thread-safe em memória.
- `NewSQLStore(db *sql.DB, opts ...SQLStoreOption)`: usa `?` por padrão; passe `WithPostgresPlaceholders()` para `$1, $2, ...`.
- `Migrations() fs.FS`: embute `0001_create_companycontext_tables.sql` com `company_profiles`, `company_policies`, `company_ownership_rules` e `company_standard_replies` (todas com `tenant_id NOT NULL`).

## Serviço

```go
svc := companycontext.NewService(
    companycontext.NewMemoryStore(),
    companycontext.WithEventBus(bus),
    companycontext.WithClock(time.Now),
)
```

Métodos:

- **Perfil:** `SaveProfile(ctx, p)`, `GetProfile(ctx)`.
- **Políticas:** `SavePolicy(ctx, p)`, `GetPolicy(ctx, id)`, `ListPolicies(ctx, cat, activeOnly)`, `DeletePolicy(ctx, id)`.
- **Responsáveis:** `SaveOwnershipRule(ctx, r)`, `ListOwnershipRules(ctx, activeOnly)`, `DeleteOwnershipRule(ctx, id)`, `ResolveOwner(ctx, text)`.
- **Respostas Padrão:** `SaveStandardReply(ctx, r)`, `GetStandardReplyBySlug(ctx, slug)`, `ListStandardReplies(ctx, channel, cat)`, `RenderStandardReply(ctx, slug, vars)`.
- **Prompt:** `BuildAgentContext(ctx, opts)`.

## Regras de Uso

- Sempre propague um `context.Context` com tenant via `core/tenant`; sem tenant, todas as operações falham com `tenant.ErrMissingTenant`.
- `ResolveOwner` pontua por quantidade de `Keywords` encontradas e desempata por `Priority`.
- `RenderStandardReply` preserva placeholders `{{chave}}` ausentes em `vars`.
- `BuildAgentContext` trunca por runes quando `MaxChars > 0`.

## Validação Offline

```bash
go test -race -v ./modules/companycontext/...
```

Eventos emitidos quando `WithEventBus` está configurado: `companycontext.profile.saved`, `companycontext.policy.saved`, `companycontext.policy.deleted`, `companycontext.ownership.saved`, `companycontext.ownership.deleted`, `companycontext.reply.saved`.
