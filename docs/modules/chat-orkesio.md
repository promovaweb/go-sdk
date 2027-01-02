# Provider Orkesio (`modules/chat/provider/orkesio`)

O pacote `orkesiochat` (`github.com/promovaweb/go-sdk/modules/chat/provider/orkesio`) conecta o motor headless `modules/chat` à API da Orkesio (`*.orkesio.dev`), utilizando `connectors/orkesio` com autenticação por headers `token` e `inboxid`.

## Visão Geral e Casos de Uso

Escolha `modules/chat/provider/orkesio` quando sua aplicação precisar de:

- **WhatsApp e Instagram via Orkesio**: envie e receba mensagens mantendo o `modules/chat` como núcleo desacoplado.
- **Sincronização inicial e incremental**: use `Syncer` para importar contatos, conversas e mensagens sem duplicar registros.
- **Webhooks seguros**: `WebhookHandler` valida o segredo em tempo constante (Standard Webhooks ou `X-Webhook-Secret`).
- **Tempo real via SSE**: `SSEBridge` consome `GET /events` da Orkesio e publica eventos no `runtime/events.Bus`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/chat/provider/orkesio
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/chat/provider/orkesio`
- **Go:** `1.27+`
- **Dependências internas:** `core/tenant`, `modules/chat`, `connectors/orkesio` e `runtime/events`

## Arquitetura e Segurança

- **Isolamento entre inboxes**: cada operação do `Provider` usa `client.ForInbox(inboxExternalID)` quando informado, sem mutar o cliente compartilhado.
- **Fail-closed por tenant**: `Syncer`, `WebhookHandler` e `SSEBridge` exigem tenant válido no contexto (`tenant.ErrMissingTenant`).
- **Redação de segredos**: tokens e credenciais da Orkesio são redigidos de mensagens de erro antes de retornarem ao chamador.
- **Comparação em tempo constante**: `WebhookHandler` protege contra timing attacks na validação de segredo.

## Exemplos Completos de Código

### 1. Configurar o `Provider` para Instagram ou WhatsApp

```go
package main

import (
	"log"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/modules/chat"
	orkesiochat "github.com/promovaweb/go-sdk/modules/chat/provider/orkesio"
)

func newOrkesioProvider(client *orkesio.Client) chat.Provider {
	// Padrão: chat.ChannelWhatsApp
	provider, err := orkesiochat.NewProvider(
		client,
		orkesiochat.WithChannel(chat.ChannelInstagram),
	)
	if err != nil {
		log.Fatal(err)
	}
	return provider
}
```

### 2. Ponte SSE em tempo real (`SSEBridge`)

```go
bridge, err := orkesiochat.NewSSEBridge(
	svc,
	client,
	inbox.ID,
	orkesiochat.WithSSEInboxExternalID("inb_principal"),
)
if err != nil {
	log.Fatal(err)
}

// Encerra de forma limpa quando ctx for cancelado.
if err := bridge.Run(ctx); err != nil {
	log.Fatal(err)
}
```

## Persistência SQL, Migrations e Laravel

Este pacote não possui tabelas próprias: toda persistência ocorre via `chat.Service` e `chat.Store`.

```bash
gosdk migrations export --modules chat --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Provider`: adapta `*orkesio.Client` para `chat.Provider`.
  - `Syncer`: sincronização inicial (`since == nil`) e incremental (`since != nil`).
  - `WebhookHandler`: handler HTTP `POST` JSON com validação de segredo em tempo constante.
  - `SSEBridge`: ponte `GET /events` -> `chat.Service` -> `runtime/events.Bus`.
- **Opções:**
  - `WithChannel(ch)`: define o canal (`chat.ChannelWhatsApp` por padrão ou `chat.ChannelInstagram`).
  - `WithSSEInboxExternalID(id)`: vincula o `SSEBridge` a uma inbox externa específica.

## Testes Offline

```bash
cd modules/chat/provider/orkesio && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [Módulo principal `chat`](./chat.md)
- [Código-fonte](../../modules/chat/provider/orkesio/)
