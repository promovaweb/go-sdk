# Paginação

A API Pública da Eduzz usa paginação numerada (1-indexed) com os parâmetros `page` e `itemsPerPage`, retornando `eduzz.Page[T]`:

```go
page, resp, err := client.MyEduzz.ListProducts(ctx, eduzz.PageOptions{
	Page:         1,
	ItemsPerPage: 25,
})
```

Para percorrer todas as páginas automaticamente sem gerenciar o contador à mão, use os iteradores `iter.Seq2` (`SalesIter`, `ChargebacksIter`, `SubscriptionsIter`, `ProductsIter`, `ProductCouponsIter`, `CustomersIter`, `AffiliatesIter`, `FinancialStatementIter`, `TransfersIter`, `BuyerFiscalDocumentsIter`, `AffiliateFiscalDocumentsIter`, `StudentsIter`, `EventsIter`):

```go
for sale, err := range client.MyEduzz.SalesIter(ctx, eduzz.ListSalesOptions{
	PageOptions: eduzz.PageOptions{ItemsPerPage: 50},
	StartDate:   start,
	EndDate:     end,
}) {
	if err != nil {
		return err
	}
	fmt.Println(sale.ID)
}
```
