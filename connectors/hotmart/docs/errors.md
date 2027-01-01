# Erros

## Erros HTTP da API (`*APIError`)

Toda resposta não-2xx da Hotmart é convertida em `*hotmart.APIError`, preenchendo `StatusCode`, `Code` (`error`), `Message` (`error_description`), `ErrorURI` (`error_uri`), `RequestID`, `RateLimit`, `RetryAfter`, `Header` (sem `Set-Cookie`) e `Body` (limitado a 64 KiB).

Segredos enviados no cabeçalho (`Authorization`), na URL de token ou no corpo da requisição (`payment_token`, `client_secret` de parceiro e `hottok`) são redigidos para `[REDACTED]` em todos os campos do `*APIError` e do `*WriteResponseError` (nas formas crua, `QueryEscape` e `PathEscape`), respeitando o comprimento mínimo de 6 caracteres para não corromper palavras comuns nas mensagens.

Sentinelas compatíveis com `errors.Is`:

- `ErrBadRequest` (400)
- `ErrUnauthorized` (401)
- `ErrForbidden` (403)
- `ErrNotFound` (404)
- `ErrConflict` (409)
- `ErrRateLimited` (429)
- `ErrServer` (5xx)

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Quando uma operação de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) recebe status **2xx** do servidor, a Hotmart já aceitou a operação. Se o corpo da resposta vier vazio, truncado, inválido em JSON, falhar na leitura ou exceder `WithMaxResponseBytes`, o SDK devolve `*hotmart.WriteResponseError` (compatível com `errors.Is(err, hotmart.ErrWriteResponseUnreadable)`) junto com o `*hotmart.Response` contendo `StatusCode` e `RequestID`.

**Não repita a escrita automaticamente sem consultar o estado antes**, para evitar cobranças, reembolsos ou notificações duplicadas.

```go
res, resp, err := client.Sales.Refund(ctx, "HP123456")
if errors.Is(err, hotmart.ErrWriteResponseUnreadable) {
	// A Hotmart respondeu 2xx (aceitou o reembolso), mas o corpo não pôde ser lido.
	// Consulte Sales.History antes de tentar novamente.
	log.Printf("status=%d request_id=%s causa=%v", resp.StatusCode, resp.RequestID, errors.Unwrap(err))
	return err
}
```

Em chamadas `GET`, uma falha de decodificação continua devolvendo o erro de decodificação comum.

## Timestamp em segundos nos filtros (`ErrSecondsTimestamp`)

Filtros de data da Hotmart esperam Unix Epoch em **milissegundos**. Passar um valor inequivocamente em segundos (`1e9..1e10`) falha antes da requisição com `errors.Is(err, hotmart.ErrSecondsTimestamp)`.
