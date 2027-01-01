# Primeiros passos

O pacote `docs` (`github.com/promovaweb/go-sdk/connectors/composio/google-docs`) executa as 48 ferramentas do Google Docs através da [Composio](https://composio.dev). Você precisa de uma conta na Composio, uma chave de API (`COMPOSIO_API_KEY`) e uma conta Google Docs conectada na plataforma.

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/google-docs@latest
```

## Variáveis de ambiente

| Variável | Obrigatória | Padrão | Função |
| --- | --- | --- | --- |
| `COMPOSIO_API_KEY` | Sim (em `NewClientFromEnv`) | — | Chave de projeto da Composio |
| `COMPOSIO_BASE_URL` | Não | `https://backend.composio.dev` | URL base alternativa |
| `COMPOSIO_TIMEOUT` | Não | `30s` | Prazo por tentativa |
| `COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID` | Não | — | Conta Google Docs conectada padrão (`ca_...`) |
| `COMPOSIO_GOOGLEDOCS_USER_ID` | Não | — | ID do usuário final na Composio |
| `COMPOSIO_GOOGLEDOCS_VERSION` | Não | `20261214_00` | Sobrescreve `DefaultVersion` |

## Início rápido com `NewClientFromEnv`

```go
cli, err := docs.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}

res, _, err := cli.ReadText(ctx, docs.ReadTextInput{
	DocumentID: "id-do-documento",
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(res.Text)
```

## Compartilhando uma conexão Composio com `NewClient`

Quando a aplicação usa mais de um toolkit da Composio, crie um único `*composio.Client` e passe-o para `NewClient`:

```go
base, err := composio.NewClient(
	composio.WithAPIKey(composio.NewSecret(os.Getenv("COMPOSIO_API_KEY"))),
)
if err != nil {
	log.Fatal(err)
}

cli, err := docs.NewClient(base,
	docs.WithConnectedAccountID("ca_sua_conta"),
	docs.WithVersion(docs.DefaultVersion),
)
```
