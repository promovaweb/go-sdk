# `core/authz`: Permissões, Papéis com Escopo, Policies e Gates

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/authz.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/authz)

O módulo `core/authz` fornece primitivas de autorização *fail-closed* para Go: correspondência de permissões com wildcards, RBAC isolado por tenant com escopos polimórficos (`global`, `account`, `resource`, `custom`), herança de papéis com detecção de ciclos, proteção de `SystemRole`, permissões diretas com `Allow` e `Deny` explícito (onde `Deny` sempre vence qualquer `Allow`, inclusive `*`), expiração temporal, catálogo de permissões, `Gate` explicável com auditoria e middlewares `net/http`.

Ele é construído apenas com a biblioteca padrão do Go além dos módulos `core/identity` e `core/tenant` do `go-sdk`, sem dependências externas adicionais.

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/authz
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/authz`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant` (mais biblioteca padrão do Go).

---

## Arquitetura e Segurança

O modelo de decisão do `core/authz` segue postura **fail-closed**: qualquer ausência de ator, tenant, escopo ou regra aplicável resulta em negação.

- **Isolamento por tenant:** todas as consultas ao `RoleStore` e `ScopedStore` exigem `tenant.FromContext(ctx)`.
- **Precedência de `Deny`:** uma negação explícita (`DenyPermission`) aplicável ao escopo vence qualquer `Allow`, inclusive wildcard global `*`.
- **Detecção de ciclos:** `DefineRoleDef` e a resolução de herança impedem ciclos entre papéis (`ErrRoleCycle`).
- **Proteção de papéis de sistema:** papéis marcados com `SystemRole: true` não podem ser removidos nem sobrescritos acidentalmente (`ErrSystemRoleProtected`).
- **Auditoria completa:** o hook `WithAuditHook` recebe toda `Decision` avaliada, com ator, tenant, escopo, ability, motivo e timestamp.
- **Ordem de avaliação no `Gate.Decide`:** `Before` hooks → ability registrada via `Define` → `Policy` registrada para `Resource.ResourceType()` → `RoleStore` / `ScopedStore` (com `RoleResolver` opcional) → `After` hooks → `AuditHook`.

---

## Exemplos de Uso

