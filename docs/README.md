# Documentação — Promovaweb Go SDK

Bem-vindo à documentação técnica do **Promovaweb Go SDK**, o kit de desenvolvimento em Go com baterias inclusas para construir CLIs, TUIs, servidores MCP seguros, APIs REST/OpenAPI e integrações com sistemas externos.

## Índice

- **[Arquitetura (`architecture.md`)](architecture.md)** — Como o repositório é organizado em módulos Go independentes (`go.mod` isolados), grafo de dependências, princípios de segurança (*fail-closed*, zero peso morto) e compatibilidade com **Termfy Go**, **Full-Stack Go** e **Laravel Go**.
- **[Catálogo de Connectors (`connectors.md`)](connectors.md)** — Lista completa dos **13 connectors diretos** e da **suíte Composio** (base + 17 serviços), com *import paths*, quantidade de operações/escopo e indicação de quais módulos possuem servidor `/mcp`.

## Referência completa por módulo (`docs/modules/`)

Cada módulo do SDK possui seu próprio `README.md` na pasta do pacote e uma página de referência detalhada em `docs/modules/`:

| Módulo | README do pacote | Referência completa |
| --- | --- | --- |
| `identity` | [`identity/README.md`](../identity/README.md) | [`docs/modules/identity.md`](modules/identity.md) |
| `tenant` | [`tenant/README.md`](../tenant/README.md) | [`docs/modules/tenant.md`](modules/tenant.md) |
| `vault` | [`vault/README.md`](../vault/README.md) | [`docs/modules/vault.md`](modules/vault.md) |
| `api` | [`api/README.md`](../api/README.md) | [`docs/modules/api.md`](modules/api.md) |
| `webhooks` | [`webhooks/README.md`](../webhooks/README.md) | [`docs/modules/webhooks.md`](modules/webhooks.md) |
| `mail` | [`mail/README.md`](../mail/README.md) | [`docs/modules/mail.md`](modules/mail.md) |
| `notify` | [`notify/README.md`](../notify/README.md) | [`docs/modules/notify.md`](modules/notify.md) |
| `db` | [`db/README.md`](../db/README.md) | [`docs/modules/db.md`](modules/db.md) |
| `cache` | [`cache/README.md`](../cache/README.md) | [`docs/modules/cache.md`](modules/cache.md) |
| `queue` | [`queue/README.md`](../queue/README.md) | [`docs/modules/queue.md`](modules/queue.md) |
| `workflow` | [`workflow/README.md`](../workflow/README.md) | [`docs/modules/workflow.md`](modules/workflow.md) |
| `mcp` | [`mcp/README.md`](../mcp/README.md) | [`docs/modules/mcp.md`](modules/mcp.md) |
| `mcp/store/sqlite` | [`mcp/store/sqlite/README.md`](../mcp/store/sqlite/README.md) | [`docs/modules/mcp-sqlite.md`](modules/mcp-sqlite.md) |
| `cli` | [`cli/README.md`](../cli/README.md) | [`docs/modules/cli.md`](modules/cli.md) |
| `tui` | [`tui/README.md`](../tui/README.md) | [`docs/modules/tui.md`](modules/tui.md) |
| `server` | [`server/README.md`](../server/README.md) | [`docs/modules/server.md`](modules/server.md) |
| `cmd/gosdk` | [`cmd/gosdk/README.md`](../cmd/gosdk/README.md) | [`docs/modules/gosdk.md`](modules/gosdk.md) |
| `examples` | [`examples/README.md`](../examples/README.md) | — |

## Guias na raiz do repositório

- **[README principal](../README.md)** — Visão geral, blocos disponíveis e instalação rápida.
- **[Comece com seu Agente (`COMECE-COM-AGENTE.md`)](../COMECE-COM-AGENTE.md)** — Como usar a skill oficial `skills/go-sdk` no Antigravity, Claude Code e Codex.
- **[Contribuindo (`CONTRIBUTING.md`)](../CONTRIBUTING.md)** — Regras de colaboração via Issues e padrões de qualidade.
- **[Segurança (`SECURITY.md`)](../SECURITY.md)** — Política de reporte de vulnerabilidades.

## Exemplos práticos (`examples/`)

Os exemplos em `examples/` são testados 100% offline com `go test -race ./...`:

- **`examples/super-mcp`** — Servidor unificado **Super-MCP + HTTP** (`/api/v1/tools`, `/api/v1/openapi.json`, `/mcp`) combinando `go-sdk/mcp`, `go-sdk/server`, `connectors/asaas/mcp` e `connectors/hotmart/mcp`.
- **`examples/http-tenant`** — Middleware HTTP multi-tenant *fail-closed* (`tenant.Middleware`) combinado com propagação de ator autenticado (`identity.Actor`), pronto para APIs Go puras ou backends **Laravel Go**.
