# Módulo `db`

O módulo `github.com/promovaweb/go-sdk/infra/db` oferece um migrador leve de esquema, gerenciamento seguro de transações, health check com timeout e guarda multi-tenant fail-closed sobre `database/sql`, escrito exclusivamente com a biblioteca padrão do Go (`go 1.27`, zero CGO e zero dependências externas).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/db
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/db`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma.

---

## Visão Geral

O pacote organiza operações essenciais de persistência em quatro blocos independentes:

1. **Migrador de esquema (`Migrator`, `Migration`, `MigrationRecord`):** ordena migrações por `Version`, rejeita versões vazias ou duplicadas, executa cada passo (`UpSQL`/`UpFunc` e `DownSQL`/`DownFunc`) em transação atômica junto ao registro na tabela de controle e garante idempotência.
2. **Transações seguras (`WithTx`):** gerencia `BeginTx`, `Commit` e `Rollback` automático tanto em retorno de erro quanto em `panic` (executando rollback antes de propagar o panic).
3. **Health check (`HealthCheck`):** verifica a saúde do pool com `PingContext` respeitando um timeout explícito (ou o deadline já presente no `context.Context` quando `timeout == 0`).
4. **Guarda multi-tenant (`RequireTenant`, `WithTenantScope`, `TenantScope`):** valida o `tenantID` em modo fail-closed antes de abrir qualquer transação no banco.

---

## Segurança e Comportamento Fail-Closed

- **Proteção contra SQL Injection na tabela de migrações:** `WithTableName` aceita apenas nomes não vazios de até 128 caracteres compostos estritamente por `[a-zA-Z0-9_]`. Qualquer outro caractere retorna `ErrInvalidTableName` na criação do `Migrator`.
- **Atomicidade de migrações:** cada migração em `Up` e cada reversão em `Down` executa a alteração de esquema e o `INSERT`/`DELETE` na tabela de controle dentro da mesma transação via `WithTx`. Em caso de falha, o estado do banco e da tabela de controle permanece consistente.
- **Isolamento multi-tenant:** `RequireTenant` rejeita strings vazias (`ErrMissingTenant`), sequências de path traversal (`..`), tamanhos acima de 128 caracteres e caracteres fora de `[a-zA-Z0-9._-]` (`ErrInvalidTenant`). `WithTenantScope` e `TenantScope.Exec` executam essa validação antes de chamar `BeginTx`.

---

## Exemplos Práticos

### Aplicando e Revertendo Migrações

```go
migrator, err := db.NewMigrator(
	conn,
	db.WithTableName("app_migrations"),
	db.WithClock(func() time.Time { return time.Now().UTC() }),
)
if err != nil {
	return err
}

migrations := []db.Migration{
	{
		Version: "20270101_01",
		Name:    "create_customers",
		UpSQL:   "CREATE TABLE customers (id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL)",
		DownSQL: "DROP TABLE customers",
	},
}

pending, err := migrator.Pending(ctx, migrations)
if err != nil {
	return err
}
if len(pending) > 0 {
	if _, err := migrator.Up(ctx, migrations); err != nil {
		return err
	}
}

// Reverter a última migração aplicada.
if _, err := migrator.Down(ctx, migrations, 1); err != nil {
	return err
}
```

### Transação com Rollback Automático

```go
err := db.WithTx(ctx, conn, &sql.TxOptions{Isolation: sql.LevelSerializable}, func(txCtx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(txCtx, "UPDATE accounts SET balance = balance - ? WHERE id = ?", 100, "acc_1"); err != nil {
		return err
	}
	_, err := tx.ExecContext(txCtx, "UPDATE accounts SET balance = balance + ? WHERE id = ?", 100, "acc_2")
	return err
})
```

### Escopo Multi-Tenant com `TenantScope`

```go
scope, err := db.NewTenantScope(reqTenantID)
if err != nil {
	return err // fail-closed: tenant ausente ou inválido
}

err = scope.Exec(ctx, conn, func(txCtx context.Context, tx *sql.Tx, tenantID string) error {
	_, err := tx.ExecContext(txCtx, "INSERT INTO invoices (tenant_id, amount) VALUES (?, ?)", tenantID, 4900)
	return err
})
```

---

## Testes 100% Offline

O módulo não exige banco externo nem CGO para testes unitários. A própria suíte (`db/mockdriver_test.go`) implementa um driver `database/sql/driver` em memória via `sql.OpenDB`, validando commits, rollbacks em erro e panic, timeouts de ping e migrações em ambiente isolado com `-race`.
