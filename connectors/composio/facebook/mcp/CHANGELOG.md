# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp` ficam registradas neste arquivo.

## [0.1.0] - 2027-01-01

- Spec: `../pkgspec/0002-mcp-server.md`.
- Primeira versão do servidor MCP do Facebook (Páginas) pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas por usuário com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada.
- Perfil padrão somente leitura com consulta de Páginas (sem expor Page access tokens), publicações, agendamentos, comentários, métricas e leitura do Messenger, com marcação `Untrusted`, listas vazias como `[]`, paginação fiel e conferência de ID em toda leitura por ID.
- Escrita opcional sob confirmação (`write`) para editar publicações, reagendar dentro da janela aceita pela Meta e criar/editar comentários.
- Grupos isolados `publish`, `messenger` e `delete` desligados por padrão, com confirmação completa via `FormatPreviewBody`, avisos de visibilidade pública ou contato externo, exibição do conteúdo perdido na exclusão e proteção contra repetição em `uncertain_outcome`.
