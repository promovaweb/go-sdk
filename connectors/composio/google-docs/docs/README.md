# Documentação do Google Docs SDK para Go, pelo Composio

Guias de uso, autenticação, atalhos de alto nível, ferramentas tipadas, tratamento de erros, testes e limites do pacote `docs` (`github.com/promovaweb/go-sdk/connectors/composio/google-docs`).

- [Primeiros passos](getting-started.md) — instalação, variáveis de ambiente e primeiro cliente.
- [Conectar conta no Composio](connect-account.md) — OAuth gerenciado ou próprio, permissões e gatilhos.
- [Atalhos de alto nível](helpers.md) — `CreateFromMarkdown`, `FillTemplate`, `AppendText`, `ReadText` e `ExportPDF`.
- [Lista de ferramentas](tools.md) — referência completa das ferramentas do toolkit `GOOGLEDOCS`.
- [Tratamento de erros](errors.md) — separação entre `*ProviderError` e `*composio.ToolExecutionError`.
- [Testes com servidor falso](testing.md) — testes determinísticos com `composiotest.NewServer`.
- [Limites do Google Docs](limits.md) — cotas, refresh tokens, tamanho de upload e ações irreversíveis.
- [Arquitetura do pacote](architecture.md) — camadas, segurança e política de não-repetição de escrita.
- [Servidor MCP](../mcp/README.md) e [referência de ferramentas MCP](../mcp/docs/tools.md) — integração com agentes de IA via `go-sdk-mcp`.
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
