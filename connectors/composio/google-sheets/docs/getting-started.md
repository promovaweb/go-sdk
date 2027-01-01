# Primeiros passos

Este pacote executa todas as 58 ferramentas do toolkit **Google Sheets** através da [Composio](https://composio.dev). Você precisa de uma conta na Composio, de uma chave de API (`COMPOSIO_API_KEY`) e de uma conta Google conectada ao toolkit `googlesheets`.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-sheets@latest
```

## Variáveis de ambiente

| Variável | Obrigatória | Descrição |
| --- | --- | --- |
| `COMPOSIO_API_KEY` | Sim | Chave de API da plataforma Composio. |
| `COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID` | Não | ID da conta Google Sheets conectada (`ca_...`). |
| `COMPOSIO_GOOGLESHEETS_USER_ID` | Não | Identificador do usuário final na Composio. |
| `COMPOSIO_GOOGLESHEETS_VERSION` | Não | Versão do toolkit Google Sheets (padrão: `20261224_00`). |

Consulte [.env.example](../.env.example) para o conjunto completo usado nos exemplos.

## Início rápido com `NewClientFromEnv`

```go
package main

import (
	"context"
	"fmt"
	"os"

	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

func main() {
	client, err := sheets.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, err := client.ReadRows(context.Background(), sheets.ReadRowsRequest{
		SpreadsheetID: "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms",
		Range:         "'Vendas'!A1:E100",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("colunas=%v linhas=%d\n", res.Headers, len(res.Rows))
}
```

## Compartilhando uma conexão `*composio.Client`

Quando sua aplicação usa vários toolkits da Composio, crie um único `*composio.Client` e passe-o para `sheets.NewClient`:

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	return err
}

client, err := sheets.NewClient(base,
	sheets.WithConnectedAccountID("ca_sua_conta"),
	sheets.WithVersion(sheets.DefaultVersion),
)
```

## Próximos passos

- [Conectar a conta no Composio](connect-account.md)
- [Atalhos de leitura e escrita](helpers.md)
- [Lista de ferramentas (58 ações)](tools.md)
