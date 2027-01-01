# Documentação do Brevo SDK para Go

Guias de uso, segurança, arquitetura e testes do `go-sdk/connectors/brevo`, SDK da Promovaweb para você integrar a Brevo no seu sistema desenvolvido em Go.

- [Primeiros passos](getting-started.md) — instalação, primeira chamada e envio seguro com `IdempotencyKey`
- [Autenticação](authentication.md) — `WithAPIKey`, `WithPartnerKey` (`/corporate/*`), OAuth 2.0 e `Secret`
- [Configuração](configuration.md) — variáveis de ambiente e opções do `Client`
- [HTTP, retry e logs](http.md) — política de repetição, idempotência, cotas `RateLimit-*` / `X-RateLimit-*`, streaming multipart e download
- [Erros](errors.md) — `*APIError`, sentinelas HTTP, `ErrWriteResponseUnreadable` e redação de segredos e dados pessoais
- [Paginação e processos](pagination.md) — paginação por offset (`All`), cursor e `Processes.Wait`
- [Webhooks](webhooks.md) — verificação sem HMAC (Bearer, Basic e faixas CIDR com `net/netip`) e eventos tipados
- [Testes com `brevotest`](testing.md) — servidor falso em memória sem rede e sem envio real
- [Arquitetura](architecture.md) — organização dos serviços, modelos tipados (`Decimal`, `Nullable[T]`, `ContactIdentifier`, `Extra`) e contratos
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [catálogo de ferramentas MCP](../mcp/docs/tools.md): servidor Model Context Protocol em módulo separado sobre `go-sdk-mcp`.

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
