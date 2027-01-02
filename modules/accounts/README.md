# `modules/accounts`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/accounts.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/accounts)

O módulo `accounts` fornece gerenciamento multi-tenant de contas (accounts), membros com papéis por conta e convites com expiração, com isolamento estrito por tenant (`fail-closed`).

Todas as operações do `Service` exigem um tenant válido no `context.Context` via `tenant.FromContext` / `tenant.Require`, retornando `tenant.ErrMissingTenant` quando ausente. O `MemoryStore` incluído permite testes 100% offline com segurança para concorrência.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/accounts
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/accounts`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`.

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

## Exemplo Completo

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/accounts"
)

func main() {
	svc := accounts.NewService(
		accounts.NewMemoryStore(),
		accounts.WithInvitationTTL(48*time.Hour),
	)

	// Propaga tenant (obrigatório) e ator autenticado (opcional para OwnerUserID/InvitedBy).
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:       "usr_ana",
		Type:     identity.TypeUser,
		TenantID: "acme",
	})

	acc, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{
		Name: "Engenharia",
		Slug: "engenharia",
	})
	if err != nil {
		log.Fatal(err)
	}

	inv, err := svc.Invite(ctx, accounts.InviteInput{
		AccountID: acc.ID,
		Email:     "bruno@acme.com",
		Role:      accounts.RoleAdmin,
	})
	if err != nil {
		log.Fatal(err)
	}

	member, err := svc.AcceptInvitation(ctx, inv.ID, "usr_bruno")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Conta %s (%s) | Novo membro: %s (%s)\n", acc.Name, acc.Slug, member.UserID, member.Role)
}
```

---

## Referência da API

### Papéis (`Role`)

- `RoleOwner` (`"owner"`): controle administrativo total da conta.
- `RoleAdmin` (`"admin"`): gerencia configurações, membros e convites.
- `RoleMember` (`"member"`): membro participante padrão.
- `RoleViewer` (`"viewer"`): acesso somente leitura.
- `(r Role) Valid() bool`: verifica se o papel é suportado.
- `(r Role) String() string`: retorna a representação textual do papel.

### Estruturas de Domínio

- `Account`: `ID`, `TenantID`, `Name`, `Slug`, `Metadata map[string]string`, `CreatedAt`, `UpdatedAt`. Possui `Clone() Account`.
- `Member`: `AccountID`, `UserID`, `Role`, `JoinedAt`.
- `Invitation`: `ID`, `TenantID`, `AccountID`, `Email`, `Role`, `InvitedBy`, `ExpiresAt`, `AcceptedAt *time.Time`, `CreatedAt`. Possui `Clone()`, `IsExpired(now)` e `IsAccepted()`.
- `CreateAccountInput`: `Name`, `Slug`, `OwnerUserID`, `Metadata`.
- `UpdateAccountInput`: `Name`, `Slug`, `Metadata`.
- `InviteInput`: `AccountID`, `Email`, `Role`, `InvitedBy`, `TTL`.

### Persistência (`Store`, `MemoryStore` e `SQLStore`)

- `Store`: interface de persistência isolada por `tenantID` para contas, membros e convites.
- `NewMemoryStore() *MemoryStore`: implementação em memória thread-safe (`sync.RWMutex`) com cópias defensivas e isolamento por `TenantID`.
- `NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`: implementação SQL padrão (`database/sql` puro, zero CGO) compatível com PostgreSQL (`WithPostgresPlaceholders()`) e SQLite.

## Migrations SQL & SQLStore

O módulo embute suas migrations SQL padrão compatíveis com PostgreSQL e SQLite via `embed.FS`, prontas para uso com `infra/db.Migrator`:

```go
migrator := db.NewMigrator(sqlDB, accounts.Migrations())
if err := migrator.Up(ctx); err != nil {
	log.Fatal(err)
}

