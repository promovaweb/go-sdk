# Primeiros passos

## Requisitos

- Go `1.26.0` ou mais novo;
- Uma instância n8n self-hosted (v2.x ou v3.x, por exemplo em Docker numa VPS StayCloud) ou n8n Cloud com Public API habilitada.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/n8n
```

## Criando o cliente

A URL da instância é obrigatória (`WithBaseURL` ou `N8N_BASE_URL`). Subcaminhos como `/n8n` são preservados e um sufixo `/api/v1` é normalizado automaticamente:

```go
client, err := n8n.NewClient(
	n8n.WithBaseURL("https://ops.suaempresa.com.br/n8n"),
	n8n.WithAPIKey(n8n.NewSecret(os.Getenv("N8N_API_KEY"))),
)
if err != nil {
	return err
}
```

Ou carregando tudo do ambiente:

```go
client, err := n8n.NewClientFromEnv()
```

## Criando uma credencial com múltiplos tipos

O campo `Data` de `CredentialCreate` e `CredentialUpdate` usa `n8n.CredentialData` (`map[string]any`), aceitando `n8n.Secret`, texto, número, booleano e objeto aninhado. Todo valor de texto e `Secret` é ocultado automaticamente em logs, `fmt`, JSON e mensagens de erro:

```go
cred, _, err := client.Credentials.Create(ctx, n8n.CredentialCreate{
	Name: "Postgres Financeiro",
	Type: "postgres",
	Data: n8n.CredentialData{
		"host":     "db.interno.exemplo",
		"port":     5432,
		"database": "faturamento",
		"user":     "n8n_app",
		"password": n8n.NewSecret(os.Getenv("DB_PASSWORD")),
		"ssl":      true,
		"options": map[string]any{
			"connectTimeout": 10,
		},
	},
})
```

Veja também [Configuração](configuration.md) e [Webhooks](webhooks.md).
