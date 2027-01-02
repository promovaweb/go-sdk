---
name: go-sdk
description: Guia oficial do Promovaweb Go SDK (github.com/promovaweb/go-sdk). Use para escolher e integrar módulos nas 6 famílias oficiais (core, runtime, infra, ai, modules, connectors) em projetos Go, Termfy Go, Full-Stack Go ou Laravel Go.
---

# Promovaweb Go SDK

Skill única do monorepo multi-módulo `github.com/promovaweb/go-sdk`. Carregue apenas a referência do módulo necessário para a tarefa atual.

## Leitura sob demanda (`references/`)

### `core/`
- `core/identity` e `core/tenant` (ator autenticado e multi-tenancy fail-closed): [references/identity-tenant.md](references/identity-tenant.md)
- `core/vault` (cofre cifrado AES-256-GCM, rotação de chave, `Mask()`, `settings.toml`): [references/vault.md](references/vault.md)
- `core/authz` (permissões, RBAC multi-tenant, `Gate`, `Policy`, middlewares HTTP): [references/authz.md](references/authz.md)
- `core/config` (`.env`, variáveis de ambiente, `Store` por tenant, redação de segredos): [references/config.md](references/config.md)
- `core/spec` (parser/validador de specs Markdown + frontmatter YAML e checklists): [references/spec.md](references/spec.md)
- `core/doctor` (motor de diagnóstico de ambiente com checks embutidos e relatório JSON/Texto): [references/doctor.md](references/doctor.md)
- `core/brand` (tokens de marca, contraste WCAG AA/AAA, CSS `:root` e JSON): [references/brand.md](references/brand.md)
- `core/scaffold` (motor de templates `fs.FS` com `DryRun` e gravação atômica): [references/scaffold.md](references/scaffold.md)
- `core/collections` (filas, listas, pilhas, deque, priority queue, ring buffer e set genéricos): [references/collections.md](references/collections.md)
- `core/slug` (slugs PT-BR/Unicode, ShortID, palavras reservadas, `SQLChecker` anti-SQLi e histórico 301): [references/slug.md](references/slug.md)

### `runtime/`
- `runtime/mcp` e `runtime/mcp/store/sqlite` (servidor MCP stdio/HTTP, OAuth 2.1, permissões, confirmação): [references/mcp.md](references/mcp.md)
- `runtime/cli` (motor CLI Cobra, OpenCLI, `--json`, `--skill`, exit codes): [references/cli.md](references/cli.md)
- `runtime/tui` (motor visual Bubble Tea v2, shell, overlays, frame harness): [references/tui.md](references/tui.md)
- `runtime/server` (servidor HTTP `/api/v1`, OpenAPI, SPA embutido via `fs.FS` sobre `runtime/mcp`): [references/server.md](references/server.md)
- `runtime/router` (roteador HTTP idiomático sobre `net/http`, grupos, middlewares, `Resource`, JSON): [references/router.md](references/router.md)
- `runtime/api` (cliente HTTP REST reutilizável: `Secret`, `APIError`, `Page[T]`, retry seguro): [references/api.md](references/api.md)
- `runtime/webhooks` (inbound/outbound, HMAC-SHA256, replay, deduper, `Dispatcher`): [references/webhooks.md](references/webhooks.md)
- `runtime/events` (Event Bus multi-tenant com wildcards, replay e `SSEHandler`): [references/events.md](references/events.md)
- `runtime/agentrun` (executor CLI/agentes com streaming, timeouts e `RunParallel`): [references/agentrun.md](references/agentrun.md)
- `runtime/openapi` (OpenAPI 3.1 builder/parser/validator e handler `/openapi.json`): [references/openapi.md](references/openapi.md)
- `runtime/proxy` (gateway HTTP anti-SSRF com injeção de credenciais e auditoria): [references/proxy.md](references/proxy.md)

