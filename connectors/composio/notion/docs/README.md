# Documentação do Notion SDK para Go

Guias completos para instalar, conectar a conta Notion no Composio, usar os atalhos, tratar erros e testar sem chamadas reais à API.

- [Primeiros passos](getting-started.md): instalação, `NewClientFromEnv`, `NewClient` compartilhado e primeira chamada.
- [Conectar conta no Composio](connect-account.md): OAuth gerenciado, OAuth próprio, API Key interna, Capabilities e compartilhamento de páginas/bases.
- [Atalhos do Notion](shortcuts.md): criar página em Markdown, acrescentar conteúdo com divisão automática acima de 2.000 caracteres, consultar base com filtro simples, criar item na base e buscar.
- [Lista de ferramentas](tools.md): referência completa das ferramentas do toolkit `NOTION` (`20261211_00`).
- [Servidor MCP](../mcp/README.md): guia do módulo separado `notion-go-sdk/connectors/composio/mcp` e [referência das ferramentas MCP](../mcp/docs/tools.md).
- [Tratamento de erros](errors.md): diferença entre erros da Composio e `*ProviderError` da API do Notion, além de `ErrPageCreateUncertain` e `ErrItemCreateUncertain`.
- [Testes com servidor falso](testing.md): testes determinísticos com `composiotest.Server` sem chave real nem chamadas de rede externas.
- [Limites do Notion](limits.md): limite de 2.000 caracteres por bloco de texto, 100 blocos por chamada, lixeira vs exclusão definitiva e atraso de indexação na busca.
- [Arquitetura do pacote](architecture.md): relação com `go-sdk/connectors/composio`, camada de ferramentas tipadas, atalhos e políticas de segurança.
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
