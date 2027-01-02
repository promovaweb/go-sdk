# `core/sharelinks`: Links Públicos Assinados e Controlados em Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/sharelinks.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/sharelinks)

O pacote `sharelinks` (`github.com/promovaweb/go-sdk/core/sharelinks`) implementa links públicos compartilháveis com escopo explícito, senha opcional, limite máximo de visualizações, expiração, revogação imediata e auditoria de acessos para aplicações multi-tenant em Go, construído sobre `core/tenant`, `core/identity` e `runtime/events`.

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
go get github.com/promovaweb/go-sdk/core/sharelinks
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/sharelinks`
- **Pacote Go:** `sharelinks`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** apenas módulos internos do `go-sdk` (`core/identity`, `core/tenant`, `runtime/events`). Zero dependências externas e zero CGO.

---

## Casos de Uso

Ideal para compartilhar recursos sem exigir login prévio do destinatário, mantendo controle total de acesso e trilha de auditoria:

- Propostas comerciais (`modules/crm`) com escopo `read` ou `accept`.
- Faturas e comprovantes (`modules/billing`) com escopo `read` ou `download`.
- Relatórios executivos (`infra/reports`) protegidos por senha e limite de visualizações.
- Pedidos (`modules/commerce`) e formulários externos (`modules/forms`).

---

## Arquitetura e Segurança

1. **Token Opaco e Hash SHA-256:**
   - Na criação (`Create`), um token aleatório de 32 bytes (codificado em `base64.RawURLEncoding`) é devolvido ao chamador **uma única vez**.
   - Apenas o hash SHA-256 hexadecimal (`TokenHash`) é armazenado no banco de dados.
   - A comparação durante a resolução pública usa `crypto/subtle.ConstantTimeCompare`.
2. **Proteção por Senha Opcional:**
   - Quando informada em `CreateInput.Password`, a senha é salva como hash SHA-256 salted (`<salt_hex>:<hash_hex>`).
   - A validação em `Resolve` compara o digest em tempo constante.
3. **Escopos Suportados (`Scope`):**
   - `ScopeRead` (`"read"`): visualização somente leitura.
   - `ScopeComment` (`"comment"`): permissão para comentar.
   - `ScopeAccept` (`"accept"`): aprovação ou aceite formal.
   - `ScopeDownload` (`"download"`): download de arquivos.
4. **Isolamento Multi-Tenant *Fail-Closed*:**
   - Operações administrativas (`Create`, `Revoke`, `ListByResource`, `ListAccessLogs`, `PruneExpired`) exigem tenant válido via `tenant.Require(ctx)`.
   - Sem tenant no contexto, retornam `tenant.ErrMissingTenant` antes de consultar o `Store`.
   - `Resolve` é público (não exige tenant no contexto), pois o acesso é autenticado pelo próprio token opaco.
5. **Auditoria e Eventos:**
   - Cada tentativa de acesso (permitida ou negada) grava um `AccessLog` com `IP`, `UserAgent`, `Allowed`, `Reason` e `AccessedAt`.
   - Quando um `events.Bus` é configurado via `WithEventBus(bus)`, o serviço publica o evento `sharelinks.accessed`.

---

## Erros Sentinela

| Erro | Quando ocorre |
| --- | --- |
| `ErrNotFound` | Token ou ID inexistente (ou pertencente a outro tenant em operações administrativas). |
| `ErrRevoked` | Link já foi revogado via `Revoke`. |
| `ErrExpired` | Data atual ultrapassou `ExpiresAt`. |
| `ErrMaxViewsReached` | `MaxViews > 0` e `ViewCount >= MaxViews`. |
| `ErrPasswordRequired` | Link protegido por senha, mas `ResolveInput.Password` veio vazio. |
| `ErrInvalidPassword` | Senha fornecida não corresponde ao hash armazenado. |
| `ErrScopeMismatch` | Escopo do link não atende ao `requiredScope` do middleware HTTP. |
| `ErrInvalidInput` | Campos obrigatórios ausentes, escopo inválido ou `MaxViews < 0`. |
| `ErrNilDB` | `NewSQLStore` recebeu uma conexão `*sql.DB` nula. |

---

## Exemplos de Uso

### 1. Criar e Resolver um Link com Senha e Limite de Visualizações

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/sharelinks"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := sharelinks.NewService(sharelinks.NewMemoryStore())

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{ID: "user_42", Kind: identity.KindUser})

	exp := time.Now().UTC().Add(48 * time.Hour)
	link, token, err := svc.Create(ctx, sharelinks.CreateInput{
		ResourceType: "proposal",
		ResourceID:   "prop_1024",
		Scope:        sharelinks.ScopeAccept,
		Password:     "cliente-2027",
		MaxViews:     5,
		ExpiresAt:    &exp,
		Metadata:     map[string]string{"canal": "whatsapp"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("ID:", link.ID, "Token exibido uma vez:", token)

	resolved, err := svc.Resolve(context.Background(), token, sharelinks.ResolveInput{
		Password:  "cliente-2027",
		IP:        "203.0.113.10",
		UserAgent: "Mozilla/5.0",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Acesso permitido! Visualizações: %d/%d\n", resolved.ViewCount, resolved.MaxViews)
}
```

