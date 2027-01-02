# Changelog

Todas as mudanças notáveis no módulo `github.com/promovaweb/go-sdk/connectors/composio/slack/mcp` serão registradas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e
este projeto adota [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] - 2027-01-01

<!-- resumo -->
- Servidor MCP para conectar agentes de IA ao Slack pelo Composio, em modo somente leitura por padrão.
- Envio de mensagens, respostas em threads, exclusão e convites em grupos isolados, desligados por padrão e com confirmação humana.
<!-- /resumo -->

### Adicionado

- **Módulo `slackmcp` (`github.com/promovaweb/go-sdk/connectors/composio/slack/mcp`, spec `0002`)** construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` (`v0.3.1`).
- **Perfil padrão somente leitura**: consulta de contas, identidade do usuário conectado, canais, informações de canal, mensagens não lidas em canais e DMs, busca, histórico de conversas, respostas de threads e lista de usuários.
- **Grupos opcionais e isolados com confirmação humana**: `WithWrite()` (reações e edição de mensagens), `WithSendMessage()` (envio de mensagens e resposta em thread), `WithDeleteMessage()` (exclusão permanente) e `WithInviteUsers()` (convite de usuários para canal).
- **Prévias completas e proteções**: verificação de posse da conta conectada no Composio, exibição de canal, visibilidade, contagem de membros, nomes resolvidos de convidados, bloqueio de menções em massa sem opt-in explícito e isolamento de conteúdo externo com `sdkmcp.Untrusted`.
- **Exemplos e documentação**: servidores executáveis em `examples/stdio` e `examples/http` e documentação gerada em `docs/tools.md` e `docs/tools.json`.
