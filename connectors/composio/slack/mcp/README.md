# Servidor MCP do Slack (pelo Composio)

Módulo separado (`github.com/promovaweb/go-sdk/connectors/composio/slack/mcp`) construído sobre o [go-sdk-mcp](https://github.com/promovaweb/go-sdk/runtime/mcp) para expor o Slack, pelo Composio, a agentes de IA via Model Context Protocol (MCP).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/slack/mcp@latest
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

## Modelo de segurança

- **Somente leitura por padrão**: o perfil padrão lista contas, mostra o usuário conectado no workspace, lista canais, consulta informações de canal, lê mensagens não lidas em canais e DMs, busca mensagens, lê histórico de conversas, lê respostas de threads e lista usuários.
- **Grupos opcionais e isolados**:
  - `WithWrite()`: habilita reações (`slack_add_reaction`, `slack_remove_reaction`) e edição de mensagens (`slack_update_message`).
  - `WithSendMessage()`: grupo isolado, desligado por padrão, para `slack_send_message` e `slack_reply_thread`.
  - `WithDeleteMessage()`: grupo isolado, desligado por padrão, para `slack_delete_message` (exclusão permanente).
  - `WithInviteUsers()`: grupo isolado, desligado por padrão, para `slack_invite_users`.
- **Confirmação humana com prévia completa**: toda ação de escrita, envio, exclusão ou convite exige confirmação humana com prévia exibindo conta, canal, visibilidade, quantidade de membros (ou aviso explícito quando indisponível), aviso destacado para menções em massa (`@channel`, `@here`, `@everyone`, `<!subteam^...>`), nomes resolvidos dos usuários convidados e corpo integral da mensagem.
- **Menções em massa bloqueadas na prévia**: mensagens contendo `@channel`, `@here`, `@everyone` ou menções de grupo são recusadas ainda na prévia, a menos que `allow_broadcast_mentions: true` seja informado explicitamente.
- **Identidade fixa por conta**: `UserID` e `ConnectedAccountID` são fixados no registro da conta no servidor e verificados na API do Composio antes de cada operação. Nenhum agente pode trocar de conta conectada ou de usuário por parâmetro.
- **Conteúdo externo marcado**: textos vindos do Slack (nomes de canais, mensagens, tópicos e nomes de usuários) são envolvidos em `sdkmcp.Untrusted`.

## Uso rápido (STDIO)

Veja os exemplos completos em [examples/stdio/main.go](examples/stdio/main.go) e [examples/http/main.go](examples/http/main.go).

## Documentação das ferramentas

- [Lista completa de ferramentas](docs/tools.md)
- [Referência JSON para agentes](docs/tools.json)

