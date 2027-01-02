# Sincronização de Agendas com Google Calendar (`modules/calendar/sync/google`)

O módulo isolado `modules/calendar/sync/google` conecta o motor de agendas multi-tenant `modules/calendar` ao Google Calendar por meio do conector `connectors/composio/google-calendar`.

## Arquitetura

- **`RemoteClient`**: contrato enxuto (`CreateEvent`, `UpdateEvent`, `DeleteEvent`, `ListEvents`) que desacopla a lógica de sincronização do transporte HTTP.
- **`ComposioAdapter`**: implementação de `RemoteClient` que chama diretamente `*gcal.Client` (`connectors/composio/google-calendar`), utilizando o `ConnectedAccountID` ou `UserID` configurado no cliente Composio.
- **`Syncer`**: orquestra `PushEvent`, `PullRange` e `Sync` com isolamento multi-tenant fail-closed (`tenant.ErrMissingTenant`) e idempotência baseada em `ExternalSource="google"` e `ExternalID`.

## Mapeamento de Campos

| Campo local (`calendar.Event`) | Campo Google Calendar | Observações |
| --- | --- | --- |
| `Title` | `summary` | Padrão `"(Sem título)"` se vazio no remoto |
| `Description` | `description` | Sincronizado nos dois sentidos |
| `Location` | `location` | Texto livre |
| `MeetingURL` | `hangoutLink` / `conferenceData` | Prioriza `hangoutLink` e faz fallback para entrada `video` |
| `StartsAt` / `EndsAt` | `start` / `end` | Suporta `dateTime` (RFC3339/fuso) e `date` (dia inteiro) |
| `Participants` / `Attendees` | `attendees` | Mapeia e-mail, nome, papel e status RSVP |
| `Status` | `status` | `confirmed`, `tentative` e `cancelled` |
| `Busy` | `transparency` | `opaque` -> `true`, `transparent` -> `false` |
| `ExternalSource` / `ExternalID` | `id` | Gravados para evitar duplicações via `FindByExternalID` |

## Operações Principais

### Enviar um Evento Local (`PushEvent`)

```go
updated, err := syncer.PushEvent(ctx, "dra-ana", eventID)
```

Se o evento ainda não possuir `ExternalID` com `ExternalSource == "google"`, um novo evento é criado no Google Calendar; caso contrário, o evento remoto existente é atualizado de forma idempotente.

### Importar um Intervalo (`PullRange`)

```go
report, err := syncer.PullRange(ctx, "dra-ana", "primary", from, to)
```

Lista os eventos remotos no intervalo `[from, to)`, consulta `FindByExternalID` no `calendar.Service` e cria ou atualiza cada registro local sem duplicar.

### Sincronização Bidirecional (`Sync`)

```go
report, err := syncer.Sync(ctx, "dra-ana", "primary", from, to)
```

Primeiro importa e atualiza os eventos remotos no intervalo e, em seguida, envia ao Google Calendar os eventos locais do mesmo intervalo que não acabaram de ser importados, retornando um `SyncReport` com contadores e eventuais erros por item.

## Segurança Multi-Tenant

Todas as chamadas exigem um tenant válido no `context.Context` (`tenant.WithTenant`). Sem tenant, `PushEvent`, `PullRange` e `Sync` falham imediatamente com `tenant.ErrMissingTenant`.
