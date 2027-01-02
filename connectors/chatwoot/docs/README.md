# Documentação do Chatwoot SDK para Go

- [Primeiros passos](getting-started.md) — instalação, URL base self-hosted e primeiro envio de mensagem.
- [Autenticação](authentication.md) — três superfícies isoladas (`Client`, `PlatformClient`, `PublicClient`) e cabeçalhos `Bearer` vs `api_access_token`.
- [Configuração](configuration.md) — `Option`, variáveis de ambiente, `WithAllowInsecureHTTP` e limites.
- [Transporte HTTP e retries](http.md) — timeouts, retry apenas em leitura, `Retry-After` e bloqueio de redirecionamento em escrita.
- [Erros](errors.md) — `*APIError`, formatos de erro do Chatwoot e sentinelas HTTP.
- [Paginação](pagination.md) — paginação por página (`List`/`All`) e por cursor (`Before`/`After`).
- [Webhooks](webhooks.md) — verificação HMAC-SHA256 (`X-Chatwoot-Signature` / `X-Chatwoot-Timestamp`) e eventos.
- [Testes e servidor falso](testing.md) — uso do pacote `chatwoottest` sem rede.
- [Arquitetura](architecture.md) — organização dos arquivos, rotas fora do escopo do OpenAPI e próximos passos (Action Cable).
- [Servidor MCP](mcp.md) — módulo separado para assistentes com perfil padrão somente leitura, confirmação humana e grupos isolados ([catálogo de ferramentas](../mcp/docs/tools.md)).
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
