# Usar `db`

O módulo `github.com/promovaweb/go-sdk/infra/db` fornece migrador SQL idempotente (`Migrator`), transações seguras contra erro e panic (`WithTx`), verificação de saúde com timeout (`HealthCheck`) e guarda multi-tenant *fail-closed* (`TenantScope`) usando apenas `database/sql` da biblioteca padrão (zero CGO).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/db
```

Drivers opcionais:

```bash
go get github.com/promovaweb/go-sdk/infra/db/driver/cloudflare
go get github.com/promovaweb/go-sdk/infra/db/driver/supabase
```

## Quando usar e integrações recomendadas

Use `infra/db` quando precisar de migrations versionadas sem binários externos, rollback automático em erro/panic, readiness checks com timeout e isolamento multi-tenant garantido.

- **Drivers oficiais**: compatível com qualquer `*sql.DB` (SQLite, PostgreSQL, MySQL) e com `infra/db/driver/cloudflare` e `infra/db/driver/supabase`.
- **Módulos com `Migrations() fs.FS`**: use `Migrator` para aplicar os arquivos SQL embutidos de módulos como `infra/notify`.
- **`core/tenant`**: combine `RequireTenant` e `WithTenantScope` para bloquear operações sem `tenant_id` válido antes mesmo de abrir a transação.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/db"
)

func setupAndTransfer(ctx context.Context, conn *sql.DB, tenantID, fromID, toID string, amount int64) error {
	if err := db.HealthCheck(ctx, conn, 2*time.Second); err != nil {
		return err
	}

	migrator, err := db.NewMigrator(conn, db.WithTableName("schema_migrations"))
	if err != nil {
		return err
	}

	applied, err := migrator.Up(ctx, []db.Migration{
		{
			Version: "001",
			Name:    "create_wallets",
			UpSQL:   "CREATE TABLE IF NOT EXISTS wallets (id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, balance INTEGER NOT NULL)",
			DownSQL: "DROP TABLE IF EXISTS wallets",
		},
	})
	if err != nil {
		return err
	}
	log.Printf("migrations aplicadas: %d", applied)

	return db.WithTenantScope(ctx, conn, tenantID, func(ctx context.Context, tx *sql.Tx, tid string) error {
		if _, err := tx.ExecContext(ctx, "UPDATE wallets SET balance = balance - ? WHERE id = ? AND tenant_id = ?", amount, fromID, tid); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE wallets SET balance = balance + ? WHERE id = ? AND tenant_id = ?", amount, toID, tid)
		return err
	})
}
```

## Principais tipos, opções `With*` e métodos

- **`Migrator`**: executor idempotente de migrations sobre `*sql.DB`.
- **`NewMigrator`**: `func NewMigrator(conn *sql.DB, opts ...MigratorOption) (*Migrator, error)`.
- **`WithTableName`**: define a tabela de controle (padrão `"schema_migrations"`, apenas `[a-zA-Z0-9_]`, até 128 chars).
- **`WithClock`**: sobrescreve o relógio usado em `AppliedAt`.
- **`Migration`**: `Version`, `Name`, `UpSQL`, `DownSQL`, `UpFunc`, `DownFunc` (funções Go têm precedência sobre SQL).
- **`MigrationRecord`**: registro persistido com `Version` e timestamp de aplicação.
- **Métodos `Migrator`**: `TableName()`, `EnsureTable(ctx)`, `Applied(ctx)`, `Pending(ctx, migrations)`, `Up(ctx, migrations)`, `Down(ctx, migrations, steps)`.
- **`WithTx`**: `func WithTx(ctx, conn, opts, fn func(tx *sql.Tx) error) error` — `Commit` em sucesso e `Rollback` em erro/panic.
- **`HealthCheck`**: `func HealthCheck(ctx, conn, timeout time.Duration) error` — `PingContext` com timeout (`0` usa deadline do `ctx`).
- **`TenantScope`**: `RequireTenant(tenantID)`, `NewTenantScope(tenantID)`, `WithTenantScope(ctx, conn, tenantID, fn)`.

## Erros sentinela

`ErrNilDB`, `ErrNilFunc`, `ErrInvalidTableName`, `ErrInvalidMigration`, `ErrDuplicateMigration`, `ErrMigrationNotFound`, `ErrNoDownMigration`, `ErrInvalidSteps`, `ErrInvalidTimeout`, `ErrMissingTenant`, `ErrInvalidTenant`.

## Regras práticas e testes offline

- `RequireTenant` rejeita `tenantID` vazio, > 128 caracteres, fora de `[a-zA-Z0-9._-]` ou contendo `..`.
- `Up` e `Down` executam cada migração em transação atômica e em ordem determinística por `Version`.
- Valide idempotência, rollback em erro/panic e isolamento de tenant com `go test -race ./infra/db/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/infra/db/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/db.md
