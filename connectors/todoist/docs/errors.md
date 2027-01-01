# Erros

## `*APIError` e sentinelas

Respostas HTTP fora da faixa `2xx` retornam `*todoist.APIError` compatível com `errors.Is`:

- `ErrBadRequest` (`400`)
- `ErrUnauthorized` (`401`)
- `ErrForbidden` (`403`)
- `ErrNotFound` (`404`)
- `ErrConflict` (`409`)
- `ErrUnprocessableEntity` (`422`)
- `ErrRateLimited` (`429`)
- `ErrServer` (`5xx`)

O parser lê o envelope unificado da Todoist API v1 (`error`, `error_code`, `error_tag`, `error_extra.event_id`, `error_extra.retry_after`) e o formato OAuth RFC 6749 (`error`, `error_description`).

## Redação automática de credenciais ecoadas

Quando o servidor repete a credencial usada na requisição dentro da resposta de erro, o SDK substitui por `[REDACTED]` a credencial crua, a forma codificada para URL, o bloco Basic em Base64 e quaisquer `Secret` enviados no pedido, em todos os campos de texto e em `APIError.Body`. Credenciais com menos de 6 bytes não são substituídas para evitar corromper mensagens comuns.

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Se uma operação de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) receber status `2xx` mas o corpo vier vazio, truncado, inválido ou acima do limite, o SDK retorna um erro que casa com `ErrWriteResponseUnreadable` **junto com `*Response`** (contendo `StatusCode` e `RequestID`). Não repita a operação sem consultar o estado antes:

```go
task, resp, err := client.Tasks.Create(ctx, todoist.TaskCreate{Content: "Enviar contrato"})
if errors.Is(err, todoist.ErrWriteResponseUnreadable) {
	// O servidor respondeu 2xx (resp.StatusCode, resp.RequestID).
	// Consulte client.Tasks.List antes de tentar criar novamente.
}
```

## Sucesso parcial no Sync (`ErrSyncPartialFailure`)

Em `POST /api/v1/sync`, o Todoist pode responder `200 OK` mesmo quando comandos individuais falham em `sync_status`. O SDK nunca trata sucesso parcial como sucesso geral: devolve tanto o `SyncResponse` preenchido quanto `*todoist.SyncError` casando com `ErrSyncPartialFailure`:

```go
res, _, err := client.Sync.Do(ctx, req)
if errors.Is(err, todoist.ErrSyncPartialFailure) {
	var syncErr *todoist.SyncError
	if errors.As(err, &syncErr) {
		for _, f := range syncErr.Failed {
			fmt.Println(f.UUID, f.ErrorTag, f.ErrorMessage)
		}
	}
}
```
