# Paginação

As listagens da API usam paginação por cursor opaco, controlada por `hubspot.ListOptions`:

- `Limit`: quantidade máxima de itens por página (`0` usa o padrão do servidor).
- `Cursor`: cursor retornado em `Page.NextCursor` da página anterior.

## Página por página com `List`

Use `List` quando você controla a paginação manualmente, por exemplo para responder a uma API própria ou salvar o cursor em banco entre execuções.

```go
package main

import (
	"context"
	"fmt"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// listAllManually walks every page using List and cursors.
func listAllManually(ctx context.Context, client *hubspot.Client) error {
	var cursor string
	for {
		page, _, err := client.Customers.List(ctx, hubspot.ListOptions{
			Limit:  50,
			Cursor: cursor,
		})
		if err != nil {
			return err
		}
		for _, customer := range page.Items {
			fmt.Println(customer.ID, customer.Email)
		}
		if page.NextCursor == "" {
			return nil
		}
		cursor = page.NextCursor
	}
}
```

## Todas as páginas com o iterador `All`

Use `All` para percorrer todas as páginas com `range` sobre `iter.Seq2[Customer, error]`.

```go
package main

import (
	"context"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// findByEmail scans customers until it finds the target email.
func findByEmail(ctx context.Context, client *hubspot.Client, target string) (hubspot.Customer, bool, error) {
	for customer, err := range client.Customers.All(ctx, hubspot.ListOptions{Limit: 100}) {
		if err != nil {
			return hubspot.Customer{}, false, err
		}
		if customer.Email == target {
			return customer, true, nil
		}
	}
	return hubspot.Customer{}, false, nil
}
```

Comportamento do iterador:

- um `break` ou `return` interrompe a busca imediatamente sem pedir as páginas restantes;
- se o `ctx` for cancelado ou vencer, o iterador entrega o erro e para;
- se o servidor devolver um cursor já visto anteriormente, o iterador devolve erro (`hubspot: pagination cursor repeated`) para evitar laço infinito.
