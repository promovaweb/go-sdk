# Documentação — Google Agenda SDK para Go, pelo Composio

- [Primeiros passos](getting-started.md) — instalação, variáveis de ambiente e primeira chamada.
- [Conectar a conta no Composio](connect-account.md) — OAuth gerenciado pelo Composio, OAuth próprio no Google Cloud e escopos.
- [Eventos, reuniões e disponibilidade](events-and-availability.md) — atalhos `CreateMeeting`, `UpcomingEvents`, `FreeSlots` e `RescheduleEvent`, fusos horários, `AllDay` e `SendUpdates`.
- [Erros e segurança em escritas](errors.md) — `*ProviderError`, `ErrProviderAPI`, `ErrEventResultUncertain`, `ErrFreeSlotsUnavailable` e ações irreversíveis.
- [Testes com servidor falso](testing.md) — testes unitários com `composiotest.NewServer(t)` sem rede nem chave real.
- [Limites e permissões](limits.md) — escopos OAuth, cotas do Google Calendar, execução em lote e canais `watch`.
- [Lista de ferramentas](tools.md) — catálogo completo das ferramentas tipadas e obsoletas.
- [Arquitetura](architecture.md) — relação com `go-sdk/connectors/composio`, versão fixada e decisões de desenho.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [ferramentas MCP](../mcp/docs/tools.md) — exposição segura do Google Agenda para assistentes de IA.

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
