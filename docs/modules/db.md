# `infra/db`

Núcleo de banco de dados do **Promovaweb Go SDK** construído sobre `database/sql` da biblioteca padrão. Fornece migrador SQL idempotente (`Migrator`), helper transacional seguro (`WithTx`), verificação de saúde com timeout (`HealthCheck`) e escopo multi-tenant *fail-closed* (`TenantScope`).

## Visão Geral e Casos de Uso

Use `infra/db` quando sua aplicação Go precisa de:

- **Migrations versionadas** sem depender de binários externos ou ORMs pesados.
- **Transações com rollback automático** em erros e *panics*, evitando vazamento de conexões.
- **Readiness/Liveness checks** com timeout explícito para Kubernetes, Docker ou Cloud Run.
- **Isolamento multi-tenant** onde consultas sem `tenant_id` válido falham imediatamente (*fail-closed*).
- **Base comum para drivers**: compatível com qualquer `*sql.DB` (SQLite, PostgreSQL, MySQL) e com os drivers oficiais [`cloudflare` (D1)](db-cloudflare.md) e [`supabase` (Postgres + PostgREST)](db-supabase.md).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/db
```

Drivers opcionais:

```bash
go get github.com/promovaweb/go-sdk/infra/db/driver/cloudflare
go get github.com/promovaweb/go-sdk/infra/db/driver/supabase
```

O núcleo `infra/db` não exige dependências de sistema nem SDKs de terceiros.

## Exemplos Completos de Código em Go

### 1. Aplicando migrations SQL com `Migrator`

```go
package main

import (
	"context"
	"database/sql"
	"log"

	"github.com/promovaweb/go-sdk/infra/db"
)

func runMigrations(ctx context.Context, conn *sql.DB) error {
	migrator, err := db.NewMigrator(conn, db.WithTableName("schema_migrations"))
	if err != nil {
		return err
	}

	migrations := []db.Migration{
		{
			Version: "001_create_users",
			Name:    "create users table",
			Up:      `CREATE TABLE IF NOT EXISTS users (id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE);`,
			Down:    `DROP TABLE IF EXISTS users;`,
		},
		{
			Version: "002_add_users_name",
			Name:    "add name column",
			Up:      `ALTER TABLE users ADD COLUMN name TEXT NOT NULL DEFAULT '';`,
			Down:    `ALTER TABLE users DROP COLUMN name;`,
		},
	}

	applied, err := migrator.Up(ctx, migrations)
	if err != nil {
		return err
	}
	log.Printf("migrations aplicadas: %d", applied)
	return nil
}
```

### 2. Transação segura com `WithTx` e `HealthCheck`

```go
package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/promovaweb/go-sdk/infra/db"
)

func transferCredits(ctx context.Context, conn *sql.DB, fromID, toID string, amount int64) error {
	if err := db.HealthCheck(ctx, conn, 2*time.Second); err != nil {
		return err
	}

	return db.WithTx(ctx, conn, nil, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance = balance - ? WHERE id = ?`, amount, fromID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE wallets SET balance = balance + ? WHERE id = ?`, amount, toID); err != nil {
			return err
		}
		return nil
	})
}
```

## Referência Completa da API

### Tipos principais

- `Migration`: struct com `Version`, `Name`, `Up` e `Down` (SQL).
- `MigrationRecord`: registro persistido com versão aplicada e timestamp.
- `Migrator`: executor idempotente de migrations sobre `*sql.DB`.
- `MigratorOption`: opção funcional para `NewMigrator`.
- `TenantScope`: helper *fail-closed* para exigir `tenant_id` válido em operações multi-tenant.

### Opções do `Migrator`

- `WithTableName(name string) MigratorOption`: define o nome da tabela de controle de migrations (validado contra caracteres inválidos).
- `WithClock(fn func() time.Time) MigratorOption`: injeta relógio determinístico para testes.

### Funções e Métodos

- `NewMigrator(conn *sql.DB, opts ...MigratorOption) (*Migrator, error)`
- `(m *Migrator) TableName() string`
- `(m *Migrator) EnsureTable(ctx context.Context) error`
- `(m *Migrator) Applied(ctx context.Context) ([]MigrationRecord, error)`
- `(m *Migrator) Pending(ctx context.Context, migrations []Migration) ([]Migration, error)`
- `(m *Migrator) Up(ctx context.Context, migrations []Migration) (int, error)`
- `(m *Migrator) Down(ctx context.Context, migrations []Migration, steps int) (int, error)`
- `WithTx(ctx context.Context, conn *sql.DB, opts *sql.TxOptions, fn func(tx *sql.Tx) error) error`
- `HealthCheck(ctx context.Context, conn *sql.DB, timeout time.Duration) error`

## Testes Offline

A suíte do módulo usa um driver `database/sql` em memória próprio, permitindo validar idempotência, rollback em erro/panic, concorrência e `TenantScope` sem banco externo:

```bash
go test -race ./infra/db/...
```

## Links Relacionados

- Driver Cloudflare D1: [`db-cloudflare.md`](db-cloudflare.md)
- Driver Supabase (Postgres + PostgREST): [`db-supabase.md`](db-supabase.md)
- Código-fonte: [`infra/db`](../../infra/db/README.md)
