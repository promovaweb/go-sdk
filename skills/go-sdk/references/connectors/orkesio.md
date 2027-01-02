# Connector Orkesio (`connectors/orkesio` e `connectors/orkesio/mcp`)

O connector Orkesio oferece o client Go em stdlib pura (`github.com/promovaweb/go-sdk/connectors/orkesio`) e o submódulo MCP (`github.com/promovaweb/go-sdk/connectors/orkesio/mcp`) apoiado em `github.com/promovaweb/go-sdk/runtime/mcp`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/orkesio
go get github.com/promovaweb/go-sdk/connectors/orkesio/mcp
```

## Client Go (`connectors/orkesio`)

- **Zero dependências externas**: implementado apenas com a biblioteca padrão do Go.
- **Autenticação**: exige a URL do servidor via `WithBaseURL` (ou `ORKESIO_BASE_URL` em `NewClientFromEnv`). Endpoints de inbox usam os headers `token` e `inboxid` (`WithToken`, `WithInboxID`). Endpoints administrativos usam `admintoken` (`WithAdminToken`). Nunca usa `Authorization: Bearer` nem token em query string.
- **Segurança em escrita**: operações de escrita (`POST`, `PUT`, `PATCH`, `DELETE`) não fazem retry automático e não seguem redirects, evitando envio duplicado de mensagens.
- **Testes offline**: o pacote `connectors/orkesio/orkesiotest` fornece helpers para testes locais sem chamadas à API real.

```go
client, err := orkesio.NewClient(
    orkesio.WithBaseURL("https://seu-servidor.orkesio.com"),
    orkesio.WithToken("seu-token"),
    orkesio.WithInboxID("seu-inbox-id"),
)
```

## Servidor MCP (`connectors/orkesio/mcp`)

- **Pacote**: `orkesiomcp`, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp`.
- **Padrão seguro**: inicia somente leitura com perfil enxuto de atendimento, isola múltiplas contas por usuário autenticado, marca conteúdo externo de contatos como `untrusted_content`, remove segredos de saídas e erros e exige confirmação explícita antes de enviar mensagens ou executar ações destrutivas.
- **Exemplos**: consulte `connectors/orkesio/mcp/examples/stdio` e `connectors/orkesio/mcp/examples/http`.
- **Catálogo de ferramentas**: documentação gerada em `connectors/orkesio/mcp/docs/`.

## Verificação

```bash
cd connectors/orkesio && go vet ./... && go test -race ./...
cd connectors/orkesio/mcp && go vet ./... && go test -race ./...
```
