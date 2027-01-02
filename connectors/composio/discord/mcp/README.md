# Servidor MCP do Discord Bot pelo Composio

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/discord/mcp`, package `discordmcp`)
sobre [`go-sdk/mcp`](https://github.com/promovaweb/go-sdk/tree/main/mcp) para expor
operações do Discord Bot via Composio a assistentes de IA com perfil padrão
somente leitura, confirmação humana completa em todas as escritas e isolamento
por conta.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/discord/mcp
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

- **Isolamento por usuário e posse verificada:** cada conta cadastrada no `AccountRegistry` fixa `APIKey`, `UserID` e `ConnectedAccountID` por `subject`. Nenhum desses identificadores é aceito como argumento de ferramenta, e a posse da conta conectada no Composio (incluindo o toolkit `discordbot`) é verificada no servidor antes de executar ações.
- **Proteção contra injeção em conteúdo externo:** nomes de servidores, canais, cargos, membros, autores e textos de mensagens são mascarados contra vazamento de segredos e devolvidos como `sdkmcp.Untrusted`.
- **Perfil padrão somente leitura:** habilita apenas consulta de contas cadastradas, servidor conectado, detalhes do servidor, canais, tópicos ativos, mensagens com paginação por cursor, detalhe de mensagem, membros e cargos.
- **Grupos isolados desligados por padrão:**
  - `messages_write` (`discordmcp.WithMessagesWrite()`): enviar mensagens (com resposta opcional e menções desativadas por padrão), editar mensagens existentes, abrir tópicos públicos e adicionar reações. A confirmação exibe o canal pelo nome, o texto completo (ou antes e depois na edição) e aviso de visibilidade no canal.
  - `permanent_delete` (`discordmcp.WithPermanentDelete()`): exclusão permanente de uma mensagem específica, exibindo na confirmação o canal, o autor, o conteúdo e os anexos que serão perdidos.
- **Sem repetição automática em escrita:** falhas de rede, erros HTTP 5xx ou respostas de escrita sem identificador confirmado retornam `uncertain_outcome` orientando consultar o canal antes de repetir.
- **Operações administrativas e destrutivas fora do MCP:** remoção de servidores ou canais, banimentos, exclusão em lote de mensagens, webhooks e o toolkit OAuth2 de usuário (`UserClient`) permanecem excluídos com motivo registrado em `OperationCatalog()`.

## Uso rápido (STDIO)

```go
reg := discordmcp.NewAccountRegistry()
_ = reg.Register("local", discordmcp.Account{
	Alias:              "comunidade",
	Label:              "Servidor Comunidade",
	APIKey:             composio.NewSecret(os.Getenv("COMPOSIO_API_KEY")),
	UserID:             os.Getenv("COMPOSIO_DISCORDBOT_USER_ID"),
	ConnectedAccountID: os.Getenv("COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID"),
})
srv, _ := discordmcp.NewServer(reg, nil)
_ = srv.RunStdio(ctx)
```

Consulte os exemplos completos em [`examples/stdio/main.go`](examples/stdio/main.go) e [`examples/http/main.go`](examples/http/main.go), e a referência detalhada das ferramentas em [`docs/tools.md`](docs/tools.md).

