# Módulo `queue/store/redis` (`github.com/promovaweb/go-sdk/infra/queue/store/redis`)

> **Voltar:** [Índice da Documentação](../README.md) · [Módulo `queue`](./queue.md) · [README do Módulo](../../queue/store/redis/README.md)

O módulo `github.com/promovaweb/go-sdk/infra/queue/store/redis` (pacote **`redis`**) fornece uma implementação persistente e distribuída da interface `queue.Queue` sobre **Redis**, **Valkey** ou **Dragonfly**, utilizando um cliente **RESP2/RESP3 nativo sobre `net.Conn`** escrito exclusivamente com a biblioteca padrão do Go.

---

## Instalação e Isolamento de Dependências

Requer **Go 1.27+**.

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/redis
```

### Por que vive em um submódulo próprio?

- O módulo `github.com/promovaweb/go-sdk/infra/queue` permanece focado no contrato (`Queue`, `Job`), na fila em memória (`MemoryQueue`) e no `WorkerPool`, sem carregar código de protocolo de rede.
- `queue/store/redis/go.mod` depende **apenas** de `github.com/promovaweb/go-sdk/infra/queue` — zero dependências externas, zero `replace` e compatibilidade imediata com qualquer servidor que fale RESP2/RESP3.
- Permite trocar `queue.NewMemoryQueue()` (desenvolvimento e testes unitários) por `redisqueue.Dial(ctx, cfg)` (produção) sem alterar uma única linha dos handlers nem do `WorkerPool`.

---

## Arquitetura de Dados no Redis

O `Store` organiza o ciclo de vida dos jobs em quatro chaves sob o prefixo configurado (`DefaultKeyPrefix = "gosdk:queue"`):

- **`<prefix>:ready` (`LIST`)**: armazena em ordem FIFO os jobs serializados em JSON que já podem ser consumidos imediatamente.
- **`<prefix>:delayed` (`ZSET`)**: armazena jobs futuros com score igual a `job.RunAt.UnixNano()`.
- **`<prefix>:inflight` (`HASH`)**: rastreia jobs atualmente reivindicados por workers (`job.ID -> JSON`), preservando `Attempts` atualizado e metadados para eventual `Nack`.
- **`<prefix>:dead` (`LIST`)**: acumula jobs que atingiram `MaxAttempts` ou falharam com `queue.ErrUnknownHandler`.

### Fluxo das Operações

1. **`Enqueue`**:
   - Valida o `Job`, gera ID único via `crypto/rand` quando vazio, aplica `defaultMaxAttempts` (`3`) e preenche `CreatedAt`/`RunAt`.
   - Se `RunAt <= now`, executa `RPUSH <prefix>:ready <json>`.
   - Se `RunAt > now`, executa `ZADD <prefix>:delayed <RunAt.UnixNano()> <json>`.
2. **`Dequeue`**:
   - Promove jobs vencidos executando `ZRANGEBYSCORE <prefix>:delayed -inf <now.UnixNano()>`. Para cada item retornado, executa `ZREM` e somente faz `RPUSH` em `<prefix>:ready` se `ZREM` devolver `> 0` — evitando duplicação quando múltiplos workers consultam concorrentemente.
   - Executa `LPOP <prefix>:ready`. Se o retorno for `nil`, devolve `(nil, queue.ErrEmpty)`.
   - Incrementa `job.Attempts`, grava o estado atualizado via `HSET <prefix>:inflight <job.ID> <json>` e devolve uma cópia defensiva.
3. **`Ack`**:
   - Executa `HDEL <prefix>:inflight <jobID>`. Se o resultado for `0`, devolve `queue.ErrJobNotFound`.
4. **`Nack`**:
   - Lê o job em `<prefix>:inflight` via `HGET` e o remove com `HDEL` (retornando `queue.ErrJobNotFound` se ausente).
   - Registra `LastError = cause.Error()`.
   - Se `job.Attempts >= job.MaxAttempts` ou `errors.Is(cause, queue.ErrUnknownHandler)`, move para `<prefix>:dead` via `RPUSH`.
   - Caso contrário, reagenda com `RunAt = retryAt`: se `retryAt <= now`, envia para `<prefix>:ready` (`RPUSH`); se futuro, envia para `<prefix>:delayed` (`ZADD`).
5. **`DeadLetters`**:
   - Executa `LRANGE <prefix>:dead 0 -1` e retorna cópias defensivas de todos os jobs armazenados.

---

## Cliente RESP2/RESP3 Nativo e Interface `Commander`

### `RESPClient`

O `RESPClient` fala o protocolo RESP diretamente sobre `net.Conn` (TCP puro ou TLS via `Config.TLSConfig`):

- **Autenticação e seleção de banco:** executa `AUTH <pass>` ou `AUTH <user> <pass>` (ACL do Redis 6+) e `SELECT <db>` automaticamente na conexão e em reconexões.
- **Tipos RESP decodificados:** Simple String (`+`), Simple Error (`-`), Integer (`:`), Bulk String (`$`), Array (`*`), Null (`$-1`, `*-1`, `_`), Boolean (`#`), Double (`,`), Blob Error (`!`), Verbatim String (`=`), Set (`~`) e Map (`%`).
- **Concorrência e cancelamento:** protegido por `sync.Mutex`, respeita deadlines de `ctx` combinados com `ReadTimeout`/`WriteTimeout` usando `context.AfterFunc` para interromper leituras/escritas bloqueadas. Erros de servidor (`*ReplyError`) mantêm a conexão reaproveitável; erros de transporte fecham a conexão para reconexão limpa na próxima chamada.

