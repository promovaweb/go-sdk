# `core/authz` — Autorização Avançada, RBAC Escopado e Auditoria

## Visão Geral e Casos de Uso

O pacote `core/authz` fornece primitivas de autorização **fail-closed** com suporte a wildcards, RBAC multi-tenant com herança de papéis, escopos polimórficos (`global`, `account`, `resource`, `custom`), negação explícita (`Deny` vence `Allow`), catálogo de permissões, decisões explicáveis (`Decide`), hooks de auditoria e middlewares `net/http`.

- **Termfy Go**: protege comandos administrativos e ferramentas MCP com `Gate.Authorize` e `WithRoleResolver`, devolvendo `Decision` auditável em logs estruturados.
- **Full-Stack Go**: combina `core/identity`, `core/tenant`, `WithScopeResolver`, `PermissionCatalog` e `WithFeatureChecker` para controlar acesso por conta/workspace, plano de assinatura e recurso específico.
- **Laravel Go**: permite registrar `Policy` por tipo de recurso (`ResourceType()`) e habilidades nomeadas (`Define`), além de hooks `Before` e `After` desacoplados dos handlers HTTP.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/authz
```

Dependências internas do SDK:

- `github.com/promovaweb/go-sdk/core/identity`
- `github.com/promovaweb/go-sdk/core/tenant`

Nenhuma dependência externa de terceiros.

## Arquitetura e Segurança

O motor de avaliação do `Gate.Decide` segue uma ordem determinística e **fail-closed**:

1. **Identidade obrigatória**: sem ator autenticado em `context.Context` (`identity.FromContext`), retorna `Allowed: false`, `MatchedBy: "unauthenticated"` e `ErrUnauthenticated`.
2. **Validação do Gate e habilidade**: `Gate == nil` ou `ability == ""` sempre negam acesso.
3. **Resolução dinâmica de papéis**: se `WithRoleResolver` estiver configurado, os papéis resolvidos para o `Scope` atual são mesclados em `evalActor.Roles` (sem duplicatas e sem mutar o ator original).
4. **Hooks `Before`**: executados em ordem; o primeiro que retornar `decided == true` encerra a avaliação com `MatchedBy: "before"`.
5. **Avaliação principal** (primeiro que casar):
   - Habilidade nomeada (`Gate.Define`) → `MatchedBy: "ability"`.
   - Política de recurso (`Gate.RegisterPolicy`) → `MatchedBy: "policy"`.
   - `RoleStore` / `ScopedStore`: em `ScopedStore`, calcula `EffectivePermissions(ctx, evalActor, scope)`; qualquer `Deny` explícito vence qualquer `Allow` (inclusive `"*"`), retornando `MatchedBy: "deny"`.
   - Nenhuma regra correspondente → `Allowed: false`, `MatchedBy: "default"`.
6. **Hooks `After`**: podem auditar ou sobrescrever o resultado final (`MatchedBy: "after"`).
7. **Auditoria**: se `WithAuditHook` estiver configurado, recebe o `Decision` final em todas as chamadas.

### Regras de segurança

- **Isolamento multi-tenant**: `MemoryRoleStore.EffectivePermissions` exige `tenant.Require(ctx)` e bloqueia atores cujo `TenantID` não coincide com o tenant ativo.
- **Proteção contra ciclos**: `DefineRoleDef` rejeita ciclos de herança com `ErrRoleCycle` antes de persistir a definição.
- **Papéis de sistema protegidos**: papéis marcados com `SystemRole: true` não podem ser alterados nem excluídos (`ErrSystemRoleProtected`).
- **Expiração automática**: atribuições (`AssignRole`) e concessões diretas (`GrantPermission`, `DenyPermission`) expiradas são ignoradas no cálculo de `EffectivePermissions`.
- **Wildcards seguros**: `MatchPermission` rejeita entradas vazias/espaço em branco e suporta `"*"`, `"<prefix>.*"` e `"<prefix>:*"`.

## Exemplos Completos de Código em Go

### Exemplo 1: RBAC escopado com herança, `Deny` explícito e auditoria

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
			fmt.Printf("audit actor=%s ability=%s allowed=%v by=%s reason=%s\n",
				d.ActorID, d.Ability, d.Allowed, d.MatchedBy, d.Reason)
		}),
	)

	ctx := tenant.WithContext(context.Background(), "acme")
	ctx = identity.WithContext(ctx, identity.Actor{ID: "u-1", TenantID: "acme"})
	ctx = authz.WithScope(ctx, authz.AccountScope("acc-9"))

	fmt.Println("read:", gate.Allows(ctx, "invoices.read", nil))     // true (herdado)
	fmt.Println("delete:", gate.Allows(ctx, "invoices.delete", nil)) // false (deny explícito)
}
```

### Exemplo 2: Catálogo de permissões e `Policy` por recurso

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
)

