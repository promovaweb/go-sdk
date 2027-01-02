# Documentação do Google Tarefas SDK para Go

Guias de uso, operação segura e referência das ferramentas do Google Tasks pelo Composio.

- [Primeiros passos](getting-started.md): instalação, `NewClientFromEnv`, atalhos principais e tratamento de datas sem hora.
- [Conectar conta no Composio](connect-account.md): OAuth2 gerenciado ou próprio, permissões e expiração em modo Testing.
- [Lista de ferramentas](tools.md): tabela completa com método Go, slug Composio, categoria e avisos de escrita/exclusão.
- [Tratamento de erros](errors.md): `*ProviderError`, `ErrUnrecognizedResponse`, sentinelas dos atalhos e preservação de `LogID` e `Raw`.
- [Testes com servidor falso](testing.md): uso do `composiotest.Server`, testes determinísticos e verificação do catálogo por reflexão.
- [Limites do Google Tasks](limits.md): cotas, limites de tamanho, paginação, restrições de datas e operações irreversíveis.
- [Arquitetura do pacote](architecture.md): camada sobre `go-sdk/connectors/composio`, geração determinística e garantias de segurança.
- [Exemplos executáveis](../examples/README.md): cinco programas prontos para executar.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md): módulo separado para conectar assistentes de IA ao Google Tarefas com leitura segura por padrão e confirmações humanas.
- [Ferramentas do servidor MCP](../mcp/docs/tools.md): referência em português das ferramentas, parâmetros e exemplos reais de confirmação.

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
