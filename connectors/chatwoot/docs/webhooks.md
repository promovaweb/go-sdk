# Webhooks

O Chatwoot assina entregas de webhook com HMAC-SHA256 sobre `"{timestamp}.{raw_body}"` e envia os cabeçalhos:

- `X-Chatwoot-Signature`: `sha256=<hex>`
- `X-Chatwoot-Timestamp`: Unix timestamp em segundos
- `X-Chatwoot-Delivery`: ID único da entrega (quando presente)

## Verificação e leitura segura

Use `ReadAndParseWebhook` diretamente sobre `r.Body` para limitar o tamanho do corpo (`DefaultMaxWebhookBytes = 1 MiB`), validar a janela do timestamp (`DefaultWebhookTolerance = 5m`) e conferir o HMAC em tempo constante:

```go
ev, err := chatwoot.ReadAndParseWebhook(r.Body, r.Header, chatwoot.NewSecret(secret))
if err != nil {
	// ErrInvalidSignature ou ErrWebhookPayloadTooLarge
}
```

As 15 constantes `WebhookEventType` cobrem todos os eventos oficiais (`WebhookEventMessageCreated`, `WebhookEventConversationCreated`, etc.), preservando valores futuros desconhecidos e o JSON bruto em `ev.Raw`.
