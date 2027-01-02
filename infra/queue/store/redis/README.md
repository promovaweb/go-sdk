# `queue/store/redis` — Fila Persistente em Redis / Valkey / Dragonfly

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/queue/store/redis.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/queue/store/redis)

O módulo `queue/store/redis` implementa a interface `queue.Queue` do pacote [`github.com/promovaweb/go-sdk/infra/queue`](../../README.md) sobre **Redis**, **Valkey** ou **Dragonfly** usando um cliente **RESP2/RESP3 nativo sobre `net.Conn`**, sem dependências externas pesadas.

Ele permite escalar o processamento assíncrono do `queue.WorkerPool` entre múltiplos processos e instâncias mantendo persistência de jobs prontos, agendados (`delayed`), em andamento (`inflight`) e falhos (`dead-letter`), além de aceitar qualquer cliente externo (como `go-redis` ou `rueidis`) por meio da interface `Commander`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/redis
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/queue/store/redis`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** apenas `github.com/promovaweb/go-sdk/infra/queue` (cliente RESP construído 100% com a biblioteca padrão do Go).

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

## Uso Básico com Redis / Valkey e `queue.WorkerPool`

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	redisqueue "github.com/promovaweb/go-sdk/infra/queue/store/redis"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := redisqueue.Dial(ctx, redisqueue.Config{
		Addr:         "127.0.0.1:6379",
		Password:     "",
		DB:           0,
		KeyPrefix:    "minhaapp:queue",
		DialTimeout:  5 * time.Second,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(4),
		queue.WithPollInterval(50*time.Millisecond),
		queue.WithBaseBackoff(500*time.Millisecond),
		queue.WithOnComplete(func(job queue.Job) {
			fmt.Printf("job concluído: %s (%s)\n", job.ID, job.Type)
		}),
		queue.WithOnError(func(job queue.Job, err error) {
			log.Printf("falha no job %s (tentativa %d): %v", job.ID, job.Attempts, err)
		}),
	)

	if err := pool.Register("email.welcome", func(ctx context.Context, job queue.Job) error {
		fmt.Printf("enviando e-mail para payload: %s\n", string(job.Payload))
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	_, err = store.Enqueue(ctx, queue.Job{
		Type:        "email.welcome",
		TenantID:    "acme",
		Payload:     json.RawMessage(`{"to":"ana@acme.com"}`),
		MaxAttempts: 3,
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

## Adaptando um Cliente Redis Externo (`Commander`)

Se a sua aplicação já utiliza um cliente Redis com pool de conexões próprio (`go-redis`, `rueidis`, etc.), basta implementar a interface `Commander` e passar para `redisqueue.New`:

```go
type meuAdapter struct {
	// cliente Redis da aplicação
}

func (a *meuAdapter) Do(ctx context.Context, args ...any) (any, error) {
	// delega para o cliente existente e devolve string, int64, []any ou nil
	return nil, nil
}

store, err := redisqueue.New(
	&meuAdapter{},
	redisqueue.WithKeyPrefix("acme:jobs"),
	redisqueue.WithDefaultMaxAttempts(5),
)
```

---

## Estrutura de Chaves no Redis

Todas as chaves usam o prefixo configurável (padrão `"gosdk:queue"`):

- **`<prefix>:ready` (`LIST`)**: fila FIFO de jobs prontos para execução (`RPUSH` / `LPOP`).
- **`<prefix>:delayed` (`ZSET`)**: jobs agendados para o futuro, pontuados pelo timestamp `RunAt.UnixNano()` (`ZADD` / `ZRANGEBYSCORE` / `ZREM`).
- **`<prefix>:inflight` (`HASH`)**: jobs atualmente em processamento, mapeados de `job.ID` para JSON (`HSET` / `HGET` / `HDEL`).
- **`<prefix>:dead` (`LIST`)**: dead-letter queue com jobs que esgotaram `MaxAttempts` ou retornaram `queue.ErrUnknownHandler` (`RPUSH` / `LRANGE`).

---

## Referência da API

### Cliente RESP e Configuração

- **`Commander` (interface)**
  - `Do(ctx context.Context, args ...any) (any, error)`: executa comandos Redis e retorna o valor RESP decodificado (`string`, `int64`, `float64`, `bool`, `[]any`, `map[string]any` ou `nil`).
- **`Config` (struct)**
  - `Addr string`: endereço `host:porta` (padrão `"127.0.0.1:6379"`).
  - `Username string`: usuário ACL opcional para `AUTH <user> <pass>`.
  - `Password string`: senha opcional para `AUTH`.
  - `DB int`: índice do banco lógico para `SELECT` quando maior que zero.
  - `DialTimeout`, `ReadTimeout`, `WriteTimeout time.Duration`: timeouts de rede (padrão `5s`).
  - `TLSConfig *tls.Config`: configuração TLS opcional para conexões criptografadas.
  - `KeyPrefix string`: prefixo das chaves no Redis (padrão `"gosdk:queue"`).
- **`RESPClient`**
  - `DialClient(cfg Config) (*RESPClient, error)`: abre conexão TCP/TLS, autentica e seleciona o DB.
  - `DialClientContext(ctx context.Context, cfg Config) (*RESPClient, error)`: variante com `context.Context`.
  - `Do(ctx context.Context, args ...any) (any, error)`: execução thread-safe com suporte a cancelamento de contexto e reconexão automática após erro de transporte.
  - `Close() error`: encerra a conexão subjacente.

### Store e Opções

- **`Dial(ctx context.Context, cfg Config, opts ...Option) (*Store, error)`**: conecta via `RESPClient` e devolve um `Store` pronto para uso.
- **`New(cmd Commander, opts ...Option) (*Store, error)`**: cria um `Store` sobre qualquer `Commander`.
- **Opções (`Option`)**:
  - `WithKeyPrefix(prefix string)`: define o namespace de chaves no Redis.
  - `WithClock(fn func() time.Time)`: injeta relógio determinístico para testes offline.
  - `WithDefaultMaxAttempts(n int)`: define o padrão de `MaxAttempts` quando `job.MaxAttempts == 0` (padrão `3`).
  - `WithIDGenerator(fn func() string)`: substitui o gerador automático de IDs.
- **Métodos de `Store`** (implementa `queue.Queue`):
  - `Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)`
  - `Dequeue(ctx context.Context) (*queue.Job, error)`
  - `Ack(ctx context.Context, jobID string) error`
  - `Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error`
  - `DeadLetters(ctx context.Context) ([]queue.Job, error)`
  - `Close() error`

### Erros

- `ErrNilCommander`: `New` chamado com `Commander` nulo.
- `ErrClientClosed`: comando executado após `RESPClient.Close()`.
- `ErrProtocol`: frame RESP malformado recebido do servidor.
- `*ReplyError`: erro retornado pelo servidor Redis (`-ERR ...` ou `!` no RESP3).
- Erros sentinela do contrato `queue.Queue`: `queue.ErrEmpty`, `queue.ErrJobNotFound`, `queue.ErrInvalidJob` e `queue.ErrUnknownHandler`.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

