# Changelog

Todas as mudanças notáveis no módulo `github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp` serão registradas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e
este projeto adota [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] - 2027-01-01

<!-- resumo -->
- Servidor MCP para conectar assistentes de IA ao YouTube pelo Composio com leitura segura por padrão e confirmação completa nas escritas.
- Grupos isolados para publicação/privacidade, comentários públicos e exclusão permanente, sem expor chaves de transmissão ao vivo.
<!-- /resumo -->

### Adicionado

- **Servidor MCP do YouTube pelo Composio (`mcp/`, [`../pkgspec/0002-mcp-server.md`](../pkgspec/0002-mcp-server.md))**: módulo separado sobre `github.com/promovaweb/go-sdk/runtime/mcp` v0.3.1 sem `replace`, com `AccountRegistry` isolado por `subject`, verificação de posse e toolkit `youtube` no servidor, restrição ao host oficial do Composio, perfil padrão somente leitura, grupos `write`, `publish`, `comments` e `delete` sob confirmação humana completa, `OperationCatalog()`, exemplos STDIO e HTTP e referência de ferramentas em português (`mcp/docs/tools.md`, `mcp/docs/tools.json`, `mcp/docs/tools.pt.json`).
