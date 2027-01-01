# Primeiros passos

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/eduzz@latest
```

## Primeira chamada

```go
package main

import (
	"context"
	"fmt"
	"os"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

func main() {
	client, err := eduzz.NewClient(
		eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret(os.Getenv("EDUZZ_ACCESS_TOKEN")))),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	me, _, err := client.Accounts.Me(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(me.ID, me.Name, me.Email)
}
```

Para uso em produção com OAuth 2.0 e `TokenStore`, leia [Autenticação](authentication.md).