### 1. Escopo Polimórfico, Herança, Expiração e Deny Explícito

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	store := authz.NewMemoryRoleStore()

	_ = store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "viewer",
		Description: "Leitura de faturas e relatórios",
		Permissions: []string{"invoices.read", "reports.read"},
	})
	_ = store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "editor",
		Description: "Edição de faturas herdando viewer",
		Permissions: []string{"invoices.write"},
		Inherits:    []string{"viewer"},
	})

	exp := time.Now().Add(24 * time.Hour)
	_ = store.AssignRole("acme", "usr_01", "editor", authz.AccountScope("acc_1"), &exp)
	_ = store.DenyPermission("acme", "usr_01", "reports.read", authz.AccountScope("acc_1"), nil)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = authz.WithScope(ctx, authz.AccountScope("acc_1"))

	actor := identity.Actor{ID: "usr_01", Type: identity.TypeUser}
	snap, err := store.EffectivePermissions(ctx, actor, authz.AccountScope("acc_1"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Papéis:", snap.Roles)
	fmt.Println("Permitidas:", snap.Allowed)
	fmt.Println("Negadas:", snap.Denied)
}
```

### 2. Gate Explicável, Auditoria, Policy e Features

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
)

func main() {
	store := authz.NewMemoryRoleStore()
	gate := authz.NewGate(
		authz.WithRoleStore(store),
		authz.WithAuditHook(func(_ context.Context, d authz.Decision) {
			fmt.Printf("[audit] actor=%s ability=%s allowed=%v by=%s reason=%s\n",
				d.ActorID, d.Ability, d.Allowed, d.MatchedBy, d.Reason)
		}),
		authz.WithRoleResolver(func(_ context.Context, actor identity.Actor, scope authz.Scope) ([]string, error) {
			return []string{"editor"}, nil
		}),
		authz.WithFeatureChecker(func(_ context.Context, feature string) (bool, error) {
			return feature == "invoicing", nil
		}),
	)

	gate.RegisterPolicy("invoice", authz.PolicyFunc(func(_ context.Context, actor identity.Actor, ability string, _ any) bool {
		return actor.ID != "" && ability == "invoices.write"
	}))

	ctx := identity.WithActor(context.Background(), identity.Actor{ID: "usr_01", Type: identity.TypeUser})
	decision := gate.Decide(ctx, "invoices.write", nil)
	fmt.Println("Permitido:", decision.Allowed, "Motivo:", decision.Reason)
}
```

### 3. Catálogo de Permissões e Middleware HTTP

```go
cat := authz.NewPermissionCatalog()
_ = cat.Register(
	authz.PermissionMeta{Key: "invoices.read", Group: "billing", Label: "Ler faturas"},
	authz.PermissionMeta{Key: "invoices.write", Group: "billing", Label: "Editar faturas"},
)
if err := cat.Validate("invoices.*"); err != nil {
	log.Fatal(err)
}

mux := http.NewServeMux()
mux.Handle("/api/invoices",
	authz.RequireFeatureAndAbility(gate, "invoicing", "invoices.read")(invoicesHandler),
)
```

---

## Referência Completa da API

### Gate, Policies e Hooks

| Símbolo | Descrição |
| --- | --- |
| `Policy` / `PolicyFunc` | Interface `Can(ctx, actor, ability, resource) bool` e adaptador funcional |
| `Resource` | Interface `ResourceType() string` para roteamento de policy |
| `BeforeFunc` / `AfterFunc` | Hooks executados antes e depois da decisão do gate |
| `AbilityFunc` | Callback registrado via `gate.Define(ability, fn)` |
| `Decision` | Struct explicável: `Allowed`, `MatchedBy`, `Scope`, `Ability`, `Reason`, `ActorID`, `TenantID`, `EvaluatedAt` |
| `AuditHookFunc` | Recebe toda `Decision` avaliada |
| `RoleResolverFunc` | Resolve papéis dinâmicos por ator e escopo |
| `FeatureCheckerFunc` | Verifica entitlements/features do plano |
| `NewGate(opts ...GateOption)` | Cria o `Gate` com `WithRoleStore`, `WithAuditHook`, `WithRoleResolver`, `WithFeatureChecker` |
| `Allows` / `Denies` / `Decide` / `Authorize` / `HasFeature` | Métodos de avaliação no `*Gate` |

### RBAC, Escopos e Permissões

- **`MatchPermission(granted, required string) bool`**: avalia correspondência exata e com wildcards (`*`, `invoices.*`).
- **`RoleStore`**: interface base (`PermissionsForActor`, `HasPermission`).
- **`MemoryRoleStore`**: implementação thread-safe em memória com `NewMemoryRoleStore()`, `DefineRole`, `DefineRoleDef`, `AssignRole`, `DenyPermission`, `EffectivePermissions`.
- **`Scope`**: escopo polimórfico com `ScopeGlobal`, `ScopeAccount`, `ScopeResource`, `ScopeCustom`, `WithScope`, `AccountScope(...)`.
- **`PermissionCatalog`**: registro e validação de metadados `PermissionMeta` (`Key`, `Group`, `Label`, `Description`).

### Middlewares `net/http`

- **`RequireAbility(gate, ability)`**: responde `401` sem ator e `403` quando `gate.Authorize` falha.
- **`RequirePermission(store, perm)`**: verifica permissão no `RoleStore` para tenant e escopo ativos.
- **`RequireRole(roles...)`**: exige ao menos um papel em `actor.Roles`.
- **`RequireFeatureAndAbility(gate, feature, ability)`**: exige feature ativa (`HasFeature`) e ability autorizada (`Authorize`).

### Erros Sentinela

- `ErrUnauthenticated`: ator ausente ou anônimo no contexto.
- `ErrForbidden`: permissão ou policy negou o acesso.
- `ErrSystemRoleProtected`: tentativa de alterar/remover papel marcado com `SystemRole`.
- `ErrRoleCycle`: ciclo detectado na herança entre papéis.
- `ErrInvalidRole`: definição de papel inválida (ex.: nome vazio).
- `ErrInvalidPermission`: chave de permissão inválida ou desconhecida no catálogo.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`. O armazenamento padrão é em memória (`MemoryRoleStore`), com interfaces (`RoleStore` / `ScopedStore`) para integração com bancos relacionais ou módulos de domínio.

---

## Testes Offline

```bash
cd core/authz && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

Distribuído sob a licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
