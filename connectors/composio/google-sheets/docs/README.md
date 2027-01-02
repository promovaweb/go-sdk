# Documentação — Google Planilhas SDK para Go, pelo Composio

Guias de uso, configuração, segurança e referência para o pacote `github.com/promovaweb/go-sdk/connectors/composio/google-sheets`.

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

## Guias principais

- [Primeiros passos](getting-started.md) — instalação, variáveis de ambiente e primeiras chamadas.
- [Conectar a conta no Composio](connect-account.md) — OAuth gerenciado ou próprio, escopos e `connected_account_id`.
- [Atalhos de leitura e escrita](helpers.md) — `ReadRows`, `AppendRows`, `UpdateRange`, `Create` e escolha entre `RAW` e `USER_ENTERED`.
- [Tratamento de erros e segurança](errors.md) — `*ProviderError`, separação de erros da Composio e proteção contra fórmulas e duplicação.
- [Testes com servidor falso](testing.md) — como testar sua aplicação sem rede usando `composiotest`.
- [Limites e cotas do Google Sheets](limits.md) — limites da API, refresh tokens, tabelas e ações irreversíveis.
- [Lista de ferramentas](tools.md) — tabela completa com slugs, tipos e parâmetros.
- [Arquitetura](architecture.md) — organização do pacote e dependência única sobre `go-sdk/connectors/composio`.
- [Exemplos executáveis](../examples/README.md) — cinco programas curtos prontos para rodar.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.

