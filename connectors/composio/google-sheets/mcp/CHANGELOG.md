# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/google-sheets/mcp` ficam registradas neste arquivo.

## [0.1.0] - 2027-01-01

- Spec: `../pkgspec/0002-mcp-server.md`.
- Primeira versão do servidor MCP do Google Planilhas pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas por usuário com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada (`googlesheets`).
- Perfil padrão somente leitura para busca de planilhas, metadados, abas, leitura de intervalos, leitura por cabeçalho, busca de linha e leitura em lote com marcação `Untrusted`, máscara de segredos e sinalizador `complete`.
- Grupo opcional `write` (com `RAW` por padrão) e grupo isolado `destructive` (`WithDestructive`) sob confirmação humana completa com destino pelo nome, antes/depois e amostra de dados perdidos ao apagar abas.
- Catálogo completo de operações (`OperationCatalog`) excluindo SQL direto, `BatchUpdate` bruto, exportação binária e operações administrativas do Drive.
