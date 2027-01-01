# Erros

## `*APIError` e sentinelas HTTP

Respostas HTTP fora da faixa `2xx` retornam `*composio.APIError`, compatível com `errors.Is`:

- `ErrBadRequest` (400)
- `ErrUnauthorized` (401)
- `ErrForbidden` (403)
- `ErrNotFound` (404)
- `ErrConflict` (409)
- `ErrRateLimited` (429, incluindo `RetryAfter`, `RateLimit` e código `7800` de app gerenciado)
- `ErrServer` (5xx)

Credenciais enviadas nos headers, campos `Secret` do corpo e dados pessoais ecoados pelo servidor são substituídos por `[REDACTED]` em `Code`, `Message`, `RequestID`, `Errors`, `Header` e `Body`. Credenciais com menos de 6 caracteres não são substituídas para não corromper mensagens comuns.

## `*ToolExecutionError` (HTTP 200 com `successful: false`)

O endpoint `POST /api/v3.1/tools/execute/{tool_slug}` pode retornar HTTP `200` com `{"successful": false, "error": "...", "log_id": "..."}`. O SDK inspeciona esse envelope e retorna `*composio.ToolExecutionError`:

- Casa com `errors.Is(err, composio.ErrToolExecution)`.
- Separa a origem em `Source`: `ToolErrorSourceComposio` (falha da plataforma Composio) ou `ToolErrorSourceProvider` (falha de um provedor externo).
- Quando a falha vem de um provedor externo, também casa com `errors.Is(err, composio.ErrProviderError)` (`IsProviderError() == true`).
- Expõe `ToolSlug`, `ProviderCode`, `ProviderSubcode`, `ProviderStatus`, `Message`, `LogID` e `Data`, todos já higienizados e com credenciais e dados pessoais redigidos, para que pacotes de toolkit classifiquem detalhes específicos do provedor.

## `ErrWriteResponseUnreadable`

Quando uma operação de escrita, exclusão ou execução recebe HTTP `2xx`, mas o corpo da resposta vem vazio, cortado, inválido ou acima do limite (`WithMaxResponseBytes`), o SDK devolve um erro que casa com `composio.ErrWriteResponseUnreadable` junto com o `*Response` (status e `RequestID`):

```go
res, resp, err := client.Tools.Execute(ctx, "GMAIL_SEND_EMAIL", req)
if errors.Is(err, composio.ErrWriteResponseUnreadable) {
	// O servidor aceitou o POST (resp.StatusCode 2xx), mas a resposta falhou ao decodificar.
	// Confira o estado da ação antes de tentar de novo para evitar duplicação.
	log.Printf("status=%d request_id=%s err=%v", resp.StatusCode, resp.RequestID, err)
	return err
}
```
