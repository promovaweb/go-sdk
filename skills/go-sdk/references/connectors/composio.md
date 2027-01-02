# Connectors Composio (`connectors/composio` + 17 serviços + `/mcp`)

Suíte completa para a API v3.1 do Composio em biblioteca padrão pura do Go, acompanhada de 17 connectors de serviços tipados e seus respectivos módulos MCP sobre `github.com/promovaweb/go-sdk/runtime/mcp`.

## Instalação

Base Composio:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio
go get github.com/promovaweb/go-sdk/connectors/composio/mcp
```

Serviços disponíveis (cada um possui também submódulo `/mcp`):

- `github.com/promovaweb/go-sdk/connectors/composio/discord` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/facebook` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/gmail` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/google-calendar` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/google-docs` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/google-drive` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/google-meet` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/google-sheets` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/google-tasks` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/instagram` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/linkedin` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/meta-ads` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/notion` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/slack` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/tiktok` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/youtube` (+ `/mcp`)
- `github.com/promovaweb/go-sdk/connectors/composio/zoom` (+ `/mcp`)

## Uso básico

1. Inicialize o cliente base `composio.NewClient(...)` com sua API key (em testes, use `composiotest.NewServer()`).
2. Passe o cliente base para o pacote do serviço desejado (por exemplo `slack.NewClient(base)` ou `notion.NewClient(base)`).
3. Para expor como ferramentas MCP para agentes de IA, importe o submódulo `/mcp` correspondente e registre o módulo no `github.com/promovaweb/go-sdk/mcp.Server`.

## Testes offline

Todos os pacotes incluem servidor falso local e rodam 100% offline com `go test -race ./...`, sem chamar a API real do Composio.
