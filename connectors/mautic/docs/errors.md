# Erros

## Os três formatos de erro do Mautic

O parser interno de `*APIError` interpreta automaticamente os três formatos
retornados por instâncias Mautic 5, 6 e 7:

1. **API REST v1 plural**: `{"errors": [{"code": 403, "message": "...", "type": "api_disabled", "details": {}}]}`.
2. **OAuth 2.0**: `{"error": "invalid_grant", "error_description": "The access token provided has expired."}`.
3. **Legado singular e RFC 7807**: `{"error": {"code": 403, "message": "..."}}` e `{"type": "...", "title": "...", "detail": "..."}`.

Sentinelas HTTP disponíveis via `errors.Is`:
`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`,
`ErrConflict`, `ErrRateLimited`, `ErrServer` e `ErrResponseTooLarge`.

## Respostas HTTP 200 com `{"errors":[...]}`

Algumas rotas do Mautic devolvem HTTP `200` com um corpo contendo apenas a
lista `errors` (sem chave de resultado nem `statusCodes`), por exemplo
`{"errors":[{"code":404,"message":"..."}]}`. O SDK detecta esse envelope:

- Em leituras `GET` comuns, retorna `*APIError` tipado usando o código numérico
  presente no corpo (permitindo `errors.Is(err, mautic.ErrNotFound)`, etc.).
- Em operações de escrita (ou `SMSesService.SendToContact`), embrulha o
  `*APIError` em `*AcceptedWriteError` (`ErrAcceptedWriteResponse`), pois o
  servidor respondeu `2xx`.
- Em operações em lote que também trazem `statusCodes` ou itens, o comportamento
  de sucesso parcial de `BatchResult[T]` é preservado integralmente.

## Redação automática de segredos em erros

Todos os caminhos de erro (`APIError` em chamadas da API, upload/download e
endpoint de token OAuth 2.0) removem automaticamente credenciais ecoadas pelo
servidor em `Code`, `Message`, `Errors`, `Body` e `Header`:

- Senha e valor Base64 de `BasicAuth`, token de `BearerAuth`, `client_secret` e
  `refresh_token` de OAuth 2.0, além de qualquer campo `Secret` presente no
  corpo da requisição (`UserPasswordInput`, `WebhookInput.Secret`).
- Cada segredo é substituído por `[REDACTED]` nas variantes crua,
  URL-encoded (`QueryEscape` e `PathEscape`) e Base64.
- Cabeçalhos `Authorization` e `Proxy-Authorization` são sempre removidos de
  `APIError.Header`.
- Segredos com menos de 6 bytes não são substituídos por substring para evitar
  falso-positivo em mensagens de erro comuns.

## Escrita aceita com resposta ilegível (`ErrAcceptedWriteResponse`)

Quando o servidor responde `2xx` a uma operação de escrita (`POST`, `PUT`,
`PATCH`, `DELETE`) ou a `SMSesService.SendToContact` (`GET` com efeito
colateral), mas o corpo da resposta vem vazio, cortado, inválido ou acima do
limite configurado, o SDK devolve `*AcceptedWriteError` (que casa com
`ErrAcceptedWriteResponse`) junto com o `*Response` (contendo `StatusCode`,
`RequestID`, `ServerVersion` e `Header`).

**Nunca repita a escrita cegamente** ao receber `ErrAcceptedWriteResponse`:
consulte o estado no Mautic antes de tentar novamente para evitar envios ou
registros duplicados.

```go
contact, resp, err := client.Contacts.Create(ctx, mautic.ContactInput{
	Email: new("ada@example.com"),
})
if errors.Is(err, mautic.ErrAcceptedWriteResponse) {
	// O servidor aceitou o POST (resp.StatusCode é 2xx), mas o corpo falhou.
	// Consulte antes de tentar de novo.
	log.Printf("escrita aceita status=%d request_id=%s causa=%v",
		resp.StatusCode, resp.RequestID, errors.Unwrap(err))
	return err
}
```

Em leituras `GET` comuns (sem efeito colateral), falhas de decodificação
continuam retornando o erro de decodificação padrão (sem `ErrAcceptedWriteResponse`).

## Sucesso parcial em lotes (`BatchResult`)

Operações `BatchCreate`, `BatchUpdate`, `BatchReplace` e `BatchDelete` podem
ter sucesso parcial no Mautic. O SDK devolve `BatchResult[T]` com `Items`,
`StatusCodes` e `Errors` por índice, sem esconder falhas:

```go
res, _, err := client.Contacts.BatchCreate(ctx, items)
if err != nil {
	return err
}
if res.HasErrors() {
	for _, itemErr := range res.Errors {
		log.Printf("item %d falhou (HTTP %d): %v", itemErr.Index, itemErr.StatusCode, itemErr.Error)
	}
}
```
