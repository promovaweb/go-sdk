# Changelog

Todas as mudanças notáveis no módulo `github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp` serão registradas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e
este projeto adota [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] - 2027-01-01

<!-- resumo -->
- Servidor MCP para conectar agentes de IA ao Google Docs pelo Composio, em modo somente leitura por padrão.
- Escrita sob confirmação humana e sobrescrita integral ou exclusão em grupos isolados e desligados por padrão.
<!-- /resumo -->

### Adicionado

- Spec: `../pkgspec/0002-mcp-server.md`.
- **Módulo `docsmcp` (`github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp`)** construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` (`v0.3.1`).
- **Perfil padrão somente leitura**: contas, busca de documentos, leitura estruturada e em texto simples, índice final, metadados e permissões do Drive e leitura de valores e gráficos de planilhas vinculadas.
- **Grupos opcionais e isolados com confirmação humana**: `write` (criar, copiar, acrescentar, inserir, substituir texto e criar aba), `overwrite` (`WithOverwrite()` para sobrescrever o corpo inteiro em Markdown) e `delete` (`WithDelete()` para excluir intervalo, aba, cabeçalho ou rodapé).
- **Proteções e catálogo completo**: verificação de posse da conta conectada no Composio, verificação de ID em toda leitura por ID, mascaramento de segredos, marcação `sdkmcp.Untrusted`, `uncertain_outcome` sem repetição automática, `OperationCatalog()` e testes de contrato.
- **Exemplos e documentação**: servidores executáveis em `examples/stdio` e `examples/http` e referência gerada em `docs/tools.md` e `docs/tools.json`.
