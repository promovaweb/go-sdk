# Módulo `core/flags`

O módulo `core/flags` (`github.com/promovaweb/go-sdk/core/flags`, pacote `flags`) entrega feature flags, rollouts graduais e segmentação multi-tenant *fail-closed* para aplicações Go.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/flags
```

Dependências diretas: apenas `core/identity`, `core/tenant` e `runtime/events`. Zero CGO e zero dependências externas.

## Conceitos Principais

### `Flag` e `FlagKind`

Cada flag pertence a um tenant (`TenantID`) e possui uma chave única (`Key`), um tipo (`FlagKindBool`, `FlagKindString`, `FlagKindInt64`, `FlagKindJSON`), um `Enabled` global (*kill switch*), um `DefaultValue`, um `RolloutPercent` (`0..100`), uma lista de `TargetingRule` e um mapa `TenantOverrides`.

### Avaliação Explicável (`EvalResult`)

A função `Evaluate(ctx, key, evalCtx)` nunca falha silenciosamente para `true`. Ela retorna `EvalResult`:

- `Key`: chave avaliada.
- `Value`: valor final da flag.
- `Enabled`: estado booleano efetivo.
- `Reason`: motivo da avaliação (`not_found`, `kill_switch`, `tenant_override`, `billing_entitlement`, `rule_match`, `rollout` ou `default`).
- `RuleID`: identificador da regra quando `Reason == ReasonRuleMatch`.

Ordem de precedência:

1. `tenant.Require(ctx)` (obrigatório, *fail-closed*).
2. Flag inexistente -> `ReasonNotFound` (`Enabled: false`).
3. `Enabled == false` -> `ReasonKillSwitch` (`Enabled: false`).
4. `TenantOverrides[tenantID]` -> `ReasonTenantOverride`.
5. `EntitlementFeature` + `WithEntitlementChecker` -> `ReasonBillingEntitlement` se negado ou erro.
6. `Rules` ordenadas por `Priority` crescente -> `ReasonRuleMatch`.
7. `RolloutPercent` via SHA-256 de `flagKey + ":" + subjectID` -> `ReasonRollout`.
8. `DefaultValue` -> `ReasonDefault`.

### Operadores de `Condition`

| Operador | Constante | Descrição |
| --- | --- | --- |
| `eq` | `OpEq` | Igualdade exata |
| `neq` | `OpNeq` | Diferença |
| `in` | `OpIn` | Pertinência em `Values` |
| `contains` | `OpContains` | Contém substring `Value` |
| `gte` | `OpGte` | Numérico `>=` |
| `lte` | `OpLte` | Numérico `<=` |

### Atalhos de Leitura

- `IsEnabled(ctx, key, evalCtx) bool`
- `StringValue(ctx, key, evalCtx, fallback string) string`
- `IntValue(ctx, key, evalCtx, fallback int64) int64`
- `EvaluateAll(ctx, evalCtx) (map[string]EvalResult, error)`

### Middleware HTTP (`RequireFlag`)

```go
mw := flags.RequireFlag(
    svc,
    "export_csv",
    func(r *http.Request) flags.EvalContext {
        return flags.EvalContext{SubjectID: r.Header.Get("X-User-ID")}
    },
    http.StatusForbidden,
)
```

Se `statusCode <= 0`, o middleware responde com `403 Forbidden`.

## Persistência e Eventos

- `MemoryStore`: thread-safe em memória para testes offline.
- `SQLStore`: usa `*sql.DB` (zero CGO), `?` por padrão e `$1` com `WithPostgresPlaceholders()`.
- `Migrations() fs.FS`: embute `0001_create_flags_tables.sql` via `//go:embed`.
- `WithEventBus(bus *events.Bus)`: publica `flags.updated` em cada `UpsertFlag` e `DeleteFlag`, incluindo `ActorID` quando há identidade no contexto (`core/identity`).

## Exemplo Completo

```go
svc := flags.NewService(
    flags.NewMemoryStore(),
    flags.WithEventBus(bus),
    flags.WithEntitlementChecker(func(ctx context.Context, feature string, ec flags.EvalContext) (bool, error) {
        return ec.Plan == "pro", nil
    }),
)

ctx := tenant.MustWithTenant(context.Background(), "acme")
_ = svc.UpsertFlag(ctx, flags.Flag{
    Key:            "novo_editor",
    Name:           "Novo Editor",
    Kind:           flags.FlagKindBool,
    Enabled:        true,
    DefaultValue:   true,
    RolloutPercent: 50,
})

snap, err := svc.EvaluateAll(ctx, flags.EvalContext{
    SubjectID: "user_99",
    Plan:      "pro",
})
```

## Validação Offline

```bash
go test -race -v ./...
```
