# Arquitetura do pacote

O pacote `tiktok` vive na raiz do módulo `github.com/promovaweb/go-sdk/connectors/composio/tiktok` e depende exclusivamente de [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio).

## Arquivos principais

- `client.go`: `Client`, `NewClient`, `Option` (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `DefaultVersion` (`20261228_00`), `ToolResult` e `execute`.
- `env.go`: `NewClientFromEnv`, delegando a base para `composio.NewClientFromEnv()` e aplicando `COMPOSIO_TIKTOK_*`.
- `errors.go`: `*ProviderError`, `ErrProviderAPI`, `ErrUnrecognizedResponse` e `classifyError` (separa erros da API do TikTok dos erros da plataforma Composio).
- `tools.go`: constantes `Slug*`, structs `*Params` e os 22 métodos tipados com validação de obrigatórios antes do envio.
- `helpers.go`: cinco atalhos de alto nível (`UploadVideoStream`, `PublishPhotos`, `WaitPublishStatus`, `RecentVideosSummary` e `LeaveCollab`), com proteção contra opções incompatíveis, preservação de IDs longos sem `float64`, métricas ausentes como `*int64` `nil` e envio seguro em fluxo.
- `catalog_reflect_test.go`: teste por reflexão que confere cada struct `*Params` contra o catálogo oficial do toolkit.
