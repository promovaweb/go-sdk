# Arquitetura

O módulo `github.com/promovaweb/go-sdk/connectors/composio/linkedin` expõe o pacote `linkedin` na raiz e depende exclusivamente de `github.com/promovaweb/go-sdk/connectors/composio` (que usa apenas a biblioteca padrão do Go).

## Organização dos arquivos

- `doc.go`: documentação de pacote para o pkg.go.dev.
- `version.go`: constante `Version` em SemVer.
- `client.go`: `Client`, `NewClient`, opções (`WithVersion`, `WithConnectedAccountID`, `WithUserID`, `WithPollInterval`, `WithMaxPollAttempts`), `ToolResult`, `ImageAttachment` e a chamada comum `execute`.
- `env.go`: `NewClientFromEnv`, que cria o `*composio.Client` base e aplica as variáveis de ambiente opcionais do LinkedIn.
- `errors.go`: `ErrProviderAPI`, `ProviderError` e classificação local de falhas originadas na API do LinkedIn vs. plataforma Composio.
- `tools.go`: constantes `Slug*`, structs `*Params` e métodos tipados das 31 ferramentas do toolkit LinkedIn com validação de campos obrigatórios antes do envio.
- `helpers.go`: fluxos multi-etapa `PublishImagePost`, `PublishVideoPost` e `UploadDocumentAndWait`, polling cancelável por contexto e extração tolerante a respostas JSON diretas ou serializadas em string.
- `*_test.go`: suíte determinística com 100% de cobertura usando `composiotest` e `testing/synctest`.

## Relação com `composio-sdk-go`

Toda execução de ferramenta passa por `composio.Client.Tools.Execute` e todo upload binário pré-assinado passa por `composio.Client.Files.PutPresigned`. Dessa forma, o pacote `linkedin` herda automaticamente o isolamento de chaves da Composio, o bloqueio de retry/redirect em escritas, a redação de credenciais e dados pessoais em erros e o prazo de inatividade em uploads.
