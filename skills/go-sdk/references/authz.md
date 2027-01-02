# Usar `authz`

O módulo `github.com/promovaweb/go-sdk/core/authz` implementa autorização *fail-closed* com wildcards, RBAC isolado por tenant, `Gate` com `Policy` e middlewares `net/http`, apoiado apenas em `identity`, `tenant` e biblioteca padrão do Go.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/authz
```

## Permissões e RBAC por tenant

Use `MatchPermission` para comparar permissões (`*`, `invoices.*`, `invoices:*` ou correspondência exata) e `MemoryRoleStore` para definir papéis por tenant em memória.

```go
store := authz.NewMemoryRoleStore()
store.DefineRole("acme", "billing", "invoices.*", "reports.read")

ctx := tenant.MustWithTenant(context.Background(), "acme")
actor := identity.Actor{
	ID:     "usr_10",
	Type:   identity.TypeUser,
	Roles:  []string{"billing"},
	Scopes: []string{"profile.read"},
}

allowed, err := store.HasPermission(ctx, actor, "invoices.create")
```

Regras importantes:
- `PermissionsForActor` e `HasPermission` são *fail-closed*: se o tenant não estiver em `ctx`, retornam `tenant.ErrMissingTenant`.
- Se `actor.TenantID` estiver preenchido e for diferente do tenant ativo em `ctx`, nenhuma permissão é concedida.
- Papéis definidos em um tenant nunca vazam para outro tenant.

## Gate, Policies e Hooks

Monte um `Gate` central para combinar hooks `Before`/`After`, abilities nomeadas, policies por tipo de recurso e fallback para `RoleStore`.

```go
gate := authz.NewGate(authz.WithRoleStore(store))

gate.Before(func(_ context.Context, actor identity.Actor, _ string, _ any) (bool, bool) {
	if actor.HasRole("superadmin") {
		return true, true
	}
	return false, false
})

gate.Define("publish", func(_ context.Context, actor identity.Actor, _ any) bool {
	return actor.HasRole("editor")
})

gate.RegisterPolicy("invoice", authz.PolicyFunc(func(_ context.Context, actor identity.Actor, ability string, resource any) bool {
	inv, ok := resource.(Invoice)
	return ok && ability == "update" && inv.OwnerID == actor.ID
}))

err := gate.Authorize(ctx, "update", inv)
```

- `Authorize` retorna `authz.ErrUnauthenticated` quando não há ator autenticado em `ctx`, e `authz.ErrForbidden` quando a operação é negada.
- `Allows` e `Denies` devolvem booleanos seguros sobre o resultado de `Authorize`.
- Para resolução explícita de policies em structs de domínio, implemente `ResourceType() string` (`authz.Resource`) ou registre pelo nome do tipo da struct.

## Middlewares `net/http`

Encadeie sempre o middleware de tenant e o middleware de autenticação antes dos middlewares do `authz`:

- `authz.RequireAbility(gate, "deploy")`: autoriza usando `gate.Authorize(r.Context(), "deploy", nil)`.
- `authz.RequirePermission(store, "invoices.create")`: verifica permissão no `RoleStore` para o tenant ativo.
- `authz.RequireRole("admin", "owner")`: exige ao menos um papel presente em `actor.Roles`.

Todos retornam `401 Unauthorized` para requisições sem ator autenticado e `403 Forbidden` quando a permissão, papel ou ability é negada.
