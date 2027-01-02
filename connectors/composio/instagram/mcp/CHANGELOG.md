# Changelog

Todas as mudanças notáveis no módulo `github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp` serão registradas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/) e
este projeto adota [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.1.0] - 2027-01-01

<!-- resumo -->
- Servidor MCP para assistentes de IA consultarem perfil, posts recentes, métricas e comentários sem resposta no Instagram pelo Composio.
- Moderação de visibilidade sob confirmação e publicação, resposta pública a comentários e exclusão permanente isoladas por padrão, com lista de domínios HTTPS permitidos para mídia.
<!-- /resumo -->

### Adicionado

- Spec: `../pkgspec/0002-mcp-server.md`.
- Módulo separado `github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp` (`package instagrammcp`) sobre `github.com/promovaweb/go-sdk/runtime/mcp` v0.3.1.
- `AccountRegistry` com isolamento por `subject`, verificação de posse no Composio e restrição ao host oficial (salvo `WithCustomHosts`).
- Perfil padrão somente leitura com marcação `sdkmcp.Untrusted` e filtro de comentários sem resposta.
- Grupo opcional `write` (`instagram_set_comment_hidden`) e grupos isolados `publish` (`WithPublish` + `WithAllowedMediaHosts`), `comment_reply` (`WithCommentReply`) e `permanent_delete` (`WithPermanentDelete`).
- `OperationCatalog()`, exemplos STDIO e HTTP + OAuth 2.1, referência em [docs/tools.md](docs/tools.md) e cobertura de testes de 100%.
