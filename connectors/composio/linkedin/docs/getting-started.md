# Primeiros passos

O pacote `linkedin` executa as 31 ferramentas do toolkit LinkedIn através da [Composio](https://composio.dev). Para usar em produção, você precisa de uma conta na Composio, uma chave de API (`COMPOSIO_API_KEY`) e uma conta do LinkedIn conectada.

## Requisitos

- Go `1.26.0` ou mais novo.
- Conta e chave de API na Composio.
- Uma conta do LinkedIn conectada (veja [Conectar a conta no Composio](connect-account.md)).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/linkedin@latest
```

## Início rápido com variáveis de ambiente

Exporte a chave da Composio e, se quiser fixar os padrões da conta, o ID da conta conectada:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID="ca_sua_conta_linkedin"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

func main() {
	li, err := linkedin.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, _, err := li.GetMyInfo(context.Background(), linkedin.GetMyInfoParams{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(string(res.Data))
}
```

## Compartilhar uma conexão Composio (`NewClient`)

Quando a sua aplicação usa mais de um toolkit da Composio, crie um único `*composio.Client` (de `github.com/promovaweb/go-sdk/connectors/composio`) e passe-o para `linkedin.NewClient`:

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

li, err := linkedin.NewClient(base,
	linkedin.WithConnectedAccountID("ca_sua_conta_linkedin"),
	linkedin.WithUserID("usuario_123"),
)
```

## Variáveis de ambiente

Lidas exclusivamente por `NewClientFromEnv`. Opções explícitas passadas na chamada têm precedência sobre as variáveis.

| Variável | Obrigatória | Padrão | Option | Função |
| --- | --- | --- | --- | --- |
| `COMPOSIO_API_KEY` | sim (via base) | | `composio.WithAPIKey` | chave de projeto da Composio |
| `COMPOSIO_BASE_URL` | não | `https://backend.composio.dev` | `composio.WithBaseURL` | URL base alternativa |
| `COMPOSIO_TIMEOUT` | não | `30s` | `composio.WithTimeout` | prazo por tentativa HTTP |
| `COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID` | não | | `WithConnectedAccountID` | conta conectada padrão no LinkedIn |
| `COMPOSIO_LINKEDIN_USER_ID` | não | | `WithUserID` | usuário final padrão na Composio |
| `COMPOSIO_LINKEDIN_VERSION` | não | `20261225_00` | `WithVersion` | versão fixada do toolkit LinkedIn |

Veja também o arquivo `.env.example` na raiz do repositório.
