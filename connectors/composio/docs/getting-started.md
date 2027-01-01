# Primeiros passos

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio@latest
```

Requer Go 1.26.0 ou mais novo, sem dependências externas.

## Configuração mínima

```bash
export COMPOSIO_API_KEY="sua-chave-de-projeto"
```

```go
client, err := composio.NewClientFromEnv()
if err != nil {
	return err
}

res, _, err := client.Tools.Execute(ctx, "GMAIL_FETCH_EMAILS", composio.ToolExecuteRequest{
	UserID:  "user_demo",
	Version: "20261225_00",
})
```
