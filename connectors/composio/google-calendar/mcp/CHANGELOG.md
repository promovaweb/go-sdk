# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp` ficam registradas neste arquivo.

## [Unreleased]

## [0.1.1] - 2027-01-01

<!-- resumo -->
- Servidor MCP atualizado para `go-sdk-mcp` `v0.3.2`, reforçando a exibição e validação das confirmações humanas.
- Variáveis de ambiente dos exemplos e da documentação do servidor MCP padronizadas com as do pacote raiz.
<!-- /resumo -->

### Alterado

- Spec: `../pkgspec/0002-mcp-server.md`.
- **Base `go-sdk-mcp` atualizada para `v0.3.2`**: dependência atualizada em `mcp/go.mod`, mantendo cobertura completa e testes de confirmação passando.
- **Variáveis de ambiente nos exemplos e no `mcp/README.md`**: padronizadas para `COMPOSIO_GOOGLECALENDAR_USER_ID` e `COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID`, iguais às variáveis do pacote raiz.

## [0.1.0] - 2027-01-01

- Spec: `../pkgspec/0002-mcp-server.md`.
- Primeira versão do servidor MCP do Google Calendar pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas por usuário com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada.
- Perfil padrão somente leitura com agendas, eventos de hoje e da semana com detecção de conflitos, busca, leitura por ID, horários livres, convites pendentes e instâncias de recorrência.
- Grupo isolado `events_write` desligado por padrão para criar, atualizar, cancelar eventos e responder convites com confirmação completa de convidados, fuso horário, recorrência e alcance da alteração.
