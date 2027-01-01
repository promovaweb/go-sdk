# Arquitetura do pacote

O `notion-composio-sdk-go` é uma camada tipada e leve sobre o cliente base [`composio-sdk-go`](https://github.com/promovaweb/go-sdk/connectors/composio) (única dependência externa).

## Camadas

1. **Cliente e configuração (`client.go`, `env.go`, `version.go`)**:
   - `NewClient(base, ...Option)` e `NewClientFromEnv(...Option)` encapsulam `*composio.Client`, fixam `DefaultVersion` (`"20261211_00"`) e aplicam `WithConnectedAccountID`, `WithUserID` e `WithVersion`.
   - `ToolResult` expõe `LogID`, `Data` (`json.RawMessage`), `SessionInfo` e `Decode(dst)`.
2. **Catálogo tipado (`tools.go`)**:
   - Constantes `Slug*`, structs `*Params` com validação de obrigatórios antes da rede e 62 métodos correspondentes às 62 ferramentas do toolkit `NOTION`.
   - Objetos e listas sem esquema fixo usam `json.RawMessage`, nunca tipos inventados.
   - Ações obsoletas (`AddPageContent`, `GetAboutMe`) trazem marca `Deprecated:` apontando para o substituto.
3. **Atalhos de alto nível (`helpers.go`)**:
   - `CreateMarkdownPage`, `AppendContent`, `QueryDatabaseSimple`, `CreateDatabaseItem` e `Search`.
   - Divisão de textos acima de 2.000 unidades UTF-16 sem perda nem corte de caracteres (`splitTextUTF16`), envio em lotes de até 100 blocos com encadeamento de `After` e relatório de progresso parcial em caso de falha.
   - Leitura estrita de listas (`ErrUnrecognizedResponse` para payloads desconhecidos ou itens inválidos), preservação integral de `Raw` e `LogID` (inclusive em erro) e conteúdo da pessoa preservado sem `TrimSpace`.
4. **Classificação de erros (`errors.go`)**:
   - `classifyError` distingue falhas da plataforma Composio de falhas da API do Notion (`*ProviderError`), preservando redação de segredos e limitando o tamanho da mensagem.
