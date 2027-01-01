# Arquitetura do pacote

O repositório publica um único pacote Go na raiz (`package facebook`) com dependência exclusiva de `github.com/promovaweb/go-sdk/connectors/composio`.

## Organização dos arquivos

- `client.go`: `Client`, `DefaultVersion` (`"20261228_00"`), opções (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `ToolResult` e `execute`.
- `env.go`: `NewClientFromEnv`, combinando `composio.NewClientFromEnv()` com as variáveis `COMPOSIO_FACEBOOK_*`.
- `errors.go`: `*ProviderError`, `ErrProviderAPI`, sentinelas dos atalhos e classificação de erros da Meta (`Code`, `Subcode`, `Status`, `Type`, `FBTraceID`).
- `tools.go`: constantes `Slug*`, structs `*Params` e métodos tipados para todas as 146 ações do toolkit Facebook, com validação de obrigatórios antes da requisição HTTP.
- `helpers.go`: os seis atalhos de alto nível para Páginas (`ListPages`, `PublishPost`, `RescheduleScheduledPost`, `ReplyComment`, `SendMessenger` e `PageMetricsSummary`), paginação com detecção de loop de cursor e redação de Page access tokens em `ManagedPage` e `String()`.
- `examples/`: cinco programas curtos executáveis com trava `COMPOSIO_CONFIRM_WRITE=yes` nas ações de escrita.
