# Erros e segurança em escritas

## Separação de erros

- **Falhas da API do Google Calendar:** retornam `*calendar.ProviderError`, que casa com `errors.Is(err, calendar.ErrProviderAPI)`, `errors.Is(err, composio.ErrProviderError)` e faz `Unwrap()` para `*composio.ToolExecutionError`.
- **Falhas da plataforma Composio:** erros de conta conectada inativa, Auth Config, chave inválida ou validação de entrada continuam como `*composio.ToolExecutionError` ou erros HTTP da base (`composio.ErrUnauthorized`, etc.), sem casar com `calendar.ErrProviderAPI`.

```go
_, _, err := cal.ListEvents(ctx, calendar.ListEventsParams{CalendarID: "primary"})
if errors.Is(err, calendar.ErrProviderAPI) {
	var pe *calendar.ProviderError
	if errors.As(err, &pe) {
		return fmt.Errorf("google calendar status=%d code=%s log=%s: %w", pe.Status, pe.Code, pe.LogID, err)
	}
}
```

## Erros específicos dos atalhos

- `calendar.ErrEventResultUncertain`: retornado por `CreateMeeting` ou `RescheduleEvent` quando a chamada teve sucesso mas a resposta não trouxe `id`/`event_id`. Inspecione a agenda usando `res.LogID` e `res.Raw` antes de tentar de novo, para evitar eventos duplicados.
- `calendar.ErrFreeSlotsUnavailable`: retornado por `FreeSlots` quando a resposta informa erro em um ou mais calendários (seja estruturado ou em formato não reconhecido e não vazio). O endereço de e-mail do calendário nunca é incluído na mensagem de erro.
- `calendar.ErrUnrecognizedResponse`: retornado por `FreeSlots` e `UpcomingEvents` quando a resposta vem vazia, inválida, sem formato conhecido (`free_slots`/`freeSlots`/`slots`/`calendars.<id>.free` ou `items`/`events`) ou contém um item/intervalo inválido, sempre preservando `res.LogID` e `res.Raw`.

## Escritas, novas tentativas e ações irreversíveis

- **Sem repetição automática em escritas:** criar, alterar, mover, enviar convites ou apagar nunca é repetido sozinho pelo cliente.
- **Ações que não se desfazem:**
  - `DeleteCalendar` (`GOOGLECALENDAR_CALENDARS_DELETE`): exclui permanentemente um calendário secundário.
  - `ClearCalendar` (`GOOGLECALENDAR_CLEAR_CALENDAR`): apaga todos os eventos do calendário principal.
  - `DeleteEvent` (`GOOGLECALENDAR_DELETE_EVENT`): exclui o evento do calendário.
  - `BatchEvents` (`GOOGLECALENDAR_BATCH_EVENTS`): pode executar exclusões em lote e disparar convites por e-mail.
- **Privacidade em logs e erros:** `*ProviderError.Error()` limita o tamanho a 512 bytes, remove quebras de linha e caracteres de controle, preserva a redação de chaves da base e não expõe e-mails, nomes ou conteúdo de eventos nas mensagens de erro dos atalhos.
