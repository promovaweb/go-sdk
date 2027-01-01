# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/discord/mcp` ficam registradas neste arquivo.

## [0.1.0] - 2027-01-01

- Primeira versão do servidor MCP do Discord Bot pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas por usuário com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada (`discordbot`).
- Perfil padrão somente leitura para consulta de servidores, canais, tópicos ativos, mensagens com paginação por cursor, membros e cargos, com conteúdo externo marcado como `Untrusted`.
- Grupos isolados `messages_write` e `permanent_delete` desligados por padrão, com confirmação humana completa mostrando canal pelo nome, autor, texto completo, antes/depois e anexos perdidos.
- Catálogo completo de operações (`OperationCatalog`) excluindo administração destrutiva, moderação em massa, webhooks e toolkit OAuth2 de usuário.
