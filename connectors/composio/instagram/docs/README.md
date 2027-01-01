# Documentação

Guia completo do pacote `instagram` (`github.com/promovaweb/go-sdk/connectors/composio/instagram`),
SDK da Promovaweb para você integrar o Instagram, pelo Composio, no seu sistema desenvolvido em Go.

- [Primeiros passos](getting-started.md): instalação, `NewClientFromEnv`, `NewClient` compartilhado e opções.
- [Conectar a conta no Composio](connect-account.md): conta Business/Creator, Auth Config, Custom Meta App e `connected_account_id`.
- [Publicação de conteúdo](publishing.md): foto, vídeo/Reel, Story, carrossel, polling de container e proteção contra duplicidade.
- [Comentários e mensagens](comments-and-messages.md): leitura, moderação, respostas privadas, DMs, anexos e fluxos de boas-vindas.
- [Erros](errors.md): `*ProviderError`, `ErrProviderAPI`, `ErrMediaNotReady`, `ErrPublishResultUncertain` e separação de erros da plataforma Composio.
- [Testes com servidor falso](testing.md): testes determinísticos com `composiotest` e `testing/synctest`.
- [Limites do Instagram e da Meta](limits.md): limites de conta, legenda, hashtags, carrossel, validade de container e App Review.
- [Catálogo de ferramentas](tools.md): referência completa dos métodos e slugs do toolkit Instagram (`20261225_00`).
- [Arquitetura](architecture.md): organização dos arquivos, contratos e decisões de segurança.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md): uso, lista de domínios de mídia e opções do módulo `mcp/`.
- [Ferramentas do servidor MCP](../mcp/docs/tools.md): referência das ferramentas e prévias reais de confirmação.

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
