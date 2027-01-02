# Referência: `core/flags`

Módulo `github.com/promovaweb/go-sdk/core/flags` (pacote `flags`).
Feature flags, rollouts progressivos e segmentação multi-tenant *fail-closed*.

## Quando Usar

- Liberar funcionalidades gradualmente sem redeploy (`RolloutPercent`).
- Acionar *kill switches* globais (`Enabled: false`).
- Ativar/desativar recursos para tenants específicos (`TenantOverrides`).
- Segmentar por `Plan`, `Role`, `AccountID`, `UserID`, `Environment` ou `Attributes`.
- Proteger rotas HTTP com `RequireFlag` ou hidratar o front-end com `EvaluateAll`.

## Dependências

- `core/tenant` (obrigatório: sem tenant retorna `tenant.ErrMissingTenant`)
- `core/identity` (opcional: grava `ActorID` em `UpdatedEvent`)
- `runtime/events` (opcional: publica `flags.updated` via `WithEventBus`)

## Construtor e Opções

```go
store := flags.NewMemoryStore()
// ou: store, err := flags.NewSQLStore(db, flags.WithPostgresPlaceholders())

svc := flags.NewService(
    store,
    flags.WithEntitlementChecker(checker),
    flags.WithEventBus(bus),
)
```

## Tipos Essenciais

- `FlagKind`: `FlagKindBool`, `FlagKindString`, `FlagKindInt64`, `FlagKindJSON`.
- `Operator`: `OpEq`, `OpNeq`, `OpIn`, `OpContains`, `OpGte`, `OpLte`.
- `EvalReason`: `ReasonKillSwitch`, `ReasonTenantOverride`, `ReasonRuleMatch`, `ReasonRollout`, `ReasonBillingEntitlement`, `ReasonDefault`, `ReasonNotFound`.
- `EvalContext`: `SubjectID`, `UserID`, `AccountID`, `Plan`, `Role`, `Environment`, `Attributes`.
- `EvalResult`: `Key`, `Value`, `Enabled`, `Reason`, `RuleID`.
- Erros sentinela: `ErrNotFound`, `ErrInvalidFlag`, `ErrNilDB`.

## Ordem de Avaliação

1. `tenant.Require(ctx)`
2. Inexistente -> `ReasonNotFound` (`Enabled: false`)
3. `!Enabled` -> `ReasonKillSwitch` (`Enabled: false`)
4. `TenantOverrides[tenantID]` -> `ReasonTenantOverride`
5. `EntitlementFeature` + `EntitlementChecker` -> `ReasonBillingEntitlement`
6. `Rules` ordenadas por `Priority` crescente -> `ReasonRuleMatch`
7. `RolloutPercent` (`RolloutBucket(key, subjectID)` via SHA-256) -> `ReasonRollout`
8. `DefaultValue` -> `ReasonDefault`

## Métodos do `Service`

- `UpsertFlag(ctx, flag) error` (publica `flags.updated` com `Action: "upsert"`)
- `DeleteFlag(ctx, key) error` (publica `flags.updated` com `Action: "delete"`)
- `GetFlag(ctx, key) (Flag, error)`
- `ListFlags(ctx) ([]Flag, error)`
- `Evaluate(ctx, key, evalCtx) (EvalResult, error)`
- `IsEnabled(ctx, key, evalCtx) bool`
- `StringValue(ctx, key, evalCtx, fallback string) string`
- `IntValue(ctx, key, evalCtx, fallback int64) int64`
- `EvaluateAll(ctx, evalCtx) (map[string]EvalResult, error)`

## Middleware HTTP

```go
handler = flags.RequireFlag(svc, "beta_export", func(r *http.Request) flags.EvalContext {
    return flags.EvalContext{SubjectID: r.Header.Get("X-User-ID")}
}, http.StatusForbidden)(handler)
```

## SQL e Migrations

- `NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)`
- `WithPostgresPlaceholders()` troca `?` por `$1, $2, ...`.
- `Migrations() fs.FS` expõe `0001_create_flags_tables.sql`.

## Regras de Qualidade

- Nunca adicione `replace` no `core/flags/go.mod`.
- Mantenha testes 100% offline e compatíveis com `-race`.
- Mantenha `core/flags` *fail-closed* para tenant ausente e flag desconhecida.
