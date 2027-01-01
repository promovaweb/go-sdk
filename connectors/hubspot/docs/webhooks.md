# Webhooks

A HubSpot entrega webhooks como um array JSON de eventos (`[]WebhookEvent`) assinado nos cabeçalhos `X-HubSpot-Signature-v3` e `X-HubSpot-Request-Timestamp`.

## Verificação v3 (padrão recomendado)

`ParseWebhookEvents` e `VerifyWebhookSignatureV3` conferem a assinatura HMAC-SHA256 em tempo constante sobre `method + normalizedURI + rawBody + timestamp` e rejeitam timestamps fora da janela de 5 minutos (`DefaultWebhookTolerance`).

Se a aplicação roda atrás de um proxy reverso ou load balancer, informe a URL pública exata configurada na HubSpot com `WithWebhookRequestURL`:

```go
events, err := hubspot.ParseWebhookEvents(
	r.Method,
	r.URL.String(),
	body,
	r.Header,
	clientSecret,
	hubspot.WithWebhookRequestURL("https://app.example.test/webhooks/hubspot"),
)
```

## Verificação v2 (opcional)

Para integrações legadas que ainda usam `X-HubSpot-Signature` (SHA-256 hexadecimal sem timestamp), use `VerifyWebhookSignatureV2` explicitamente.

## Gestão de assinaturas via API

Use `client.Webhooks` para ler e configurar `Settings` (`GetSettings`, `UpdateSettings`) e gerenciar `Subscriptions` (`ListSubscriptions`, `CreateSubscription`, `UpdateSubscription`, `DeleteSubscription`).
