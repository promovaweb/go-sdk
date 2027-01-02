# Documentação do Hotmart SDK para Go

- [Primeiros passos](getting-started.md) — instalação, credenciais e primeira chamada.
- [Catálogo de serviços e operações](services.md) — operações, lotes, enums e campos brutos.
- [Referência de métodos](methods.md) — assinatura, parâmetros, retornos, erros e exemplos em Go de cada método.
- [Autenticação](authentication.md) — OAuth 2.0 no formato da Hotmart, credenciais separadas por ambiente e token externo.
- [Configuração e ambientes](configuration.md) — `Production`, `Sandbox`, variáveis de ambiente e `WithSelect`.
- [Transporte HTTP, retries e limites](http.md) — timeouts, `502` em consultas pesadas, rate limit e bloqueio de retry/redirect em escritas.
- [Erros](errors.md) — `*APIError`, sentinelas HTTP e `*WriteResponseError` (`ErrWriteResponseUnreadable`).
- [Paginação](pagination.md) — cursor `page_token` e iteradores `iter.Seq2`.
- [Webhooks](webhooks.md) — `X-HOTMART-HOTTOK`, ausência de assinatura do corpo, limite de tamanho, deduplicação e eventos v2.0.0.
- [Testes e servidor falso](testing.md) — pacote `hotmarttest`, contrato OpenAPI e cobertura de 100%.
- [Servidor MCP](mcp.md) — integração com assistentes de IA, segurança por padrão e exemplos STDIO/HTTP.
- [Ferramentas MCP](../mcp/docs/tools.md) — referência completa das ferramentas, grupos e exclusões do módulo `mcp`.
- [Arquitetura](architecture.md) — organização dos arquivos, tipos monetários e datas em milissegundos.
- [Cobertura de sandbox](sandbox-coverage.md) — uso opcional contra o sandbox da Hotmart.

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
