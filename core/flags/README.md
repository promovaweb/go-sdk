# `core/flags`: Feature Flags, Rollouts Progressivos e Segmentação Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/flags.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/flags)

O pacote `flags` (`github.com/promovaweb/go-sdk/core/flags`) implementa feature flags, rollouts graduais e segmentação multi-tenant *fail-closed* para aplicações Go. Ele é construído sobre `core/tenant` (isolamento obrigatório por tenant), `core/identity` (rastreamento do ator nos eventos de atualização) e `runtime/events` (publicação de `flags.updated` para invalidação de cache ou *broadcast* em tempo real).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/flags
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/flags`
- **Pacote Go:** `flags`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`core/identity`, `core/tenant`, `runtime/events`). Zero dependências externas e zero CGO.

---

## Ordem de Avaliação Explicável e *Fail-Closed*

Toda chamada a `Evaluate(ctx, key, evalCtx)` retorna um `EvalResult` contendo `Key`, `Value`, `Enabled`, `Reason` e `RuleID`. A avaliação segue sempre uma ordem determinística e *fail-closed*:

1. **Tenant obrigatório:** sem tenant válido no `context.Context`, retorna `tenant.ErrMissingTenant`.
2. **Flag inexistente (`not_found`):** retorna `Enabled: false` e `Value: false`.
3. **Kill switch global (`kill_switch`):** se `Flag.Enabled == false`, desliga a flag imediatamente, mesmo que existam overrides ou regras.
4. **Override por tenant (`tenant_override`):** se `Flag.TenantOverrides[tenantID]` existir, aplica o valor configurado.
5. **Entitlement de plano (`billing_entitlement`):** se `Flag.EntitlementFeature` estiver preenchida e um `EntitlementChecker` tiver sido registrado via `WithEntitlementChecker`, exige retorno `true` sem erro.
6. **Regras de segmentação (`rule_match`):** avalia `Flag.Rules` ordenadas por `Priority` crescente. Todas as condições de uma regra precisam corresponder (`AND`).
7. **Rollout percentual determinístico (`rollout`):** se `RolloutPercent` estiver entre `1` e `99`, calcula `RolloutBucket(flagKey, subjectID)` usando SHA-256 de `flagKey + ":" + subjectID` (`% 100`).
8. **Valor padrão (`default`):** retorna `Flag.DefaultValue`.

---

## Operadores de Segmentação Suportados

| Operador | Constante | Comportamento |
| --- | --- | --- |
| `eq` | `OpEq` | Igualdade exata com `Condition.Value`. |
| `neq` | `OpNeq` | Diferença em relação a `Condition.Value`. |
| `in` | `OpIn` | Pertinência à lista `Condition.Values`. |
| `contains` | `OpContains` | Verifica se o atributo contém a substring `Condition.Value`. |
| `gte` | `OpGte` | Comparação numérica `float64` (`atributo >= Value`). |
| `lte` | `OpLte` | Comparação numérica `float64` (`atributo <= Value`). |

Os atributos nativos de `EvalContext` são `subject_id`, `user_id`, `account_id`, `plan`, `role` e `environment`. Qualquer outra chave é buscada automaticamente em `EvalContext.Attributes`.

---

## Exemplos de Uso

### 1. Kill Switch, Override por Tenant e Rollout SHA-256

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/flags"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := flags.NewService(flags.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_ = svc.UpsertFlag(ctx, flags.Flag{
		Key:            "novo_checkout",
		Name:           "Novo Checkout",
		Kind:           flags.FlagKindBool,
		Enabled:        true,
		DefaultValue:   true,
		RolloutPercent: 25,
		TenantOverrides: map[string]any{
			"acme_beta": true,
		},
	})

	res, _ := svc.Evaluate(ctx, "novo_checkout", flags.EvalContext{
		SubjectID: "user_42",
	})
	fmt.Printf("enabled=%v reason=%s\n", res.Enabled, res.Reason)
}
```

