# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp` ficam registradas neste arquivo.

## [0.1.0] - 2027-01-01

- Spec: `../pkgspec/0002-mcp-server.md`.
- Primeira versão do servidor MCP do Gmail pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas por usuário com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada.
- Perfil padrão somente leitura com triagem de não lidos de hoje, busca estruturada, leitura de mensagens e conversas com remoção de HTML escondido e marcação `Untrusted`, rascunhos pendentes e marcadores.
- Escrita opcional sob confirmação para rascunhos, marcadores, lixeira, restauração, arquivamento em lote limitado e download de anexos em memória.
- Grupos isolados `send` e `permanent_delete` desligados por padrão, com confirmação completa e destaque para destinatários fora da conversa.