store, err := accounts.NewSQLStore(sqlDB, accounts.WithPostgresPlaceholders())
if err != nil {
	log.Fatal(err)
}
svc := accounts.NewService(store)
```

- `Migrations() fs.FS`: retorna os arquivos SQL embutidos (`0001_create_accounts_tables.sql` com tabelas `accounts`, `account_members` e `account_invitations`).
- `WithPostgresPlaceholders()`: reescreve placeholders `?` para `$1, $2, ...` em PostgreSQL.
- `ErrNilDB`: retornado por `NewSQLStore` quando `db == nil`.

### Serviço (`Service`)

- `NewService(store Store, opts ...Option) *Service`: cria o serviço (usa `MemoryStore` se `store == nil`).
- Opções: `WithClock(fn)`, `WithIDGenerator(fn)`, `WithInvitationTTL(ttl)`.
- `CreateAccount(ctx, input) (Account, error)`: cria conta no tenant atual; se `OwnerUserID` estiver vazio, usa o ator autenticado em `identity.FromContext(ctx)`.
- `GetAccount(ctx, accountID) (Account, error)`: busca conta por ID no tenant atual.
- `ListAccounts(ctx) ([]Account, error)`: lista contas do tenant atual.
- `UpdateAccount(ctx, accountID, input) (Account, error)`: atualiza nome, slug e/ou metadados da conta, mantendo unicidade de slug no tenant.
- `DeleteAccount(ctx, accountID) error`: remove a conta, seus membros e convites no tenant atual.
- `AddMember(ctx, accountID, userID, role) (Member, error)`: adiciona membro com papel validado.
- `UpdateMemberRole(ctx, accountID, userID, role) (Member, error)`: altera papel do membro (retorna `ErrLastOwner` ao rebaixar o último `owner`).
- `RemoveMember(ctx, accountID, userID) error`: remove membro (retorna `ErrLastOwner` ao remover o último `owner`).
- `ListMembers(ctx, accountID) ([]Member, error)`: lista membros da conta.
- `ListUserAccounts(ctx, userID) ([]Account, error)`: lista contas do tenant atual às quais o usuário pertence.
- `Invite(ctx, input) (Invitation, error)`: cria convite com expiração; se `InvitedBy` estiver vazio, usa `identity.FromContext(ctx)`.
- `AcceptInvitation(ctx, invitationID, userID) (Member, error)`: valida expiração e aceitação, adiciona o usuário à conta e marca o convite como aceito.
- `RevokeInvitation(ctx, invitationID) error`: revoga (remove) um convite pendente.

### Erros Sentinela

- `tenant.ErrMissingTenant`: retornado quando o contexto não possui tenant válido.
- `ErrAccountNotFound`, `ErrAccountExists`, `ErrInvalidAccount`.
- `ErrInvalidRole`, `ErrMemberNotFound`, `ErrMemberExists`, `ErrLastOwner`.
- `ErrInvitationNotFound`, `ErrInvitationExpired`, `ErrInvitationAccepted`, `ErrInvalidInvitation`.

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todas as operações de `Service` exigem um tenant válido no `context.Context`
via `tenant.Require(ctx)`. Contas, membros e convites ficam estritamente
isolados por `tenantID`.

### Proteção do Último `owner`

Ao tentar remover ou rebaixar o único membro com `RoleOwner` de uma conta, o
serviço bloqueia a operação e retorna `ErrLastOwner`, evitando contas órfãs.

### Convites com Expiração

`Invite` define `ExpiresAt` com base em `InvitationTTL` (configurável via
`WithInvitationTTL`). `AcceptInvitation` rejeita convites expirados ou já
aceitos com `ErrInvitationExpired` e `ErrInvitationAccepted`.

---

## Testes Offline

```bash
cd modules/accounts && go vet ./... && go test -race -v ./...
```

---

## Exportação Laravel

```bash
gosdk migrations export --modules accounts --format laravel
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

