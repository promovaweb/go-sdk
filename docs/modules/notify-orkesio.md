# `infra/notify/driver/orkesio`

Driver Orkesio (WhatsApp) para `infra/notify`. Envia notificações diretamente para o WhatsApp usando a API da Orkesio em Go puro.

## Visão Geral e Casos de Uso

- Alertas transacionais e notificações críticas entregues no WhatsApp.
- Integração direta com o hub `infra/notify` mantendo histórico de entrega.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/notify/driver/orkesio
```

## Exemplo em Go

```go
package main

import (
	"log"
	"os"

	notifyorkesio "github.com/promovaweb/go-sdk/infra/notify/driver/orkesio"
)

func newOrkesioChannel() *notifyorkesio.Channel {
	ch, err := notifyorkesio.New(notifyorkesio.Config{
		BaseURL: os.Getenv("ORKESIO_BASE_URL"),
		APIKey:  os.Getenv("ORKESIO_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}
	return ch
}
```

## Testes Offline

```bash
go test -race ./infra/notify/driver/orkesio/...
```

## Links Relacionados

- Núcleo `infra/notify`: [`notify.md`](notify.md)
- Catálogo de conectores: [`../connectors.md`](../connectors.md)
