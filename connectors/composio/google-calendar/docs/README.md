# Documentação — Google Agenda SDK para Go, pelo Composio

- [Primeiros passos](getting-started.md) — instalação, variáveis de ambiente e primeira chamada.
- [Conectar a conta no Composio](connect-account.md) — OAuth gerenciado pelo Composio, OAuth próprio no Google Cloud e escopos.
- [Eventos, reuniões e disponibilidade](events-and-availability.md) — atalhos `CreateMeeting`, `UpcomingEvents`, `FreeSlots` e `RescheduleEvent`, fusos horários, `AllDay` e `SendUpdates`.
- [Erros e segurança em escritas](errors.md) — `*ProviderError`, `ErrProviderAPI`, `ErrEventResultUncertain`, `ErrFreeSlotsUnavailable` e ações irreversíveis.
- [Testes com servidor falso](testing.md) — testes unitários com `composiotest.NewServer(t)` sem rede nem chave real.
- [Limites e permissões](limits.md) — escopos OAuth, cotas do Google Calendar, execução em lote e canais `watch`.
- [Lista de ferramentas](tools.md) — catálogo completo das ferramentas tipadas e obsoletas.
- [Arquitetura](architecture.md) — relação com `composio-sdk-go`, versão fixada e decisões de desenho.
- [Referência de métodos](methods.md): todos os métodos, parâmetros, constantes e erros.
- [Servidor MCP](../mcp/README.md) e [ferramentas MCP](../mcp/docs/tools.md) — exposição segura do Google Agenda para assistentes de IA.
