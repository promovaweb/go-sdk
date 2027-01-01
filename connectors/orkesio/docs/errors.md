# Erros

A API da Orkesio retorna erros JSON no formato:

```json
{ "error": "invalid_request", "field": "inboxid", "message": "..." }
```

O SDK decodifica respostas não-2xx em `*orkesio.APIError`, expondo `StatusCode`,
`Code` (o campo `error`), `Field`, `Message`, `RetryAfter`, `RateLimit`,
`RequestID` e `Body` (limitado a 64 KiB).

## Sentinelas compatíveis com `errors.Is`

- HTTP: `ErrBadRequest` (400), `ErrUnauthorized` (401), `ErrForbidden` (403),
  `ErrNotFound` (404), `ErrConflict` (409), `ErrRateLimited` (429),
  `ErrNotImplemented` (501 `unsupported_for_channel`), `ErrDisconnected`
  (503 com `error: "disconnected"`), `ErrServer` (5xx).
- Locais (antes de enviar HTTP): `ErrMissingBaseURL`, `ErrMissingToken`,
  `ErrMissingInboxID`, `ErrMissingAdminToken`, `ErrMissingCredentials`,
  `ErrOneChangePerRequest`, `ErrResponseTooLarge`, `ErrInvalidSignature`.
- Escrita aceita com resposta ilegível: `ErrWriteResponseUnreadable` (casa com `*WriteResponseError`).
- SSE (`GET /events`): `ErrStreamClosed`, `ErrStreamIdleTimeout`, `ErrUnexpectedContentType`, `ErrInvalidEvent` (`*EventDecodeError`), `ErrEventTooLarge`.

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Se um `POST`, `PUT`, `PATCH` ou `DELETE` recebe HTTP `2xx` do servidor mas o
corpo da resposta falha na leitura, ultrapassa `WithMaxResponseBytes`, vem
vazio ou contém JSON cortado/inválido, o SDK retorna `*WriteResponseError`
(compatível com `errors.Is(err, orkesio.ErrWriteResponseUnreadable)`) junto com
o `*Response` (contendo `StatusCode` e `RequestID`). **Não repita a operação
sem consultar antes** (por exemplo, via `GET /messages`), pois o servidor já
aceitou a escrita:

```go
msg, resp, err := client.Messages.Send(ctx, params)
if errors.Is(err, orkesio.ErrWriteResponseUnreadable) {
	// O servidor retornou 2xx (resp.StatusCode / resp.RequestID):
	// consulte GET /messages antes de reenviar para evitar duplicidade.
	log.Printf("write accepted (status=%d req=%s), verify before retry: %v",
		resp.StatusCode, resp.RequestID, err)
	return err
}
```

## Regra `one_change_per_request`

Em `PATCH /groups`, `PATCH /newsletters` e `PATCH /business-profiles/me`, o
WhatsApp aceita apenas um campo alterável por requisição. O SDK valida isso
localmente e retorna `ErrOneChangePerRequest` se zero ou mais de um campo for
informado.

## Redação de credenciais ecoadas em erros

Ao montar `*orkesio.APIError`, o SDK substitui por `[REDACTED]` qualquer
credencial usada na chamada (`token`, `admintoken` e campos `Secret` enviados
no corpo do pedido) que o servidor ecoe na resposta — na forma crua, escapada
para URL (`QueryEscape` e `PathEscape`) e em base64 — em `Code`, `Message`,
`Field`, `Errors`, `RequestID` e `Body`. Credenciais com menos de 6 caracteres
não são substituídas para não corromper mensagens comuns de erro.
