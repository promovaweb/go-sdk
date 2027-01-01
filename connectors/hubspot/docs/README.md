# Documentação do `go-sdk/connectors/hubspot`

- [Escopo e versões da API](scope.md) — operações cobertas na `v0.1.0`, prioridades futuras e `WithAPIVersions`.
- [Primeiros passos](getting-started.md) — instalação, configuração inicial e primeira chamada.
- [Autenticação](authentication.md) — Private App token (`WithAccessToken`), OAuth 2.0 (`NewRefreshTokenSource`) e `TokenStore`.
- [Configuração](configuration.md) — opções de `NewClient`, variáveis de ambiente e `WithAPIVersions`.
- [HTTP, retry e logs](http.md) — política de retry sem repetição de escritas, `POST` de leitura, redirecionamentos e logs.
- [Erros](errors.md) — `*APIError`, HTTP `207 Multi-Status`, `ErrWriteResponseUnreadable`, `ErrSearchLimitReached` e redação de segredos/PII.
- [Paginação](pagination.md) — cursor `after`, `Page[T]`, `iter.Seq2` e teto de 10.000 resultados em buscas.
- [Webhooks](webhooks.md) — `X-HubSpot-Signature-v3`, proxy reverso (`WithWebhookRequestURL`) e fallback v2.
- [Testes com `hubspottest`](testing.md) — servidor falso em memória e assinadores de webhook.
- [Cobertura contra sandbox](sandbox-coverage.md) — como rodar testes opcionais em Developer Test Accounts.
- [Arquitetura](architecture.md) — organização interna do pacote.
- [Servidor MCP](mcp.md) — módulo separado para assistentes com perfil padrão somente leitura, sandbox padrão, somas exatas por moeda e confirmação humana ([catálogo de ferramentas](../mcp/docs/tools.md)).
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.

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
