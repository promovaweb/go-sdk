# Documentação

Guias de uso do cliente Go para o toolkit Google Drive na Composio (`github.com/promovaweb/go-sdk/connectors/composio/google-drive`).

- [Primeiros passos](getting-started.md) — instalação, configuração por ambiente e primeira consulta.
- [Conectar conta no Composio](connect-account.md) — OAuth2 gerenciado, OAuth próprio e escopos do Google Drive.
- [Arquivos e pastas](files-and-folders.md) — envio em fluxo (`UploadStream`), download (`Download` e `DownloadTo`), busca (`Search`) e criação de pastas (`MakeFolder`).
- [Compartilhamento e permissões](sharing-and-permissions.md) — `Share`, travas para acesso público e transferência de propriedade, e operações irreversíveis.
- [Lista de ferramentas](tools.md) — referência completa das ferramentas geradas a partir do catálogo.
- [Tratamento de erros](errors.md) — `*ProviderError`, `ErrProviderAPI`, `composio.ErrProviderError` e proteção de URLs assinadas e dados pessoais.
- [Testes com servidor falso](testing.md) — como testar chamadas de Drive sem acessar a API real.
- [Limites do Google Drive](limits.md) — cotas, tamanho de envio, exportação e refresh tokens.
- [Arquitetura do pacote](architecture.md) — separação entre a base `go-sdk/connectors/composio` e o cliente tipado `drive`.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md): guia do servidor MCP e [referência de ferramentas](../mcp/docs/tools.md).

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
