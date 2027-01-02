# Módulo `modules/accounts`

O módulo `github.com/promovaweb/go-sdk/modules/accounts` implementa gestão multi-tenant de contas (workspaces/organizações), membros com papéis por conta e convites com expiração, com isolamento estrito por tenant (`fail-closed`).

## Visão Geral e Casos de Uso

Escolha `modules/accounts` quando sua aplicação precisar de:

- **Espaços de trabalho por cliente**: contas com nome, slug único dentro do tenant e lista de membros.
- **Controle de papéis por conta**: distinção clara entre `RoleOwner`, `RoleAdmin`, `RoleMember` e `RoleViewer`.
- **Proteção contra contas órfãs**: garantia atômica de que o último `RoleOwner` não pode ser removido nem rebaixado (`ErrLastOwner`).
- **Onboarding por convites**: envio, aceitação com checagem de expiração e revogação de convites pendentes.
- **Persistência plugável**: `NewMemoryStore()` para testes rápidos offline e `NewSQLStore(db)` com migrations embarcadas (`Migrations() fs.FS`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/accounts
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/accounts`
- **Go:** `1.27+`
- **Dependências internas:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` chamam `tenant.Require(ctx)`. Sem tenant válido no contexto, falham imediatamente com `tenant.ErrMissingTenant`.
- **Derivação opcional de ator**: quando `OwnerUserID`, `InvitedBy` ou `userID` (em `AcceptInvitation`) são omitidos, o serviço tenta obter o ID do ator autenticado via `identity.FromContext(ctx)`.
- **Proteção atômica do último owner**: `RemoveMember` e `UpdateMemberRole` retornam `ErrLastOwner` se a operação deixaria a conta sem nenhum membro com papel `RoleOwner`.
- **Ciclo de vida de convites**: `AcceptInvitation` valida existência no tenant, uso prévio (`ErrInvitationAccepted`) e expiração (`ErrInvitationExpired`). `RevokeInvitation` remove convites pendentes.
- **Cópias defensivas**: `Account.Clone()` e `Invitation.Clone()` isolam metadados para uso concorrente seguro.
- **SQL parametrizado**: `SQLStore` utiliza placeholders `?` por padrão e suporta `$1, $2, ...` via `WithPostgresPlaceholders()`.

## Exemplos Completos de Código

### 1. Setup básico e criação de conta

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/accounts"
)

func main() {
	svc := accounts.NewService(
		accounts.NewMemoryStore(),
		accounts.WithInvitationTTL(48*time.Hour),
	)

	ctx := tenant.MustWithTenant(context.Background(), "acme")

	acc, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{
		Name:        "Produto",
		OwnerUserID: "usr_1",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(acc.ID, acc.Name)
}
```

### 2. Fluxo completo de convite, aceitação e papéis

```go
inv, err := svc.Invite(ctx, accounts.InviteInput{
	AccountID: acc.ID,
	Email:     "maria@acme.com",
	Role:      accounts.RoleMember,
	InvitedBy: "usr_1",
})
if err != nil {
	return err
}

// Aceita o convite e adiciona maria como membro da conta
member, err := svc.AcceptInvitation(ctx, inv.ID, "usr_2")
if err != nil {
	return err
}

// Promove membro a administrador
_, err = svc.UpdateMemberRole(ctx, acc.ID, member.UserID, accounts.RoleAdmin)
if err != nil {
	return err
}
```

### 3. Integração com `modules/users` e `core/identity`

```go
import (
	"context"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/accounts"
	"github.com/promovaweb/go-sdk/modules/users"
)

func createAccountForUser(ctx context.Context, userSvc *users.Service, accSvc *accounts.Service, userID, name string) (accounts.Account, error) {
	u, err := userSvc.Get(ctx, userID)
	if err != nil {
		return accounts.Account{}, err
	}

	// Deriva OwnerUserID automaticamente do ator no contexto
	actorCtx := identity.WithActor(ctx, u.ToActor())
	return accSvc.CreateAccount(actorCtx, accounts.CreateAccountInput{
		Name: name,
	})
}
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/accounts"
)

func setupAccountsSQL(ctx context.Context, sqlDB *sql.DB) (*accounts.Service, error) {
	migrator := db.NewMigrator(sqlDB, accounts.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := accounts.NewSQLStore(sqlDB, accounts.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return accounts.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules accounts --format laravel
```

## Referência Completa da API

- **Tipos e papéis:**
  - `Role`: `RoleOwner`, `RoleAdmin`, `RoleMember`, `RoleViewer`.
  - `Account`: entidade da conta com `Clone()`.
  - `Member`: vínculo de usuário à conta com papel (`Role`).
  - `Invitation`: convite pendente/aceito com expiração e `Clone()`.
  - `CreateAccountInput` e `InviteInput`: structs de entrada do serviço.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`.
- **Opções `Option` (Service):**
  - `WithInvitationTTL(ttl time.Duration)`: define o prazo padrão de validade dos convites.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`: usa placeholders `$1, $2, ...` para PostgreSQL.
- **Operações principais do `Service`:**
  - `CreateAccount(ctx, input)`
  - `Invite(ctx, input)`
  - `AcceptInvitation(ctx, invitationID, userID)`
  - `RevokeInvitation(ctx, invitationID)`
  - `UpdateMemberRole(ctx, accountID, userID, role)`
  - `RemoveMember(ctx, accountID, userID)`
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna o sistema de arquivos embutido com as migrations SQL.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.
  - `ErrLastOwner`: tentativa de remover ou rebaixar o último owner da conta.
  - `ErrInvitationAccepted`: tentativa de aceitar convite já utilizado.
  - `ErrInvitationExpired`: tentativa de aceitar convite expirado.

## Testes Offline

```bash
cd modules/accounts && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/accounts/README.md)
- [Código-fonte](../../modules/accounts/)
