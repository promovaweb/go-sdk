# Primeiros passos

Este pacote executa ações do Instagram através da **Composio Platform API v3.1**
(usando `github.com/promovaweb/go-sdk/connectors/composio`). Para usar em produção,
você precisa de:

1. Uma conta e chave de API (`COMPOSIO_API_KEY`) na [Composio](https://composio.dev).
2. Uma conta Instagram **Business** ou **Creator** conectada na Composio (veja [Conectar a conta no Composio](connect-account.md)).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/instagram@latest
```

## Início rápido com `NewClientFromEnv`

Defina as variáveis de ambiente:

```bash
export COMPOSIO_API_KEY="ak_sua_chave_composio"
export COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID="ca_sua_conta_instagram"
```

```go
package main

import (
	"context"
	"fmt"
	"os"

	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

func main() {
	ig, err := instagram.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, _, err := ig.GetUserInfo(context.Background(), instagram.GetUserInfoParams{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var profile map[string]any
	if err := res.Decode(&profile); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(profile["username"], res.LogID)
}
```

## Compartilhar uma conexão Composio com `NewClient`

Se a sua aplicação usa várias redes ou recursos da Composio, crie um único
`*composio.Client` e passe-o para `instagram.NewClient`:

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

ig, err := instagram.NewClient(base,
	instagram.WithConnectedAccountID(os.Getenv("COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID")),
)
if err != nil {
	return err
}
```

## Opções disponíveis

| Opção | Variável de ambiente | Padrão | Descrição |
| --- | --- | --- | --- |
| `WithConnectedAccountID` | `COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID` | vazio | ID padrão da conta Instagram conectada (`ca_...`) |
| `WithUserID` | `COMPOSIO_INSTAGRAM_USER_ID` | vazio | ID padrão do usuário final na Composio |
| `WithVersion` | `COMPOSIO_INSTAGRAM_VERSION` | `20261225_00` | Versão fixada do toolkit Instagram na Composio |
| `WithPollInterval` | — | `3s` | Intervalo entre consultas de status nos ajudantes de publicação |
| `WithMaxPollAttempts` | — | `20` | Número máximo de consultas antes de abortar com `ErrMediaNotReady` |

Opções passadas explicitamente em `NewClientFromEnv(opts...)` têm precedência
sobre as variáveis de ambiente.

## Versão fixada do toolkit

Na Composio Platform API v3.1, omitir o campo `version` executa a versão
`latest` do toolkit, o que pode alterar campos sem aviso. Por padrão, o pacote
fixa `DefaultVersion = "20261225_00"` em toda chamada. Use `WithVersion` ou
`COMPOSIO_INSTAGRAM_VERSION` quando quiser fixar outra versão.