### `infra/`
- `infra/db` (+ `driver/cloudflare`, `driver/supabase`): [references/db.md](references/db.md)
- `infra/cache` (+ `store/cloudflare`): [references/cache.md](references/cache.md)
- `infra/csv` (`Import[T]`/`Export[T]` streaming, BOM UTF-8 e anti Formula Injection): [references/csv.md](references/csv.md)
- `infra/queue` (+ `store/sql`, `store/redis`, `store/rabbitmq`, `store/cloudflare`, `store/supabase`): [references/queue.md](references/queue.md)
- `infra/jobs` (dispatcher tipado, `Chain`, `Batch` sobre `infra/queue`): [references/jobs.md](references/jobs.md)
- `infra/mail` (+ drivers `resend`, `mailersend`, `ses` AWS SES v2): [references/mail.md](references/mail.md)
- `infra/media` (magic bytes, edição nativa de imagens em Go + `ffmpeg`/`ffprobe`/`magick` com `CheckDependencies()`): [references/media.md](references/media.md)
- `infra/notify` (+ `Store` SQL/in-app e drivers `mail`, `orkesio`, `discord`, `googlechat`): [references/notify.md](references/notify.md)
- `infra/pdf` (+ renderers `browserless`, `chromium`/Playwright/Puppeteer, `cloudflare`): [references/pdf.md](references/pdf.md)
- `infra/reports` (+ driver `renderer/cloudflare` para PDF/PNG via Cloudflare Browser Rendering): [references/reports.md](references/reports.md)
- `infra/scheduler` (cron de 5 campos, locks distribuídos, histórico SQL, `GetTaskStats`, `Pause`/`TriggerNow` e alertas): [references/scheduler.md](references/scheduler.md)
- `infra/storage` (+ drivers `local`, `cloudflare` R2, `supabase`): [references/storage.md](references/storage.md)
- `infra/tempdir` (diretórios temporários com limpeza em 4 camadas, `runtime.AddCleanup` no GC e Reaper pós-crash): [references/tempdir.md](references/tempdir.md)
- `infra/tools` (ferramentas CLI de servidor Linux: Whisper, LibreOffice, Pandoc, Ghostscript, Poppler, WebP/AVIF): [references/tools.md](references/tools.md)
- `infra/workflow` (+ `store/cloudflare`, execução sequencial/paralela e compensação Saga): [references/workflow.md](references/workflow.md)

### `ai/`
- `ai` (+ provedores `openai`, `openrouter`, `opencode`, `StructuredOutput[T]` e `Router` com fallback): [references/ai.md](references/ai.md)
- `ai/agents` (runtime de agentes de IA com prompt, tools customizadas, servidores MCP via `runtime/mcp`, `search_knowledge` + citações, permissões, `UsageHook` e memória de sessão): [references/ai-agents.md](references/ai-agents.md)
- `ai/filesearch/gemini` (Gemini File Search RAG + metadados em banco SQL/memória e SHA-256): [references/ai-filesearch-gemini.md](references/ai-filesearch-gemini.md)
- `ai/media` (imagens, visão, transcrição de áudio e TTS): [references/ai-media.md](references/ai-media.md)

### `modules/`
- `modules/users`: [references/modules/users.md](references/modules/users.md)
- `modules/contacts` (contatos multi-tenant, deduplicação, `Merge` e import/export CSV): [references/modules/contacts.md](references/modules/contacts.md)
- `modules/accounts`: [references/modules/accounts.md](references/modules/accounts.md)
- `modules/activitylog`: [references/modules/activitylog.md](references/modules/activitylog.md)
- `modules/billing` (+ `gateway/asaas`, `gateway/stripe`, assinaturas, compras avulsas, add-ons, sujeito `account`/`user`/misto, trial, Free Tier, cotas, `UsageLog`, faturas + HTML, reembolsos, cupons e auditoria): [references/modules/billing.md](references/modules/billing.md)
- `modules/tags`: [references/modules/tags.md](references/modules/tags.md)
- `modules/timeline`: [references/modules/timeline.md](references/modules/timeline.md)
- `modules/calendar` (+ `sync/google` via `connectors/composio/google-calendar`, múltiplas agendas, slots e blocos livres/ocupados): [references/modules/calendar.md](references/modules/calendar.md)
- `modules/chat` (+ `provider/orkesio` + `LocalProvider`, suíte completa de chat/atendimento com handoff humano ↔ IA, reações, sentimento, resumos/compactação, SLA, CSAT, `Migrations() fs.FS` e `SQLStore`): [references/modules/chat.md](references/modules/chat.md)
- `modules/comments` (comentários polimórficos com Markdown seguro anti-XSS, threads, menções, reações, anexos de mídia, `Migrations() fs.FS` e `SQLStore`): [references/modules/comments.md](references/modules/comments.md)
- `modules/crm` (empresas, pipelines/estágios com `RottenDays`, deals + `ConversationIDs` + passagem/clonagem entre pipelines, propostas HTML/PDF, atividades, timeline 360°, forecast/analytics, `Migrations() fs.FS` e `SQLStore`): [references/modules/crm.md](references/modules/crm.md)
- `modules/knowledge` (bases de conhecimento multi-tenant sobre `ai/filesearch/gemini` com permissões, SHA-256, citações, `QueryLog` + `UsageRecorder`, `Migrations() fs.FS` e `SQLStore`): [references/modules/knowledge.md](references/modules/knowledge.md)
- `modules/kanban` (quadros, Kanban de Deals com múltiplos pipelines, dono, valor, contato, `GetBoardSummary`): [references/modules/kanban.md](references/modules/kanban.md)
- `modules/pipeline`: [references/modules/pipeline.md](references/modules/pipeline.md)
- `modules/credits` (ledger de créditos, lotes FIFO, reservas e `MeteredDebit`): [references/modules/credits.md](references/modules/credits.md)
- `modules/licensing` (chaves seriais SHA-256, assentos e verificação offline Ed25519): [references/modules/licensing.md](references/modules/licensing.md)
- `modules/medialibrary` (biblioteca de mídias sobre `infra/storage`, `Owner` conta/usuário, *cascade delete*, cota de bytes, `Migrations() fs.FS` e `SQLStore`): [references/modules/medialibrary.md](references/modules/medialibrary.md)
- `modules/tickets` (helpdesk `TKT-00001`, SLA dinâmico por plano com pausa/escalonamento, visão pública vs notas internas, `AIResponder`, CSAT, métricas, `Migrations() fs.FS` e `SQLStore`): [references/modules/tickets.md](references/modules/tickets.md)
- `modules/webinars` (eventos online e séries, redirecionamento por fase `pre`/`live`/`replay`/`expired`, inscrições + waitlist automática, CSV, `.ics`, lembretes, feedback, `Migrations() fs.FS` e `SQLStore`): [references/modules/webinars.md](references/modules/webinars.md)

