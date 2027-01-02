# Documentação do Zoom SDK para Go

Guias completos para usar `github.com/promovaweb/go-sdk/connectors/composio/zoom`, construído sobre [`connectors/composio`](https://github.com/promovaweb/go-sdk/tree/main/connectors/composio).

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

## Guias

- [Primeiros passos](getting-started.md): instalação, configuração de variáveis e primeiras chamadas.
- [Conectar conta no Composio](connect-account.md): OAuth gerenciado ou app próprio no Zoom App Marketplace.
- [Reuniões, presença, gravações e resumos](meetings.md): atalhos de alto nível, fuso horário, `ProtectedValue`, `IdentityUncertain` e codificação de UUID.
- [Lista de ferramentas](tools.md): tabela completa das ações tipadas do toolkit Zoom.
- [Tratamento de erros](errors.md): `*ProviderError`, sentinelas do pacote e proteção de segredos em logs.
- [Testes com servidor falso](testing.md): testes unitários sem chamar o Zoom nem a Composio.
- [Limites do Zoom](limits.md): cotas, janelas de consulta, planos necessários e ações irreversíveis.
- [Arquitetura do pacote](architecture.md): relação com o `go-sdk/connectors/composio`, segurança e versão fixada.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [ferramentas MCP](../mcp/docs/tools.md): módulo separado para conectar assistentes de IA ao Zoom pelo Composio.

