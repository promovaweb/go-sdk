# Usar `authz`

O módulo `github.com/promovaweb/go-sdk/core/authz` implementa autorização *fail-closed* com wildcards, RBAC isolado por tenant com escopos polimórficos, herança de papéis, `Deny` explícito, expiração, catálogo de permissões, `Gate` explicável com auditoria e middlewares `net/http`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/authz
```

## Escopos Polimórficos

Use `Scope` (`ScopeGlobal`, `ScopeAccount`, `ScopeResource`, `ScopeCustom`) para restringir papéis e permissões a um contexto específico:

```go
ctx := tenant.MustWithTenant(context.Background(), "acme")
ctx = authz.WithScope(ctx, authz.AccountScope("acc_1"))
scope, ok := authz.ScopeFromContext(ctx)
```

## RBAC com Escopo, Herança, Expiração e Deny Explícito

`MemoryRoleStore` implementa `RoleStore` e `ScopedStore`:

- `DefineRoleDef(tenantID, RoleDefinition)`: suporta `Inherits` (rejeita ciclos com `ErrRoleCycle`) e `SystemRole` (bloqueia alteração e `DeleteRole` com `ErrSystemRoleProtected`).
- `AssignRole` / `RevokeRole` e `GrantPermission` / `DenyPermission` / `RevokeDirectPermission`: aceitam `Scope` e `expiresAt *time.Time`.
- `EffectivePermissions(ctx, actor, scope)` retorna `EffectiveSnapshot{Roles, Allowed, Denied, Scope}`.
- **Regra de ouro:** `Deny` explícito sempre vence qualquer `Allow` (inclusive `*`).

## Catálogo de Permissões

```go
cat := authz.NewPermissionCatalog()
_ = cat.Register(authz.PermissionMeta{Key: "invoices.read", Group: "billing", Label: "Ler Faturas"})
_ = cat.Validate("invoices.*")
```

## Gate Explicável, Auditoria e Integrações

```go
gate := authz.NewGate(
	authz.WithRoleStore(store),
	authz.WithAuditHook(func(ctx context.Context, d authz.Decision) { /* auditar */ }),
	authz.WithRoleResolver(func(ctx context.Context, actor identity.Actor, scope authz.Scope) ([]string, error) {
		return []string{"editor"}, nil
	}),
	authz.WithFeatureChecker(func(ctx context.Context, feature string) (bool, error) {
		return true, nil
	}),
)

decision := gate.Decide(ctx, "invoices.create", nil)
```

## Middlewares `net/http`

- `authz.WithScopeResolver(fn)`: extrai e injeta `Scope` no `r.Context()`.
- `authz.RequireAbility(gate, "deploy")`: autoriza via `gate.Authorize`.
- `authz.RequireFeatureAndAbility(gate, "invoicing", "invoices.create")`: exige feature ativa e ability autorizada.
- `authz.RequirePermission(store, "invoices.create")`: verifica permissão no `RoleStore` para tenant e escopo ativos.
- `authz.RequireRole("admin", "owner")`: exige ao menos um papel presente em `actor.Roles`.
