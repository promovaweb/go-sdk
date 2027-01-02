# Família `runtime/` — Superfícies de Entrada e Saída

Superfícies de execução e rede do **Promovaweb Go SDK** para construir servidores HTTP, APIs REST, servidores MCP, CLIs, interfaces de terminal (TUI) e receptores/despachantes de webhooks.

## Módulos disponíveis

- **[`runtime/mcp`](mcp/README.md)** + **[`runtime/mcp/store/sqlite`](mcp/store/sqlite/README.md)** — Servidor MCP (STDIO e Streamable HTTP) com OAuth 2.1, permissões em duas camadas, confirmações com prévia, Resources, Prompts, Completion, `Catalog()` e execução in-process.
- **[`runtime/cli`](cli/README.md)** — Motor de CLIs com saída `--json`, OpenCLI, documentação embutida `--skill`, autocomplete e exit codes padronizados.
- **[`runtime/tui`](tui/README.md)** — Motor visual em Bubble Tea v2 com shell, componentes, overlays, tema e testes por frame.
- **[`runtime/server`](server/README.md)** — Servidor HTTP unificado com `/api/v1`, OpenAPI 3.1 automático, SPA embutida e endpoint `/mcp`.
- **[`runtime/router`](router/README.md)** — Roteador ergonômico sobre `http.ServeMux` com grupos aninhados, `Resource`, rotas nomeadas e helpers JSON. *(stdlib pura)*
- **[`runtime/api`](api/README.md)** — Cliente HTTP REST reutilizável com `Secret` redigido, `APIError`, `Page[T]` e retry seguro em `GET`/`HEAD`. *(stdlib pura)*
- **[`runtime/webhooks`](webhooks/README.md)** — Assinatura/verificação HMAC-SHA256 em tempo constante, proteção contra replay, deduplicação e `Dispatcher` outbound. *(stdlib pura)*
- **[`runtime/events`](events/README.md)** — Barramento de eventos multi-tenant *fail-closed* com wildcards, ring buffer de replay e `SSEHandler` (`Last-Event-ID` + keepalive). *(stdlib pura)*
- **[`runtime/agentrun`](agentrun/README.md)** — Executor headless de processos e agentes CLI com streaming linha a linha, `Timeout`/`IdleTimeout`, `RunParallel` e `FakeBackend`. *(stdlib pura)*
- **[`runtime/openapi`](openapi/README.md)** — Builder, parser e validador OpenAPI 3.1 com catálogo de operações e handler HTTP `/openapi.json` com ETag. *(stdlib pura)*
- **[`runtime/proxy`](proxy/README.md)** — Reverse proxy / gateway HTTP com bloqueio anti-SSRF, injeção de credenciais sem vazamento e hook de auditoria. *(stdlib pura)*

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

## Licença

Distribuído sob a licença [MIT](../LICENSE). Copyright (c) 2027 Promovaweb.

