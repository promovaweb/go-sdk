# `modules/chat/provider/orkesio`: Provider Oficial da Orkesio para `modules/chat`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/chat/provider/orkesio.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/chat/provider/orkesio)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../../../LICENSE)

O módulo `modules/chat/provider/orkesio` (pacote `orkesiochat`) implementa o
contrato oficial `chat.Provider`, o sincronizador idempotente (`Syncer`), o
receptor de webhooks (`WebhookHandler`) e a ponte em tempo real (`SSEBridge`)
sobre a API da Orkesio (`*.orkesio.dev`, autenticação por headers `token` e
`inboxid` via `connectors/orkesio`).

Use este módulo quando sua aplicação precisar de:

- Envio e recebimento de mensagens WhatsApp/Instagram no motor `modules/chat`.
- Sincronização inicial e incremental idempotente de contatos e conversas.
- Recebimento seguro de webhooks com validação de segredo em tempo constante.
- Ponte SSE em tempo real com reconexão automática.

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

## Instalação e Dependências

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/chat/provider/orkesio
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/chat/provider/orkesio`
- **Pacote:** `orkesiochat`
- **Dependências internas:** `connectors/orkesio`, `core/tenant`, `modules/chat`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Tanto o `Syncer` quanto o `WebhookHandler` operam em modo fail-closed: sem um
tenant válido resolvido via `context.Context` ou `WithTenantResolver`, nenhuma
mensagem ou conversa é gravada no `chat.Service`.

### Sanitização de Credenciais

Tokens da Orkesio são automaticamente redigidos antes de retornar erros ao
chamador, evitando vazamento em logs de observabilidade.

### Arquitetura do Pacote

```text
modules/chat/provider/orkesio/
  provider.go  -> Provider (implementa chat.Provider)
  sync.go      -> Syncer (sincronização idempotente)
  realtime.go  -> WebhookHandler e SSEBridge
```

---

## Exemplos de Uso

### 1. Conectar Provider, Syncer e Webhook ao `chat.Service`

```go
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/chat"
	orkesiochat "github.com/promovaweb/go-sdk/modules/chat/provider/orkesio"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	client, err := orkesio.NewClient(
		orkesio.WithBaseURL("https://sua-instancia.orkesio.dev"),
		orkesio.WithToken(orkesio.NewSecret("seu-token-da-orkesio")),
		orkesio.WithInboxID("inb_principal"),
	)
	if err != nil {
		log.Fatal(err)
	}

	provider, err := orkesiochat.NewProvider(client)
	if err != nil {
		log.Fatal(err)
	}

	svc := chat.NewService(chat.NewMemoryStore(), chat.WithEventBus(bus))
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:       "WhatsApp Orkesio",
		Channel:    chat.ChannelWhatsApp,
		ExternalID: "inb_principal",
	})
	if err != nil {
		log.Fatal(err)
	}
	svc.RegisterProvider(inbox.ID, provider)

	// Sincronização inicial e incremental idempotente
	syncer := orkesiochat.NewSyncer(svc, provider)
	if _, err := syncer.SyncInbox(ctx, inbox.ID, nil); err != nil {
		log.Fatal(err)
	}

	// Webhook HTTP da Orkesio alimentando o chat.Service em tempo real
	mux := http.NewServeMux()
	mux.Handle("/webhooks/orkesio", orkesiochat.WebhookHandler(
		svc,
		inbox.ID,
		orkesiochat.WithWebhookSecret("whsec_seu_segredo"),
		orkesiochat.WithTenantResolver(tenant.HeaderExtractor("X-Tenant-ID")),
	))
}
```

### 2. Ponte SSE em Tempo Real (`SSEBridge`)

```go
bridge := orkesiochat.NewSSEBridge(client, svc, inbox.ID)
go func() {
	if err := bridge.Run(ctx); err != nil && ctx.Err() == nil {
		log.Printf("SSEBridge encerrada: %v", err)
	}
}()
```

### 3. Canal Instagram

```go
igProvider, err := orkesiochat.NewProvider(
	client,
	orkesiochat.WithChannel(chat.ChannelInstagram),
)
_, _ = igProvider, err
```

---

## Persistência

Este submódulo não possui tabelas próprias; toda a persistência de inboxes,
conversas, mensagens e contatos é delegada ao `modules/chat` (`MemoryStore` ou
`SQLStore` com `chat.Migrations()`).

---

## Referência Completa da API

### `Provider`

Implementa `chat.Provider` com:
- `SendText`, `SendMedia` (`image`, `audio`, `video`, `document`)
- `MarkRead`, `SendPresence`
- `SyncConversations`, `SyncMessages`, `SyncContacts`
- Opção `WithChannel(chat.Channel)` (padrão `chat.ChannelWhatsApp`).

### `Syncer`

- `NewSyncer(svc *chat.Service, provider *Provider) *Syncer`
- `SyncInbox(ctx, inboxID, opts) (SyncReport, error)`

### `WebhookHandler`

- `WithWebhookSecret(secret string)`: validação em tempo constante.
- `WithTenantResolver(fn)`: resolução fail-closed do tenant.

### `SSEBridge`

- Assina o stream `GET /events` da Orkesio com reconexão automática e encerra
  de forma limpa no cancelamento do `context.Context`.

---

## Testes Offline

```bash
cd modules/chat/provider/orkesio && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../../../LICENSE) para mais detalhes.
