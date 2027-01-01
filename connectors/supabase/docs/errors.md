# Erros e redação de segredos

## Sentinelas e `*APIError`

Use `errors.Is` com as sentinelas exportadas e `errors.As` para inspecionar `*supabase.APIError`:

- `ErrBadRequest` (400)
- `ErrUnauthorized` (401)
- `ErrForbidden` (403)
- `ErrNotFound` (404)
- `ErrConflict` (409)
- `ErrRateLimited` (429)
- `ErrServer` (5xx)
- `ErrResponseTooLarge`
- `ErrWriteResponseUnreadable`

Para erros do PostgREST (`pgmq_public`), `*APIError` também preenche `Code`,
`Message`, `Details` e `Hint`.

## Escrita aceita com resposta ilegível (`ErrWriteResponseUnreadable`)

Quando uma operação de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) recebe status
`2xx`, mas o corpo está vazio, truncado, excede o limite ou tem JSON inválido,
o SDK retorna `ErrWriteResponseUnreadable` junto com o `*Response` (status e
`RequestID`). **Não repita a escrita cegamente**: consulte o estado no servidor
antes de tentar novamente.

```go
proj, resp, err := mgmt.Projects.CreateProject(ctx, body)
if errors.Is(err, supabase.ErrWriteResponseUnreadable) {
	// O servidor retornou 2xx (resp.StatusCode), mas a resposta não pôde ser lida.
	// Consulte os projetos existentes antes de tentar criar novamente.
	fmt.Println("status:", resp.StatusCode, "request_id:", resp.RequestID)
	return err
}
```

## Redação automática

Ao construir `*APIError`, o SDK substitui por `[REDACTED]` qualquer credencial
enviada (cabeçalhos de autenticação e campos `Secret` do corpo, a partir de 6
caracteres), bem como consultas SQL e valores de texto/número em `Parameters`
(a partir de 3 caracteres, em `Query`, `QueryReadOnly`, migrações,
`CreateProjectBody.DBSQL` e consultas SQL de logs) nas formas crua, escapada em
JSON, URL-escaped e base64, em `Code`, `Message`, `Details`, `Hint`,
`RequestID`, `Errors`, `Header` e `Body`. Valores abaixo do limite mínimo não
são substituídos para evitar corromper mensagens comuns.
