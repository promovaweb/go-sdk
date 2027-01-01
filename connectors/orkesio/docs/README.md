# Documentação do Orkesio SDK para Go

SDK da Promovaweb para você integrar a Orkesio no seu sistema desenvolvido em Go (`github.com/promovaweb/go-sdk/connectors/orkesio`).

- [Referência de métodos do SDK](methods.md): todos os serviços, métodos, opções, helpers, webhooks, tipos e exemplos em Go.
- [Primeiros passos](getting-started.md): instalação, configuração inicial e primeiro envio.
- [Autenticação](authentication.md): headers `token`, `inboxid`, `admintoken` e rotas públicas.
- [Configuração](configuration.md): opções de `NewClient`, `ForInbox` e variáveis de ambiente.
- [Transporte HTTP, retries e limites](http.md): timeouts, retry apenas em leitura, redirects e download de mídia.
- [Erros](errors.md): `*APIError`, códigos estáveis da Orkesio, sentinelas e `ErrOneChangePerRequest`.
- [Paginação](pagination.md): cursor opaco com `List` e iterador `All` (`iter.Seq2`).
- [Webhooks e SSE](webhooks.md): Standard Webhooks e `GET /events` em tempo real.
- [Testes e servidor falso](testing.md): pacote `orkesiotest` e testes de contrato contra o OpenAPI.
- [Arquitetura](architecture.md): organização dos serviços, rotas `preview` e exclusão do WebSocket `GET /calls/agent`.
- [Servidor MCP](../mcp/docs/mcp.md): conectar assistentes de IA à Orkesio por STDIO ou Streamable HTTP com OAuth 2.1, múltiplas contas e confirmação de envio.
- [Referência das ferramentas MCP](../mcp/docs/tools.md): cada ferramenta do servidor MCP, com parâmetros, permissões, confirmação, exemplos e erros.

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
