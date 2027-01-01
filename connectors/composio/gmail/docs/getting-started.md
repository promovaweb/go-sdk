# Primeiros passos

## Pré-requisitos

1. Go **1.26.0** ou mais novo.
2. Uma conta na [Composio](https://composio.dev) com `COMPOSIO_API_KEY`.
3. Uma conta Gmail conectada na Composio (veja [Conectar a conta no Composio](connect-account.md)).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/gmail@latest
```

## Variáveis de ambiente

| Variável | Obrigatória | Padrão | Função |
| --- | --- | --- | --- |
| `COMPOSIO_API_KEY` | sim (em `NewClientFromEnv`) | | chave de API da Composio |
| `COMPOSIO_BASE_URL` | não | `https://backend.composio.dev` | URL base alternativa |
| `COMPOSIO_TIMEOUT` | não | `30s` | prazo por tentativa |
| `COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID` | não | | conta Gmail padrão (`ca_...`) |
| `COMPOSIO_GMAIL_USER_ID` | não | | usuário final padrão na Composio |
| `COMPOSIO_GMAIL_VERSION` | não | `20261216_01` | sobrescreve `DefaultVersion` |
| `COMPOSIO_CONFIRM_WRITE` | não | | trava (`yes`) nos exemplos que escrevem |

## Criando o cliente

### Início direto com `NewClientFromEnv`

```go
cli, err := gmail.NewClientFromEnv()
if err != nil {
	return err
}
```

Opções explícitas sobrescrevem variáveis de ambiente:

```go
cli, err := gmail.NewClientFromEnv(
	gmail.WithConnectedAccountID("ca_sua_conta"),
	gmail.WithVersion("20261216_01"),
)
```

### Compartilhando um `*composio.Client`

Quando a aplicação usa mais de um serviço pelo Composio, crie o cliente base uma única vez e passe-o para `gmail.NewClient`:

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	return err
}

cli, err := gmail.NewClient(base,
	gmail.WithConnectedAccountID("ca_sua_conta"),
)
```
