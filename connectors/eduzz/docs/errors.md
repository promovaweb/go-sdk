# Erros

## `*eduzz.APIError` e sentinelas

Toda resposta HTTP fora da faixa `2xx` devolve `*eduzz.APIError`, que implementa `Is` para as sentinelas:

- `eduzz.ErrBadRequest` (400)
- `eduzz.ErrUnauthorized` (401)
- `eduzz.ErrForbidden` (403)
- `eduzz.ErrNotFound` (404)
- `eduzz.ErrConflict` (409)
- `eduzz.ErrUnprocessableEntity` (422)
- `eduzz.ErrRateLimited` (429)
- `eduzz.ErrServer` (5xx)

Campos disponíveis em `*eduzz.APIError`: `StatusCode`, `Code`, `Message`, `Link`, `Errors` (`[]ErrorItem`, cada um com `Code`, `Description`, `Field` e `Data`), `RequestID`, `RetryAfter`, `RateLimit`, `Header` (sem `Set-Cookie`) e `Body` (limitado a 64 KiB).

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Quando uma operação de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) recebe status `2xx`, mas a leitura ou decodificação do corpo falha (resposta vazia inesperada, conexão cortada, JSON inválido ou corpo acima do limite), o SDK devolve `eduzz.ErrWriteResponseUnreadable` **junto da `*eduzz.Response`** (com `StatusCode` e `RequestID`).

**Nunca repita a operação automaticamente** ao receber `ErrWriteResponseUnreadable`: o servidor já aceitou a escrita. Consulte o estado atual antes de decidir o próximo passo:

```go
chg, resp, err := client.MyEduzz.AddAdditionalCharge(ctx, input)
if errors.Is(err, eduzz.ErrWriteResponseUnreadable) {
	// O servidor retornou 2xx, mas a resposta não pôde ser lida/decodificada.
	// Não repita a cobrança sem consultar a assinatura antes.
	log.Printf("cobrança aceita (HTTP %d, request_id=%s), mas resposta ilegível: %v",
		resp.StatusCode, resp.RequestID, err)
	return err
}
if err != nil {
	return err
}
fmt.Println(chg.ID)
```

## Redação de segredos em erros

Se a API ou o endpoint `/oauth/token` repetir uma credencial no corpo, mensagem, link, cabeçalhos ou itens de erro, o SDK substitui todas as ocorrências (crua, URL-escaped e base64) por `[REDACTED]`. Credenciais com menos de 6 caracteres não são substituídas para evitar corromper mensagens comuns.
