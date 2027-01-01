# Paginação

Listagens paginadas por cursor retornam `composio.Page[T]` com `Items`, `NextCursor`, `CurrentPage`, `TotalItems` e `TotalPages`.

Os serviços paginados oferecem também iteradores `All` / `All*` retornando `iter.Seq2[T, error]` (por exemplo `Tools.All`, `ConnectedAccounts.All`, `AuthConfigs.All`, `Toolkits.All`, `WebhookSubscriptions.All`):

```go
for acc, err := range client.ConnectedAccounts.All(ctx, &composio.ConnectedAccountListOptions{
	Limit: 50,
}) {
	if err != nil {
		return err
	}
	fmt.Println(acc.ID, acc.Status)
}
```

O iterador interrompe imediatamente ao encontrar `break` e devolve erro caso o servidor repita um cursor já visitado.
