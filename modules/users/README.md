# `modules/users`: Gestão Multi-Tenant de Usuários

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/users.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/users)

O módulo `modules/users` oferece gestão multi-tenant de usuários, ciclo de vida de status, papéis (roles) e conversão direta para `identity.Actor`, com isolamento estrito por tenant em modo fail-closed.

Ele foi projetado para desacoplar o domínio de usuários de frameworks HTTP ou bancos específicos: você usa `Service` sobre a interface `Store` (ou o `MemoryStore` incluído para testes offline e protótipos), sempre exigindo um tenant válido em `context.Context` via `tenant.FromContext`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/users
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/users`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant` (apenas biblioteca padrão do Go além desses dois módulos do SDK).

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

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/users"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := users.NewService(users.NewMemoryStore())

	ctx, err := tenant.WithTenant(context.Background(), "acme-prod")
	if err != nil {
		log.Fatal(err)
	}

	created, err := svc.Create(ctx, users.User{
		Email:    "Ana@Acme.com",
		Name:     "Ana Silva",
		Roles:    []string{"member"},
		Metadata: map[string]string{"plan": "pro"},
	})
	if err != nil {
		log.Fatal(err)
	}

	updated, err := svc.AssignRole(ctx, created.ID, "admin")
	if err != nil {
		log.Fatal(err)
	}

	actor := updated.ToActor()
	ctx = identity.WithActor(ctx, actor)

	current, ok := identity.FromContext(ctx)
	if ok && current.HasRole("admin") {
		fmt.Printf("Usuário %s (%s) autenticado no tenant %s\n",
			current.ID, current.Email, current.TenantID)
	}
}
```

---

## Referência da API

### Tipos e Constantes

- **`Status`** (`type Status string`): estado do ciclo de vida do usuário.
  - `StatusActive` (`"active"`): usuário ativo.
  - `StatusInvited` (`"invited"`): usuário convidado aguardando ativação.
  - `StatusSuspended` (`"suspended"`): usuário suspenso.
  - `(s Status) IsValid() bool`: informa se o status é válido.
- **`User`**: registro de usuário isolado por tenant.
  - `ID string`: identificador único do usuário.
  - `TenantID string`: identificador do tenant proprietário.
  - `Email string`: e-mail normalizado em minúsculas e único por tenant.
  - `Name string`: nome de exibição.
  - `Status Status`: status atual (`StatusActive`, `StatusInvited` ou `StatusSuspended`).
  - `Roles []string`: lista de papéis atribuídos ao usuário.
  - `Metadata map[string]string`: metadados arbitrários em chave e valor.
  - `CreatedAt time.Time`: data de criação em UTC.
  - `UpdatedAt time.Time`: data da última atualização em UTC.
  - `(u User) Clone() User`: retorna cópia profunda com `Roles` e `Metadata` clonados defensivamente.
  - `(u User) ToActor() identity.Actor`: converte o usuário em `identity.Actor` do tipo `identity.TypeUser`.
- **`ListFilter`**: critérios de busca e paginação para listagem.
  - `Query string`: filtro case-insensitive em `Email` ou `Name`.
  - `Status Status`: filtra por status exato quando preenchido.
  - `Role string`: filtra usuários que possuem o papel informado.
  - `Limit int`: limite máximo de itens retornados.
  - `Offset int`: quantidade de itens iniciais ignorados.

### Persistência (`Store`, `MemoryStore` e `SQLStore`)

- **`Store`**: contrato de persistência multi-tenant.
  - `Create(ctx context.Context, user User) (User, error)`
  - `Get(ctx context.Context, tenantID, id string) (User, error)`
  - `GetByEmail(ctx context.Context, tenantID, email string) (User, error)`
  - `Update(ctx context.Context, user User) (User, error)`
  - `Delete(ctx context.Context, tenantID, id string) error`
  - `List(ctx context.Context, tenantID string, filter ListFilter) ([]User, error)`
- **`NewMemoryStore() *MemoryStore`**: cria um armazenamento em memória seguro para concorrência (`sync.RWMutex`), com isolamento estrito por `TenantID` e unicidade de e-mail por tenant.
- **`NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`**: implementação SQL padrão (`database/sql` puro, zero CGO) compatível com PostgreSQL (`WithPostgresPlaceholders()`) e SQLite.

## Migrations SQL & SQLStore

O módulo embute suas migrations SQL padrão compatíveis com PostgreSQL e SQLite via `embed.FS`, prontas para uso com `infra/db.Migrator`:

```go
migrator := db.NewMigrator(sqlDB, users.Migrations())
if err := migrator.Up(ctx); err != nil {
	log.Fatal(err)
}

