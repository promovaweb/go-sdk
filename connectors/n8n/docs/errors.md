# Erros

## `*APIError` e sentinelas

Toda resposta HTTP fora da faixa `2xx` retorna `*n8n.APIError`, que casa com `errors.Is`:

| Sentinela | Status HTTP |
| --- | --- |
| `ErrBadRequest` | `400` |
| `ErrUnauthorized` | `401` |
| `ErrForbidden` | `403` (também comum em recursos Enterprise em instâncias Community) |
| `ErrNotFound` | `404` |
| `ErrConflict` | `409` |
| `ErrRateLimited` | `429` (`APIError.RetryAfter` e `APIError.RateLimit`) |
| `ErrServer` | `500`–`599` |

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Quando uma operação de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) recebe status `2xx`, mas a leitura do corpo falha, ultrapassa o limite ou o JSON vem cortado/vazio/inválido, o SDK retorna `ErrWriteResponseUnreadable` junto com `*n8n.Response` (contendo `StatusCode` e `RequestID`):

```go
wf, resp, err := client.Workflows.Create(ctx, n8n.Workflow{Name: "Sync"})
if errors.Is(err, n8n.ErrWriteResponseUnreadable) {
	// O servidor aceitou a escrita (resp.StatusCode == 2xx).
	// Consulte o recurso antes de tentar novamente para evitar duplicidade.
	log.Printf("write accepted (status=%d req=%s), response unreadable: %v",
		resp.StatusCode, resp.RequestID, err)
	return nil
}
```

Em operações `GET`, erros de leitura/decodificação continuam retornando o erro normal sem `ErrWriteResponseUnreadable`.

## Webhook de teste sem escuta (`ErrWebhookNotRegistered`)

Webhooks de teste (`/webhook-test/{path}`) ficam ativos apenas por ~120 segundos após clicar em *Listen for test event* no editor do n8n. Quando o servidor responde `404`, `Webhooks.CallTest` e `Webhooks.CallTestRaw` devolvem um erro que casa com **ambas** as sentinelas `ErrWebhookNotRegistered` e `ErrNotFound`:

```go
_, err := client.Webhooks.CallTest(ctx, "meu-teste", n8n.WebhookRequest{})
if errors.Is(err, n8n.ErrWebhookNotRegistered) {
	// Abra o editor do n8n e clique em "Listen for test event".
}
```

## Limites de resposta e fluxo

- `ErrResponseTooLarge`: resposta ultrapassou `WithMaxResponseBytes` (padrão 10 MiB) ou `MaxResponseBytes`/`MaxBytes` da chamada.
- `ErrStreamIdleTimeout`: upload ou download em fluxo ficou sem progresso acima de `IdleTimeout` (padrão 30s).
