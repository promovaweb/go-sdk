# Módulo `queue/store/sql`

O submódulo `github.com/promovaweb/go-sdk/infra/queue/store/sql` (pacote `sqlstore`) implementa a fila persistente de jobs `queue.Queue` sobre `database/sql`, com suporte nativo a **PostgreSQL**, **SQLite** e **MySQL**, sem CGO e sem dependências além da biblioteca padrão e de `github.com/promovaweb/go-sdk/infra/queue`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/sql
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/queue/store/sql`
- **Pacote:** `sqlstore`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/infra/queue` e biblioteca padrão (`database/sql`).

---

## Visão Geral

Em produção, aplicações que usam `queue.WorkerPool` precisam sobreviver a reinicializações, coordenar múltiplos workers em paralelo e inspecionar ou reprocessar falhas sem precisar introduzir um broker dedicado (como Redis ou RabbitMQ) quando já possuem um banco relacional.

O `queue/store/sql` oferece:

1. **Isolamento de driver:** depende exclusivamente de `*sql.DB`, deixando a escolha do driver SQL (como `pgx/v5/stdlib`, `modernc.org/sqlite` ou `go-sql-driver/mysql`) para a aplicação.
2. **Reserva atômica por dialeto:** usa transações com `FOR UPDATE SKIP LOCKED` em PostgreSQL e MySQL 8+ para evitar contenção entre múltiplos workers, e transação direta em SQLite.
3. **Recuperação por *visibility timeout*:** se um worker cair durante o processamento sem chamar `Ack` ou `Nack`, o campo `locked_until` expira e o job volta a ser elegível no próximo `Dequeue`.
4. **Operações administrativas:** `DeadLetters`, `RequeueDead` e `Stats` permitem construir dashboards, alertas e reprocessamento seguro de falhas.

---

## Esquema SQL e Dialetos

`EnsureSchema(ctx)` cria a tabela configurada (padrão `gosdk_queue_jobs`) e o índice composto `idx_<table>_status_run_at` sobre `(status, run_at)` de forma idempotente:

- **Colunas da tabela:**
  - `id VARCHAR(128) PRIMARY KEY`: identificador único do job (gerado com `crypto/rand` quando vazio).
  - `type VARCHAR(255) NOT NULL`: tipo do job roteado pelo `WorkerPool`.
  - `tenant_id VARCHAR(128) NOT NULL DEFAULT ''`: identificador opcional para cenários multi-tenant.
  - `payload TEXT NOT NULL`: payload JSON bruto do job.
  - `metadata TEXT NOT NULL`: mapa `map[string]string` serializado em JSON.
  - `status VARCHAR(32) NOT NULL`: estado atual (`pending`, `processing` ou `dead`).
  - `attempts INTEGER NOT NULL DEFAULT 0`: número de tentativas já iniciadas.
  - `max_attempts INTEGER NOT NULL DEFAULT 3`: limite máximo de tentativas antes de ir para `dead`.
  - `run_at BIGINT NOT NULL`: instante agendado em nanosegundos Unix UTC.
  - `created_at BIGINT NOT NULL`: instante de criação em nanosegundos Unix UTC.
  - `locked_until BIGINT NOT NULL DEFAULT 0`: expiração da reserva em nanosegundos Unix UTC enquanto `status = 'processing'`.
  - `last_error TEXT NOT NULL`: última mensagem de erro registrada em `Nack`.

- **Diferenças por dialeto:**
  - `DialectSQLite`: placeholders `?`, `CREATE INDEX IF NOT EXISTS` separado, `Dequeue` sem `FOR UPDATE SKIP LOCKED`.
  - `DialectPostgres`: placeholders `$1, $2, ...`, `CREATE INDEX IF NOT EXISTS` separado, `Dequeue` com `FOR UPDATE SKIP LOCKED`.
  - `DialectMySQL`: placeholders `?`, `INDEX idx_<table>_status_run_at (status, run_at)` inline no `CREATE TABLE IF NOT EXISTS`, `Dequeue` com `FOR UPDATE SKIP LOCKED`.

- **Segurança do nome da tabela:** `WithTableName` aceita apenas caracteres ASCII em `[a-zA-Z0-9_]`. Qualquer outro caractere retorna `ErrInvalidTableName` na construção via `New`.

---

## Ciclo de Vida e Visibility Timeout

1. **`Enqueue`**: valida `job.Validate()`, aplica defaults (`ID`, `MaxAttempts`, `CreatedAt`, `RunAt`) e persiste com `status = 'pending'` e `locked_until = 0`.
2. **`Dequeue`**: abre uma transação e seleciona o registro mais antigo (por `run_at ASC, created_at ASC`) onde `(status = 'pending' AND run_at <= now)` ou `(status = 'processing' AND locked_until > 0 AND locked_until <= now)`. Incrementa `attempts`, marca `status = 'processing'`, define `locked_until = now + visibilityTimeout` e faz commit. Se não houver registro elegível, retorna `(nil, queue.ErrEmpty)`.
3. **`Ack`**: executa `DELETE` condicionado a `id = ? AND status = 'processing'`. Se nenhuma linha for afetada, retorna `queue.ErrJobNotFound`.
4. **`Nack`**: dentro de uma transação, lê o job em `processing`. Se `attempts >= max_attempts` ou `cause` envolver `queue.ErrUnknownHandler`, atualiza para `status = 'dead'` com `locked_until = 0` e grava `last_error`. Caso contrário, devolve para `status = 'pending'` com `run_at = retryAt`, `locked_until = 0` e `last_error`.
5. **`RequeueDead`**: move um job em `status = 'dead'` de volta para `status = 'pending'`, zerando `attempts`, `locked_until` e `last_error`, com `run_at = now`. Retorna `queue.ErrJobNotFound` se o job não estiver em `dead`.
6. **`Stats`**: agrupa registros por `status` e retorna `Stats{Pending, Processing, Dead}`.

---

## Exemplo Prático: Reprocessamento de Dead-Letters e Monitoramento

```go
package ops

import (
	"context"
	"fmt"

	sqlstore "github.com/promovaweb/go-sdk/infra/queue/store/sql"
)

func InspectAndRequeue(ctx context.Context, store *sqlstore.Store) error {
	stats, err := store.Stats(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("fila: pending=%d processing=%d dead=%d\n",
		stats.Pending, stats.Processing, stats.Dead)

	deadJobs, err := store.DeadLetters(ctx)
	if err != nil {
		return err
	}

	for _, job := range deadJobs {
		if job.Type == "invoice.sync" {
			if err := store.RequeueDead(ctx, job.ID); err != nil {
				return err
			}
		}
	}
	return nil
}
```

---

## Referência da API

- **Tipos:** `Dialect` (`DialectSQLite`, `DialectPostgres`, `DialectMySQL`), `Option`, `Stats`, `Store`.
- **Construtor:** `New(db *sql.DB, opts ...Option) (*Store, error)`.
- **Opções:** `WithDialect`, `WithTableName`, `WithClock`, `WithDefaultMaxAttempts`, `WithVisibilityTimeout`.
- **Métodos de `Store`:** `EnsureSchema`, `Enqueue`, `Dequeue`, `Ack`, `Nack`, `DeadLetters`, `RequeueDead`, `Stats`, `Dialect`, `TableName`.
- **Erros sentinela:** `ErrNilDB`, `ErrInvalidTableName`, `ErrInvalidDialect` (além de `queue.ErrEmpty`, `queue.ErrJobNotFound` e `queue.ErrInvalidJob`).
