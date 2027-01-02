# `infra/queue/store/cloudflare`

Driver Cloudflare Queues para `infra/queue`. Permite publicar e consumir mensagens na Cloudflare via API REST em Go puro, mantendo compatibilidade com `infra/queue.WorkerPool` e `infra/jobs.Dispatcher`.

## Visão Geral e Casos de Uso

Use `infra/queue/store/cloudflare` quando você precisa de:

- Filas gerenciadas sem manter brokers como Redis ou RabbitMQ.
- Integrar workers Go rodando em containers/VPS com **Cloudflare Queues**.
- Publicação de jobs a partir da API e consumo com *ack* explícito.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/queue/store/cloudflare
```

Nenhuma dependência de sistema é necessária.

## Exemplos Completos de Código em Go

### 1. Publicando e processando mensagens com `WorkerPool`

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/infra/queue"
	cfqueue "github.com/promovaweb/go-sdk/infra/queue/store/cloudflare"
)

func main() {
	ctx := context.Background()
	q, err := cfqueue.New(cfqueue.Config{
		AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		QueueID:   os.Getenv("CLOUDFLARE_QUEUE_ID"),
		APIToken:  os.Getenv("CLOUDFLARE_API_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}

	if err := q.Enqueue(ctx, queue.Message{Topic: "emails.send", Payload: []byte(`{"to":"ana@example.com"}`)}); err != nil {
		log.Fatal(err)
	}
}
```

## Referência Completa da API

- `Config`: `AccountID`, `QueueID`, `APIToken` e cliente HTTP opcional.
- `New(cfg Config, opts ...Option) (*Store, error)`: cria o driver compatível com `queue.Queue`.
- Erros de API retornam detalhes HTTP com redaction automático de `APIToken`.

## Testes Offline

```bash
go test -race ./infra/queue/store/cloudflare/...
```

## Links Relacionados

- Núcleo `infra/queue`: [`queue.md`](queue.md)
- Driver SQL: [`queue-sql.md`](queue-sql.md)
- Driver Supabase: [`queue-supabase.md`](queue-supabase.md)
