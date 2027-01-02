# Documentação

Este índice cobre o uso completo do pacote `linkedin` (`github.com/promovaweb/go-sdk/connectors/composio/linkedin`), SDK da Promovaweb para você integrar o LinkedIn, pelo Composio, no seu sistema desenvolvido em Go.

- [Primeiros passos](getting-started.md): instalação, `NewClientFromEnv`, cliente compartilhado `NewClient` e variáveis de ambiente.
- [Conectar a conta no Composio](connect-account.md): OAuth gerenciado para perfil pessoal e Custom Auth Config para Company Pages.
- [Publicar conteúdo](publishing.md): post de texto, artigo/URL, imagem com upload seguro, vídeo, documento (`UploadDocumentAndWait`) e exclusão de posts.
- [Comentários e reações](comments-and-engagement.md): criação e remoção de comentários, reações, estatísticas e escopo de mensagens diretas.
- [Erros e proteção contra duplicação](errors.md): `*ProviderError`, separação entre API do LinkedIn e plataforma Composio, redação de credenciais e sentinelas.
- [Testes com servidor falso](testing.md): testes sem rede usando `composiotest.NewServer` e `testing/synctest`.
- [Limites e permissões do LinkedIn](limits.md): escopos OAuth, papéis em organizações, versão fixada do toolkit e ações legadas.
- [Lista de ferramentas](tools.md): referência das ferramentas do toolkit LinkedIn com fonte e data.
- [Arquitetura](architecture.md): organização dos arquivos e relação com `go-sdk/connectors/composio`.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [ferramentas MCP](../mcp/docs/tools.md): módulo separado para conectar assistentes de IA ao LinkedIn pelo Composio.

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
