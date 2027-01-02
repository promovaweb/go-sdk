# Usar `db`

O módulo `github.com/promovaweb/go-sdk/infra/db` fornece migrador leve de esquema,
transações seguras contra erro e panic, health check com timeout e guarda
multi-tenant fail-closed usando apenas a biblioteca padrão do Go (`database/sql`,
sem CGO e sem dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/db
```

## Migrador (`Migrator`)

Crie o migrador com `db.NewMigrator(conn, opts...)`. Opções disponíveis:

- `db.WithTableName(name)`: padrão `"schema_migrations"`, aceita apenas `[a-zA-Z0-9_]` (até 128 caracteres) para bloquear SQL injection.
- `db.WithClock(fn)`: sobrescreve o relógio usado em `AppliedAt`.

Cada `db.Migration` aceita `Version`, `Name`, `UpSQL`, `DownSQL`, `UpFunc` e
`DownFunc` (funções Go têm precedência sobre strings SQL). Métodos principais:

- `EnsureTable(ctx)`: cria a tabela de controle se ainda não existir.
- `Applied(ctx)`: retorna `[]db.MigrationRecord` ordenado por `Version`.
- `Pending(ctx, migrations)`: retorna migrações pendentes ordenadas por `Version`.
- `Up(ctx, migrations)`: valida duplicidades, ordena por `Version` e aplica cada migração em transação atômica.
- `Down(ctx, migrations, steps)`: reverte até `steps` migrações em ordem inversa, cada uma em transação atômica.

```go
migrator, err := db.NewMigrator(conn)
if err != nil {
	return err
}
applied, err := migrator.Up(ctx, []db.Migration{
	{
		Version: "001",
		Name:    "create_users",
		UpSQL:   "CREATE TABLE users (id TEXT PRIMARY KEY)",
		DownSQL: "DROP TABLE users",
	},
})
```

## Transações, health check e multi-tenant

- `db.WithTx(ctx, conn, opts, fn)`: abre transação, faz `Commit` em sucesso e `Rollback` automático em erro ou panic (re-lançando o panic após o rollback).
- `db.HealthCheck(ctx, conn, timeout)`: executa `PingContext` com timeout (`timeout == 0` usa o deadline de `ctx`; `timeout < 0` retorna `db.ErrInvalidTimeout`).
- `db.RequireTenant(tenantID)`: valida `tenantID` em modo fail-closed (não vazio, até 128 caracteres, apenas `[a-zA-Z0-9._-]`, sem `..`).
- `db.WithTenantScope(ctx, conn, tenantID, fn)` e `db.NewTenantScope(tenantID)`: validam o tenant antes de abrir a transação e executam `fn(ctx, tx, tenantID)` dentro de `WithTx`.

## Erros sentinela principais

`ErrNilDB`, `ErrNilFunc`, `ErrInvalidTableName`, `ErrInvalidMigration`,
`ErrDuplicateMigration`, `ErrMigrationNotFound`, `ErrNoDownMigration`,
`ErrInvalidSteps`, `ErrInvalidTimeout`, `ErrMissingTenant`, `ErrInvalidTenant`.
