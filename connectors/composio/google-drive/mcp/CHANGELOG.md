# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp` ficam registradas neste arquivo.

## [0.1.0] - 2027-01-01

- Spec: `../pkgspec/0002-mcp-server.md`.
- Primeira versão do servidor MCP do Google Drive pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas por usuário com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada.
- Perfil padrão somente leitura com busca de arquivos e pastas, metadados, drives compartilhados, permissões, comentários, revisões, Google Docs e leitura de planilhas Google Sheets com mascaramento e conteúdo `Untrusted`.
- Escrita sob confirmação humana completa (`files_write`, `comments_write`, `workspace_write`) e grupos isolados desligados por padrão para compartilhamento (`sharing_write`, sem transferência de propriedade) e exclusão permanente (`permanent_delete`).
