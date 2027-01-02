# `modules/calendar/sync/google`: Sincronização com Google Calendar

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/calendar/sync/google.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/calendar/sync/google)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../../../LICENSE)

O módulo `modules/calendar/sync/google` sincroniza agendas e eventos do
`modules/calendar` com o Google Calendar através do conector oficial
`connectors/composio/google-calendar`. Suporta envio (`PushEvent`), importação
(`PullRange`) e sincronização bidirecional (`Sync`) com idempotência garantida
por `ExternalSource` e `ExternalID`.

Use este módulo quando sua aplicação precisar de:

- Sincronização bidirecional entre `modules/calendar` e Google Calendar.
- Criação automática de salas Google Meet via `WithCreateMeetingRoom(true)`.
- Testes offline determinísticos usando implementações falsas de `RemoteClient`.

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
go get github.com/promovaweb/go-sdk/modules/calendar/sync/google
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/calendar/sync/google`
- **Pacote:** `google`
- **Dependências internas:** `modules/calendar`, `connectors/composio/google-calendar`, `core/tenant`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todas as operações de `Syncer` exigem um tenant válido no `context.Context`
via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.

### Idempotência por `ExternalID`

Eventos sincronizados gravam `ExternalSource` (padrão `"google"`) e
`ExternalID`. Reexecutar `PullRange` ou `Sync` no mesmo intervalo atualiza os
registros existentes sem criar duplicatas.

### Arquitetura do Pacote

```text
modules/calendar/sync/google/
  remote.go   -> interface RemoteClient e tipos remotos
  adapter.go  -> ComposioAdapter sobre connectors/composio/google-calendar
  syncer.go   -> Syncer e SyncReport (PushEvent, PullRange, Sync)
```

---

## Exemplos de Uso

### 1. Sincronização Bidirecional Completa

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	gcal "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/calendar"
	gcalSync "github.com/promovaweb/go-sdk/modules/calendar/sync/google"
)

func main() {
	ctx, err := tenant.WithTenant(context.Background(), "clinica-acme")
	if err != nil {
		log.Fatal(err)
	}

	base, err := composio.NewClient(composio.WithAPIKey("sua-chave-composio"))
	if err != nil {
		log.Fatal(err)
	}
	gcalClient, err := gcal.NewClient(
		base,
		gcal.WithConnectedAccountID("ca_sua_conta_google"),
	)
	if err != nil {
		log.Fatal(err)
	}

	adapter, err := gcalSync.NewComposioAdapter(
		gcalClient,
		gcalSync.WithAdapterTimezone("America/Sao_Paulo"),
		gcalSync.WithCreateMeetingRoom(true),
	)
	if err != nil {
		log.Fatal(err)
	}

	calSvc := calendar.NewService(calendar.NewMemoryStore())
	syncer := gcalSync.NewSyncer(calSvc, adapter, gcalSync.WithRemoteCalendarID("primary"))

	from := time.Now().UTC().Truncate(24 * time.Hour)
	to := from.Add(7 * 24 * time.Hour)

	report, err := syncer.Sync(ctx, "dra-ana", "primary", from, to)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf(
		"Locais criados=%d atualizados=%d | Remotos criados=%d atualizados=%d | Erros=%d\n",
		report.CreatedLocal,
		report.UpdatedLocal,
		report.CreatedRemote,
		report.UpdatedRemote,
		len(report.Errors),
	)
}
```

### 2. Push de um Evento Específico

```go
ev, err := syncer.PushEvent(ctx, "dra-ana", eventID)
if err != nil {
	return err
}
fmt.Println("ExternalID:", ev.ExternalID)
```

---

## Persistência

Este submódulo não possui tabelas próprias; os metadados `ExternalSource` e
`ExternalID` são persistidos no `modules/calendar` (`MemoryStore` ou `SQLStore`
com `calendar.Migrations()`).

---

## Referência Completa da API

### `ComposioAdapter`

- `NewComposioAdapter(client *gcal.Client, opts ...AdapterOption) (*ComposioAdapter, error)`
- `WithAdapterTimezone(tz string)`: fuso horário IANA padrão (padrão `"UTC"`).
- `WithCreateMeetingRoom(enabled bool)`: solicita criação automática de sala Google Meet.
- `WithSendUpdates(mode string)`: controla notificações (`"all"`, `"externalOnly"`, `"none"`).

### `Syncer`

- `NewSyncer(calSvc *calendar.Service, remote RemoteClient, opts ...SyncOption) *Syncer`
- `WithRemoteCalendarID(id string)`: agenda remota padrão (padrão `"primary"`).
- `WithSource(source string)`: valor de `Event.ExternalSource` (padrão `"google"`).
- `PushEvent(ctx, calendarID, eventID) (calendar.Event, error)`
- `PushEventTo(ctx, calendarID, remoteCalendarID, eventID) (calendar.Event, error)`
- `PullRange(ctx, calendarID, remoteCalendarID, from, to) (SyncReport, error)`
- `Sync(ctx, calendarID, remoteCalendarID, from, to) (SyncReport, error)`

---

## Testes Offline

```bash
cd modules/calendar/sync/google && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../../../LICENSE) para mais detalhes.
