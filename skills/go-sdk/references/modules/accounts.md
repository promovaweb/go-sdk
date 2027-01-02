# Referência: `modules/accounts`

Gestão multi-tenant de contas (workspaces/organizações), membros com papéis por conta, proteção do último `RoleOwner` e convites com expiração, em modo fail-closed.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/accounts
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/accounts`
- **Dependências internas:** `core/tenant`

## Quando usar e integrações

Use para aplicações B2B ou colaborativas onde um usuário pode pertencer a várias contas com papéis diferentes dentro do mesmo tenant.

- **`modules/users`**: gerencie o cadastro e status do usuário; vincule `user.ID` em `accounts` via `AddMember` ou `Invite`.
- **`core/tenant`**: propague o tenant ativo no contexto antes de qualquer chamada.
- **`infra/db`**: aplique `accounts.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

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
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	svc := accounts.NewService(
		accounts.NewMemoryStore(),
		accounts.WithClock(func() time.Time { return now }),
	)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	acc, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{
		Name:        "Engenharia",
		OwnerUserID: "usr_1",
	})
	if err != nil {
		log.Fatal(err)
	}

	inv, err := svc.Invite(ctx, accounts.InviteInput{
		AccountID: acc.ID,
		Email:     "dev@acme.com",
		Role:      accounts.RoleMember,
		InvitedBy: "usr_1",
		ExpiresAt: now.Add(48 * time.Hour),
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(acc.ID, inv.ID)
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` com `WithClock(fn func() time.Time)` para testes determinísticos de expiração.
- **`Role`:** `RoleOwner` (`owner`), `RoleAdmin` (`admin`), `RoleMember` (`member`), `RoleViewer` (`viewer`), com `Valid()` e `String()`.
- **Tipos:** `Account` (`ID`, `TenantID`, `Name`, `Slug`, `Metadata`, `CreatedAt`, `UpdatedAt`, `Clone()`), `Member` (`AccountID`, `UserID`, `Role`, `JoinedAt`), `Invitation` (`ID`, `TenantID`, `AccountID`, `Email`, `Role`, `InvitedBy`, `ExpiresAt`, `AcceptedAt`, `CreatedAt`, `Clone()`, `IsExpired(now)`, `IsAccepted()`).
- **Contas:** `CreateAccount`, `GetAccount`, `ListAccounts`, `UpdateAccount`, `DeleteAccount`.
- **Membros:** `AddMember`, `UpdateMemberRole`, `RemoveMember`, `ListMembers`, `ListUserAccounts`.
- **Convites:** `Invite`, `AcceptInvitation`, `RevokeInvitation`.
- **Armazenamento:** `NewMemoryStore()` (thread-safe, isolado por `TenantID`) e `NewSQLStore(db, opts...)`.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `accounts.ErrAccountNotFound`, `accounts.ErrAccountExists`, `accounts.ErrInvalidAccount`
- `accounts.ErrInvalidRole`
- `accounts.ErrMemberNotFound`, `accounts.ErrMemberExists`, `accounts.ErrLastOwner`
- `accounts.ErrInvitationNotFound`, `accounts.ErrInvitationExpired`, `accounts.ErrInvitationAccepted`, `accounts.ErrInvalidInvitation`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, accounts.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := accounts.NewSQLStore(sqlDB)
if err != nil {
	return err
}
svc := accounts.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules accounts --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/accounts/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/accounts.md`
