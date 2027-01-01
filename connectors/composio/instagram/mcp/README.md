# Instagram MCP Server (pelo Composio)

Servidor MCP em módulo Go separado (`github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp`) construído sobre [go-sdk-mcp](https://github.com/promovaweb/go-sdk/mcp) v0.3.1.

## Segurança por padrão

- **Somente leitura no perfil padrão**: consulta perfil, cota de publicação, posts recentes, métricas de post e de conta, comentários (com filtro de comentários sem resposta) e respostas.
- **Conteúdo externo marcado como `Untrusted`**: biografias, legendas, nomes de usuário e comentários vindos do Instagram são envolvidos em `sdkmcp.Untrusted`.
- **Contas isoladas por usuário**: `UserID` e `ConnectedAccountID` são fixados em `AccountRegistry` e verificados no Composio; nunca são aceitos como argumentos de ferramenta.
- **Grupos isolados desligados por padrão** (inclusive sob `sdkmcp.WithAllGroups()`):
  - `WithPublish()`: publica foto, Reel/Story ou carrossel, exigindo `WithAllowedMediaHosts(...)` com domínios HTTPS aprovados pelo operador.
  - `WithCommentReply()`: responde publicamente a comentários com prévia completa.
  - `WithPermanentDelete()`: exclui comentários de forma irreversível com prévia completa.

## Uso rápido (STDIO)

```go
reg := instagrammcp.NewAccountRegistry()
_ = reg.Register("local", instagrammcp.Account{
	Alias:              "principal",
	Label:              "Instagram Principal",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_CONNECTED_ACCOUNT_ID"),
})
srv, _ := instagrammcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Veja os exemplos em [examples/stdio/main.go](examples/stdio/main.go) e [examples/http/main.go](examples/http/main.go), a referência das ferramentas em [docs/tools.md](docs/tools.md) e o guia técnico em [docs/mcp.md](docs/mcp.md).
