# `modules/calendar/sync/google`: Sincronização com Google Calendar

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/calendar/sync/google.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/calendar/sync/google)

O módulo `modules/calendar/sync/google` sincroniza agendas e eventos do `modules/calendar` com o Google Calendar através do conector oficial `connectors/composio/google-calendar`.

Todas as operações de `Syncer` são fail-closed em relação ao tenant: sem um identificador válido no `context.Context` via `tenant.FromContext`, o sincronizador retorna `tenant.ErrMissingTenant`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/calendar/sync/google
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/calendar/sync/google`
- **Pacote:** `google`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `modules/calendar`, `connectors/composio/google-calendar` e `core/tenant`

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

## Exemplo Completo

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

	// 1. Inicializa o cliente Composio + Google Calendar com ConnectedAccountID.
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

	// 2. Cria o adaptador remoto e o serviço de agendas local.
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

	// 3. Sincroniza bidirecionalmente a semana atual.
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

---

## Referência da API

### `RemoteClient` e `ComposioAdapter`

- **`RemoteClient`**: interface que abstrai `CreateEvent`, `UpdateEvent`, `DeleteEvent` e `ListEvents` no Google Calendar, permitindo uso com `ComposioAdapter` em produção ou implementações falsas offline em testes.
- **`NewComposioAdapter(client *gcal.Client, opts ...AdapterOption) (*ComposioAdapter, error)`**: conecta diretamente ao cliente de `connectors/composio/google-calendar` (que já carrega `ConnectedAccountID` e/ou `UserID`).
- Opções do adaptador:
  - `WithAdapterTimezone(tz string)`: fuso horário IANA padrão ao enviar horários (padrão `"UTC"`).
  - `WithCreateMeetingRoom(enabled bool)`: solicita criação automática de sala Google Meet.
  - `WithSendUpdates(mode string)`: controla notificações (`"all"`, `"externalOnly"`, `"none"`).

### `Syncer` e `SyncReport`

- **`NewSyncer(calSvc *calendar.Service, remote RemoteClient, opts ...SyncOption) *Syncer`**
  - `WithRemoteCalendarID(id string)`: define a agenda remota padrão (padrão `"primary"`).
  - `WithSource(source string)`: define o valor gravado em `Event.ExternalSource` (padrão `"google"`).
- **`PushEvent(ctx, calendarID, eventID) (calendar.Event, error)`**: cria ou atualiza o evento local no Google Calendar de forma idempotente e grava `ExternalSource="google"` e `ExternalID` no evento local.
- **`PushEventTo(ctx, calendarID, remoteCalendarID, eventID) (calendar.Event, error)`**: variante de `PushEvent` informando a agenda remota explicitamente.
- **`PullRange(ctx, calendarID, remoteCalendarID, from, to) (SyncReport, error)`**: importa ou atualiza eventos do Google Calendar no intervalo `[from, to)` com idempotência via `FindByExternalID`, mapeando título, descrição, local, horários, participantes, link de reunião, disponibilidade e status.
- **`Sync(ctx, calendarID, remoteCalendarID, from, to) (SyncReport, error)`**: executa sincronização bidirecional (pull remoto seguido de push dos eventos locais não recém-importados) e retorna `SyncReport` com `CreatedLocal`, `UpdatedLocal`, `CreatedRemote`, `UpdatedRemote` e `Errors`.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

