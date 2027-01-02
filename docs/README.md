# Documentação — Promovaweb Go SDK

Bem-vindo à documentação técnica do **Promovaweb Go SDK**, o kit de desenvolvimento em Go com baterias inclusas para construir CLIs, TUIs, servidores MCP seguros, APIs REST/OpenAPI e integrações com sistemas externos.

Os módulos são organizados em **6 famílias oficiais**: `core/`, `runtime/`, `infra/`, `ai/`, `modules/` e `connectors/`.

## Índice

- **[Arquitetura (`architecture.md`)](architecture.md)** — Como o repositório é organizado em 6 famílias e módulos Go independentes (`go.mod` isolados), grafo de dependências, princípios de segurança (*fail-closed*, zero peso morto) e compatibilidade com **Termfy Go**, **Full-Stack Go** e **Laravel Go**.
- **[Catálogo de Connectors (`connectors.md`)](connectors.md)** — Lista completa dos **13 connectors diretos** e da **suíte Composio** (base + 17 serviços), com *import paths*, quantidade de operações/escopo e indicação de quais módulos possuem servidor `/mcp`.
- **Índices das famílias:** [`core/`](../core/README.md) · [`runtime/`](../runtime/README.md) · [`infra/`](../infra/README.md) · [`ai/`](../ai/README.md) · [`modules/`](../modules/README.md) · [`connectors/`](../connectors/README.md)

## Referência completa por módulo (`docs/modules/`)

### `core/` — Fundações de domínio e segurança

- `core/identity` — [README](../core/identity/README.md) · [Referência](modules/identity.md)
- `core/tenant` — [README](../core/tenant/README.md) · [Referência](modules/tenant.md)
- `core/vault` — [README](../core/vault/README.md) · [Referência](modules/vault.md)
- `core/authz` — [README](../core/authz/README.md) · [Referência](modules/authz.md)
- `core/config` — [README](../core/config/README.md) · [Referência](modules/config.md)
- `core/spec` — [README](../core/spec/README.md) · [Referência](modules/spec.md)
- `core/doctor` — [README](../core/doctor/README.md) · [Referência](modules/doctor.md)
- `core/brand` — [README](../core/brand/README.md) · [Referência](modules/brand.md)
- `core/scaffold` — [README](../core/scaffold/README.md) · [Referência](modules/scaffold.md)
- `core/collections` — [README](../core/collections/README.md) · [Referência](modules/collections.md)
- `core/flags` — [README](../core/flags/README.md) · [Referência](modules/flags.md)
- `core/i18n` — [README](../core/i18n/README.md) · [Referência](modules/i18n.md)
- `core/id` — [README](../core/id/README.md) · [Referência](modules/id.md)
- `core/markdown` — [README](../core/markdown/README.md) · [Referência](modules/markdown.md)
- `core/sharelinks` — [README](../core/sharelinks/README.md) · [Referência](modules/sharelinks.md)
- `core/slug` — [README](../core/slug/README.md) · [Referência](modules/slug.md)
- `core/template` — [README](../core/template/README.md) · [Referência](modules/template.md)

### `runtime/` — Superfícies de execução e transporte

- `runtime/mcp` — [README](../runtime/mcp/README.md) · [Referência](modules/mcp.md)
- `runtime/mcp/store/sqlite` — [README](../runtime/mcp/store/sqlite/README.md) · [Referência](modules/mcp-sqlite.md)
- `runtime/cli` — [README](../runtime/cli/README.md) · [Referência](modules/cli.md)
- `runtime/tui` — [README](../runtime/tui/README.md) · [Referência](modules/tui.md)
- `runtime/server` — [README](../runtime/server/README.md) · [Referência](modules/server.md)
- `runtime/router` — [README](../runtime/router/README.md) · [Referência](modules/router.md)
- `runtime/api` — [README](../runtime/api/README.md) · [Referência](modules/api.md)
- `runtime/webhooks` — [README](../runtime/webhooks/README.md) · [Referência](modules/webhooks.md)
- `runtime/events` — [README](../runtime/events/README.md) · [Referência](modules/events.md)
- `runtime/agentrun` — [README](../runtime/agentrun/README.md) · [Referência](modules/agentrun.md)
- `runtime/openapi` — [README](../runtime/openapi/README.md) · [Referência](modules/openapi.md)
- `runtime/proxy` — [README](../runtime/proxy/README.md) · [Referência](modules/proxy.md)
- `runtime/ratelimit` — [README](../runtime/ratelimit/README.md) · [Referência](modules/ratelimit.md)
- `runtime/supervisor` — [README](../runtime/supervisor/README.md) · [Referência](modules/supervisor.md)

