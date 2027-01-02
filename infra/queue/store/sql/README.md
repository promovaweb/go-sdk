# `queue/store/sql` — Fila Persistente sobre `database/sql` (PostgreSQL, SQLite e MySQL)

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/queue/store/sql.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/queue/store/sql)

O submódulo `queue/store/sql` (pacote `sqlstore`) implementa a interface `queue.Queue` do módulo `github.com/promovaweb/go-sdk/infra/queue` diretamente sobre `database/sql`, sem CGO e sem acoplamento a um driver específico.

Você conecta qualquer driver compatível com `database/sql` para **PostgreSQL**, **SQLite** ou **MySQL**, escolhe o `Dialect` correspondente e usa o mesmo `queue.WorkerPool` com persistência transacional, agendamento futuro (`RunAt`), *visibility timeout*, dead-letter queue, reenvio de jobs mortos (`RequeueDead`) e métricas (`Stats`).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/sql
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/queue/store/sql`
- **Pacote Go:** `sqlstore`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** apenas `database/sql` (biblioteca padrão) e `github.com/promovaweb/go-sdk/infra/queue` (zero CGO).
- **Driver SQL:** traga o driver de sua preferência na aplicação (`pgx/v5/stdlib`, `modernc.org/sqlite`, `go-sql-driver/mysql`, etc.).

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

## Exemplos de Uso

### PostgreSQL + `queue.WorkerPool`

```go
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/promovaweb/go-sdk/infra/queue"
	sqlstore "github.com/promovaweb/go-sdk/infra/queue/store/sql"
)

func main() {
	db, err := sql.Open("pgx", "postgres://user:pass@localhost:5432/app?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store, err := sqlstore.New(
		db,
		sqlstore.WithDialect(sqlstore.DialectPostgres),
		sqlstore.WithTableName("gosdk_queue_jobs"),
		sqlstore.WithDefaultMaxAttempts(5),
		sqlstore.WithVisibilityTimeout(2*time.Minute),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	if err := store.EnsureSchema(ctx); err != nil {
		log.Fatal(err)
	}

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(4),
		queue.WithPollInterval(50*time.Millisecond),
		queue.WithBaseBackoff(500*time.Millisecond),
	)

	if err := pool.Register("email.welcome", func(ctx context.Context, job queue.Job) error {
		fmt.Printf("enviando email para payload=%s (tentativa %d)\n", string(job.Payload), job.Attempts)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	_, err = store.Enqueue(ctx, queue.Job{
		Type:     "email.welcome",
		TenantID: "acme",
		Payload:  json.RawMessage(`{"to":"ana@acme.com"}`),
	})
	if err != nil {
		log.Fatal(err)
	}

	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Run(runCtx); err != nil {
		log.Fatal(err)
	}
}
```

### SQLite (Zero CGO)

```go
db, err := sql.Open("sqlite", "file:jobs.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
if err != nil {
	log.Fatal(err)
}
defer db.Close()

store, err := sqlstore.New(
	db,
	sqlstore.WithDialect(sqlstore.DialectSQLite),
	sqlstore.WithVisibilityTimeout(1*time.Minute),
)
if err != nil {
	log.Fatal(err)
}
if err := store.EnsureSchema(context.Background()); err != nil {
	log.Fatal(err)
}
```

### MySQL 8+

```go
db, err := sql.Open("mysql", "user:pass@tcp(127.0.0.1:3306)/app")
if err != nil {
	log.Fatal(err)
}
defer db.Close()

store, err := sqlstore.New(
	db,
	sqlstore.WithDialect(sqlstore.DialectMySQL),
	sqlstore.WithTableName("background_jobs"),
)
if err != nil {
	log.Fatal(err)
}
if err := store.EnsureSchema(context.Background()); err != nil {
	log.Fatal(err)
}
```

---

## Referência da API

### Dialetos (`Dialect`)

- `DialectSQLite`: usa placeholders `?`, DDL com `CREATE INDEX IF NOT EXISTS` e seleção em transação sem `FOR UPDATE SKIP LOCKED`.
- `DialectPostgres`: usa placeholders posicionais `$1, $2, ...`, DDL com `CREATE INDEX IF NOT EXISTS` e `FOR UPDATE SKIP LOCKED` na reserva atômica.
- `DialectMySQL`: usa placeholders `?`, índice inline no `CREATE TABLE IF NOT EXISTS` e `FOR UPDATE SKIP LOCKED` na reserva atômica.
- `(d Dialect) Valid() bool`: verifica se o dialeto é suportado.

### Construtor e Opções

- `New(db *sql.DB, opts ...Option) (*Store, error)`: cria o store validando `db`, dialeto e nome da tabela.
- `WithDialect(d Dialect)`: define o dialeto SQL (padrão `DialectSQLite`).
- `WithTableName(name string)`: define o nome da tabela (padrão `"gosdk_queue_jobs"`), validado estritamente contra `[a-zA-Z0-9_]` para prevenir SQL injection.
- `WithClock(fn func() time.Time)`: injeta relógio determinístico para testes e controle de tempo.
- `WithDefaultMaxAttempts(n int)`: define o padrão de `MaxAttempts` quando `job.MaxAttempts == 0` (padrão `3`).
- `WithVisibilityTimeout(d time.Duration)`: define por quanto tempo um job em `processing` permanece reservado antes de voltar a ficar elegível para redelivery (padrão `5m`).

### Métodos de `Store`

- `EnsureSchema(ctx context.Context) error`: cria a tabela e o índice em `(status, run_at)` de forma idempotente.
- `Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)`: valida o job, aplica defaults e insere com status `pending`.
- `Dequeue(ctx context.Context) (*queue.Job, error)`: reserva atomicamente em transação o próximo job pronto (`pending` com `run_at <= now` ou `processing` com visibility timeout expirado), incrementa `attempts` e atualiza `locked_until`. Retorna `(nil, queue.ErrEmpty)` quando não há jobs prontos.
- `Ack(ctx context.Context, jobID string) error`: remove o job em `processing` após sucesso ou retorna `queue.ErrJobNotFound`.
- `Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error`: grava `last_error`; se `attempts >= max_attempts` (ou `cause` envolver `queue.ErrUnknownHandler`), move para `dead`; caso contrário, reagenda como `pending` em `retryAt`.
- `DeadLetters(ctx context.Context) ([]queue.Job, error)`: lista todos os jobs com status `dead`.
- `RequeueDead(ctx context.Context, jobID string) error`: move um job de `dead` de volta para `pending`, zerando `attempts`, `locked_until` e `last_error` com `run_at = now`.
- `Stats(ctx context.Context) (Stats, error)`: retorna a contagem atual de jobs em `Pending`, `Processing` e `Dead`.
- `Dialect() Dialect` e `TableName() string`: inspecionam a configuração ativa do store.

### Erros Sentinela

- `ErrNilDB`: `db` nulo passado para `New`.
- `ErrInvalidTableName`: nome de tabela vazio ou com caracteres fora de `[a-zA-Z0-9_]`.
- `ErrInvalidDialect`: dialeto não suportado passado para `WithDialect`.
- Erros herdados do contrato `queue.Queue`: `queue.ErrEmpty`, `queue.ErrJobNotFound`, `queue.ErrInvalidJob`.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

