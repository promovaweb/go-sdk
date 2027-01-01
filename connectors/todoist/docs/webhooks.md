# Webhooks

Documentação oficial: <https://developer.todoist.com/api/v1/webhooks.md>.

## Regras importantes do Todoist

1. **Responda sempre HTTP `200 OK`**: qualquer outro código (inclusive `201` ou `204`) pode ser interpretado como falha de entrega. Em falha, o Todoist tenta novamente até 3 vezes com intervalos de 15 minutos.
2. **Assinatura**: o cabeçalho `X-Todoist-Hmac-SHA256` contém `base64(HMAC-SHA256(corpo_bruto, client_secret))`, validado em tempo constante (`hmac.Equal`).
3. **Deduplicação**: o cabeçalho `X-Todoist-Delivery-ID` permanece idêntico em reentregas e fica disponível em `ev.DeliveryID`. Em produção, grave `ev.DeliveryID` no banco da aplicação **somente depois de processar o evento com sucesso** (não marque antes de processar, para não descartar reentregas após uma falha, nem use mapa em memória sem limite).
4. **Corpo limitado**: `ReadAndParseWebhook` limita a leitura a `1 MiB` por padrão (`WithWebhookMaxBytes`), retornando `ErrWebhookPayloadTooLarge` acima do teto.

## Exemplo de receptor HTTP

```go
func handleTodoistWebhook(w http.ResponseWriter, r *http.Request) {
	ev, err := todoist.ReadAndParseWebhook(r.Body, r.Header, clientSecret)
	if err != nil {
		if errors.Is(err, todoist.ErrWebhookPayloadTooLarge) {
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	// Consulte ev.DeliveryID no banco da aplicação e marque como processado
	// somente após concluir o tratamento com sucesso.
	if ev.EventName == todoist.WebhookEventItemAdded {
		var task todoist.Task
		_ = ev.DecodeEventData(&task)
	}

	w.WriteHeader(http.StatusOK)
}
```

## Os 25 eventos oficiais

- **Tarefas (`item:*`)**: `WebhookEventItemAdded`, `WebhookEventItemUpdated`, `WebhookEventItemDeleted`, `WebhookEventItemCompleted`, `WebhookEventItemUncompleted`.
- **Comentários (`note:*`)**: `WebhookEventNoteAdded`, `WebhookEventNoteUpdated`, `WebhookEventNoteDeleted`.
- **Projetos (`project:*`)**: `WebhookEventProjectAdded`, `WebhookEventProjectUpdated`, `WebhookEventProjectDeleted`, `WebhookEventProjectArchived`, `WebhookEventProjectUnarchived`.
- **Seções (`section:*`)**: `WebhookEventSectionAdded`, `WebhookEventSectionUpdated`, `WebhookEventSectionDeleted`, `WebhookEventSectionArchived`, `WebhookEventSectionUnarchived`.
- **Etiquetas (`label:*`)**: `WebhookEventLabelAdded`, `WebhookEventLabelUpdated`, `WebhookEventLabelDeleted`.
- **Filtros (`filter:*`)**: `WebhookEventFilterAdded`, `WebhookEventFilterUpdated`, `WebhookEventFilterDeleted`.
- **Lembretes (`reminder:*`)**: `WebhookEventReminderFired`.
