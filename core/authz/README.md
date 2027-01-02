# `authz`: Permissões, Papéis, Policies e Gates

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/authz.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/authz)

O módulo `authz` fornece primitivas de autorização *fail-closed* para Go: correspondência de permissões com wildcards, RBAC isolado por tenant, avaliação centralizada com `Gate` e `Policy` e middlewares `net/http`.

Ele é construído apenas com a biblioteca padrão do Go além dos módulos `identity` e `tenant` do `go-sdk`, sem dependências externas adicionais.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/authz
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/authz`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant` (mais biblioteca padrão do Go).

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
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Uso Básico: RBAC com Wildcards e Isolamento por Tenant

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := authz.NewMemoryRoleStore()
	store.DefineRole("acme", "billing", "invoices.*", "reports.read")
	store.DefineRole("beta", "billing", "invoices.read")

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	actor := identity.Actor{
		ID:     "usr_01",
		Type:   identity.TypeUser,
		Roles:  []string{"billing"},
		Scopes: []string{"profile.read"},
	}

	allowed, err := store.HasPermission(ctx, actor, "invoices.create")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Pode criar faturas na acme:", allowed)
}
```

---

## Gate, Policies e Hooks `Before` / `After`

O `Gate` centraliza decisões de autorização usando o ator presente em `context.Context` via `identity.FromContext`. A ordem de avaliação segue quatro etapas:

1. Hooks `Before`: o primeiro hook que retornar `decided = true` encerra a avaliação normal (útil para bypass de super-administradores).
2. Ability explícita registrada com `Define`.
3. `Policy` registrada com `RegisterPolicy` (resolvida por interface `Resource`, `string`, nome de struct ou prefixo da ability).
4. Fallback para o `RoleStore` configurado via `WithRoleStore`.

Ao final, todos os hooks `After` são executados para auditoria ou ajuste da decisão final. Sem ator autenticado no contexto, `Authorize` retorna `ErrUnauthenticated`.

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

type Invoice struct {
	ID      string
	OwnerID string
}

func (Invoice) ResourceType() string { return "invoice" }

func main() {
	store := authz.NewMemoryRoleStore()
	store.DefineRole("acme", "viewer", "reports.*")

	gate := authz.NewGate(authz.WithRoleStore(store))

	gate.Before(func(_ context.Context, actor identity.Actor, _ string, _ any) (bool, bool) {
		if actor.HasRole("superadmin") {
			return true, true
		}
		return false, false
	})

	gate.Define("deploy", func(_ context.Context, actor identity.Actor, _ any) bool {
		return actor.HasRole("devops")
	})

	gate.RegisterPolicy("invoice", authz.PolicyFunc(func(_ context.Context, actor identity.Actor, ability string, resource any) bool {
		inv, ok := resource.(Invoice)
		return ok && ability == "update" && inv.OwnerID == actor.ID
	}))

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:    "usr_42",
		Type:  identity.TypeUser,
		Roles: []string{"viewer"},
	})

	fmt.Println("Editar própria fatura:", gate.Allows(ctx, "update", Invoice{ID: "inv_1", OwnerID: "usr_42"}))
	fmt.Println("Exportar relatório:", gate.Allows(ctx, "reports.export", nil))

	if err := gate.Authorize(ctx, "deploy", nil); errors.Is(err, authz.ErrForbidden) {
		fmt.Println("Deploy negado para viewer")
	}
}
```

---

## Middlewares `net/http`

Os middlewares inspecionam o ator em `r.Context()` e respondem `401 Unauthorized` quando o chamador é anônimo ou ausente, e `403 Forbidden` quando a autorização falha.

```go
package main

import (
	"net/http"

	"github.com/promovaweb/go-sdk/core/authz"
)

func buildRoutes(gate *authz.Gate, store authz.RoleStore) http.Handler {
	mux := http.NewServeMux()

	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.Handle("POST /deploy", authz.RequireAbility(gate, "deploy")(ok))
	mux.Handle("POST /invoices", authz.RequirePermission(store, "invoices.create")(ok))
	mux.Handle("GET /admin", authz.RequireRole("admin", "owner")(ok))

	return mux
}
```

---

## Referência da API

### Erros Sentinela

- **`ErrUnauthenticated`**: retornado quando não existe ator autenticado no `context.Context`.
- **`ErrForbidden`**: retornado quando o ator está autenticado, mas não tem autorização para a operação.

### Permissões e Wildcards

- **`MatchPermission(granted, required string) bool`**: verifica se `granted` cobre `required`. Suporta `*`, prefixo com ponto (`invoices.*`) e prefixo com dois-pontos (`invoices:*`). Entradas vazias retornam `false`.

### RBAC (`RoleStore` e `MemoryRoleStore`)

- **`RoleStore`**: interface com `PermissionsForActor(ctx, actor) ([]string, error)` e `HasPermission(ctx, actor, perm) (bool, error)`.
- **`NewMemoryRoleStore() *MemoryRoleStore`**: cria um store em memória seguro para uso concorrente e particionado por tenant.
- **`(*MemoryRoleStore).DefineRole(tenantID, role string, permissions ...string)`**: define ou substitui as permissões de um papel dentro de `tenantID`.
- **`(*MemoryRoleStore).PermissionsForActor(ctx, actor) ([]string, error)`**: exige tenant ativo no contexto (`tenant.ErrMissingTenant` se ausente) e combina `actor.Scopes` com as permissões dos papéis do ator no tenant atual.
- **`(*MemoryRoleStore).HasPermission(ctx, actor, perm) (bool, error)`**: avalia se alguma permissão efetiva do ator satisfaz `perm` via `MatchPermission`.

### Gate e Policies

- **`Policy`**: interface com `Can(ctx, actor, ability string, resource any) bool`.
- **`PolicyFunc`**: adaptador de função que implementa `Policy`.
- **`Resource`**: interface opcional (`ResourceType() string`) para declarar explicitamente o tipo de recurso de uma struct.
- **`NewGate(opts ...GateOption) *Gate`**: cria um `Gate` thread-safe.
- **`WithRoleStore(store RoleStore) GateOption`**: conecta um `RoleStore` como fallback do `Gate`.
- **`(*Gate).Before(fn)`**: registra hook pré-avaliação com retorno `(allowed, decided)`.
- **`(*Gate).After(fn)`**: registra hook pós-avaliação para auditoria ou ajuste da decisão.
- **`(*Gate).Define(ability string, fn)`**: registra callback para uma ability específica.
- **`(*Gate).RegisterPolicy(resourceType string, policy Policy)`**: associa uma `Policy` a um tipo de recurso.
- **`(*Gate).Allows(ctx, ability, resource) bool`**: retorna `true` quando `Authorize` retorna `nil`.
- **`(*Gate).Denies(ctx, ability, resource) bool`**: retorna o inverso de `Allows`.
- **`(*Gate).Authorize(ctx, ability, resource) error`**: retorna `nil`, `ErrUnauthenticated` ou `ErrForbidden`.

### Middlewares `net/http`

- **`RequireAbility(gate *Gate, ability string) func(http.Handler) http.Handler`**: exige aprovação do `Gate` para `ability`.
- **`RequirePermission(store RoleStore, perm string) func(http.Handler) http.Handler`**: exige que o ator possua `perm` no `RoleStore` para o tenant ativo.
- **`RequireRole(roles ...string) func(http.Handler) http.Handler`**: exige que o ator possua ao menos um dos papéis informados.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

