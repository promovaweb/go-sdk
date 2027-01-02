# `core/authz`: Permissões, Papéis com Escopo, Policies e Gates

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/authz.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/authz)

O módulo `core/authz` fornece primitivas de autorização *fail-closed* para Go: correspondência de permissões com wildcards, RBAC isolado por tenant com escopos polimórficos (`global`, `account`, `resource`, `custom`), herança de papéis com detecção de ciclos, proteção de `SystemRole`, permissões diretas com `Allow` e `Deny` explícito (onde `Deny` sempre vence qualquer `Allow`, inclusive `*`), expiração temporal, catálogo de permissões, `Gate` explicável com auditoria e middlewares `net/http`.

Ele é construído apenas com a biblioteca padrão do Go além dos módulos `core/identity` e `core/tenant` do `go-sdk`, sem dependências externas adicionais.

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

## Escopo Polimórfico, Herança, Expiração e Deny Explícito

O `MemoryRoleStore` implementa tanto `RoleStore` quanto `ScopedStore`, permitindo definir papéis com herança (`RoleDefinition`), atribuir papéis ou permissões diretas em escopos específicos (`ScopeGlobal`, `ScopeAccount`, `ScopeResource`, `ScopeCustom`) com expiração opcional (`ExpiresAt`) e aplicar negações explícitas.

**Regra de ouro:** um `DenyPermission` aplicável ao escopo sempre vence qualquer `Allow`, inclusive `*`.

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

---

## Gate Explicável, Auditoria e Integração com Contas e Billing

O `Gate` centraliza decisões de autorização e oferece `Decide`, que devolve uma struct `Decision` explicável (`Allowed`, `MatchedBy`, `Scope`, `Ability`, `Reason`, `ActorID`, `TenantID`, `EvaluatedAt`).

Opções disponíveis em `NewGate`:

- `WithRoleStore(store)`: fallback RBAC (com suporte automático a `ScopedStore` e `Deny` explícito).
- `WithAuditHook(fn)`: recebe toda `Decision` avaliada para trilha de auditoria.
- `WithRoleResolver(fn)`: resolve papéis dinâmicos por ator e escopo (ex.: membros em `modules/accounts`).
- `WithFeatureChecker(fn)`: verifica entitlements/features do plano (ex.: integração com `modules/billing`).

```go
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

decision := gate.Decide(ctx, "invoices.write", nil)
fmt.Println("Permitido:", decision.Allowed, "Motivo:", decision.Reason)
```

---

## Catálogo de Permissões

Use `PermissionCatalog` para registrar metadados de permissões, agrupar por categoria para interfaces administrativas e validar conjuntos de permissões (incluindo wildcards).

```go
cat := authz.NewPermissionCatalog()
_ = cat.Register(
	authz.PermissionMeta{Key: "invoices.read", Group: "billing", Label: "Ler faturas"},
	authz.PermissionMeta{Key: "invoices.write", Group: "billing", Label: "Editar faturas"},
)
if err := cat.Validate("invoices.*"); err != nil {
	log.Fatal(err)
}
```

---

## Middlewares `net/http`

Os middlewares inspecionam o ator em `r.Context()` e respondem `401 Unauthorized` quando o chamador é anônimo ou ausente, e `403 Forbidden` quando a autorização ou feature falha.

- `WithScopeResolver(resolver)`: resolve o `Scope` da requisição HTTP e injeta no contexto via `WithScope`.
- `RequireAbility(gate, ability)`: autoriza usando `gate.Authorize`.
- `RequireFeatureAndAbility(gate, feature, ability)`: exige feature ativa (`gate.HasFeature`) e ability autorizada (`gate.Authorize`).
- `RequirePermission(store, perm)`: verifica permissão no `RoleStore` para o tenant e escopo ativos.
- `RequireRole(roles...)`: exige ao menos um dos papéis informados em `actor.Roles`.

---

## Licença

MIT.