### 2. Regras de Segmentação e Ponte com `modules/billing`

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/flags"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	checker := func(ctx context.Context, feature string, ec flags.EvalContext) (bool, error) {
		return feature == "ia_avancada" && (ec.Plan == "pro" || ec.Plan == "enterprise"), nil
	}

	svc := flags.NewService(
		flags.NewMemoryStore(),
		flags.WithEntitlementChecker(checker),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	_ = svc.UpsertFlag(ctx, flags.Flag{
		Key:                "tema_painel",
		Name:               "Tema do Painel",
		Kind:               flags.FlagKindString,
		Enabled:            true,
		DefaultValue:       "classic",
		EntitlementFeature: "ia_avancada",
		Rules: []flags.TargetingRule{
			{
				ID:       "enterprise_aurora",
				Name:     "Enterprise com >= 100 assentos",
				Priority: 10,
				Enabled:  true,
				Conditions: []flags.Condition{
					{Attribute: "plan", Operator: flags.OpEq, Value: "enterprise"},
					{Attribute: "seats", Operator: flags.OpGte, Value: "100"},
				},
				ServeValue: "aurora",
			},
		},
	})

	tema := svc.StringValue(ctx, "tema_painel", flags.EvalContext{
		Plan:       "enterprise",
		Attributes: map[string]string{"seats": "150"},
	}, "classic")
	fmt.Println("tema:", tema)
}
```

### 3. Middleware HTTP `RequireFlag`, `EvaluateAll` e Eventos

```go
package main

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/promovaweb/go-sdk/core/flags"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func montarRotas(store flags.Store, bus *events.Bus) http.Handler {
	svc := flags.NewService(store, flags.WithEventBus(bus))
	mux := http.NewServeMux()

	// Endpoint de hidratação para React/Inertia/Vue/Astro
	mux.HandleFunc("GET /api/flags", func(w http.ResponseWriter, r *http.Request) {
		snap, err := svc.EvaluateAll(r.Context(), flags.EvalContext{
			SubjectID: r.Header.Get("X-User-ID"),
			Plan:      r.Header.Get("X-Plan"),
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(snap)
	})

	// Rota protegida por feature flag (404 se desativada)
	exportar := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("POST /api/exportar", flags.RequireFlag(
		svc,
		"export_csv",
		func(r *http.Request) flags.EvalContext {
			return flags.EvalContext{SubjectID: r.Header.Get("X-User-ID")}
		},
		http.StatusNotFound,
	)(exportar))

	return mux
}

func escutarAtualizacoes(ctx context.Context, bus *events.Bus) error {
	sub, err := bus.Subscribe(ctx, flags.EventFlagsUpdated)
	if err != nil {
		return err
	}
	go func() {
		defer sub.Close()
		for range sub.Events() {
			// Invalidar cache local ou notificar clientes SSE/WebSocket.
		}
	}()
	return nil
}
```

---

## Persistência SQL e Migrations

O `SQLStore` usa exclusivamente `*sql.DB` (zero CGO) e suporta tanto placeholders `?` (SQLite/MySQL) quanto `$1` (PostgreSQL, via `WithPostgresPlaceholders()`).

```go
store, err := flags.NewSQLStore(db, flags.WithPostgresPlaceholders())
if err != nil {
    return err
}
svc := flags.NewService(store)
```

As migrations SQL estão embutidas via `//go:embed migrations/*.sql` e expostas por `flags.Migrations() fs.FS`:

```go
mfs := flags.Migrations()
```

Arquivo incluído:
- `0001_create_flags_tables.sql`: cria a tabela `feature_flags` com `UNIQUE (tenant_id, flag_key)` e índice `idx_feature_flags_tenant`.

---

## Testes Offline

O módulo é 100% testável offline, sem banco externo e sem CGO:

```bash
go test -race -v ./...
```

A suíte cobre *fail-closed*, *kill switch*, overrides por tenant, isolamento multi-tenant, todos os operadores de segmentação (`eq`, `neq`, `in`, `contains`, `gte`, `lte`), rollout determinístico SHA-256, `WithEntitlementChecker`, `RequireFlag`, `EvaluateAll`, eventos `flags.updated`, `Migrations() fs.FS`, `SQLStore` (`?` e `$1`) e concorrência sob `-race`.

---

## Licença

MIT — veja o arquivo `LICENSE` na raiz do repositório.
