# Arquitetura

O repositório entrega um único pacote Go na raiz (`package instagram`, módulo
`github.com/promovaweb/go-sdk/connectors/composio/instagram`), construído sobre
`github.com/promovaweb/go-sdk/connectors/composio`.

## Estrutura de arquivos

- `doc.go`: documentação do pacote no `pkg.go.dev`.
- `version.go`: constante `Version` com a versão semântica do módulo (`0.1.0`).
- `client.go`: `Client`, `NewClient`, opções (`WithVersion`, `WithConnectedAccountID`, `WithUserID`, `WithPollInterval`, `WithMaxPollAttempts`), `ToolResult`, `ToolResult.Decode` e `execute`.
- `env.go`: `NewClientFromEnv`, leitura de `COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID`, `COMPOSIO_INSTAGRAM_USER_ID` e `COMPOSIO_INSTAGRAM_VERSION` sobre `composio.NewClientFromEnv`.
- `errors.go`: `*ProviderError`, `ErrProviderAPI` e classificação de erros da Meta / Instagram Graph API sobre `*composio.ToolExecutionError`.
- `helpers.go`: ajudantes multi-etapa `PublishPhoto`, `PublishVideo` e `PublishCarousel`, constantes de status de container (`StatusFinished`, `StatusInProgress`, `StatusPublished`, `StatusError`, `StatusExpired`), `ErrMediaNotReady` e `ErrPublishResultUncertain`.
- `tools.go`: constantes `Slug*`, structs `*Params` e os 61 métodos tipados do toolkit Instagram.
- `instagram_test.go`, `env_test.go`, `errors_test.go`, `example_test.go`: suíte de testes com 100% de cobertura usando `composiotest` e `testing/synctest`.
- `examples/`: exemplos executáveis curtos por caso de uso (`profile`, `publish-photo`, `publish-reel`, `publish-carousel`, `comments`, `shared-client`).

## Decisões de projeto

- **Dependência única**: o `go.mod` depende apenas de `github.com/promovaweb/go-sdk/connectors/composio`, que por sua vez usa apenas a biblioteca padrão do Go.
- **Execução segura sem retry**: todas as 61 ferramentas passam por `composio.Client.Tools.Execute` (`POST /api/v3.1/tools/execute/{slug}`), que nunca repete escritas nem segue redirecionamentos.
- **Versão fixada**: toda requisição envia `Version: c.version` (`DefaultVersion = "20261225_00"` por padrão) para evitar quebras silenciosas quando o toolkit muda no servidor.
- **Redação preservada**: `*ProviderError` reaproveita os campos já sanitizados e redigidos de `*composio.ToolExecutionError`, garantindo que chaves de API e dados sensíveis não vazem em logs ou erros.
