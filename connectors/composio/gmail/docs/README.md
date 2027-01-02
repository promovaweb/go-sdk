# Documentação do Gmail SDK para Go, pelo Composio

Guias práticos para conectar, operar e testar o pacote `gmail` construído sobre o `go-sdk/connectors/composio`.

- [Primeiros passos](getting-started.md) — instalação, variáveis de ambiente e primeiro uso.
- [Conectar a conta no Composio](connect-account.md) — app gerenciado da Composio, OAuth próprio no Google Cloud e escopos.
- [Mensagens, rascunhos e anexos](messaging.md) — uso dos cinco atalhos (`SendMessage`, `ReplyThread`, `SearchMessages`, `ComposeDraft` e `DownloadAttachment`) e cuidados com ações irreversíveis.
- [Tratamento de erros](errors.md) — separação entre `*ProviderError` (Gmail) e `*composio.ToolExecutionError` (Composio), privacidade e sem retry em escrita.
- [Testes com servidor falso](testing.md) — testes determinísticos com `composiotest` sem rede nem risco de envio real.
- [Limites e permissões do Gmail](limits.md) — cotas do Google, paginação, lotes, refresh tokens e escopos restritos.
- [Lista de ferramentas](tools.md) — referência completa dos métodos, slugs e atalhos.
- [Servidor MCP](../mcp/README.md) — guia do módulo separado `gmail-go-sdk/connectors/composio/mcp` e [referência de ferramentas MCP](../mcp/docs/tools.md).
- [Arquitetura](architecture.md) — organização dos arquivos, contratos e decisões de desenho do pacote.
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
