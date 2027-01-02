# Usar `authz`

O módulo `github.com/promovaweb/go-sdk/core/authz` implementa autorização *fail-closed* com wildcards, RBAC multi-tenant com escopos polimórficos, herança de papéis, `Deny` explícito, expiração, catálogo de permissões, `Gate` explicável com auditoria e middlewares `net/http`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/authz
```

## Quando usar e integrações recomendadas

Use `core/authz` sempre que comandos, rotas HTTP ou ferramentas MCP exigirem controle de acesso determinístico e auditável.

- **`core/identity`**: fornece `identity.Actor` no `context.Context`; sem ator autenticado, `Gate.Decide` nega com `ErrUnauthenticated`.
- **`core/tenant`**: isola `MemoryRoleStore.EffectivePermissions` por tenant (`tenant.Require(ctx)`).
- **`runtime/server`**: aplique `RequireAbility`, `RequireFeatureAndAbility`, `RequirePermission`, `RequireRole` e `WithScopeResolver` nos handlers HTTP.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := authz.NewMemoryRoleStore()
	_ = store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "viewer",
		Permissions: []string{"invoices.read"},
		SystemRole:  true,
	})
	_ = store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "editor",
		Permissions: []string{"invoices.write"},
		Inherits:    []string{"viewer"},
	})

	expires := time.Now().UTC().Add(24 * time.Hour)
	_ = store.AssignRole("acme", "u-1", "editor", authz.AccountScope("acc-9"), &expires)
	_ = store.DenyPermission("acme", "u-1", "invoices.delete", authz.AccountScope("acc-9"), nil)

	gate := authz.NewGate(
		authz.WithRoleStore(store),
		authz.WithAuditHook(func(_ context.Context, d authz.Decision) {
			fmt.Printf("audit actor=%s ability=%s allowed=%v by=%s\n",
				d.ActorID, d.Ability, d.Allowed, d.MatchedBy)
		}),
	)

	ctx := tenant.WithContext(context.Background(), "acme")
	ctx = identity.WithContext(ctx, identity.Actor{ID: "u-1", TenantID: "acme"})
	ctx = authz.WithScope(ctx, authz.AccountScope("acc-9"))

	fmt.Println("read:", gate.Allows(ctx, "invoices.read", nil))     // true (herdado)
	fmt.Println("delete:", gate.Allows(ctx, "invoices.delete", nil)) // false (deny explícito)
}
```

## Ordem de avaliação do `Gate.Decide`

1. **Identidade**: sem `identity.Actor` -> `Allowed: false`, `MatchedBy: "unauthenticated"`, `ErrUnauthenticated`.
2. **Papéis dinâmicos**: `WithRoleResolver` mescla papéis resolvidos para o `Scope` atual sem mutar o ator original.
3. **Hooks `Before`**: primeiro que retornar `decided == true` encerra com `MatchedBy: "before"`.
4. **Regra principal**: habilidade (`Define`), política (`RegisterPolicy`), ou `RoleStore`/`ScopedStore` (`Deny` explícito sempre vence qualquer `Allow`, inclusive `"*"`).
5. **Hooks `After`**: podem sobrescrever o resultado (`MatchedBy: "after"`).
6. **Auditoria**: `WithAuditHook` recebe o `Decision` final em todas as chamadas.

## Principais tipos, opções `With*` e middlewares

- **Escopos**: `Scope`, `ScopeKind` (`ScopeGlobal`, `ScopeAccount`, `ScopeResource`, `ScopeCustom`), `GlobalScope()`, `AccountScope(id)`, `ResourceScope(id)`, `CustomScope(id)`, `WithScope`, `ScopeFromContext`.
- **Gate**: `NewGate(opts...)`, `Before`, `After`, `Define`, `RegisterPolicy`, `Allows`, `Denies`, `HasFeature`, `Decide`, `Authorize`.
- **Opções `With*`**: `WithRoleStore(store)`, `WithAuditHook(fn)`, `WithRoleResolver(fn)`, `WithFeatureChecker(fn)`.
- **RBAC e catálogo**: `MemoryRoleStore`, `NewMemoryRoleStore()`, `ScopedStore`, `RoleDefinition`, `EffectiveSnapshot`, `PermissionMeta`, `PermissionCatalog`, `NewPermissionCatalog()`, `MatchPermission`.
- **Políticas**: `Policy`, `PolicyFunc`, `Resource` (`ResourceType() string`), `Decision`.
- **Middlewares HTTP**: `WithScopeResolver`, `RequireAbility`, `RequireFeatureAndAbility`, `RequirePermission`, `RequireRole`.

## Erros sentinela

`ErrUnauthenticated`, `ErrForbidden`, `ErrSystemRoleProtected`, `ErrRoleCycle`, `ErrInvalidRole`, `ErrInvalidPermission`.

## Regras de segurança e testes offline

- `DefineRoleDef` rejeita ciclos de herança com `ErrRoleCycle`.
- Papéis com `SystemRole: true` não podem ser alterados ou removidos (`ErrSystemRoleProtected`).
- Atribuições e concessões expiradas são ignoradas em `EffectivePermissions`.
- Teste isolamento entre tenants, concorrência e hooks de auditoria offline com `go test -race ./core/authz/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/core/authz/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/authz.md
