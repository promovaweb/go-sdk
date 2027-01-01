# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/notion/mcp` ficam registradas neste arquivo.

## [0.1.0] - 2027-01-01

- Spec: `../pkgspec/0002-mcp-server.md`.
- Primeira versão do servidor MCP do Notion pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada.
- Perfil padrão somente leitura para pesquisa, leitura de páginas e Markdown, blocos filhos, esquema e consulta de bases, comentários e usuários.
- Escrita opcional sob confirmação e grupo isolado `archive` para arquivamento de páginas e remoção de blocos.
