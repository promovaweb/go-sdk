# Arquitetura do pacote

O pacote raiz `youtube` (`github.com/promovaweb/go-sdk/connectors/composio/youtube`) é uma camada fina e tipada sobre `github.com/promovaweb/go-sdk/connectors/composio` (sua única dependência externa):

- `client.go`: `Client`, `NewClient`, `Option` (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `ToolResult` (com `Decode` e `String` redigido) e execução centralizada via `composio.ToolsService.Execute`.
- `env.go`: `NewClientFromEnv`, lendo `COMPOSIO_YOUTUBE_*` além das variáveis base da Composio.
- `tools.go`: as 113 constantes `Slug*`, structs `*Params`, validação local de parâmetros obrigatórios e métodos tipados no `*Client`.
- `helpers.go`: os seis atalhos de alto nível (`UploadVideoStream`, `SetThumbnail`, `VideoStats`, `ListComments`, `ReplyComment`, `UploadCaption`) com streaming de upload sem carregar arquivos em memória e paginação segura.
- `errors.go`: classificação de erros da API do YouTube em `*ProviderError` (`ErrProviderAPI`), sentinela `ErrUnrecognizedResponse` e redação de chaves de transmissão ao vivo (`streamName`, `rtmp://`, `rtmps://`).
- `version.go`: constante `Version` (`"0.1.0"`).
