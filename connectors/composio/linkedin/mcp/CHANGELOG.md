# Changelog

Todas as mudanças relevantes do módulo `github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp` ficam registradas neste arquivo.

## [Unreleased]

- Spec: `../pkgspec/0002-mcp-server.md` (R10).
- Aviso na prévia de `create_post` listando caracteres reservados sem escape do formato "little text" do LinkedIn (`| { } @ [ ] ( ) < > # \ * _ ~`), sem alterar o texto enviado e sem aplicar a regra a `create_comment` nem `create_article_share`.
- Aviso de visibilidade na prévia de `create_post` e `create_article_share` alinhado ao valor escolhido (`PUBLIC`, `CONNECTIONS` ou `LOGGED_IN`).

## [0.1.0] - 2027-01-01

- Spec: `../pkgspec/0002-mcp-server.md`.
- Primeira versão do servidor MCP do LinkedIn pelo Composio sobre `go-sdk-mcp`.
- Cadastro de contas por usuário com `UserID` e `ConnectedAccountID` fixos, validação de host oficial e verificação de posse da conta conectada no Composio.
- Perfil padrão somente leitura com consulta de contas, perfil autenticado, empresas administradas, tamanho da rede, estatísticas de página e publicações, leitura de post, listagem de reações e perfil por URN, com marcação `Untrusted`, listas vazias como `[]`, paginação fiel e conferência de URN/ID.
- Grupos isolados `publish` e `permanent_delete` desligados por padrão, com confirmação completa via `FormatPreviewBody`, identificação do publicador pelo nome, verificação de papel `APPROVED` em empresas, contagem de caracteres Unicode, aviso de menções e visibilidade pública, leitura real do post e do comentário antes de excluir e proteção contra repetição em `uncertain_outcome`.