### `infra/` — Persistência, mensageria e drivers

- `infra/backup` — [README](../infra/backup/README.md) · [Referência](modules/backup.md)
- `infra/db` — [README](../infra/db/README.md) · [Referência](modules/db.md)
- `infra/db/driver/cloudflare` — [README](../infra/db/driver/cloudflare/README.md) · [Referência](modules/db-cloudflare.md)
- `infra/db/driver/supabase` — [README](../infra/db/driver/supabase/README.md) · [Referência](modules/db-supabase.md)
- `infra/cache` — [README](../infra/cache/README.md) · [Referência](modules/cache.md)
- `infra/cache/store/cloudflare` — [README](../infra/cache/store/cloudflare/README.md) · [Referência](modules/cache-cloudflare.md)
- `infra/csv` — [README](../infra/csv/README.md) · [Referência](modules/csv.md)
- `infra/docker` — [README](../infra/docker/README.md) · [Referência](modules/docker.md)
- `infra/git` — [README](../infra/git/README.md) · [Referência](modules/git.md)
- `infra/queue` — [README](../infra/queue/README.md) · [Referência](modules/queue.md)
- `infra/queue/store/sql` — [README](../infra/queue/store/sql/README.md) · [Referência](modules/queue-sql.md)
- `infra/queue/store/redis` — [README](../infra/queue/store/redis/README.md) · [Referência](modules/queue-redis.md)
- `infra/queue/store/rabbitmq` — [README](../infra/queue/store/rabbitmq/README.md) · [Referência](modules/queue-rabbitmq.md)
- `infra/queue/store/cloudflare` — [README](../infra/queue/store/cloudflare/README.md) · [Referência](modules/queue-cloudflare.md)
- `infra/queue/store/supabase` — [README](../infra/queue/store/supabase/README.md) · [Referência](modules/queue-supabase.md)
- `infra/jobs` — [README](../infra/jobs/README.md) · [Referência](modules/jobs.md)
- `infra/mail` — [README](../infra/mail/README.md) · [Referência](modules/mail.md)
- `infra/mail/driver/resend` — [README](../infra/mail/driver/resend/README.md) · [Referência](modules/mail-resend.md)
- `infra/mail/driver/mailersend` — [README](../infra/mail/driver/mailersend/README.md) · [Referência](modules/mail-mailersend.md)
- `infra/mail/driver/ses` — [README](../infra/mail/driver/ses/README.md) · [Referência](modules/mail-ses.md)
- `infra/media` — [README](../infra/media/README.md) · [Referência](modules/media.md)
- `infra/notify` — [README](../infra/notify/README.md) · [Referência](modules/notify.md)
- `infra/notify/driver/mail` — [README](../infra/notify/driver/mail/README.md) · [Referência](modules/notify-mail.md)
- `infra/notify/driver/orkesio` — [README](../infra/notify/driver/orkesio/README.md) · [Referência](modules/notify-orkesio.md)
- `infra/notify/driver/discord` — [README](../infra/notify/driver/discord/README.md) · [Referência](modules/notify-discord.md)
- `infra/notify/driver/googlechat` — [README](../infra/notify/driver/googlechat/README.md) · [Referência](modules/notify-googlechat.md)
- `infra/pdf` — [README](../infra/pdf/README.md) · [Referência](modules/pdf.md)
- `infra/pdf/renderer/browserless` — [README](../infra/pdf/renderer/browserless/README.md) · [Referência](modules/pdf-browserless.md)
- `infra/pdf/renderer/chromium` — [README](../infra/pdf/renderer/chromium/README.md) · [Referência](modules/pdf-chromium.md)
- `infra/pdf/renderer/cloudflare` — [README](../infra/pdf/renderer/cloudflare/README.md) · [Referência](modules/pdf-cloudflare.md)
- `infra/proxmox` — [README](../infra/proxmox/README.md) · [Referência](modules/proxmox.md)
- `infra/reports` — [README](../infra/reports/README.md) · [Referência](modules/reports.md)
- `infra/reports/renderer/cloudflare` — [README](../infra/reports/renderer/cloudflare/README.md) · [Referência](modules/reports-cloudflare.md)
- `infra/scheduler` — [README](../infra/scheduler/README.md) · [Referência](modules/scheduler.md)
- `infra/search` — [README](../infra/search/README.md) · [Referência](modules/search.md)
- `infra/storage` — [README](../infra/storage/README.md) · [Referência](modules/storage.md)
- `infra/storage/driver/local` — [README](../infra/storage/driver/local/README.md) · [Referência](modules/storage-local.md)
- `infra/storage/driver/cloudflare` — [README](../infra/storage/driver/cloudflare/README.md) · [Referência](modules/storage-cloudflare.md)
- `infra/storage/driver/supabase` — [README](../infra/storage/driver/supabase/README.md) · [Referência](modules/storage-supabase.md)
- `infra/sysservice` — [README](../infra/sysservice/README.md) · [Referência](modules/sysservice.md)
- `infra/tempdir` — [README](../infra/tempdir/README.md) · [Referência](modules/tempdir.md)
- `infra/tools` — [README](../infra/tools/README.md) · [Referência](modules/tools.md)
- `infra/updater` — [README](../infra/updater/README.md) · [Referência](modules/updater.md)
- `infra/workflow` — [README](../infra/workflow/README.md) · [Referência](modules/workflow.md)
- `infra/workflow/store/cloudflare` — [README](../infra/workflow/store/cloudflare/README.md) · [Referência](modules/workflow-cloudflare.md)

