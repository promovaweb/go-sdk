# Módulo `authz`

O módulo `github.com/promovaweb/go-sdk/core/authz` fornece autorização *fail-closed* para aplicações Go com suporte a permissões com wildcards, RBAC isolado por tenant, `Gate` com hooks `Before` e `After`, `Policy` por recurso e middlewares `net/http`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/authz
```

- **Import path:** `github.com/promovaweb/go-sdk/core/authz`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go.

---

## Visão Geral

O módulo organiza a autorização em quatro camadas independentes e componíveis:

- **Wildcards (`MatchPermission`):** valida permissões exatas, curinga global (`*`) e prefixos (`invoices.*`, `invoices:*`). Entradas vazias retornam sempre `false`.
- **RBAC por tenant (`RoleStore` e `MemoryRoleStore`):** associa papéis a listas de permissões por `tenantID`. As consultas exigem tenant ativo em `context.Context` via `tenant.Require` (retornando `tenant.ErrMissingTenant` quando ausente) e combinam `actor.Scopes` com as permissões dos `actor.Roles` do tenant atual.
- **Gate e Policies (`Gate`, `Policy`, `PolicyFunc`):** centraliza decisões usando o ator de `identity.FromContext(ctx)`. Suporta hooks `Before` (como bypass de super-administrador), callbacks por ability (`Define`), policies por tipo de recurso (`RegisterPolicy`), fallback para `RoleStore` (`WithRoleStore`) e hooks `After` para auditoria ou ajuste final.
- **Middlewares `net/http`:** `RequireAbility`, `RequirePermission` e `RequireRole` retornam `401 Unauthorized` para chamadores anônimos e `403 Forbidden` quando a verificação falha.

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := authz.NewMemoryRoleStore()
	store.DefineRole("acme", "billing", "invoices.*")

	gate := authz.NewGate(authz.WithRoleStore(store))
	gate.Define("deploy", func(_ context.Context, actor identity.Actor, _ any) bool {
		return actor.HasRole("devops")
	})

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:    "usr_1",
		Type:  identity.TypeUser,
		Roles: []string{"billing"},
	})

	fmt.Println("Criar fatura:", gate.Allows(ctx, "invoices.create", nil))
	fmt.Println("Deploy:", gate.Allows(ctx, "deploy", nil))

	mux := http.NewServeMux()
	mux.Handle("POST /invoices", authz.RequirePermission(store, "invoices.create")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
}
```

---

## Referência Rápida

- **Erros:** `ErrUnauthenticated`, `ErrForbidden`.
- **Wildcards:** `MatchPermission(granted, required string) bool`.
- **RBAC:** `RoleStore`, `MemoryRoleStore`, `NewMemoryRoleStore`, `DefineRole`, `PermissionsForActor`, `HasPermission`.
- **Gate e Policies:** `Gate`, `GateOption`, `WithRoleStore`, `NewGate`, `Before`, `After`, `Define`, `RegisterPolicy`, `Policy`, `PolicyFunc`, `Resource`, `Allows`, `Denies`, `Authorize`.
- **Middlewares HTTP:** `RequireAbility`, `RequirePermission`, `RequireRole`.
