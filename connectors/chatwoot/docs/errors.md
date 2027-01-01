# Erros

## Erros HTTP (`*APIError`)

Toda resposta não `2xx` retorna `*chatwoot.APIError`, que casa com as sentinelas via `errors.Is`:

- `ErrBadRequest` (400)
- `ErrUnauthorized` (401)
- `ErrForbidden` (403)
- `ErrNotFound` (404)
- `ErrConflict` (409)
- `ErrUnprocessableEntity` (422)
- `ErrRateLimited` (429, com `RetryAfter` preenchido pelo header ou pelo JSON `retry_after`)
- `ErrServer` (5xx)

O parser entende os três formatos retornados pelo Chatwoot: `{"error": "..."}`, `{"message": "...", "attributes": [...]}` e `{"description": "...", "errors": [{"field": "...", "message": "...", "code": "..."}]}`.

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Quando uma operação de escrita (`POST`, `PUT`, `PATCH`, `DELETE`, incluindo envio multipart de anexos ou avatar) recebe **HTTP `2xx`**, o servidor aceitou a mutação. Se depois disso o corpo vier vazio, truncado, inválido em JSON ou acima de `maxResponseBytes` (`ErrResponseTooLarge`), o SDK retorna `*chatwoot.WriteResponseError` junto com o `*chatwoot.Response` (contendo `StatusCode` e `RequestID`).

Esse erro casa com `ErrWriteResponseUnreadable` via `errors.Is` e preserva a causa original via `Unwrap`:

```go
msg, resp, err := client.Messages.Create(ctx, accountID, conversationID, chatwoot.MessageCreate{
	Content:     "Olá!",
	MessageType: chatwoot.MessageTypeOutgoing,
})
if errors.Is(err, chatwoot.ErrWriteResponseUnreadable) {
	// O servidor respondeu 2xx (resp.StatusCode / resp.RequestID):
	// NÃO reenvie às cegas; consulte as mensagens da conversa antes de tentar de novo.
	fmt.Printf("escrita aceita (status=%d request_id=%s), causa=%v\n",
		resp.StatusCode, resp.RequestID, errors.Unwrap(err))
	return
}
```

Em chamadas de leitura (`GET`, `HEAD`, `OPTIONS`), erros de leitura ou decodificação continuam retornando o erro padrão (sem `ErrWriteResponseUnreadable`).

## Redação de credenciais ecoadas em erros

Ao montar `*chatwoot.APIError`, o SDK substitui por `[REDACTED]` qualquer
credencial usada na chamada (headers de autenticação `Authorization`,
`api_access_token`, Basic e campos `Secret` enviados no corpo do pedido) que o
servidor ecoe na resposta — na forma crua, escapada para URL (`QueryEscape` e
`PathEscape`) e em base64 — em `Code`, `Message`, `Errors`, `RequestID`,
`Header` e `Body`. Credenciais com menos de 6 caracteres não são substituídas
para não corromper mensagens comuns de erro.