### `ai/` — Inteligência artificial e provedores

- `ai` — [README](../ai/README.md) · [Referência](modules/ai.md)
- `ai/agents` — [README](../ai/agents/README.md) · [Referência](modules/ai-agents.md)
- `ai/approvals` — [README](../ai/approvals/README.md) · [Referência](modules/ai-approvals.md)
- `ai/assistants` — [README](../ai/assistants/README.md) · [Referência](modules/ai-assistants.md)
- `ai/guardrails` — [README](../ai/guardrails/README.md) · [Referência](modules/ai-guardrails.md)
- `ai/memory` — [README](../ai/memory/README.md) · [Referência](modules/ai-memory.md)
- `ai/prompts` — [README](../ai/prompts/README.md) · [Referência](modules/ai-prompts.md)
- `ai/traces` — [README](../ai/traces/README.md) · [Referência](modules/ai-traces.md)
- `ai/provider/openai` — [README](../ai/provider/openai/README.md) · [Referência](modules/ai-openai.md)
- `ai/provider/anthropic` — [README](../ai/provider/anthropic/README.md) · [Referência](modules/ai-anthropic.md)
- `ai/provider/gemini` — [README](../ai/provider/gemini/README.md) · [Referência](modules/ai-gemini.md)
- `ai/provider/ollama` — [README](../ai/provider/ollama/README.md) · [Referência](modules/ai-ollama.md)
- `ai/provider/openrouter` — [README](../ai/provider/openrouter/README.md) · [Referência](modules/ai-openrouter.md)
- `ai/provider/opencode` — [README](../ai/provider/opencode/README.md) · [Referência](modules/ai-opencode.md)
- `ai/filesearch/gemini` — [README](../ai/filesearch/gemini/README.md) · [Referência](modules/ai-filesearch-gemini.md)
- `ai/media` — [README](../ai/media/README.md) · [Referência](modules/ai-media.md)

### `modules/` — Módulos de domínio multi-tenant