### Injeção de Cliente Externo (`Commander`)

Para projetos que já possuem um cliente Redis configurado com pool ou Sentinel/Cluster, basta adaptar o método `Do(ctx context.Context, args ...any) (any, error)` e construir o store com `New(cmd, opts...)`.

---

## Exemplo Completo com TLS, ACL e `WorkerPool`

```go
package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	redisqueue "github.com/promovaweb/go-sdk/infra/queue/store/redis"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store, err := redisqueue.Dial(ctx, redisqueue.Config{
		Addr:         "valkey.interno:6380",
		Username:     "worker",
		Password:     "segredo",
		DB:           2,
		KeyPrefix:    "producao:queue",
		DialTimeout:  3 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		TLSConfig:    &tls.Config{MinVersion: tls.VersionTLS12},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(8),
		queue.WithPollInterval(25*time.Millisecond),
		queue.WithBaseBackoff(250*time.Millisecond),
	)

	if err := pool.Register("invoice.sync", func(ctx context.Context, job queue.Job) error {
		log.Printf("sincronizando fatura %s (tenant=%s)", job.ID, job.TenantID)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	_, err = store.Enqueue(ctx, queue.Job{
		Type:        "invoice.sync",
		TenantID:    "tenant_01",
		Payload:     json.RawMessage(`{"invoice_id":"inv_987"}`),
		MaxAttempts: 5,
		RunAt:       time.Now().Add(2 * time.Second),
	})
	if err != nil {
		log.Fatal(err)
	}

	if err := pool.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
```

---

## Testes 100% Offline

A suíte de testes de `queue/store/redis` inclui um servidor RESP TCP em memória (`mockredis_test.go`) escutando em `127.0.0.1:0` com suporte a `PING`, `AUTH`, `SELECT`, `RPUSH`, `LPOP`, `LRANGE`, `ZADD`, `ZRANGEBYSCORE`, `ZREM`, `HSET`, `HGET` e `HDEL`. Isso permite validar `RESPClient`, `Store` e `queue.WorkerPool` de ponta a ponta sem depender de containers ou rede externa, com detector de race conditions (`go test -race ./...`).

---

## Referência da API

- **Construtores:**
  - `DialClient(cfg Config) (*RESPClient, error)`
  - `DialClientContext(ctx context.Context, cfg Config) (*RESPClient, error)`
  - `Dial(ctx context.Context, cfg Config, opts ...Option) (*Store, error)`
  - `New(cmd Commander, opts ...Option) (*Store, error)`
- **Opções (`Option`):**
  - `WithKeyPrefix(prefix string)`
  - `WithClock(fn func() time.Time)`
  - `WithDefaultMaxAttempts(n int)`
  - `WithIDGenerator(fn func() string)`
- **Erros exportados:**
  - `ErrNilCommander`, `ErrClientClosed`, `ErrProtocol`, `*ReplyError`.
