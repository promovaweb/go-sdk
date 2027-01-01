# Erros

Toda resposta HTTP fora da faixa `2xx` retorna `*brevo.APIError`, que implementa `error` e casa com sentinelas via `errors.Is`:

| Sentinela | Status HTTP |
| --- | --- |
| `ErrBadRequest` | `400` |
| `ErrUnauthorized` | `401` |
| `ErrPaymentRequired` | `402` (sem créditos ou limite de plano) |
| `ErrForbidden` | `403` |
| `ErrNotFound` | `404` |
| `ErrConflict` | `409` |
| `ErrUnprocessableEntity` | `422` |
| `ErrRateLimited` | `429` |
| `ErrServer` | `500`–`599` |

Outras sentinelas exportadas:

- `ErrResponseTooLarge`: resposta ultrapassou `WithMaxResponseBytes` (ou `DownloadOptions.MaxBytes`).
- `ErrWriteResponseUnreadable`: escrita aceita pelo servidor (`2xx`), mas o corpo estava vazio, truncado, inválido ou acima do limite. **Não repita a operação sem consultar o estado antes**, para evitar envio duplicado.
- `ErrProcessFailed`: processo assíncrono consultado por `Processes.Wait` terminou em `failed` ou `cancelled`.
- `ErrWebhookNoVerifier` / `ErrWebhookUnauthorized`: falha de configuração ou autenticação de webhook.
- `ErrMissingCredentials`: `NewClientFromEnv` sem chave configurada.

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

```go
res, resp, err := client.TransactionalEmails.Send(ctx, req)
if errors.Is(err, brevo.ErrWriteResponseUnreadable) {
	// A Brevo respondeu 2xx (o e-mail pode já ter sido aceito), mas a resposta
	// não pôde ser lida ou decodificada. Consulte antes de reenviar.
	log.Printf("status=%d request_id=%s err=%v", resp.StatusCode, resp.RequestID, err)
	return err
}
_ = res
```

## Redação de segredos e dados pessoais

Se a Brevo ecoar credenciais (`api-key`, `partner-key`, `Authorization`, `Secret` do corpo) ou dados pessoais enviados na requisição — incluindo campos próprios (`email`, `ext_id`, telefone, WhatsApp, SMS, nome, assunto, conteúdo da mensagem) e qualquer texto ou número com 3 ou mais caracteres dentro de mapas abertos (`Attributes`, `Params`, `contact_properties`, `event_properties`, `customData`, `metaInfo`, `jsonBody`) em qualquer profundidade — o SDK substitui esses valores (cru, escapado em JSON, URL e Base64) por `[REDACTED]` em `Code`, `Message`, `Errors`, `RequestID`, `Header`, `Body` e `Error()`, preservando o restante da mensagem legível.
