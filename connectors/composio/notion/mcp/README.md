# Servidor MCP do Notion pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/notion/mcp`, package `notionmcp`)
sobre [`go-sdk-mcp`](https://github.com/promovaweb/go-sdk/mcp) para expor busca,
leitura de páginas, consulta de bases e edição protegida no Notion via Composio.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/notion/mcp
```

## Segurança e garantias

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject` e verifica a posse da conta conectada + toolkit `notion` no Composio antes das chamadas.
- **Conteúdo externo marcado como `Untrusted`:** títulos de páginas e bases, conteúdo Markdown, blocos, comentários e nomes de usuários saem como `sdkmcp.Untrusted`.
- **Verificação de ID e confirmações seguras:** toda leitura por ID rejeita IDs ausentes ou divergentes; textos externos nas prévias entram em uma linha entre aspas (`QuotePreviewLabel`) e corpos usam `FormatPreviewBody`.
- **Grupo isolado `archive` desligado por padrão:** arquivar/restaurar páginas e apagar blocos exigem `notionmcp.WithArchive()` + `sdkmcp.AllowDelete()` + `sdkmcp.WithGroups("archive")`. Publicação de páginas na web fica fora do MCP.

## Uso rápido (STDIO)

```go
reg := notionmcp.NewAccountRegistry()
_ = reg.Register("local", notionmcp.Account{
	Alias:              "workspace",
	Label:              "Notion Equipe",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_NOTION_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID"),
})
srv, _ := notionmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência das ferramentas em [`docs/tools.md`](docs/tools.md).