### 2. Middleware HTTP `RequireShareLink`

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/core/sharelinks"
)

func buildHandler(svc *sharelinks.Service) http.Handler {
	endpoint := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		link, ok := sharelinks.ShareLinkFromContext(r.Context())
		if !ok {
			http.Error(w, "link ausente no contexto", http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "recurso=%s/%s escopo=%s\n", link.ResourceType, link.ResourceID, link.Scope)
	})

	// Por padrão extrai o token da query string (?token=...).
	// Para links protegidos por senha, envie o header X-Share-Password.
	return sharelinks.RequireShareLink(svc, sharelinks.ScopeRead, nil)(endpoint)
}
```

### 3. Persistência com `SQLStore` (SQLite, MySQL ou PostgreSQL)

```go
package main

import (
	"context"
	"database/sql"
	"io/fs"

	"github.com/promovaweb/go-sdk/core/sharelinks"
)

func setupStore(ctx context.Context, db *sql.DB, postgres bool) (*sharelinks.SQLStore, error) {
	// Aplique a migration embutida antes de usar o store.
	sqlBytes, err := fs.ReadFile(sharelinks.Migrations(), "0001_create_sharelinks_tables.sql")
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, string(sqlBytes)); err != nil {
		return nil, err
	}

	var opts []sharelinks.SQLStoreOption
	if postgres {
		opts = append(opts, sharelinks.WithPostgresPlaceholders())
	}
	return sharelinks.NewSQLStore(db, opts...)
}
```

---

## Migrations SQL

A função `sharelinks.Migrations() fs.FS` expõe o arquivo `0001_create_sharelinks_tables.sql`, que cria:

- `share_links`: armazena `id`, `tenant_id NOT NULL`, `token_hash UNIQUE`, `resource_type`, `resource_id`, `scope`, `password_hash`, `max_views`, `view_count`, `expires_at`, `revoked_at`, `created_by`, `metadata_json` e `created_at`, com índices compostos por `(tenant_id, resource_type, resource_id, created_at)` e `(tenant_id, expires_at)`.
- `share_link_access_logs`: armazena `id`, `tenant_id NOT NULL`, `link_id`, `ip`, `user_agent`, `allowed`, `reason` e `accessed_at`, com índice composto por `(tenant_id, link_id, accessed_at)`.

---

## Testes Offline

O módulo foi validado 100% offline com detector de condições de corrida (`-race`):

```bash
go test -race -v ./...
```

A suíte cobre criação e resolução, proteção por senha (ausente, inválida e correta), limite `MaxViews` sob concorrência, expiração, revogação, `PruneExpired`, logs de acesso, isolamento multi-tenant *fail-closed*, middleware HTTP `RequireShareLink`, leitura de `Migrations() fs.FS` e validação de `NewSQLStore(nil)`.

---

## Licença

Distribuído sob a licença [MIT](../../LICENSE).
