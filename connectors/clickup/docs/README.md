# Documentação do ClickUp SDK para Go

Guias em português para integrar as APIs públicas v2 e v3 do ClickUp com o
pacote `github.com/promovaweb/go-sdk/connectors/clickup`.

- [Primeiros passos](getting-started.md): instalação, criação do cliente e primeiras chamadas.
- [Autenticação](authentication.md): Personal API Token (sem `Bearer`), OAuth 2.0 (com `Bearer`), `AuthorizeURL` com `state` e proteção em `Secret`.
- [Configuração](configuration.md): opções do `NewClient`, variáveis de ambiente e limites.
- [Transporte HTTP, retries e anexos](http.md): retries apenas em `GET`/`HEAD`, `X-RateLimit-Reset`, redirecionamentos e upload em fluxo de até 1 GiB.
- [Erros](errors.md): `*APIError` (v2, v3 e OIDC), redação de credenciais ecoadas e `ErrWriteResponseUnreadable`.
- [Paginação](pagination.md): páginas base-0 de tarefas, cursor duplo (`start` + `start_id`) de comentários e cursor opaco v3 com `iter.Seq2`.
- [Webhooks](webhooks.md): verificação HMAC-SHA256 em `X-Signature`, limite de tamanho, eventos desconhecidos e deduplicação sem timestamp assinado.
- [Testes e servidor falso](testing.md): uso do pacote `clickuptest` e suíte de contrato por reflexão.
- [Arquitetura](architecture.md): cliente único v2/v3, camada de overrides OpenAPI, tipos próprios vs `json.RawMessage` e organização dos serviços.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [ferramentas MCP](../mcp/docs/tools.md): servidor MCP em submódulo separado com confirmação humana e exemplos STDIO e HTTP.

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