### `connectors/` e ferramentas
- Connector Asaas (API v3 + MCP): [references/connectors/asaas.md](references/connectors/asaas.md)
- Connector Stripe (REST API v1 + Webhooks HMAC + MCP): [references/connectors/stripe.md](references/connectors/stripe.md)
- Connector Orkesio (API `*.orkesio.dev` + SSE + Webhooks + MCP): [references/connectors/orkesio.md](references/connectors/orkesio.md)
- Connector Hotmart (Developers API + OAuth 2.0 + Webhooks v2 + MCP): [references/connectors/hotmart.md](references/connectors/hotmart.md)
- Connector ClickUp (APIs v2 e v3, 211 operações): [references/connectors/clickup.md](references/connectors/clickup.md)
- Connector Chatwoot (163 operações): [references/connectors/chatwoot.md](references/connectors/chatwoot.md)
- Connector Mautic (363 rotas): [references/connectors/mautic.md](references/connectors/mautic.md)
- Connector n8n (227 operações): [references/connectors/n8n.md](references/connectors/n8n.md)
- Connector Supabase (Management API, 176 operações): [references/connectors/supabase.md](references/connectors/supabase.md)
- Connector Brevo (API v3, 326 operações): [references/connectors/brevo.md](references/connectors/brevo.md)
- Connector HubSpot (CRM essencial, 53 operações): [references/connectors/hubspot.md](references/connectors/hubspot.md)
- Connector Todoist (API v1, 126 operações): [references/connectors/todoist.md](references/connectors/todoist.md)
- Connector Eduzz (113 operações): [references/connectors/eduzz.md](references/connectors/eduzz.md)
- Connector Herdr Core (terminais, eventos e tela ao vivo): [references/connectors/herdr.md](references/connectors/herdr.md)
- Connectors Composio (base v3.1 + 17 serviços + 18 módulos MCP): [references/connectors/composio.md](references/connectors/composio.md)
- CLI `gosdk` (`catalog`, `spec`, `scaffold`, `check`): [references/gosdk.md](references/gosdk.md)

## Arquitetura multi-módulo em 6 famílias

Cada pacote possui seu próprio `go.mod` com versionamento sincronizado (`<família>/<módulo>/vX.Y.Z`):

- `core/`: fundações sem acoplamento de transporte (`identity`, `tenant`, `vault`, `authz`, `config`).
- `runtime/`: superfícies de execução e rede (`mcp`, `cli`, `tui`, `server`, `router`, `api`, `webhooks`).
- `infra/`: persistência, filas, jobs, e-mail, notificações e workflows (`db`, `cache`, `queue`, `jobs`, `mail`, `notify`, `workflow` e seus drivers).
- `ai/`: camada de inteligência artificial e provedores.
- `modules/`: blocos de domínio multi-tenant (`users`, `accounts`, `contacts`, `activitylog`, `billing`, `tags`, `timeline`, `calendar`, `chat`, `kanban`, `pipeline`, `credits`, `licensing`).
- `connectors/`: integrações externas com clients em biblioteca padrão pura e submódulo `/mcp` separado.

## Uso nos alvos oficiais

- **Termfy Go:** combine `runtime/cli`, `runtime/tui`, `core/vault`, `core/identity`, `core/tenant` e `runtime/mcp` conforme o perfil do comando.
- **Full-Stack Go Starter Kit:** combine `core/identity`, `core/tenant`, `runtime/mcp`, `runtime/mcp/store/sqlite` e `runtime/server` para entregar `/api/v1`, OpenAPI, SPA embutido e `/mcp` no mesmo binário.
- **Laravel Go:** conecte `core/identity`, `core/tenant`, `core/authz`, `core/config`, `runtime/router` e `infra/jobs` em middlewares `net/http` e exponha ferramentas via `runtime/mcp` e `runtime/server`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/<familia>/<modulo>
```

Para instalar esta skill no seu agente (Antigravity, Claude Code ou Codex):

```bash
npx skills add promovaweb/go-sdk
```
