# Documentação do Google Meet SDK para Go, pelo Composio

Guias de uso, conexão, erros, testes e referência do pacote `meet` (`github.com/promovaweb/go-sdk/connectors/composio/google-meet`).

- [Primeiros passos](getting-started.md) — instalação, configuração por ambiente e primeiros exemplos com atalhos.
- [Conectar conta no Composio](connect-account.md) — OAuth gerenciado ou próprio no Google Cloud e escopos do Google Meet.
- [Lista de ferramentas](tools.md) — tabela das ferramentas do toolkit e resumo dos atalhos.
- [Tratamento de erros](errors.md) — diferença entre erros da Composio e `*ProviderError`, sentinelas e proteção de dados.
- [Testes com servidor falso](testing.md) — como testar seu código com `composiotest.Server` sem tocar na API real.
- [Limites e permissões do Google Meet](limits.md) — cotas, edições do Google Workspace, gravações, Smart Notes e paginação.
- [Arquitetura do pacote](architecture.md) — relação com `go-sdk/connectors/composio`, fixação de versão e política de não repetição em escritas.
- [Exemplos executáveis](../examples/README.md) — programas curtos prontos para rodar.
- [Servidor MCP](mcp.md) — uso do módulo `mcp/` para assistentes de IA, segurança por padrão e grupos isolados.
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