type Invoice struct {
	ID      string
	OwnerID string
}

func (Invoice) ResourceType() string { return "invoice" }

func main() {
	catalog := authz.NewPermissionCatalog()
	_ = catalog.Register(
		authz.PermissionMeta{Key: "invoice.read", Group: "billing", Label: "Ler faturas"},
		authz.PermissionMeta{Key: "invoice.update", Group: "billing", Label: "Editar faturas"},
	)

	if err := catalog.Validate("invoice.*"); err != nil {
		panic(err)
	}

	gate := authz.NewGate()
	gate.RegisterPolicy("invoice", authz.PolicyFunc(func(_ context.Context, actor identity.Actor, ability string, resource any) bool {
		inv, ok := resource.(Invoice)
		return ok && ability == "invoice.update" && inv.OwnerID == actor.ID
	}))

	ctx := identity.WithContext(context.Background(), identity.Actor{ID: "u-42", TenantID: "acme"})
	fmt.Println("dono:", gate.Allows(ctx, "invoice.update", Invoice{ID: "1", OwnerID: "u-42"}))
	fmt.Println("outro:", gate.Allows(ctx, "invoice.update", Invoice{ID: "1", OwnerID: "u-99"}))
}
```

## Referência Completa da API

### Erros sentinela

- `ErrUnauthenticated` — nenhum ator autenticado encontrado em `context.Context`.
- `ErrForbidden` — ator autenticado sem permissão para executar a ação.
- `ErrSystemRoleProtected` — tentativa de alterar ou excluir papel marcado com `SystemRole: true`.
- `ErrRoleCycle` — ciclo detectado no grafo de herança de papéis.
- `ErrInvalidRole` — nome ou definição de papel inválida.
- `ErrInvalidPermission` — chave de permissão inválida ou não registrada no catálogo.

### Tipos e interfaces principais

- `ScopeKind`: `ScopeGlobal` (`"global"`), `ScopeAccount` (`"account"`), `ScopeResource` (`"resource"`), `ScopeCustom` (`"custom"`).
- `Scope`: `{Kind ScopeKind, ID string}` com `Normalized()`, `IsGlobal()`, `String()`.
- `GlobalScope()`, `AccountScope(id)`, `ResourceScope(id)`, `CustomScope(id)`.
- `WithScope(ctx, scope)`, `ScopeFromContext(ctx) (Scope, bool)`.
- `WithScopeResolver(resolver func(*http.Request) (Scope, error)) func(http.Handler) http.Handler`.
- `Policy` (`Can(ctx, actor, ability, resource) bool`), `PolicyFunc`, `Resource` (`ResourceType() string`).
- `BeforeFunc`, `AfterFunc`, `AbilityFunc`, `AuditHookFunc`, `RoleResolverFunc`, `FeatureCheckerFunc`.
- `Decision`: `{Allowed, MatchedBy, Scope, Ability, Reason, ActorID, TenantID, EvaluatedAt}`.
- `GateOption`: `WithRoleStore(store)`, `WithAuditHook(fn)`, `WithRoleResolver(fn)`, `WithFeatureChecker(fn)`.
- `Gate`: `NewGate(opts...)`, `Before(fn)`, `After(fn)`, `Define(ability, fn)`, `RegisterPolicy(resourceType, policy)`, `Allows(ctx, ability, resource)`, `Denies(ctx, ability, resource)`, `HasFeature(ctx, feature)`, `Decide(ctx, ability, resource)`, `Authorize(ctx, ability, resource)`.
- `RoleDefinition`: `{Name, Description, Permissions, Inherits, SystemRole}`.
- `PermissionMeta`: `{Key, Group, Label, Description}`.
- `PermissionCatalog`: `NewPermissionCatalog()`, `Register(metas...)`, `List()`, `GroupByCategory()`, `Has(key)`, `Validate(perms...)`.
- `EffectiveSnapshot`: `{Roles, Allowed, Denied, Scope}`.
- `ScopedStore`: estende `RoleStore` com `DefineRoleDef`, `DeleteRole`, `AssignRole`, `RevokeRole`, `GrantPermission`, `DenyPermission`, `RevokeDirectPermission`, `EffectivePermissions`.
- `MatchPermission(granted, required string) bool`.

## Testes Offline

O módulo é 100% testável offline com `NewMemoryRoleStore()`, `NewPermissionCatalog()` e `httptest`:

```bash
cd core/authz && go test -race ./...
```

- Simule múltiplos tenants com `tenant.WithContext` e verifique que `EffectivePermissions` nunca cruza dados entre tenants.
- Teste `WithAuditHook` capturando decisões em um slice protegido por mutex para validar `MatchedBy` (`unauthenticated`, `before`, `ability`, `policy`, `deny`, `role_store`, `after`, `default`).
- Verifique concorrência com `-race` registrando políticas e avaliando `Decide` em goroutines paralelas.
