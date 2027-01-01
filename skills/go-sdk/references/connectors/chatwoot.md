# Connector Chatwoot (`connectors/chatwoot`)

O connector Chatwoot oferece o client Go em stdlib pura (`github.com/promovaweb/go-sdk/connectors/chatwoot`) para as APIs Application, Platform e Client (Public) do Chatwoot, voltado principalmente a instâncias self-hosted.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/chatwoot
```

## Client Go (`connectors/chatwoot`)

- **Zero dependências externas**: implementado apenas com a biblioteca padrão do Go.
- **Três clients isolados**: `Client` para Application API (`/api/v1` e `/api/v2`), `PlatformClient` para Platform API (`/platform/api/v1`) e `PublicClient` para Client API (`/public/api/v1`), evitando que credenciais cruzem superfícies diferentes.
- **Autenticação e URL base**: exige a URL base via `WithBaseURL` (ou `CHATWOOT_BASE_URL` em `NewClientFromEnv`). Use `WithBearerToken` no Chatwoot v4.19.0+ ou `WithAPIKey` em instâncias legadas que esperam o header `api_access_token`.
- **Segurança em escrita**: requisições `POST`, `PUT`, `PATCH` e `DELETE` não fazem retry automático e não seguem redirects, evitando envio duplicado de mensagens ou remoções indevidas.
- **Webhooks e arquivos**: inclui validação de webhooks (`WebhookHandler`) e suporte a anexos e exportações.
- **Testes offline**: o pacote `connectors/chatwoot/chatwoottest` fornece servidor HTTP em memória e gerador de webhooks para testes locais sem chamadas à API real.

```go
client, err := chatwoot.NewClient(
    chatwoot.WithBaseURL("https://chat.sua-empresa.com"),
    chatwoot.WithBearerToken("seu-token"),
)
```

Exemplos prontos ficam em `connectors/chatwoot/examples/basic` e `connectors/chatwoot/examples/webhook`.

## Verificação

```bash
cd connectors/chatwoot && go vet ./... && go test -race ./...
```
