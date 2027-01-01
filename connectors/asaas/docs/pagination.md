# Paginação

Os endpoints de listagem do Asaas usam paginação por `offset` e `limit`:

- `limit`: de `1` a `100` (quando `0`, o SDK omite o parâmetro e o Asaas usa o padrão `10`). Valores maiores que `100` ou negativos falham localmente antes do envio.
- `offset`: posição inicial baseada em zero.
- Resposta `Page[T]`: traz `Object` (`"list"`), `HasMore`, `TotalCount`, `Limit`, `Offset` e `Data`.

## Página individual (`List`)

```go
page, resp, err := client.Customers.List(ctx, asaas.CustomerListOptions{
	ListOptions: asaas.ListOptions{Limit: 25, Offset: 0},
	Name:        "Maria",
})
if err != nil {
	return err
}
fmt.Printf("total=%d hasMore=%v itens=%d\n", page.TotalCount, page.HasMore, len(page.Data))
```

## Iterador sob demanda (`All`)

`All` devolve `iter.Seq2[T, error]` e busca páginas sob demanda avançando
`Offset` por `len(page.Data)` enquanto `HasMore` for `true`:

```go
for customer, err := range client.Customers.All(ctx, asaas.CustomerListOptions{
	ListOptions: asaas.ListOptions{Limit: 50},
}) {
	if err != nil {
		return err
	}
	fmt.Println(customer.ID, customer.Name)
}
```

- Um `break` no laço interrompe imediatamente sem buscar novas páginas.
- Se o servidor devolver página vazia com `hasMore: true`, o iterador retorna `ErrNoProgress`.
- O limite de segurança `MaxPages` (padrão `DefaultMaxPages = 10000`) protege contra laços infinitos retornando `ErrTooManyPages`.
