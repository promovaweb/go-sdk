# Primeiros passos

## Requisitos

- Go `1.26.0` ou superior.
- Um Personal API Token (`pk_...`) gerado em **Settings -> Apps -> API Token** no ClickUp ou um access token OAuth 2.0.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/clickup
```

## Primeira chamada

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/connectors/clickup"
)

func main() {
	client, err := clickup.NewClient(
		clickup.WithPersonalToken(clickup.NewSecret(os.Getenv("CLICKUP_PERSONAL_TOKEN"))),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	task, _, err := client.Tasks.Get(context.Background(), "86abc123", nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(task.Name, task.Status.Status, task.List.Name)
}
```

O mesmo `Client` atende chamadas da API v2 (`/api/v2/...`, como `Workspaces`,
`Spaces`, `Folders`, `Lists`, `Tasks`) e da API v3 (`/api/v3/...`, como
`Docs`, `Chat`, `Attachments`, `ACLs`, `AI`).

## Próximos passos

- Leia [Autenticação](authentication.md) para escolher entre Personal Token e OAuth 2.0.
- Leia [Erros](errors.md) para tratar `*APIError` e `ErrWriteResponseUnreadable`.
- Veja exemplos executáveis em `examples/basic`, `examples/oauth2` e `examples/webhook`.
