# Referência: `modules/users`

Gestão multi-tenant de usuários com ciclo de vida de status (`active`, `invited`, `suspended`), unicidade de e-mail por tenant, normalização automática, papéis e conversão para `identity.Actor`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/users
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/users`
- **Dependências internas:** `core/identity`, `core/tenant`

## Quando usar e integrações

Use para manter o diretório de usuários isolado por tenant e propagar o ator autenticado em todo o SDK.

- **`core/identity`**: converta com `u.ToActor()` e injete no contexto com `identity.WithActor(ctx, u.ToActor())`.
- **`modules/accounts`**: associe `u.ID` como membro ou proprietário de contas.
- **`infra/db`**: aplique `users.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/users"
)

func main() {
	svc := users.NewService(users.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	u, err := svc.Create(ctx, users.User{
		Email: "Ana@Acme.com ",
		Name:  "Ana Silva",
		Roles: []string{"admin"},
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx = identity.WithActor(ctx, u.ToActor())
	found, err := svc.GetByEmail(ctx, "ana@acme.com")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(found.ID, found.Email, found.Status)
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` com `WithClock`, `WithIDGenerator` e `WithDefaultStatus`.
- **`Status`:** `StatusActive` (`active`), `StatusInvited` (`invited`), `StatusSuspended` (`suspended`), com `IsValid()`.
- **`User`:** `ID`, `TenantID`, `Email`, `Name`, `Status`, `Roles`, `Metadata`, `CreatedAt`, `UpdatedAt`, `Clone()` e `ToActor() identity.Actor`.
- **`ListFilter`:** `Query`, `Status`, `Role`, `Limit`, `Offset`.
- **Métodos de `Service`:**
  - `Create`, `Get`, `GetByEmail`, `Update`, `List`.
  - `Suspend`, `Activate`.
  - `AssignRole`, `RevokeRole`.
- **Regras:** e-mails são normalizados para minúsculas sem espaços; o mesmo e-mail é permitido em tenants distintos, mas retorna `ErrDuplicateEmail` no mesmo tenant.
- **Armazenamento:** `NewMemoryStore()` (thread-safe, isolado por `TenantID`) e `NewSQLStore(db, opts...)`.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `users.ErrNotFound`
- `users.ErrDuplicateEmail`
- `users.ErrInvalidEmail`
- `users.ErrInvalidStatus`
- `users.ErrInvalidUserID`
- `users.ErrInvalidRole`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, users.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := users.NewSQLStore(sqlDB)
if err != nil {
	return err
}
svc := users.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules users --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/users/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/users.md`
