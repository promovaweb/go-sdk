# Módulo `authz`

O módulo `github.com/promovaweb/go-sdk/core/authz` fornece autorização *fail-closed* para aplicações Go com suporte a permissões com wildcards, RBAC isolado por tenant com escopos polimórficos, herança de papéis, `Deny` explícito, expiração temporal, catálogo de permissões, `Gate` explicável com auditoria e middlewares `net/http`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/authz
```

- **Import path:** `github.com/promovaweb/go-sdk/core/authz`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant` e biblioteca padrão do Go.

---

## Visão Geral

O módulo organiza a autorização em camadas independentes e componíveis:

- **Wildcards (`MatchPermission`):** valida permissões exatas, curinga global (`*`) e prefixos (`invoices.*`, `invoices:*`). Entradas vazias retornam sempre `false`.
- **Escopo Polimórfico (`Scope`, `ScopeKind`):** suporta `ScopeGlobal`, `ScopeAccount`, `ScopeResource` e `ScopeCustom`, com propagação via `WithScope` / `ScopeFromContext` e middleware `WithScopeResolver`.
- **RBAC com Escopo (`RoleStore`, `ScopedStore`, `MemoryRoleStore`):** isola papéis por tenant, suporta `RoleDefinition` com herança (com detecção de ciclos via `ErrRoleCycle` e proteção de `SystemRole` via `ErrSystemRoleProtected`), `AssignRole` / `RevokeRole`, `GrantPermission` / `DenyPermission` / `RevokeDirectPermission` com `ExpiresAt` e `EffectivePermissions` (`EffectiveSnapshot`). `Deny` explícito sempre vence qualquer `Allow`, inclusive `*`.
- **Catálogo de Permissões (`PermissionCatalog`, `PermissionMeta`):** registro thread-safe com `Register`, `List`, `GroupByCategory`, `Has` e `Validate`.
- **Gate Explicável e Policies (`Gate`, `Decision`, `Policy`):** suporta `Before` / `After`, `Define`, `RegisterPolicy`, `WithRoleStore`, `WithAuditHook`, `WithRoleResolver`, `WithFeatureChecker`, `Decide` e `HasFeature`.
- **Middlewares `net/http`:** `WithScopeResolver`, `RequireAbility`, `RequireFeatureAndAbility`, `RequirePermission` e `RequireRole`.

---

## Referência Rápida

- **Erros:** `ErrUnauthenticated`, `ErrForbidden`, `ErrSystemRoleProtected`, `ErrRoleCycle`, `ErrInvalidRole`, `ErrInvalidPermission`.
- **Escopos:** `ScopeKind`, `Scope`, `GlobalScope`, `AccountScope`, `ResourceScope`, `CustomScope`, `WithScope`, `ScopeFromContext`, `WithScopeResolver`.
- **RBAC e Catálogo:** `RoleStore`, `ScopedStore`, `MemoryRoleStore`, `RoleDefinition`, `EffectiveSnapshot`, `PermissionMeta`, `PermissionCatalog`.
- **Gate:** `Gate`, `Decision`, `WithRoleStore`, `WithAuditHook`, `WithRoleResolver`, `WithFeatureChecker`, `Decide`, `HasFeature`, `Authorize`, `Allows`, `Denies`.
- **Middlewares HTTP:** `WithScopeResolver`, `RequireAbility`, `RequireFeatureAndAbility`, `RequirePermission`, `RequireRole`.
