# Arquitetura do pacote

O pacote `drive` (`github.com/promovaweb/go-sdk/connectors/composio/google-drive`) é uma camada fina e tipada sobre `github.com/promovaweb/go-sdk/connectors/composio`, sem dependências externas adicionais.

- **`client.go` e `env.go`:** gerenciam `Client`, `Option` (`WithConnectedAccountID`, `WithUserID`, `WithVersion`), `NewClientFromEnv`, `ToolResult.Decode` e o envio com versão fixada (`DefaultVersion`).
- **`tools.go`:** reúne as 105 constantes `Slug*`, os structs `*Params` com validação de campos obrigatórios e os métodos de execução no `Client`.
- **`helpers.go`:** implementa os 5 fluxos de alto nível (`UploadStream`, `Download`/`DownloadTo`, `Search`, `MakeFolder`, `Share`), com transmissão em fluxo sem buffer integral em memória, timeout de inatividade e travas de segurança para compartilhamento público e transferência de propriedade.
- **`errors.go`:** classifica falhas da API do Google Drive em `*ProviderError` mantendo intactos os erros da plataforma Composio e a redação de segredos.
