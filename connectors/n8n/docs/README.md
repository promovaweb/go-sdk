# Documentação do go-sdk/connectors/n8n

Guias práticos para configurar, autenticar, disparar webhooks e testar integrações com o `go-sdk/connectors/n8n`.

- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Primeiros passos](getting-started.md): instalação, configuração self-hosted e primeira chamada.
- [Autenticação](authentication.md): `X-N8N-API-KEY`, Bearer JWT e isolamento de credenciais em webhooks.
- [Configuração](configuration.md): `WithBaseURL`, subcaminho, `WithWebhookBaseURL`, HTTP interno e variáveis de ambiente.
- [Transporte HTTP e retries](http.md): `WithIdempotencyKey`, política de retry, limites de tamanho e fluxos.
- [Erros](errors.md): `*APIError`, sentinelas, `ErrWriteResponseUnreadable`, `ErrWebhookNotRegistered` e redação de segredos.
- [Paginação](pagination.md): paginação por cursor (`data` e `nextCursor`) com `List` e `All` (`iter.Seq2`).
- [Webhooks](webhooks.md): produção (`/webhook`), teste (`/webhook-test`), espera (`/webhook-waiting`) e streaming (`CallRaw`).
- [Testes e servidor falso](testing.md): uso do pacote `n8ntest` sem rede nem credenciais.
- [Arquitetura](architecture.md): organização dos serviços, OpenAPI em dois arquivos e tipos tipados.
- [Servidor MCP](../mcp/docs/mcp.md): conectar assistentes de IA ao n8n em modo somente leitura com confirmação em escritas e grupos isolados.
- [Referência das ferramentas MCP](../mcp/docs/tools.md): cada ferramenta do servidor MCP, com parâmetros, permissões, prévias reais e erros.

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
