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
| `db/driver/cloudflare` | [`db/driver/cloudflare/README.md`](../db/driver/cloudflare/README.md) | [`docs/modules/db-cloudflare.md`](modules/db-cloudflare.md) |
| `db/driver/supabase` | [`db/driver/supabase/README.md`](../db/driver/supabase/README.md) | [`docs/modules/db-supabase.md`](modules/db-supabase.md) |
| `cache` | [`cache/README.md`](../cache/README.md) | [`docs/modules/cache.md`](modules/cache.md) |
| `cache/store/cloudflare` | [`cache/store/cloudflare/README.md`](../cache/store/cloudflare/README.md) | [`docs/modules/cache-cloudflare.md`](modules/cache-cloudflare.md) |
| `queue` | [`queue/README.md`](../queue/README.md) | [`docs/modules/queue.md`](modules/queue.md) |
| `queue/store/sql` | [`queue/store/sql/README.md`](../queue/store/sql/README.md) | [`docs/modules/queue-sql.md`](modules/queue-sql.md) |
| `queue/store/redis` | [`queue/store/redis/README.md`](../queue/store/redis/README.md) | [`docs/modules/queue-redis.md`](modules/queue-redis.md) |
| `queue/store/rabbitmq` | [`queue/store/rabbitmq/README.md`](../queue/store/rabbitmq/README.md) | [`docs/modules/queue-rabbitmq.md`](modules/queue-rabbitmq.md) |
| `queue/store/cloudflare` | [`queue/store/cloudflare/README.md`](../queue/store/cloudflare/README.md) | [`docs/modules/queue-cloudflare.md`](modules/queue-cloudflare.md) |
| `queue/store/supabase` | [`queue/store/supabase/README.md`](../queue/store/supabase/README.md) | [`docs/modules/queue-supabase.md`](modules/queue-supabase.md) |
| `workflow` | [`workflow/README.md`](../workflow/README.md) | [`docs/modules/workflow.md`](modules/workflow.md) |
| `workflow/store/cloudflare` | [`workflow/store/cloudflare/README.md`](../workflow/store/cloudflare/README.md) | [`docs/modules/workflow-cloudflare.md`](modules/workflow-cloudflare.md) |
| `modules/users` | [`modules/users/README.md`](../modules/users/README.md) | [`docs/modules/users.md`](modules/users.md) |
| `modules/teams` | [`modules/teams/README.md`](../modules/teams/README.md) | [`docs/modules/teams.md`](modules/teams.md) |
| `modules/activitylog` | [`modules/activitylog/README.md`](../modules/activitylog/README.md) | [`docs/modules/activitylog.md`](modules/activitylog.md) |
| `modules/tags` | [`modules/tags/README.md`](../modules/tags/README.md) | [`docs/modules/tags.md`](modules/tags.md) |
| `modules/timeline` | [`modules/timeline/README.md`](../modules/timeline/README.md) | [`docs/modules/timeline.md`](modules/timeline.md) |
| `modules/calendar` | [`modules/calendar/README.md`](../modules/calendar/README.md) | [`docs/modules/calendar.md`](modules/calendar.md) |
| `modules/kanban` | [`modules/kanban/README.md`](../modules/kanban/README.md) | [`docs/modules/kanban.md`](modules/kanban.md) |
| `modules/pipeline` | [`modules/pipeline/README.md`](../modules/pipeline/README.md) | [`docs/modules/pipeline.md`](modules/pipeline.md) |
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
