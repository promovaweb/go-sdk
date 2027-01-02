# `infra/queue/store/supabase`

Driver Supabase Queues (pgmq via API REST/Postgres) para `infra/queue`. Permite enfileirar, reservar e confirmar mensagens usando a infraestrutura Supabase já existente no projeto.

## Visão Geral e Casos de Uso

Use `infra/queue/store/supabase` quando você precisa de:

- Filas duráveis sobre o banco Supabase sem provisionar Redis ou RabbitMQ.
- Integração direta com `infra/queue.WorkerPool` e `infra/jobs.Dispatcher`.
- Testes offline simulando a API REST com `httptest.Server`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/supabase
```

Nenhuma dependência externa ou pacote de sistema é necessário.

## Exemplos Completos de Código em Go

### 1. Enfileirando uma mensagem no Supabase

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/queue"
	sbqueue "github.com/promovaweb/go-sdk/infra/queue/store/supabase"
)

func main() {
	ctx := context.Background()
	q, err := sbqueue.New(sbqueue.Config{
		URL:       os.Getenv("SUPABASE_URL"),
		APIKey:    os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		QueueName: "default",
	})
	if err != nil {
		log.Fatal(err)
	}

	err = q.Enqueue(ctx, queue.Message{
		Topic:   "webhooks.deliver",
		Payload: []byte(`{"event":"invoice.paid"}`),
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

## Referência Completa da API

- `Config`: `URL`, `APIKey`, `QueueName` e opções HTTP.
- `New(cfg Config, opts ...Option) (*Store, error)`: retorna um driver que implementa `queue.Queue`.

## Testes Offline

```bash
go test -race ./infra/queue/store/supabase/...
```

## Links Relacionados

- Núcleo `infra/queue`: [`queue.md`](queue.md)
- Driver Supabase DB: [`db-supabase.md`](db-supabase.md)