store, err := users.NewSQLStore(sqlDB, users.WithPostgresPlaceholders())
if err != nil {
	log.Fatal(err)
}
svc := users.NewService(store)
```

- `Migrations() fs.FS`: retorna os arquivos SQL embutidos (`0001_create_users_tables.sql`).
- `WithPostgresPlaceholders()`: reescreve placeholders `?` para `$1, $2, ...` em PostgreSQL.
- `ErrNilDB`: retornado por `NewSQLStore` quando `db == nil`.

### Serviço (`Service` e Opções)

- **`NewService(store Store, opts ...Option) *Service`**: cria o serviço de usuários. Se `store` for `nil`, inicializa um `MemoryStore`.
- **Opções (`Option`)**:
  - `WithClock(clock func() time.Time) Option`: define o relógio usado em `CreatedAt` e `UpdatedAt`.
  - `WithIDGenerator(gen func() string) Option`: define o gerador de IDs quando `Create` recebe `ID` vazio.
  - `WithDefaultStatus(status Status) Option`: define o status padrão quando `Create` recebe `Status` vazio (padrão `StatusActive`).
- **Métodos de `Service`** (todos exigem `tenant.FromContext(ctx)`):
  - `Create(ctx context.Context, user User) (User, error)`: cria o usuário no tenant do contexto, normalizando e-mail e papéis.
  - `Get(ctx context.Context, id string) (User, error)`: busca um usuário por ID no tenant do contexto.
  - `GetByEmail(ctx context.Context, email string) (User, error)`: busca um usuário por e-mail no tenant do contexto.
  - `Update(ctx context.Context, user User) (User, error)`: atualiza dados do usuário preservando `CreatedAt` e o tenant do contexto.
  - `Delete(ctx context.Context, id string) error`: remove o usuário do tenant do contexto.
  - `Suspend(ctx context.Context, id string) (User, error)`: altera o status para `StatusSuspended`.
  - `Activate(ctx context.Context, id string) (User, error)`: altera o status para `StatusActive`.
  - `AssignRole(ctx context.Context, id, role string) (User, error)`: adiciona um papel de forma idempotente.
  - `RevokeRole(ctx context.Context, id, role string) (User, error)`: remove um papel de forma idempotente.
  - `List(ctx context.Context, filter ListFilter) ([]User, error)`: lista usuários do tenant aplicando `ListFilter`.

### Erros Exportados

- `ErrNotFound`: usuário não encontrado no tenant informado.
- `ErrDuplicateEmail`: já existe outro usuário com o mesmo e-mail no mesmo tenant.
- `ErrInvalidEmail`: e-mail vazio ou com formato inválido.
- `ErrInvalidStatus`: status fora dos valores suportados.
- `ErrInvalidUserID`: identificador de usuário vazio.
- `ErrInvalidRole`: nome de papel vazio.
- `tenant.ErrMissingTenant` / `tenant.ErrInvalidTenant`: retornados quando o contexto não possui tenant válido (comportamento fail-closed).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Toda operação de `Service` exige um tenant válido em `context.Context` via
`tenant.FromContext`. Sem tenant, retorna `tenant.ErrMissingTenant`. A
unicidade de e-mail é garantida por `(tenant_id, email)`, permitindo que o
mesmo e-mail exista em tenants distintos sem conflito.

### Integração com `core/identity`

`user.ToActor()` converte o registro de domínio diretamente em
`identity.Actor` (`identity.TypeUser`), pronto para ser injetado no contexto
e consumido por módulos como `activitylog`, `crm`, `tickets` e `comments`.

---

## Testes Offline

```bash
cd modules/users && go vet ./... && go test -race -v ./...
```

---

## Exportação Laravel

```bash
gosdk migrations export --modules users --format laravel
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

