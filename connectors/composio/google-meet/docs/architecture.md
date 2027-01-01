# Arquitetura do pacote

O pacote `meet` (`github.com/promovaweb/go-sdk/connectors/composio/google-meet`) é uma camada fina e tipada construída sobre o [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio).

## Organização dos arquivos

- `client.go`: `Client`, opções (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `DefaultVersion` (`"20261125_00"`), `ToolResult` e execução via `composio.ToolsService.Execute`.
- `env.go`: `NewClientFromEnv`, que cria o `*composio.Client` base e lê `COMPOSIO_GOOGLEMEET_*`.
- `errors.go`: `*ProviderError`, `ErrProviderAPI`, `ErrUnrecognizedResponse` e classificação de erros do Google Meet com sanitização e limite de tamanho.
- `tools.go`: constantes `Slug*`, structs `*Params` e os 25 métodos gerados para o toolkit `GOOGLEMEET`, com validação prévia dos parâmetros obrigatórios.
- `helpers.go`: 6 atalhos ergonômicos (`CreateRoom`, `LatestConference`, `AttendanceReport`, `FullTranscript`, `ConferenceRecordings` e `EndConference`) com paginação protegida, fusão de sessões sobrepostas e preservação de `Raw`/`LogID`.

## Concorrência e segurança de escrita

- Um `*Client` é seguro para uso simultâneo por várias goroutines.
- Toda chamada recebe `context.Context` e respeita cancelamento e prazo.
- Ações de escrita e exclusão nunca são repetidas automaticamente pelo pacote. Quando uma operação multi-etapa falha no meio (por exemplo, adicionar co-hosts após criar uma sala ou paginar sessões), o atalho devolve o resultado parcial obtido e os `LogIDs` junto com o erro para evitar duplicação.
