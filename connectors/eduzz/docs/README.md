# Documentação

Guias de uso e arquitetura do pacote. A referência de cada símbolo exportado fica no [pkg.go.dev](https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/eduzz).

| Página | Assunto |
| --- | --- |
| [getting-started.md](getting-started.md) | Instalar, criar o cliente e fazer a primeira chamada |
| [authentication.md](authentication.md) | Regra de token único ativo, `TokenStore`, OAuth 2.0 e Token Pessoal |
| [configuration.md](configuration.md) | Options, variáveis de ambiente, padrões e validações |
| [http.md](http.md) | Timeout, retry, escritas sem repetição, redirects, limites e logs |
| [errors.md](errors.md) | `APIError`, sentinelas, `ErrWriteResponseUnreadable` e redação de segredos |
| [pagination.md](pagination.md) | Paginação `page`/`itemsPerPage` e iteradores `iter.Seq2` |
| [webhooks.md](webhooks.md) | Assinatura `x-signature` HMAC-SHA256 hex, `ping`, `originSecret` e eventos |
| [testing.md](testing.md) | Servidor falso `eduzztest`, cobertura total (100%) e testes de contrato |
| [architecture.md](architecture.md) | Fluxo de uma chamada, serviços de domínio e camada de patches do OpenAPI |
| [methods.md](methods.md) | Referência completa de métodos, constantes e erros |
| [Ferramentas MCP](../mcp/docs/tools.md) | Catálogo em português das ferramentas do servidor MCP |

Guias de construção e manutenção do SDK (`pkgspec`, OpenAPI, publicação e atualização das skills) ficam nas referências do [go-sdk-skills v0.12.1](https://github.com/promovaweb/go-sdk-skills/tree/v0.12.1).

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
