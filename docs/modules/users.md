# Módulo `modules/users`

O módulo `github.com/promovaweb/go-sdk/modules/users` implementa o domínio de gestão multi-tenant de usuários, ciclo de vida de status, papéis e conversão para `identity.Actor`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/users
```

## Garantias de Isolamento e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` exigem um tenant válido no contexto via `tenant.FromContext(ctx)`. Sem tenant válido, o método falha imediatamente com `tenant.ErrMissingTenant`.
- **Unicidade de e-mail por tenant**: e-mails são normalizados para minúsculas e não podem se repetir dentro do mesmo tenant (`ErrDuplicateEmail`), mas o mesmo endereço pode existir em tenants distintos.
- **Imutabilidade defensiva**: `User.Clone()` e `User.ToActor()` clonam slices e mapas para evitar mutações acidentais entre goroutines.
- **Concorrência segura**: `MemoryStore` protege leituras e escritas com `sync.RWMutex` e valida `TenantID` em todas as operações.

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/modules/users"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := users.NewService(users.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	u, err := svc.Create(ctx, users.User{
		Email: "Ana@Acme.com",
		Name:  "Ana Silva",
		Roles: []string{"editor"},
	})
	if err != nil {
		log.Fatal(err)
	}

	u, err = svc.AssignRole(ctx, u.ID, "admin")
	if err != nil {
		log.Fatal(err)
	}

	actor := u.ToActor()
	fmt.Println(actor.ID, actor.Email, actor.HasRole("admin"))
}
```

## Operações Principais

- **Ciclo de vida**: `Create`, `Get`, `GetByEmail`, `Update`, `Delete`, `Suspend`, `Activate`.
- **Papéis**: `AssignRole` e `RevokeRole` (ambos idempotentes).
- **Consulta**: `List` com `ListFilter` (`Query`, `Status`, `Role`, `Limit`, `Offset`).
- **Integração com `identity`**: `User.ToActor()` produz um `identity.Actor` com `Type: identity.TypeUser`.
