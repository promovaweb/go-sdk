# Documentação do Composio SDK para Go

- [Primeiros passos](getting-started.md) — instalação, primeira chamada e variáveis de ambiente.
- [Autenticação](authentication.md) — as três chaves (`x-api-key`, `x-org-api-key`, `x-user-api-key`), escopo por rota e proteção de `Secret`.
- [Configuração](configuration.md) — opções do `NewClient`, URL base, prazos e `WithIdleTimeout`.
- [HTTP, retry e logs](http.md) — política de retry apenas em leitura, redirecionamentos, `Files.PutPresigned` e logs `slog`.
- [Erros](errors.md) — `*APIError`, `*ToolExecutionError` (provedor externo vs Composio), `ErrWriteResponseUnreadable` e redação de segredos.
- [Paginação](pagination.md) — páginas `Page[T]` e iteradores `*All` com `iter.Seq2`.
- [Webhooks](webhooks.md) — verificação **Standard Webhooks** (`webhook-id`, `webhook-timestamp`, `webhook-signature`, `whsec_`).
- [Testes com `composiotest`](testing.md) — servidor falso em memória, simulação de ferramentas e assinatura de webhooks.
- [Arquitetura](architecture.md) — organização dos pacotes, contrato OpenAPI v3.1, tipos próprios vs JSON bruto e `Extra`.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [referência de ferramentas MCP](../mcp/docs/tools.md): administração segura do Composio por assistentes de IA.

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
