# Webhooks

O ClickUp assina o corpo bruto (raw body) das entregas de webhook com
**HMAC-SHA256** usando o `webhook.secret` retornado na criação
(`client.Webhooks.Create`), enviado em hexadecimal no header `X-Signature`
(sem prefixo `sha256=`).

## Verificação e leitura em um handler HTTP

```go
func handleClickUpWebhook(w http.ResponseWriter, r *http.Request) {
	ev, err := clickup.ParseWebhookRequest(
		r,
		clickup.NewSecret(os.Getenv("CLICKUP_WEBHOOK_SECRET")),
		clickup.WithMaxWebhookBytes(1<<20),
	)
	if err != nil {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	switch ev.Event {
	case clickup.WebhookEventTaskCreated:
		fmt.Println("nova tarefa:", ev.TaskID)
	default:
		// Eventos desconhecidos ou futuros são preservados em ev.Event e ev.RawPayload.
		fmt.Println("evento:", ev.Event)
	}
	w.WriteHeader(http.StatusOK)
}
```

## Segurança e ausência de timestamp assinado

- A comparação da assinatura é feita em tempo constante com `hmac.Equal`.
- O corpo é limitado por padrão a `DefaultMaxWebhookBytes` (1 MiB), retornando
  `ErrResponseTooLarge` se exceder.
- **Sem timestamp assinado**: o ClickUp não envia um timestamp assinado no
  header `X-Signature`. Para proteção contra replay, deduplicar eventos
  processados usando `ev.WebhookID` e os IDs em `ev.HistoryItems`.
- O campo `Webhook.Secret` retornado pela API usa o tipo `Secret` para não
  vazar em logs ou serializações.
