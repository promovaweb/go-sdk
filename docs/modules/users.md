# Módulo `modules/users`

O módulo `github.com/promovaweb/go-sdk/modules/users` implementa o domínio de gestão multi-tenant de usuários, ciclo de vida de status, papéis (roles), metadados livres e conversão direta para `identity.Actor`.

## Visão Geral e Casos de Uso

Escolha `modules/users` quando sua aplicação precisar de:

- **Cadastro multi-tenant isolado**: um mesmo endereço de e-mail pode existir em tenants diferentes sem colisão, mantendo unicidade dentro de cada tenant.
- **Ciclo de vida explícito**: ativação, suspensão e atualização controlada de usuários com validação de status.
- **Gestão idempotente de papéis**: atribuição e revogação de roles (`AssignRole`, `RevokeRole`) sem duplicatas e com normalização automática.
- **Integração nativa com autenticação**: conversão de `User` para `identity.Actor` via `ToActor()` para uso imediato com `core/identity`, `modules/authz`, `modules/activitylog` e `modules/timeline`.
- **Persistência intercambiável**: comece com `NewMemoryStore()` em testes offline e migre para `NewSQLStore(db)` em SQLite ou PostgreSQL com migrations embarcadas (`Migrations() fs.FS`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/users
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/users`
- **Go:** `1.27+`
- **Dependências internas:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` exigem um tenant válido no `context.Context` via `tenant.FromContext(ctx)` (helper interno `requireTenant`). Sem tenant válido, o método falha imediatamente com `tenant.ErrMissingTenant`.
- **Unicidade de e-mail por tenant**: e-mails são normalizados (`strings.ToLower` e `strings.TrimSpace`) antes de persistir ou consultar. Endereços duplicados no mesmo tenant retornam erro de duplicidade, mas o mesmo e-mail é permitido em tenants distintos.
- **Normalização de papéis**: `normalizeRoles` remove espaços, entradas vazias e duplicatas ao criar, atualizar ou alterar papéis.
- **Imutabilidade defensiva**: `User.Clone()` e `User.ToActor()` clonam slices e mapas de metadados para evitar mutações acidentais e data races entre goroutines.
- **Concorrência segura**: `MemoryStore` protege leituras e escritas com `sync.RWMutex` e valida `tenantID` em todas as chamadas.
- **SQL parametrizado**: `SQLStore` usa exclusivamente queries parametrizadas (`?` por padrão, ou `$1, $2, ...` com `WithPostgresPlaceholders()`).

## Exemplos Completos de Código

### 1. Setup básico e criação de usuário

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/users"
)

func main() {
	svc := users.NewService(
		users.NewMemoryStore(),
		users.WithDefaultStatus(users.StatusActive),
	)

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

	fmt.Println(u.ID, u.Email, u.Status, u.Roles)
}
```

### 2. Fluxo completo de papéis e ciclo de vida

```go
// Atribuir papel (idempotente)
u, err = svc.AssignRole(ctx, u.ID, "admin")
if err != nil {
	return err
}

// Suspender e reativar
u, err = svc.Suspend(ctx, u.ID)
if err != nil {
	return err
}
u, err = svc.Activate(ctx, u.ID)
if err != nil {
	return err
}

// Listar com filtro
admins, err := svc.List(ctx, users.ListFilter{
	Status: users.StatusActive,
	Role:   "admin",
	Limit:  20,
})
if err != nil {
	return err
}

// Revogar papel e remover
_, err = svc.RevokeRole(ctx, u.ID, "editor")
if err != nil {
	return err
}
_ = admins
```

### 3. Integração com `core/identity` e `modules/activitylog`

```go
import (
	"context"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/activitylog"
	"github.com/promovaweb/go-sdk/modules/users"
)

func promoteUser(ctx context.Context, userSvc *users.Service, audit *activitylog.Logger, userID string) error {
	u, err := userSvc.AssignRole(ctx, userID, "admin")
	if err != nil {
		return err
	}

	// Injeta o ator no contexto para auditoria automática
	actorCtx := identity.WithActor(ctx, u.ToActor())
	_, err = audit.Log(actorCtx).
		InLog("users").
		PerformedOn("user", u.ID).
		Event("role.assigned").
		WithProperties(map[string]any{"role": "admin"}).
		Write("Papel admin atribuído")
	return err
}
```

## Persistência SQL, Migrations e Laravel

O pacote embarca migrations SQL via `users.Migrations() fs.FS` e fornece `NewSQLStore(db *sql.DB, opts ...SQLOption)`.

```go
package main

import (
	"context"
	"database/sql"
	"log"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/users"
)

func setupUsersSQL(ctx context.Context, sqlDB *sql.DB) (*users.Service, error) {
	migrator := db.NewMigrator(sqlDB, users.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := users.NewSQLStore(sqlDB, users.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return users.NewService(store), nil
}

func example() {
	log.Println("Use users.WithPostgresPlaceholders() apenas para PostgreSQL.")
}
```

Para projetos híbridos que gerenciam o schema via Laravel:

```bash
gosdk migrations export --modules users --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Status`: enum string de estado do usuário com método `IsValid() bool`.
  - `User`: entidade principal com `Clone() User` e `ToActor() identity.Actor`.
  - `ListFilter`: critérios de consulta (`Query`, `Status`, `Role`, `Limit`, `Offset`).
  - `Store`: interface de persistência (`Create`, `Get`, `GetByEmail`, `Update`, `Delete`, `List`).
  - `MemoryStore`: implementação em memória thread-safe (`NewMemoryStore()`).
  - `SQLStore`: implementação SQL (`NewSQLStore(db *sql.DB, opts ...SQLOption)`).
  - `Service`: fachada de domínio fail-closed (`NewService(store Store, opts ...Option)`).
- **Opções `Option` (Service):**
  - `WithClock(clock func() time.Time)`: injeta relógio UTC para testes determinísticos.
  - `WithIDGenerator(gen func() string)`: substitui o gerador de IDs.
  - `WithDefaultStatus(status Status)`: define o status inicial aplicado em `Create`.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`: converte placeholders `?` para `$1, $2, ...`.
- **Métodos do `Service`:**
  - `Create(ctx, user) (User, error)`
  - `Get(ctx, id) (User, error)`
  - `GetByEmail(ctx, email) (User, error)`
  - `Update(ctx, user) (User, error)`
  - `Delete(ctx, id) error`
  - `Suspend(ctx, id) (User, error)`
  - `Activate(ctx, id) (User, error)`
  - `AssignRole(ctx, id, role) (User, error)`
  - `RevokeRole(ctx, id, role) (User, error)`
  - `List(ctx, filter) ([]User, error)`
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna o sistema de arquivos embutido com as migrations SQL.
- **Erros sentinela:**
  - `users.ErrNilDB`: retornado por `NewSQLStore` quando `db == nil`.
  - `tenant.ErrMissingTenant`: retornado quando o contexto não possui tenant válido.

## Testes Offline

```bash
cd modules/users && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/users/README.md)
- [Código-fonte](../../modules/users/)
