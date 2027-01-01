# Arquitetura do pacote

O pacote `slack` (`github.com/promovaweb/go-sdk/connectors/composio/slack`) é uma camada tipada e focada no domínio do Slack sobre o cliente base [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio).

## Estrutura dos arquivos

- `client.go` e `env.go`: construtores `NewClient` e `NewClientFromEnv`, opções (`WithVersion`, `WithConnectedAccountID`, `WithUserID`), `DefaultVersion` e o wrapper `ToolResult`.
- `errors.go`: classificação de erros da API do Slack em `*ProviderError` (`ErrProviderAPI`, `composio.ErrProviderError`) e sentinelas exportadas dos atalhos.
- `tools.go`: todas as 176 constantes `Slug*`, structs `*Params`, validação de campos obrigatórios e métodos tipados gerados a partir do catálogo oficial do toolkit Slack na Composio.
- `helpers.go`: atalhos de alto nível para mensagens (`WriteMessage`, `ReplyThread`, `SchedulePost`), leitura ordenada de threads (`ReadThread`), busca paginada (`FindMessages`) e guarda contra menções em massa (`<!channel>`, `<!here>`, `<!everyone>`, `<!subteam^ID>`).
- `files.go`: envio em fluxo em duas etapas (`UploadStream`) com proteção da URL temporária secreta e download com opt-in explícito de URL pública (`DownloadTo`).
- `catalog_reflect_test.go`, `client_test.go`, `tools_test.go`, `helpers_test.go`, `files_test.go`: suíte de testes 100% offline com `composiotest` e 100% de cobertura.
