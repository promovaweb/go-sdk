# Erros

## `*APIError` e envelopes v2, v3 e OIDC

O ClickUp retorna três formatos distintos de erro entre suas superfícies:

- **API v2**: `{"err": "Oauth token not found", "ECODE": "OAUTH_019"}`
- **API v3**: `{"status": 400, "message": "...", "trace_id": "...", "timestamp": ...}`
- **OIDC v3**: `{"error": "invalid_token", "error_description": "..."}`

O SDK normaliza os três em `*clickup.APIError`, preenchendo `StatusCode`,
`Code`, `Message`, `TraceID`, `RequestID`, `Errors`, `RetryAfter`, `RateLimit`
e `Body` (limitado a 64 KiB). Use `errors.Is` com as sentinelas:

- `ErrBadRequest` (400)
- `ErrUnauthorized` (401)
- `ErrForbidden` (403)
- `ErrNotFound` (404)
- `ErrConflict` (409)
- `ErrRateLimited` (429)
- `ErrServer` (5xx)

```go
task, _, err := client.Tasks.Get(ctx, "86abc", nil)
if errors.Is(err, clickup.ErrNotFound) {
	// tarefa inexistente ou sem permissão
}
var apiErr *clickup.APIError
if errors.As(err, &apiErr) && apiErr.HasCode("GBUSED_005") {
	// cota de armazenamento de anexos atingida
}
```

## Redação automática de credenciais ecoadas

Quando o servidor ecoa a credencial usada na chamada (ou um campo `Secret`
enviado no corpo do pedido) em qualquer campo do erro (`Message`, `Code`,
`TraceID`, `RequestID`, `Errors`, `Body`) ou no log de debug, o SDK substitui
as formas bruta, URL-encoded e Base64 (Basic) por `[REDACTED]`.

Credenciais muito curtas (**menos de 6 caracteres**) não são substituídas para
não corromper mensagens comuns de erro.

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Se uma operação de escrita (`POST`, `PUT`, `PATCH` ou `DELETE`) receber status
`2xx`, mas o corpo vier vazio, cortado, com JSON inválido ou acima do limite
(`ErrResponseTooLarge`), o SDK devolve um erro que casa com
`ErrWriteResponseUnreadable` (preservando a causa em `Unwrap`) **junto com o
`*Response`** (contendo `StatusCode` e `RequestID`).

O servidor aceitou a operação; **não repita a escrita sem consultar o estado
remoto antes**:

```go
created, resp, err := client.Tasks.Create(ctx, listID, req, nil)
if errors.Is(err, clickup.ErrWriteResponseUnreadable) {
	// O ClickUp respondeu 2xx (resp.StatusCode, resp.RequestID), mas o corpo
	// falhou ao ler ou decodificar. Consulte a lista antes de reenviar.
	return fmt.Errorf("estado incerto (status=%d req=%s): %w", resp.StatusCode, resp.RequestID, err)
}
```

Em chamadas `GET`, erros de decodificação continuam retornando o erro normal
sem `ErrWriteResponseUnreadable`.
