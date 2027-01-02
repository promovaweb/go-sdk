---
name: go-sdk
description: Guia oficial e roteador agêntico do Promovaweb Go SDK (github.com/promovaweb/go-sdk, 157 módulos em 6 famílias). Use para descobrir, escolher, integrar e exportar migrations de módulos em projetos Go, Termfy Go, Full-Stack Go ou Laravel Go.
---

# Promovaweb Go SDK

Skill única e roteador agêntico oficial do monorepo multi-módulo `github.com/promovaweb/go-sdk` (**157 módulos em 6 famílias**). Carregue apenas a referência do módulo necessário para a tarefa atual.

## Descoberta Rápida (Local e GitHub)

### Direto do GitHub (sem precisar clonar)
- Índice conciso para agentes: `https://raw.githubusercontent.com/promovaweb/go-sdk/main/llms.txt`
- Catálogo estruturado em JSON: `https://raw.githubusercontent.com/promovaweb/go-sdk/main/catalog.json`
- Documentação por módulo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/<mod>.md`

### Localmente com a CLI `gosdk`
- Listar catálogo de módulos em JSON:
  ```bash
  gosdk catalog --json
  ```
- Listar migrations SQL disponíveis nos módulos:
  ```bash
  gosdk migrations list
  ```
- Exportar migrations no formato Laravel (ou SQL puro) para o projeto alvo:
  ```bash
  gosdk migrations export --modules <lista|all> --format laravel --out database/migrations
  ```
- Referência da CLI `gosdk`: [references/gosdk.md](references/gosdk.md)

## Mapa de Decisão Rápida por Problema

Se o usuário pedir...

- **SaaS multi-tenant (autenticação, isolamento por tenant e contas):** use `core/identity`, `core/tenant`, `modules/users` e `modules/accounts`. Carregue [references/identity-tenant.md](references/identity-tenant.md), [references/modules/users.md](references/modules/users.md) e [references/modules/accounts.md](references/modules/accounts.md).
- **RBAC e permissões (papéis, wildcards, Gate/Policy e middlewares HTTP):** use `core/authz`. Carregue [references/authz.md](references/authz.md).
- **Assinaturas e billing (planos, faturas, trial, Free Tier, cotas, Asaas e Stripe):** use `modules/billing` + `modules/billing/gateway/asaas` ou `modules/billing/gateway/stripe` (e `modules/credits` para saldo FIFO/metered). Carregue [references/modules/billing.md](references/modules/billing.md) e [references/modules/credits.md](references/modules/credits.md).
- **Chat omnichannel e WhatsApp (atendimento, handoff humano ↔ IA, SLA, CSAT, Orkesio):** use `modules/chat` + `modules/chat/provider/orkesio` (ou `LocalProvider`) e `connectors/orkesio`. Carregue [references/modules/chat.md](references/modules/chat.md) e [references/connectors/orkesio.md](references/connectors/orkesio.md).
- **CRM comercial (empresas, pipelines/estágios, deals, propostas HTML/PDF, forecast):** use `modules/crm`, `modules/contacts`, `modules/kanban` e `modules/pipeline`. Carregue [references/modules/crm.md](references/modules/crm.md), [references/modules/contacts.md](references/modules/contacts.md), [references/modules/kanban.md](references/modules/kanban.md) e [references/modules/pipeline.md](references/modules/pipeline.md).
- **Suporte, tickets e SLA (helpdesk, notas internas, escalonamento, IA e CSAT):** use `modules/tickets` (com `modules/billing` para SLA por plano e `ai/agents` para `AIResponder`). Carregue [references/modules/tickets.md](references/modules/tickets.md).
- **Base de conhecimento e RAG com Gemini (uploads SHA-256, citações, `QueryLog`):** use `modules/knowledge` sobre `ai/filesearch/gemini`. Carregue [references/modules/knowledge.md](references/modules/knowledge.md) e [references/ai-filesearch-gemini.md](references/ai-filesearch-gemini.md).
- **Agentes de IA com MCP (tools customizadas, `search_knowledge`, memória e `UsageHook`):** use `ai`, `ai/agents` e `runtime/mcp`. Carregue [references/ai.md](references/ai.md), [references/ai-agents.md](references/ai-agents.md) e [references/mcp.md](references/mcp.md).
- **Webinars e eventos online (séries, fases pre/live/replay/expired, waitlist, `.ics`):** use `modules/webinars`. Carregue [references/modules/webinars.md](references/modules/webinars.md).
- **Agenda, slots e Google Agenda (múltiplas agendas, livre/ocupado, sync bidirecional):** use `modules/calendar` + `modules/calendar/sync/google` via `connectors/composio/google-calendar`. Carregue [references/modules/calendar.md](references/modules/calendar.md).
- **Comentários Markdown (polimórficos, anti-XSS, threads, menções, reações, anexos):** use `modules/comments`. Carregue [references/modules/comments.md](references/modules/comments.md).
- **Biblioteca de mídias e cota R2 (upload, *cascade delete*, cota de bytes por plano):** use `modules/medialibrary` sobre `infra/storage` (`local`, `cloudflare` R2 ou `supabase`). Carregue [references/modules/medialibrary.md](references/modules/medialibrary.md) e [references/storage.md](references/storage.md).
- **Geração de PDF (Browserless, Chromium/Playwright/Puppeteer ou Cloudflare):** use `infra/pdf` e seus renderers. Carregue [references/pdf.md](references/pdf.md).
- **Relatórios HTML/PDF/PNG:** use `infra/reports` (+ `renderer/cloudflare`). Carregue [references/reports.md](references/reports.md).
- **Cron e scheduler (locks distribuídos, histórico SQL, pausa/trigger e alertas):** use `infra/scheduler`. Carregue [references/scheduler.md](references/scheduler.md).
- **Notificações (in-app SQL, WhatsApp/Orkesio, Discord, Google Chat e e-mail):** use `infra/notify` + `infra/mail`. Carregue [references/notify.md](references/notify.md) e [references/mail.md](references/mail.md).
- **Arquivos temporários seguros (limpeza em 4 camadas e reaper pós-crash):** use `infra/tempdir`. Carregue [references/tempdir.md](references/tempdir.md).
- **Ferramentas Linux (Whisper, LibreOffice, Pandoc, Ghostscript, Poppler, WebP/AVIF):** use `infra/tools`. Carregue [references/tools.md](references/tools.md).
- **Slugs e ShortID (PT-BR/Unicode, palavras reservadas, unicidade SQL e redirect 301):** use `core/slug`. Carregue [references/slug.md](references/slug.md).
- **Migrations SQL e Laravel (exportação padronizada para banco):** use `infra/db` e a CLI `gosdk migrations list` / `gosdk migrations export --modules <lista|all> --format laravel --out database/migrations`. Carregue [references/db.md](references/db.md) e [references/gosdk.md](references/gosdk.md).
- **32 conectores com servidor MCP (Asaas, Stripe, Orkesio, Hotmart, ClickUp, Chatwoot, Mautic, n8n, Supabase, Brevo, HubSpot, Todoist, Eduzz, Herdr + suíte Composio com 17 serviços):** use `connectors/<servico>` e `connectors/<servico>/mcp`. Carregue a referência correspondente em `references/connectors/`.

## Leitura sob demanda (`references/`) — Catálogo Completo das 6 Famílias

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
- `core/flags` (feature flags multi-tenant, kill switch, regras, rollout SHA-256, ponte `modules/billing`, `RequireFlag`, `Migrations() fs.FS` e `SQLStore`): [references/flags.md](references/flags.md)
- `core/i18n` (catálogos JSON via `embed.FS`, fallback de locale, pluralização `zero`/`one`/`other`, middleware HTTP e `FormatMoneyCents` em `int64`): [references/i18n.md](references/i18n.md)
- `core/id` (ULID monotônico, UUIDv7 RFC 9562 e `PrefixID` em stdlib pura com JSON e `database/sql`): [references/id.md](references/id.md)
- `core/markdown` (Frontmatter YAML, HTML anti-XSS + GFM, TOC, `PlainText`, `ReadingTime` e `ChunkByHeadings` para RAG): [references/markdown.md](references/markdown.md)
- `core/sharelinks` (links públicos assinados com escopo, senha, `MaxViews`, expiração, revogação, `AccessLog`, `RequireShareLink`, `Migrations() fs.FS` e `SQLStore`): [references/sharelinks.md](references/sharelinks.md)
- `core/slug` (slugs PT-BR/Unicode, ShortID, palavras reservadas, `SQLChecker` anti-SQLi e histórico 301): [references/slug.md](references/slug.md)
- `core/template` (motor Mustache em stdlib pura com dot-notation, seções/loops, partials, filtros, `ExtractVariables` e anti-XSS): [references/template.md](references/template.md)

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
- `runtime/ratelimit` (Token Bucket, Sliding Window, `PolicyResolver` por plano, headers RFC + 429, `IdempotencyMiddleware` e `TurnstileVerifier`): [references/ratelimit.md](references/ratelimit.md)
- `runtime/supervisor` (supervisor de serviços/workers com backoff, circuit breaker, panic recovery, shutdown reverso e `FileLock` cross-process): [references/supervisor.md](references/supervisor.md)

### `infra/`
- `infra/backup` (snapshots `.tar.gz`, SHA-256, AES-256-GCM, retenção GFS sobre `infra/storage`, `Verify` e `Restore` anti path traversal): [references/backup.md](references/backup.md)
- `infra/db` (+ `driver/cloudflare`, `driver/supabase`): [references/db.md](references/db.md)
- `infra/cache` (+ `store/cloudflare`): [references/cache.md](references/cache.md)
- `infra/csv` (`Import[T]`/`Export[T]` streaming, BOM UTF-8 e anti Formula Injection): [references/csv.md](references/csv.md)
- `infra/docker` (cliente Docker Engine + Swarm em stdlib pura via Unix Socket/HTTP, logs demux 8-bytes e `ScaleService`): [references/docker.md](references/docker.md)
- `infra/git` (automação Git segura, redação de tokens em URLs, worktrees e `FakeRunner`): [references/git.md](references/git.md)
- `infra/queue` (+ `store/sql`, `store/redis`, `store/rabbitmq`, `store/cloudflare`, `store/supabase`): [references/queue.md](references/queue.md)
- `infra/jobs` (dispatcher tipado, `Chain`, `Batch` sobre `infra/queue`): [references/jobs.md](references/jobs.md)
- `infra/mail` (+ drivers `resend`, `mailersend`, `ses` AWS SES v2): [references/mail.md](references/mail.md)
- `infra/media` (magic bytes, edição nativa de imagens em Go + `ffmpeg`/`ffprobe`/`magick` com `CheckDependencies()`): [references/media.md](references/media.md)
- `infra/notify` (+ `Store` SQL/in-app e drivers `mail`, `orkesio`, `discord`, `googlechat`): [references/notify.md](references/notify.md)
- `infra/pdf` (+ renderers `browserless`, `chromium`/Playwright/Puppeteer, `cloudflare`): [references/pdf.md](references/pdf.md)
- `infra/proxmox` (cliente REST Proxmox VE em stdlib pura: `PVEAPIToken` redigido, nós, `WaitTask`, QEMU/LXC, snapshots, `vzdump`, storages e firewall): [references/proxmox.md](references/proxmox.md)
- `infra/reports` (+ driver `renderer/cloudflare` para PDF/PNG via Cloudflare Browser Rendering): [references/reports.md](references/reports.md)
- `infra/scheduler` (cron de 5 campos, locks distribuídos, histórico SQL, `GetTaskStats`, `Pause`/`TriggerNow` e alertas): [references/scheduler.md](references/scheduler.md)
- `infra/search` (busca global `Ctrl+K`, BM25 PT-BR, prefix/autocomplete, fuzzy, highlight anti-XSS, facetas, ACL, `EventIndexer`, `SQLIndex` e `Migrations() fs.FS`): [references/search.md](references/search.md)
- `infra/storage` (+ drivers `local`, `cloudflare` R2, `supabase`): [references/storage.md](references/storage.md)
- `infra/sysservice` (instalador/gestor `systemd` Linux e `launchd` macOS com `DryRun` e `FakeRunner`): [references/sysservice.md](references/sysservice.md)
- `infra/tempdir` (diretórios temporários com limpeza em 4 camadas, `runtime.AddCleanup` no GC e Reaper pós-crash): [references/tempdir.md](references/tempdir.md)
- `infra/tools` (ferramentas CLI de servidor Linux: Whisper, LibreOffice, Pandoc, Ghostscript, Poppler, WebP/AVIF): [references/tools.md](references/tools.md)
- `infra/updater` (auto-update assinado de binários Go via GitHub Releases / Manifest, SHA-256 + Ed25519 e troca atômica com rollback): [references/updater.md](references/updater.md)
- `infra/workflow` (+ `store/cloudflare`, execução sequencial/paralela e compensação Saga): [references/workflow.md](references/workflow.md)

### `ai/`
- `ai` (+ provedores `openai`, `anthropic`, `gemini`, `ollama`, `openrouter`, `opencode`, `StructuredOutput[T]` e `Router` com fallback): [references/ai.md](references/ai.md) · [anthropic](references/ai-anthropic.md) · [gemini](references/ai-gemini.md) · [ollama](references/ai-ollama.md)
- `ai/agents` (runtime de agentes de IA com streaming SSE, `SQLSessionStore` + `Migrations()`, compactação de contexto, Budget Guard, multimídia, `RunHooks`, tools, MCP, `search_knowledge` e `UsageHook`): [references/ai-agents.md](references/ai-agents.md)
- `ai/approvals` (inbox HITL persistente multi-tenant, políticas com wildcards, payload editável, `runtime/events`, `ApprovalGate`, `Migrations() fs.FS` e `SQLStore`): [references/ai-approvals.md](references/ai-approvals.md)
- `ai/assistants` (`ScheduledAssistant`, `EventAssistant`, `AgentTeam` Supervisor + Maker-Checker + `HandoffSummary` e `ComplexityRouter`): [references/ai-assistants.md](references/ai-assistants.md)
- `ai/guardrails` (middleware `GuardedProvider` fail-closed sobre `ai.Provider`: redação/restauração de PII — CPF/CNPJ/Luhn/API keys, `InjectionGuard`, `OutputGuard` com auto-retry, `Pipeline` e `AuditHook`): [references/ai-guardrails.md](references/ai-guardrails.md)
- `ai/memory` (memória em 3 camadas multi-tenant: longo prazo por sujeito + LGPD `ForgetSubject`, episódica `RecordCorrection` + `BuildContextPrompt`, `LLMExtractor`, `Migrations() fs.FS` e `SQLStore`): [references/ai-memory.md](references/ai-memory.md)
- `ai/prompts` (templates versionados com publish/rollback, A/B determinístico `Experiment`, `Playbook`/`MatchPlaybooks`, `Persona` por canal + `ComposeSystemPrompt`, `Migrations() fs.FS` e `SQLStore`): [references/ai-prompts.md](references/ai-prompts.md)
- `ai/traces` (`PricingTable` em `int64` micro-cents, `TracedProvider` com TTFT, `ToolCallLog`, `GetUsageSummary`, `Migrations() fs.FS` e `SQLStore`): [references/ai-traces.md](references/ai-traces.md)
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
- `modules/companycontext` (perfil institucional, políticas, matriz "quem cuida de quê" `ResolveOwner`, respostas padrão, `BuildAgentContext`, `Migrations() fs.FS` e `SQLStore`): [references/modules/companycontext.md](references/modules/companycontext.md)
- `modules/crm` (empresas, pipelines/estágios com `RottenDays`, deals + `ConversationIDs` + passagem/clonagem entre pipelines, propostas HTML/PDF, atividades, timeline 360°, forecast/analytics, `Migrations() fs.FS` e `SQLStore`): [references/modules/crm.md](references/modules/crm.md)
- `modules/customfields` (campos personalizados polimórficos tipados, `GetPublicValues`, `FindEntityIDs`, JSON Schema, `Migrations() fs.FS` e `SQLStore`): [references/modules/customfields.md](references/modules/customfields.md)
- `modules/datatables` (`ModeStructured` + `ModeDocument` JSON, queries dot-notation, Merge Patch, `InferColumns`, `UpsertRow`, `Aggregate`, CSV, multi-banco, `Migrations() fs.FS` e `SQLStore`): [references/modules/datatables.md](references/modules/datatables.md)
- `modules/forms` (formulários multi-step, `ShowWhen`, honeypot, UTM, NPS/Quiz score, CSV, `Migrations() fs.FS` e `SQLStore`): [references/modules/forms.md](references/modules/forms.md)
- `modules/knowledge` (bases de conhecimento multi-tenant sobre `ai/filesearch/gemini` com permissões, SHA-256, citações, `QueryLog` + `UsageRecorder`, `Migrations() fs.FS` e `SQLStore`): [references/modules/knowledge.md](references/modules/knowledge.md)
- `modules/kanban` (quadros, Kanban de Deals com múltiplos pipelines, dono, valor, contato, `GetBoardSummary`): [references/modules/kanban.md](references/modules/kanban.md)
- `modules/pipeline`: [references/modules/pipeline.md](references/modules/pipeline.md)
- `modules/credits` (ledger de créditos, lotes FIFO, reservas e `MeteredDebit`): [references/modules/credits.md](references/modules/credits.md)
- `modules/licensing` (chaves seriais SHA-256, assentos e verificação offline Ed25519): [references/modules/licensing.md](references/modules/licensing.md)
- `modules/medialibrary` (biblioteca de mídias sobre `infra/storage`, `Owner` conta/usuário, *cascade delete*, cota de bytes, `Migrations() fs.FS` e `SQLStore`): [references/modules/medialibrary.md](references/modules/medialibrary.md)
- `modules/onboarding` (onboarding dinâmico ponderado por `RuleEvaluator` + Setup Wizard condicional com rascunho e `CompleteWizard` idempotente, `Migrations() fs.FS` e `SQLStore`): [references/modules/onboarding.md](references/modules/onboarding.md)
- `modules/shortlinks` (links curtos via `core/slug`, UTMs, expiração `410 Gone`, A/B + device targeting, QR Code SVG/PNG em stdlib pura, Link Tracking por contato vs anônimo, `Migrations() fs.FS` e `SQLStore`): [references/modules/shortlinks.md](references/modules/shortlinks.md)
- `modules/tickets` (helpdesk `TKT-00001`, SLA dinâmico por plano com pausa/escalonamento, visão pública vs notas internas, `AIResponder`, CSAT, métricas, `Migrations() fs.FS` e `SQLStore`): [references/modules/tickets.md](references/modules/tickets.md)
- `modules/trash` (lixeira universal polimórfica multi-tenant com snapshot JSON, retenção, `Restore`/`PurgeExpired` com callbacks, `Migrations() fs.FS` e `SQLStore`): [references/modules/trash.md](references/modules/trash.md)
- `modules/webinars` (eventos online e séries, redirecionamento por fase `pre`/`live`/`replay`/`expired`, inscrições + waitlist automática, CSV, `.ics`, lembretes, feedback, `Migrations() fs.FS` e `SQLStore`): [references/modules/webinars.md](references/modules/webinars.md)

### `connectors/` e ferramentas (32 conectores com `/mcp`)
- `connectors/asaas` (API v3 + MCP): [references/connectors/asaas.md](references/connectors/asaas.md)
- `connectors/stripe` (REST API v1 + Webhooks HMAC + MCP): [references/connectors/stripe.md](references/connectors/stripe.md)
- `connectors/orkesio` (API `*.orkesio.dev` + SSE + Webhooks + MCP): [references/connectors/orkesio.md](references/connectors/orkesio.md)
- `connectors/hotmart` (Developers API + OAuth 2.0 + Webhooks v2 + MCP): [references/connectors/hotmart.md](references/connectors/hotmart.md)
- `connectors/clickup` (APIs v2 e v3, 211 operações + MCP): [references/connectors/clickup.md](references/connectors/clickup.md)
- `connectors/chatwoot` (163 operações + MCP): [references/connectors/chatwoot.md](references/connectors/chatwoot.md)
- `connectors/mautic` (363 rotas + MCP): [references/connectors/mautic.md](references/connectors/mautic.md)
- `connectors/n8n` (227 operações + MCP): [references/connectors/n8n.md](references/connectors/n8n.md)
- `connectors/supabase` (Management API, 176 operações + MCP): [references/connectors/supabase.md](references/connectors/supabase.md)
- `connectors/brevo` (API v3, 326 operações + MCP): [references/connectors/brevo.md](references/connectors/brevo.md)
- `connectors/hubspot` (CRM essencial, 53 operações + MCP): [references/connectors/hubspot.md](references/connectors/hubspot.md)
- `connectors/todoist` (API v1, 126 operações + MCP): [references/connectors/todoist.md](references/connectors/todoist.md)
- `connectors/eduzz` (113 operações + MCP): [references/connectors/eduzz.md](references/connectors/eduzz.md)
- `connectors/herdr` (terminais, eventos e tela ao vivo + MCP): [references/connectors/herdr.md](references/connectors/herdr.md)
- `connectors/composio` (base v3.1 + 17 serviços + 18 módulos MCP: `discord`, `facebook`, `gmail`, `google-calendar`, `google-docs`, `google-drive`, `google-meet`, `google-sheets`, `google-tasks`, `instagram`, `linkedin`, `meta-ads`, `notion`, `slack`, `tiktok`, `youtube`, `zoom`): [references/connectors/composio.md](references/connectors/composio.md)
- CLI `gosdk` (`catalog`, `migrations`, `spec`, `scaffold`, `check`): [references/gosdk.md](references/gosdk.md)

## Arquitetura multi-módulo em 6 famílias

Cada pacote possui seu próprio `go.mod` com versionamento sincronizado (`<família>/<módulo>/vX.Y.Z`):

- `core/`: fundações sem acoplamento de transporte (`identity`, `tenant`, `vault`, `authz`, `config`, `spec`, `doctor`, `brand`, `scaffold`, `collections`, `flags`, `i18n`, `id`, `markdown`, `sharelinks`, `slug`, `template`).
- `runtime/`: superfícies de execução e rede (`mcp`, `cli`, `tui`, `server`, `router`, `api`, `webhooks`, `events`, `agentrun`, `openapi`, `proxy`, `ratelimit`, `supervisor`).
- `infra/`: persistência, filas, jobs, e-mail, notificações, mídia, PDF, backup, busca, automação e workflows (`backup`, `db`, `cache`, `csv`, `docker`, `git`, `queue`, `jobs`, `mail`, `media`, `notify`, `pdf`, `proxmox`, `reports`, `scheduler`, `search`, `storage`, `sysservice`, `tempdir`, `tools`, `updater`, `workflow` e seus drivers).
- `ai/`: camada de inteligência artificial, agentes, aprovações HITL, assistentes, guardrails, memória, prompts, traces, RAG e provedores (`ai`, `agents`, `approvals`, `assistants`, `guardrails`, `memory`, `prompts`, `traces`, `filesearch/gemini`, `media` e `provider/*`).
- `modules/`: blocos de domínio multi-tenant (`users`, `contacts`, `accounts`, `activitylog`, `billing`, `tags`, `timeline`, `calendar`, `chat`, `comments`, `companycontext`, `crm`, `customfields`, `datatables`, `forms`, `knowledge`, `kanban`, `pipeline`, `credits`, `licensing`, `medialibrary`, `onboarding`, `shortlinks`, `tickets`, `trash`, `webinars`).
- `connectors/`: integrações externas com clients em biblioteca padrão pura e submódulo `/mcp` separado.

## Uso nos alvos oficiais

- **Termfy Go:** combine `runtime/cli`, `runtime/tui`, `core/vault`, `core/identity`, `core/tenant` e `runtime/mcp` conforme o perfil do comando.
- **Full-Stack Go Starter Kit:** combine `core/identity`, `core/tenant`, `runtime/mcp`, `runtime/mcp/store/sqlite` e `runtime/server` para entregar `/api/v1`, OpenAPI, SPA embutido e `/mcp` no mesmo binário.
- **Laravel Go:** conecte `core/identity`, `core/tenant`, `core/authz`, `core/config`, `runtime/router` e `infra/jobs` em middlewares `net/http`, exporte migrations com `gosdk migrations export --format laravel` e exponha ferramentas via `runtime/mcp` e `runtime/server`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/<familia>/<modulo>
```

Para instalar esta skill no seu agente (Antigravity, Claude Code ou Codex):

```bash
npx skills add promovaweb/go-sdk
```