- `modules/users` — [README](../modules/users/README.md) · [Referência](modules/users.md)
- `modules/contacts` — [README](../modules/contacts/README.md) · [Referência](modules/contacts.md)
- `modules/accounts` — [README](../modules/accounts/README.md) · [Referência](modules/accounts.md)
- `modules/activitylog` — [README](../modules/activitylog/README.md) · [Referência](modules/activitylog.md)
- `modules/billing` — [README](../modules/billing/README.md) · [Referência](modules/billing.md)
- `modules/billing/gateway/asaas` — [README](../modules/billing/gateway/asaas/README.md) · [Referência](modules/billing-asaas.md)
- `modules/billing/gateway/stripe` — [README](../modules/billing/gateway/stripe/README.md) · [Referência](modules/billing-stripe.md)
- `modules/tags` — [README](../modules/tags/README.md) · [Referência](modules/tags.md)
- `modules/timeline` — [README](../modules/timeline/README.md) · [Referência](modules/timeline.md)
- `modules/calendar` — [README](../modules/calendar/README.md) · [Referência](modules/calendar.md)
- `modules/calendar/sync/google` — [README](../modules/calendar/sync/google/README.md) · [Referência](modules/calendar-google.md)
- `modules/chat` — [README](../modules/chat/README.md) · [Referência](modules/chat.md)
- `modules/chat/provider/orkesio` — [README](../modules/chat/provider/orkesio/README.md) · [Referência](modules/chat-orkesio.md)
- `modules/comments` — [README](../modules/comments/README.md) · [Referência](modules/comments.md)
- `modules/companycontext` — [README](../modules/companycontext/README.md) · [Referência](modules/companycontext.md)
- `modules/crm` — [README](../modules/crm/README.md) · [Referência](modules/crm.md)
- `modules/customfields` — [README](../modules/customfields/README.md) · [Referência](modules/customfields.md)
- `modules/datatables` — [README](../modules/datatables/README.md) · [Referência](modules/datatables.md)
- `modules/forms` — [README](../modules/forms/README.md) · [Referência](modules/forms.md)
- `modules/knowledge` — [README](../modules/knowledge/README.md) · [Referência](modules/knowledge.md)
- `modules/kanban` — [README](../modules/kanban/README.md) · [Referência](modules/kanban.md)
- `modules/pipeline` — [README](../modules/pipeline/README.md) · [Referência](modules/pipeline.md)
- `modules/credits` — [README](../modules/credits/README.md) · [Referência](modules/credits.md)
- `modules/licensing` — [README](../modules/licensing/README.md) · [Referência](modules/licensing.md)
- `modules/medialibrary` — [README](../modules/medialibrary/README.md) · [Referência](modules/medialibrary.md)
- `modules/onboarding` — [README](../modules/onboarding/README.md) · [Referência](modules/onboarding.md)
- `modules/shortlinks` — [README](../modules/shortlinks/README.md) · [Referência](modules/shortlinks.md)
- `modules/tickets` — [README](../modules/tickets/README.md) · [Referência](modules/tickets.md)
- `modules/trash` — [README](../modules/trash/README.md) · [Referência](modules/trash.md)
- `modules/webinars` — [README](../modules/webinars/README.md) · [Referência](modules/webinars.md)

### Ferramentas e exemplos

- `cmd/gosdk` — [README](../cmd/gosdk/README.md) · [Referência](modules/gosdk.md)
- `examples` — [README](../examples/README.md)

## Guias na raiz do repositório

- **[README principal](../README.md)** — Visão geral, blocos disponíveis e instalação rápida.
- **[Comece com seu Agente (`COMECE-COM-AGENTE.md`)](../COMECE-COM-AGENTE.md)** — Como usar a skill oficial `skills/go-sdk` no Antigravity, Claude Code e Codex.
- **[Contribuindo (`CONTRIBUTING.md`)](../CONTRIBUTING.md)** — Regras de colaboração via Issues e padrões de qualidade.
- **[Segurança (`SECURITY.md`)](../SECURITY.md)** — Política de reporte de vulnerabilidades.

## Exemplos práticos (`examples/`)

Os exemplos em `examples/` são testados 100% offline com `go test -race ./...`:

- **`examples/super-mcp`** — Servidor unificado **Super-MCP + HTTP** (`/api/v1/tools`, `/api/v1/openapi.json`, `/mcp`) combinando `go-sdk/runtime/mcp`, `go-sdk/runtime/server`, `connectors/asaas/mcp` e `connectors/hotmart/mcp`.
- **`examples/http-tenant`** — Middleware HTTP multi-tenant *fail-closed* (`tenant.Middleware`) combinado com propagação de ator autenticado (`identity.Actor`), pronto para APIs Go puras ou backends **Laravel Go**.
