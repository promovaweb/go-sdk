# Eventos, reuniões e disponibilidade

Além dos 50 métodos diretos do catálogo, o pacote oferece quatro atalhos em `helpers.go` com entradas tipadas em Go, leitura tolerante da resposta e preservação do JSON original em `Raw`.

## 1. Criar reunião (`CreateMeeting`)

Cria um evento com horário marcado via `GOOGLECALENDAR_CREATE_EVENT`:

```go
start := time.Date(2027, 1, 20, 14, 0, 0, 0, time.UTC)
res, err := cal.CreateMeeting(ctx, calendar.CreateMeetingRequest{
	Summary:     "Alinhamento de produto",
	Start:       start,
	End:         start.Add(45 * time.Minute),
	TimeZone:    "America/Sao_Paulo",
	Attendees:   []string{"equipe@example.com"},
	WithMeet:    true,
	SendUpdates: "all",
})
```

Pontos importantes:

- **Google Meet (`WithMeet`):** o serviço usa `create_meeting_room=true` por padrão. Por isso, `CreateMeeting` sempre envia o booleano explicitamente: `WithMeet: false` envia `"create_meeting_room": false`.
- **Fuso horário (`TimeZone`):** `Start` e `End` são convertidos para o fuso IANA informado (como `America/Sao_Paulo` ou `America/New_York`, respeitando horário de verão) e enviados como hora local sem deslocamento junto com `timezone`. Se `TimeZone` ficar vazio, usa-se o nome IANA de `Start.Location()` ou `"UTC"` — nunca `"Local"`.
- **Notificações por e-mail (`SendUpdates`):**
  - `"all"`: envia convite/aviso para todos os convidados.
  - `"externalOnly"`: envia apenas para convidados fora do Google Calendar.
  - `"none"`: não envia e-mails.
  - `""` (vazio): o campo é omitido na requisição, deixando o Google Calendar aplicar o padrão da conta.

## 2. Próximos eventos (`UpcomingEvents`)

Lista eventos expandindo recorrências (`singleEvents=true`, `orderBy="startTime"`) via `GOOGLECALENDAR_EVENTS_LIST`:

```go
res, err := cal.UpcomingEvents(ctx, calendar.UpcomingEventsRequest{
	From:       time.Now().UTC(),
	Until:      time.Now().UTC().Add(7 * 24 * time.Hour),
	MaxResults: 20,
	TimeZone:   "America/Sao_Paulo",
	PageToken:  "",
})
```

- Use `PageToken: res.NextPageToken` para buscar a página seguinte.
- Eventos de dia inteiro (`start.date` / `end.date`) chegam com `AllDay: true` e data exata em UTC à meia-noite (`YYYY-MM-DD`), sem virar o dia por causa do fuso local.
- **Horários sem deslocamento (`2027-01-05T10:00:00`):** se a resposta trouxer `dateTime` sem fuso, o atalho usa o `timeZone` do próprio objeto `start`/`end`; sem ele, usa o `TimeZone` pedido na chamada; sem nenhum dos dois, deixa `Start`/`End` zerados (`time.Time{}`) em vez de supor UTC.
- Se a resposta não trouxer `items` nem `events`, ou se algum item não puder ser decodificado, `UpcomingEvents` devolve `ErrUnrecognizedResponse` com `LogID` e `Raw` preenchidos (nunca uma lista vazia ou parcial silenciosa). Uma lista reconhecida e vazia (`{"items": []}`) continua sem erro.

## 3. Horários livres (`FreeSlots`)

Consulta janelas livres via `GOOGLECALENDAR_FIND_FREE_SLOTS` e filtra pela duração mínima desejada:

```go
res, err := cal.FreeSlots(ctx, calendar.FreeSlotsRequest{
	Calendars:   []string{"primary"},
	From:        from,
	Until:       until,
	TimeZone:    "America/Sao_Paulo",
	MinDuration: 30 * time.Minute,
})
```

- Aceita listas de topo (`free_slots`, `freeSlots`, `slots`) e também horários livres por calendário (`calendars.<id>.free`). Com mais de um calendário, devolve apenas a **interseção** (janelas livres em todos os calendários), nunca a soma.
- Se a resposta do Google Calendar trouxer erro em qualquer calendário consultado (inclusive em formato não padronizado e não vazio em `errors`), `FreeSlots` retorna `ErrFreeSlotsUnavailable` em vez de devolver horários livres falsos.
- Se a resposta vier vazia, inválida, sem formato reconhecido de horários livres ou com algum intervalo de data inválida, `FreeSlots` devolve `ErrUnrecognizedResponse` com `LogID` e `Raw` preenchidos. Uma lista reconhecida e vazia continua sem erro.

## 4. Remarcar evento (`RescheduleEvent`)

Move um evento existente para outro horário via `GOOGLECALENDAR_PATCH_EVENT`:

```go
res, err := cal.RescheduleEvent(ctx, calendar.RescheduleEventRequest{
	EventID:     "evt_123",
	Start:       newStart,
	End:         newEnd,
	TimeZone:    "America/Sao_Paulo",
	SendUpdates: "all",
})
```

Apenas os campos preenchidos são enviados no `PATCH`: título, descrição, local e convidados existentes não são apagados quando ficam vazios na requisição.
