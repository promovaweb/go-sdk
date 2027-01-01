# Paginação

A API Pública do n8n pagina listas por cursor usando `limit` (1 a 250, padrão 100 no servidor) e `cursor`, retornando o envelope:

```json
{
  "data": [ ... ],
  "nextCursor": "MTIzZTQ1NjctZTg5Yi0xMmQzLWE0NTYtNDI2NjE0MTc0MDA"
}
```

## Página única (`List`)

```go
page, _, err := client.Workflows.List(ctx, n8n.WorkflowListOptions{
	ListOptions: n8n.ListOptions{Limit: 50},
})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.NextCursor)
```

## Iterador completo (`All` com `iter.Seq2`)

Os serviços principais expõem `All`, que percorre todas as páginas até `NextCursor` vir vazio, para imediatamente no `break` e protege contra laços infinitos caso o servidor repita um cursor já visto:

```go
for exec, err := range client.Executions.All(ctx, n8n.ExecutionListOptions{
	Status:      n8n.ExecutionStatusError,
	ListOptions: n8n.ListOptions{Limit: 100},
}) {
	if err != nil {
		return err
	}
	fmt.Println(exec.ID, exec.WorkflowID)
}
```
