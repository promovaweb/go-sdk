# Arquitetura do pacote

O pacote `zoom` (`github.com/promovaweb/go-sdk/connectors/composio/zoom`) é uma camada tipada e leve sobre [`github.com/promovaweb/go-sdk/connectors/composio`](https://github.com/promovaweb/go-sdk/connectors/composio).

## Estrutura dos arquivos

- `client.go`: `Client`, `NewClient`, `Option` (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `DefaultVersion` (`"20261210_00"`) e `ToolResult`.
- `env.go`: `NewClientFromEnv`, delegando a conexão base para `composio.NewClientFromEnv` e lendo `COMPOSIO_ZOOM_*`.
- `tools.go`: constantes `Slug*`, structs `*Params` e métodos tipados das **113 ferramentas** do toolkit Zoom, com validação dos campos obrigatórios antes da chamada HTTP.
- `helpers.go`: atalhos de alto nível (`ScheduleMeeting`, `UpcomingMeetings`, `AttendanceReport`, `MeetingRecordings`, `DeleteRecordings`, `MeetingTranscript`, `MeetingSummary`), leitura tolerante sem `float64` para IDs longos e paginação segura.
- `secret.go`: tipo `ProtectedValue`, `EncodeZoomUUID`, mascaramento de `pwd=` em `JoinURL` e redação de segredos Zoom.
- `errors.go`: `*ProviderError`, `ErrProviderAPI`, sentinelas do pacote e classificação entre erros da API do Zoom e erros da plataforma Composio.
- `version.go`: constante `Version` do SDK.

## Garantias de desenho

- **Dependência única**: apenas `github.com/promovaweb/go-sdk/connectors/composio` no `go.mod`.
- **Segurança concorrente**: `*Client` é imutável após a construção e seguro para uso simultâneo em várias goroutines.
- **Sem retry em escrita**: operações que escrevem, enviam ou apagam executam uma única vez.
- **Sem segredos em logs ou erros**: `start_url`, senhas, `pwd=` e `download_access_token` são redigidos em formatação e mensagens de erro.
