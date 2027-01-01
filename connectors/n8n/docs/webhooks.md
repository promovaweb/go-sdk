# Webhooks

No n8n, o caso de uso principal é **disparar webhooks** expostos por nós Webhook de workflows publicados, em modo teste ou em nós Wait.

## Rotas suportadas

- **Produção**: `client.Webhooks.Call(ctx, path, req)` / `CallProduction` → `<webhookBaseURL>/webhook/<path>`
- **Teste**: `client.Webhooks.CallTest(ctx, path, req)` → `<webhookBaseURL>/webhook-test/<path>`
- **Espera (Wait node)**: `client.Webhooks.CallWaiting(ctx, executionID, req)` → `<webhookBaseURL>/webhook-waiting/<executionId>`
- **Streaming / binário grande**: `CallRaw`, `CallTestRaw`, `CallWaitingRaw` retornam `*n8n.WebhookStream` (feche `stream.Close()` ao terminar).

## Isolamento de credenciais e segurança

- `X-N8N-API-KEY` **nunca** é enviado em chamadas de webhook.
- Use `WebhookAuthNone()`, `WebhookAuthBasic`, `WebhookAuthHeader` ou `WebhookAuthBearer` conforme a autenticação do nó Webhook.
- Chamadas de webhook **nunca** são repetidas automaticamente e não seguem redirecionamentos.
- Em anexos multipart (`MultipartFiles`), `ContentType` é validado com `mime.ParseMediaType`, caracteres de controle são recusados e o `Content-Disposition` é montado com `multipart.FileContentDisposition`. Cancelar `ctx` devolve o controle imediatamente mesmo se o `Reader` do anexo travar (não reutilize o `Reader` após cancelar; quem chama continua responsável por fechá-lo se implementar `io.Closer`).

## Exemplo de resposta JSON, binária e streaming

```go
// JSON
resp, err := client.Webhooks.Call(ctx, "pedidos/novo", n8n.WebhookRequest{
	Auth: n8n.WebhookAuthBearer(n8n.NewSecret(jwtToken)),
	JSON: map[string]any{"pedido": 123},
})
if err != nil {
	return err
}
var out map[string]any
if err := resp.DecodeJSON(&out); err != nil {
	return err
}

// Streaming / binário com limite de inatividade
stream, err := client.Webhooks.CallRaw(ctx, "relatorios/pdf", n8n.WebhookRequest{
	Method:      http.MethodGet,
	IdleTimeout: 30 * time.Second,
})
if err != nil {
	return err
}
defer stream.Close()
```
