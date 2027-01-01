# Primeiros passos

O pacote `drive` (`github.com/promovaweb/go-sdk/connectors/composio/google-drive`) executa as 105 ferramentas do Google Drive através da [Composio](https://composio.dev). Você precisa de uma conta na Composio, uma chave de API (`COMPOSIO_API_KEY`) e uma conta Google Drive conectada.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-drive@latest
```

## Configuração por variáveis de ambiente

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID="ca_sua_conta_drive"
# Opcionais:
export COMPOSIO_GOOGLEDRIVE_USER_ID="usuario_composio"
export COMPOSIO_GOOGLEDRIVE_VERSION="20261228_00"
```

## Primeira busca

```go
package main

import (
	"context"
	"fmt"
	"os"

	drive "github.com/promovaweb/go-sdk/connectors/composio/google-drive"
)

func main() {
	client, err := drive.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, err := client.Search(context.Background(), drive.SearchRequest{
		Query:    "trashed = false",
		PageSize: 10,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, f := range res.Files {
		fmt.Printf("%s (%s)\n", f.Name, f.ID)
	}
}
```

## Conexão compartilhada com outros pacotes

Para usar o mesmo `*composio.Client` com Google Drive e outros toolkits da Composio:

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

client, err := drive.NewClient(base,
	drive.WithConnectedAccountID("ca_sua_conta_drive"),
)
```
