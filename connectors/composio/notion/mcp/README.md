# Servidor MCP do Notion pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/notion/mcp`, package `notionmcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor busca,
leitura de páginas, consulta de bases e edição protegida no Notion via Composio.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/notion/mcp
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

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

