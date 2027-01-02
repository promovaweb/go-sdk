# `queue/store/rabbitmq` — Backend RabbitMQ (AMQP 0-9-1) para `queue.Queue`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq)

O submódulo `queue/store/rabbitmq` implementa o contrato [`queue.Queue`](../../README.md) sobre **RabbitMQ (AMQP 0-9-1)** utilizando `github.com/rabbitmq/amqp091-go`, mantendo o módulo principal `queue` livre de dependências externas.

Ele oferece persistência de mensagens (`DeliveryMode: Persistent`), controle thread-safe de entregas em andamento (`inflight`), reagendamento e backoff via fila de retry com TTL (`Expiration` + `x-dead-letter-exchange`) e inspeção segura da dead-letter queue (DLQ) sem perda de mensagens.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq
```

- **Módulo:** `github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** `github.com/promovaweb/go-sdk/infra/queue`, `github.com/rabbitmq/amqp091-go`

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

## Topologia AMQP

Ao chamar `EnsureTopology(ctx)`, o `Store` declara de forma idempotente os seguintes recursos duráveis:

- **Exchange direct** (`gosdk.jobs` por padrão): recebe todas as publicações e roteia pelas routing keys das filas.
- **Fila principal** (`gosdk.jobs.main`): consome jobs prontos para execução; configurada com `x-dead-letter-exchange` apontando para a exchange principal e `x-dead-letter-routing-key` apontando para a DLQ.
- **Fila de retry** (`gosdk.jobs.retry`): recebe jobs agendados no futuro (`RunAt > now`) ou falhas reagendadas com `Expiration` em milissegundos; configurada com `x-dead-letter-exchange` apontando de volta para a fila principal assim que o TTL expira.
- **Dead-Letter Queue (DLQ)** (`gosdk.jobs.dlq`): armazena jobs que atingiram `MaxAttempts`, falharam com `queue.ErrUnknownHandler` ou possuíam payload JSON inválido.

---

## Uso com `rabbitmq.Dial` e `queue.WorkerPool`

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
	"github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, closeStore, err := rabbitmq.Dial(
		"amqp://guest:guest@localhost:5672/",
		rabbitmq.WithExchange("app.jobs"),
		rabbitmq.WithQueueName("app.jobs.main"),
		rabbitmq.WithRetryQueue("app.jobs.retry"),
		rabbitmq.WithDeadLetterQueue("app.jobs.dlq"),
		rabbitmq.WithDefaultMaxAttempts(3),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := closeStore(); err != nil {
			log.Printf("erro ao fechar RabbitMQ: %v", err)
		}
	}()

	if err := store.EnsureTopology(ctx); err != nil {
		log.Fatal(err)
	}

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(4),
		queue.WithPollInterval(50*time.Millisecond),
		queue.WithBaseBackoff(500*time.Millisecond),
		queue.WithOnComplete(func(job queue.Job) {
			fmt.Printf("job concluído: %s (%s)\n", job.ID, job.Type)
		}),
		queue.WithOnError(func(job queue.Job, err error) {
			log.Printf("erro no job %s (tentativa %d/%d): %v",
				job.ID, job.Attempts, job.MaxAttempts, err)
		}),
	)

	if err := pool.Register("email.welcome", func(ctx context.Context, job queue.Job) error {
		fmt.Printf("enviando e-mail: %s\n", string(job.Payload))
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

## Referência da API

### Conexão e Abstração de Canal

- **`Channel` (interface)**: abstrai `ExchangeDeclare`, `QueueDeclare`, `QueueBind`, `PublishWithContext`, `Get`, `Ack`, `Nack` e `Close` para permitir testes determinísticos offline.
- **`AMQPChannel`**: adaptador concreto sobre `*amqp091.Channel`, construído via `NewAMQPChannel(ch *amqp091.Channel) Channel`.
- **`Dial(url string, opts ...Option) (*Store, func() error, error)`**: abre conexão AMQP, cria o canal, instancia o `Store` e devolve uma função idempotente de encerramento de canal e conexão.

### Store e Opções

- **`New(ch Channel, opts ...Option) (*Store, error)`**: cria um `Store` que implementa `queue.Queue` com acesso serializado ao canal AMQP.
- **`WithExchange(name string)`**: define o nome da exchange direct (padrão `gosdk.jobs`).
- **`WithQueueName(name string)`**: define o nome da fila principal (padrão `gosdk.jobs.main`).
- **`WithDeadLetterQueue(name string)`**: define o nome da fila DLQ (padrão `gosdk.jobs.dlq`).
- **`WithRetryQueue(name string)`**: define o nome da fila de retry com TTL (padrão `gosdk.jobs.retry`).
- **`WithClock(fn func() time.Time)`**: injeta relógio customizado para timestamps e cálculo de `Expiration`.
- **`WithDefaultMaxAttempts(n int)`**: define o padrão de `MaxAttempts` quando o job chega com `0` (padrão `3`).

### Métodos Principais

- **`EnsureTopology(ctx context.Context) error`**: declara exchange, fila principal, fila de retry, DLQ e bindings.
- **`Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)`**: valida, aplica defaults e publica JSON persistente na fila principal ou na fila de retry (quando `RunAt > now`).
- **`Dequeue(ctx context.Context) (*queue.Job, error)`**: consome via `Get(queue, autoAck=false)`, incrementa `Attempts`, registra o `deliveryTag` em `inflight` e retorna `(nil, queue.ErrEmpty)` quando vazia.
- **`Ack(ctx context.Context, jobID string) error`**: confirma o `deliveryTag` no broker e remove o job de `inflight`.
- **`Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error`**: atualiza `LastError`, republica na DLQ (se `Attempts >= MaxAttempts` ou `queue.ErrUnknownHandler`) ou na fila de retry com `Expiration` calculado de `retryAt - now`, e só então confirma a entrega original.
- **`DeadLetters(ctx context.Context) ([]queue.Job, error)`**: inspeciona as mensagens da DLQ e faz requeue individual (`Nack(tag, false, true)`) para não perder mensagens nem interferir em jobs em andamento.
- **`InFlight() int`**: retorna a quantidade atual de jobs reivindicados aguardando `Ack` ou `Nack`.

### Erros Sentinela

- **`ErrNilChannel`**: retornado por `New` quando o `Channel` informado é `nil`.
- **`ErrEmptyURL`**: retornado por `Dial` quando a URL AMQP está vazia.
- Além dos erros padrão do módulo `queue` (`queue.ErrEmpty`, `queue.ErrJobNotFound`, `queue.ErrInvalidJob`, `queue.ErrUnknownHandler`).

---


---

## Guia de Integração e Boas Práticas

O módulo `infra/queue/store/rabbitmq` (`github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Channel`, `AMQPChannel`, `Option`, `Store`.
- **Opções `With*`:** `WithExchange`, `WithQueueName`, `WithDeadLetterQueue`, `WithRetryQueue`, `WithClock`, `WithDefaultMaxAttempts`.
- **Construtores e funções:** `NewAMQPChannel`, `Dial`, `New`.
- **Métodos principais:** `ExchangeDeclare`, `QueueDeclare`, `QueueBind`, `PublishWithContext`, `Get`, `Ack`, `Nack`, `Close`, `EnsureTopology`, `Enqueue`, `Dequeue`, `DeadLetters`, `InFlight`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd infra/queue/store/rabbitmq && GOWORK=off go vet ./...
cd infra/queue/store/rabbitmq && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

