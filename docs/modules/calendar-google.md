# Sincronização com Google Calendar (`modules/calendar/sync/google`)

O módulo isolado `github.com/promovaweb/go-sdk/modules/calendar/sync/google` conecta o motor de agendas multi-tenant `modules/calendar` ao Google Calendar por meio do conector `connectors/composio/google-calendar`.

## Visão Geral e Casos de Uso

Escolha `modules/calendar/sync/google` quando sua aplicação precisar de:

- **Espelhamento bidirecional**: mantenha eventos locais em `modules/calendar` sincronizados com agendas do Google Calendar sem duplicações.
- **Idempotência garantida**: usa `ExternalSource = "google"` e `ExternalID` para atualizar registros existentes via `FindByExternalID`.
- **Desacoplamento de transporte**: a interface `RemoteClient` permite testar todo o fluxo de sincronização offline com fakes em memória.
- **Isolamento multi-tenant**: cada chamada valida `tenant.FromContext(ctx)` antes de tocar nos dados locais ou remotos.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/calendar/sync/google
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/calendar/sync/google`
- **Go:** `1.27+`
- **Dependências internas:** `core/tenant`, `modules/calendar` e `connectors/composio/google-calendar`

## Arquitetura e Segurança

- **`RemoteClient`**: contrato enxuto (`CreateEvent`, `UpdateEvent`, `DeleteEvent`, `ListEvents`) que desacopla a sincronização do cliente HTTP.
- **`ComposioAdapter`**: implementação de `RemoteClient` que chama `*gcal.Client` (`connectors/composio/google-calendar`) usando o `ConnectedAccountID` ou `UserID` configurado.
- **`Syncer`**: orquestra `PushEvent`, `PullRange` e `Sync` com política fail-closed (`tenant.ErrMissingTenant`) e idempotência por `(ExternalSource, ExternalID)`.
- **Falha isolada por item**: em `PullRange` e `Sync`, erros em um evento individual são registrados no `SyncReport` sem abortar o restante do lote.

## Mapeamento de Campos

- **`Title` <-> `summary`**: usa `"(Sem título)"` como padrão se vier vazio do Google Calendar.
- **`Description` <-> `description`**: sincronizado nos dois sentidos.
- **`Location` <-> `location`**: texto livre.
- **`MeetingURL` <-> `hangoutLink` / `conferenceData`**: prioriza `hangoutLink` e faz fallback para a entrada de vídeo.
- **`StartsAt` / `EndsAt` <-> `start` / `end`**: suporta `dateTime` (RFC3339 com fuso) e `date` (dia inteiro).
- **`Participants` / `Attendees` <-> `attendees`**: mapeia e-mail, nome, papel e status RSVP.
- **`Status` <-> `status`**: mapeia `confirmed`, `tentative` e `cancelled`.
- **`Busy` <-> `transparency`**: `opaque` equivale a `true`; `transparent` equivale a `false`.
- **`ExternalSource` / `ExternalID` <-> `id`**: gravados para prevenir duplicações em sincronizações repetidas.

## Exemplos Completos de Código

### 1. Setup do `Syncer` com `ComposioAdapter`

```go
package main

import (
	"context"
	"log"
	"time"

	gcal "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/calendar"
	gsync "github.com/promovaweb/go-sdk/modules/calendar/sync/google"
)

func syncCalendar(calSvc *calendar.Service, gcalClient *gcal.Client) {
	adapter := gsync.NewComposioAdapter(gcalClient)
	syncer := gsync.NewSyncer(calSvc, adapter)

	ctx, err := tenant.WithTenant(context.Background(), "clinica-alpha")
	if err != nil {
		log.Fatal(err)
	}

	from := time.Now().UTC()
	to := from.Add(30 * 24 * time.Hour)

	report, err := syncer.Sync(ctx, "dra-ana", "primary", from, to)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Sincronização concluída: %+v", report)
}
```

### 2. Envio pontual de um evento local (`PushEvent`)

```go
updated, err := syncer.PushEvent(ctx, "dra-ana", eventID)
if err != nil {
	return err
}
// Se ainda não possuía ExternalID, cria no Google Calendar;
// caso contrário, atualiza o evento remoto existente.
_ = updated
```

### 3. Importação de intervalo (`PullRange`)

```go
report, err := syncer.PullRange(ctx, "dra-ana", "primary", from, to)
if err != nil {
	return err
}
// Consulta FindByExternalID no calendar.Service para criar ou atualizar sem duplicar.
_ = report
```

## Persistência SQL, Migrations e Laravel

Este módulo não possui tabelas próprias: toda persistência local ocorre através do `calendar.Service` e do `calendar.Store` subjacente (memória ou SQL).

Para configurar o banco do motor principal:

```bash
gosdk migrations export --modules calendar --format laravel
```

## Referência Completa da API

- **Tipos e interfaces:**
  - `RemoteClient`: interface com `CreateEvent`, `UpdateEvent`, `DeleteEvent` e `ListEvents`.
  - `ComposioAdapter`: adaptador para `*gcal.Client`.
  - `Syncer`: orquestrador de sincronização.
  - `SyncReport`: contadores de criação, atualização e lista de erros por item.
- **Métodos do `Syncer`:**
  - `PushEvent(ctx, calendarID, eventID)`: envia/atualiza um evento local no Google Calendar.
  - `PullRange(ctx, calendarID, remoteCalendarID, from, to)`: importa eventos remotos no intervalo `[from, to)`.
  - `Sync(ctx, calendarID, remoteCalendarID, from, to)`: executa `PullRange` e envia os eventos locais pendentes do mesmo intervalo.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Testes Offline

```bash
cd modules/calendar/sync/google && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [Módulo principal `calendar`](./calendar.md)
- [Código-fonte](../../modules/calendar/sync/google/)
