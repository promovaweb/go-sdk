# Paginação

Os endpoints paginados da Hotmart usam cursor opaco (`page_token` e `max_results`) e retornam `Page[T]` com `Items` e `PageInfo` (`TotalResults`, `NextPageToken`, `PrevPageToken`, `ResultsPerPage`).

Além dos métodos de página única (`History`, `List`, `Users`, `Participants`), os serviços oferecem iteradores `iter.Seq2[T, error]` (`AllHistory`, `All`, `AllUsers`, `AllParticipants`) que percorrem todas as páginas automaticamente, param imediatamente no `break` e devolvem erro se o servidor repetir um `page_token` já visto.

```go
for sub, err := range client.Subscriptions.All(ctx, hotmart.SubscriptionsListOptions{
	ListOptions: hotmart.ListOptions{MaxResults: 100},
	Status:      hotmart.SubscriptionStatusActive,
}) {
	if err != nil {
		return err
	}
	fmt.Println(sub.SubscriberCode, sub.Status)
}
```
