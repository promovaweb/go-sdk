# Webhooks

A Composio assina entregas de webhook no padrão **Standard Webhooks**, enviando três cabeçalhos HTTP:

- `webhook-id`: identificador único da entrega.
- `webhook-timestamp`: timestamp Unix em segundos.
- `webhook-signature`: uma ou mais assinaturas separadas por espaço no formato `v1,<base64>` (HMAC-SHA256 sobre `<webhook-id>.<webhook-timestamp>.<corpo_bruto>`).

## Verificação e leitura

```go
secret := composio.NewSecret(os.Getenv("COMPOSIO_WEBHOOK_SECRET")) // aceita prefixo whsec_ ou texto bruto
event, err := composio.ParseWebhook(rawBody, r.Header, secret)
if errors.Is(err, composio.ErrInvalidSignature) {
	http.Error(w, "invalid signature", http.StatusUnauthorized)
	return
}
```

- `VerifyWebhook` e `ParseWebhook` usam comparação em tempo constante (`hmac.Equal`) e validam a janela de replay (padrão de 5 minutos, configurável por `WithWebhookTolerance` e `WithWebhookClock`).
- Segredos com prefixo `whsec_` têm o sufixo decodificado em base64 padrão conforme a especificação Standard Webhooks.
- Múltiplas assinaturas `v1,...` no mesmo cabeçalho são aceitas para rotação sem interrupção.
- Campos desconhecidos do payload são preservados em `WebhookEvent.Extra`.
