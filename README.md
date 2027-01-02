<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/logo-light.svg" />
    <img src="assets/logo-light.svg" alt="Promovaweb Go SDK" width="320" />
  </picture>
</p>

<h3 align="center">Kit de Desenvolvimento em Go com Baterias Inclusas para Agentes</h3>

<p align="center">
  <img src="assets/mascot.png" alt="Mascote Go Gopher com óculos da Promovaweb" width="108" />
</p>

<p align="center">
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.27+" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/Licença-MIT-14E0C8?style=flat-square" alt="Licença MIT" /></a>
  <a href="COMECE-COM-AGENTE.md"><img src="https://img.shields.io/badge/Agentes-Antigravity%20%7C%20Claude%20%7C%20Codex-00161E?style=flat-square" alt="Compatível com Agentes" /></a>
  <a href="https://promovaweb.com/discord"><img src="https://img.shields.io/badge/Discord-Comunidade%20Promovaweb-5865F2?style=flat-square&logo=discord&logoColor=white" alt="Discord Promovaweb" /></a>
</p>

---

Construa **CLIs profissionais**, **interfaces de terminal (TUI)**, **servidores MCP seguros**, **APIs REST com OpenAPI** e **integrações com sistemas externos** em Go — sem reinventar autenticação, multi-tenancy, cofre de credenciais ou protocolos de IA a cada novo projeto.

O **Promovaweb Go SDK** reúne blocos independentes, testados 100% offline e prontos para você (ou o seu agente de IA) montar ferramentas e aplicações Go em produção muito mais rápido.

---

## Por que usar o Promovaweb Go SDK?

- **Baterias inclusas, zero peso morto:** cada capacidade vive em seu próprio módulo Go (`go.mod` independente). Precisa só de identidade e multi-tenancy? Puxa zero dependências externas. Precisa de um servidor MCP? Nunca puxa interface de terminal nem CLI junto.
- **Feito para trabalhar com agentes de IA:** acompanha uma única skill oficial (`skills/go-sdk`) com referências sob demanda compatível com **Antigravity (`agy`)**, **Claude Code** e **Codex** — sem poluir a lista de skills do seu agente.
- **Segurança pronta de fábrica:** multi-tenancy *fail-closed*, cofre cifrado AES-256-GCM com rotação de chave mestra, OAuth 2.1 completo, permissões em duas camadas e confirmação vinculada à prévia antes de ações sensíveis.
- **Um ecossistema, três formas de entregar:** funciona perfeitamente em ferramentas de terminal (**Termfy Go**), aplicações web (**Full-Stack Go**) e projetos em **Laravel Go**.
- **Confiável e previsível:** toda a suíte de testes roda 100% offline com detector de race conditions (`go test -race ./...`), sem depender de credenciais reais nem chamadas externas.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## O que já vem pronto

O repositório é organizado em **famílias claras de módulos independentes** (cada pacote possui seu próprio `go.mod` e `README.md`):

### [`core/`](core/README.md) — Fundação e Utilitários Puros

- **[Identity (`core/identity`)](core/identity/README.md)** — Usuários, serviços e agentes com papéis, escopos e propagação segura em `context.Context`. *(stdlib pura)*
- **[Tenant (`core/tenant`)](core/tenant/README.md)** — Isolamento multi-tenant *fail-closed* com validação estrita de ID e middleware `net/http`. *(stdlib pura)*
- **[Vault (`core/vault`)](core/vault/README.md)** — Cofre cifrado AES-256-GCM multiconta, rotação de chave mestra, redação em logs e `settings.toml`.
- **[Authz (`core/authz`)](core/authz/README.md)** — Permissões com wildcards, papéis multi-tenant, `Gate`, `Policy` e middlewares `net/http`.
- **[Config (`core/config`)](core/config/README.md)** — Configuração em camadas (defaults → `.env` → env → banco por tenant) com redação automática de `Secret`.
- **[Spec (`core/spec`)](core/spec/README.md)** — Parser, validador e gerador de índice para especificações Markdown + frontmatter YAML com progresso de checklists. *(stdlib pura)*
- **[Doctor (`core/doctor`)](core/doctor/README.md)** — Motor de diagnóstico de ambiente com checks paralelos (`EnvCheck`, `BinaryCheck`, `DirWritableCheck`, `HTTPCheck`) e relatórios JSON/Texto. *(stdlib pura)*
- **[Brand (`core/brand`)](core/brand/README.md)** — Tokens de marca, cálculo de luminância/contraste WCAG AA/AAA e exportação CSS `:root` e JSON. *(stdlib pura)*
- **[Scaffold (`core/scaffold`)](core/scaffold/README.md)** — Motor de templates sobre `fs.FS` com `DryRun`, helpers de casing e gravação atômica segura. *(stdlib pura)*
- **[Collections (`core/collections`)](core/collections/README.md)** — Estruturas de dados genéricas em Go: `Queue[T]`, `Stack[T]`, `List[T]`, `Deque[T]`, `PriorityQueue[T]`, `RingBuffer[T]` e `Set[T]`. *(stdlib pura)*
- **[Slug (`core/slug`)](core/slug/README.md)** — Slugs PT-BR/Unicode, códigos curtos (`ShortID`), palavras reservadas, unicidade (`SQLChecker`) e histórico 301. *(stdlib pura)*

### [`runtime/`](runtime/README.md) — Superfícies de Entrada e Saída

- **[MCP (`runtime/mcp`)](runtime/mcp/README.md)** + **[SQLite Store (`runtime/mcp/store/sqlite`)](runtime/mcp/store/sqlite/README.md)** — Servidor MCP (STDIO e Streamable HTTP) com OAuth 2.1, permissões em duas camadas, confirmações com prévia, Resources, Prompts, Completion, `Catalog()` e execução in-process.
- **[CLI (`runtime/cli`)](runtime/cli/README.md)** — Motor de CLIs com saída `--json`, descrição OpenCLI, documentação embutida `--skill`, autocomplete e exit codes padronizados.
- **[TUI (`runtime/tui`)](runtime/tui/README.md)** — Motor visual em Bubble Tea v2 com shell, componentes, overlays, tema e testes por frame.
- **[Server (`runtime/server`)](runtime/server/README.md)** — Servidor HTTP unificado com `/api/v1`, OpenAPI 3.1 automático, SPA embutida e endpoint `/mcp`.
- **[Router (`runtime/router`)](runtime/router/README.md)** — Roteador sobre `http.ServeMux` com grupos aninhados, `Resource`, rotas nomeadas e helpers JSON. *(stdlib pura)*
- **[API (`runtime/api`)](runtime/api/README.md)** — Cliente HTTP REST reutilizável com `Secret` redigido, `APIError`, `Page[T]` e retry seguro apenas em `GET`/`HEAD`. *(stdlib pura)*
- **[Webhooks (`runtime/webhooks`)](runtime/webhooks/README.md)** — Assinatura/verificação HMAC-SHA256 em tempo constante, proteção contra replay, deduplicação e `Dispatcher` outbound. *(stdlib pura)*
- **[Events (`runtime/events`)](runtime/events/README.md)** — Event Bus multi-tenant *fail-closed* com wildcards, replay e `SSEHandler` (`Last-Event-ID` + keepalive). *(stdlib pura)*
- **[AgentRun (`runtime/agentrun`)](runtime/agentrun/README.md)** — Executor de processos e agentes CLI com streaming stdout/stderr, `Timeout`/`IdleTimeout`, `RunParallel` e `FakeBackend`. *(stdlib pura)*
- **[OpenAPI (`runtime/openapi`)](runtime/openapi/README.md)** — Builder, parser e validador OpenAPI 3.1 com catálogo de operações e handler `/openapi.json` com ETag. *(stdlib pura)*
- **[Proxy (`runtime/proxy`)](runtime/proxy/README.md)** — Gateway/reverse proxy HTTP com bloqueio anti-SSRF, injeção de credenciais sem vazamento e auditoria. *(stdlib pura)*

### [`infra/`](infra/README.md) — Infraestrutura e Drivers Plugáveis

- **[DB (`infra/db`)](infra/db/README.md)** — Migrador SQL (`Migrator`), `WithTx`, `HealthCheck` e `TenantScope` *fail-closed* *(stdlib pura, zero CGO)*. Drivers: [Cloudflare D1](infra/db/driver/cloudflare/README.md) · [Supabase (Postgres + PostgREST API)](infra/db/driver/supabase/README.md).
- **[Cache (`infra/cache`)](infra/cache/README.md)** — `Store`, `MemoryStore` com TTL/LRU, `NamespacedStore` e `Remember[T]` *(stdlib pura)*. Driver: [Cloudflare Workers KV](infra/cache/store/cloudflare/README.md).
- **[CSV (`infra/csv`)](infra/csv/README.md)** — Streaming `Import[T]` e `Export[T]` com detecção de delimitador, BOM UTF-8 e proteção contra CSV Formula Injection. *(stdlib pura)*
- **[Queue (`infra/queue`)](infra/queue/README.md)** — Fila de jobs com agendamento (`RunAt`), dead-letter queue e `WorkerPool` *(stdlib pura)*. Drivers: [SQL (Postgres/SQLite/MySQL)](infra/queue/store/sql/README.md) · [Redis](infra/queue/store/redis/README.md) · [RabbitMQ](infra/queue/store/rabbitmq/README.md) · [Cloudflare Queues](infra/queue/store/cloudflare/README.md) · [Supabase Queues (`pgmq`)](infra/queue/store/supabase/README.md).
- **[Jobs (`infra/jobs`)](infra/jobs/README.md)** — `Dispatcher`, `Chain` e `Batch` (`Then`/`Catch`/`Finally`) sobre `infra/queue`.
- **[Mail (`infra/mail`)](infra/mail/README.md)** — E-mails transacionais com `Message`, `BuildMIME`, `TemplateRenderer`, `MemoryMailer` e `SMTPMailer` *(stdlib pura)*. Drivers: [Resend](infra/mail/driver/resend/README.md) · [MailerSend](infra/mail/driver/mailersend/README.md) · [AWS SES v2 (SigV4)](infra/mail/driver/ses/README.md).
- **[Media (`infra/media`)](infra/media/README.md)** — Validação por magic bytes, edição nativa de imagens em Go + corte de vídeo/áudio via `ffmpeg`/`ffprobe`/`magick` com `CheckDependencies()`. *(stdlib pura)*
- **[Notify (`infra/notify`)](infra/notify/README.md)** — Central de notificações multi-canal com `Store` SQL (`Migrations() fs.FS`) e sino in-app. Drivers: [Mail](infra/notify/driver/mail/README.md) · [Orkesio](infra/notify/driver/orkesio/README.md) · [Discord](infra/notify/driver/discord/README.md) · [Google Chat](infra/notify/driver/googlechat/README.md).
- **[PDF (`infra/pdf`)](infra/pdf/README.md)** — Motor programático de PDF (`Cover`, `Header`/`Footer`, `Columns`, `Table`, `Callout`) + layouts HTML/CSS *(stdlib pura)*. Renderers: [Browserless](infra/pdf/renderer/browserless/README.md) · [Chromium/Playwright/Puppeteer](infra/pdf/renderer/chromium/README.md) · [Cloudflare](infra/pdf/renderer/cloudflare/README.md).
- **[Reports (`infra/reports`)](infra/reports/README.md)** — Composição de relatórios HTML (`Composer`, `@page`, `Service`, `MemoryRenderer`) e renderização PDF/PNG *(stdlib pura)*. Driver: [Cloudflare Browser Rendering](infra/reports/renderer/cloudflare/README.md).
- **[Scheduler (`infra/scheduler`)](infra/scheduler/README.md)** — Agendador cron com locks distribuídos, histórico de execuções em banco (`SQLStore` + `Migrations() fs.FS`), `GetTaskStats`, `Pause`/`TriggerNow` e alertas `OnFailure`/`OnRecovery`. *(stdlib pura)*
- **[Storage (`infra/storage`)](infra/storage/README.md)** — Armazenamento multi-tenant (`Store`, `MemoryStore`, `TenantStore`). Drivers: [Local FS](infra/storage/driver/local/README.md) · [Cloudflare R2 (SigV4)](infra/storage/driver/cloudflare/README.md) · [Supabase Storage](infra/storage/driver/supabase/README.md).
- **[TempDir (`infra/tempdir`)](infra/tempdir/README.md)** — Diretórios temporários em disco com limpeza automática em 4 camadas (`Close`, contexto, `runtime.AddCleanup` no GC e `Sweep`/Reaper pós-crash). *(stdlib pura)*
- **[Tools (`infra/tools`)](infra/tools/README.md)** — Camada segura de ferramentas CLI de servidor Linux (`Whisper`, `LibreOffice`, `Pandoc`, `Ghostscript`, `Poppler`, `WebP`/`AVIF`) com `CheckAll` e `FakeRunner`. *(stdlib pura)*
- **[Workflow (`infra/workflow`)](infra/workflow/README.md)** — Workflows sequenciais e paralelos com compensação Saga (`Compensate`) e `StateStore` *(stdlib pura)*. Driver: [Cloudflare Workflows + KV](infra/workflow/store/cloudflare/README.md).

### [`ai/`](ai/README.md) — Inteligência Artificial e Provedores

- **[AI Core (`ai`)](ai/README.md)** — Contratos unificados `Provider`, `StreamProvider`, `Embedder`, `StructuredOutput[T]`, `Router` com fallback e `MockProvider` *(stdlib pura)*.
- **[AI Agents (`ai/agents`)](ai/agents/README.md)** — Runtime de agentes de IA com prompt, tools customizadas, servidores MCP (`runtime/mcp`), busca em base de conhecimento (`search_knowledge` + citações), permissões *fail-closed*, `UsageHook`, `MaxSteps` e memória de sessão.
- **Provedores:** [OpenAI (`ai/provider/openai`)](ai/provider/openai/README.md) · [Anthropic (`ai/provider/anthropic`)](ai/provider/anthropic/README.md) · [Gemini (`ai/provider/gemini`)](ai/provider/gemini/README.md) · [Ollama (`ai/provider/ollama`)](ai/provider/ollama/README.md) · [OpenRouter (`ai/provider/openrouter`)](ai/provider/openrouter/README.md) · [OpenCode (`ai/provider/opencode`)](ai/provider/opencode/README.md).
- **[Gemini File Search (`ai/filesearch/gemini`)](ai/filesearch/gemini/README.md)** — RAG/busca vetorial gerenciada no Gemini com persistência local de metadados em banco (`SQLMetadataStore`/`MemoryMetadataStore`), isolamento multi-tenant *fail-closed* e deduplicação SHA-256.
- **[AI Media (`ai/media`)](ai/media/README.md)** — Geração/edição/visão de imagens, transcrição de áudio com segmentos e síntese de voz (TTS) com `OpenAIClient` e `MockClient`.

### [`modules/`](modules/README.md) — Módulos de Domínio Multi-Tenant

Blocos multi-tenant *fail-closed* em biblioteca padrão pura sobre `core/identity` e `core/tenant`:

- **[Users (`modules/users`)](modules/users/README.md)** — Gestão de usuários, status, papéis e ponte direta para `identity.Actor`.
- **[Contacts (`modules/contacts`)](modules/contacts/README.md)** — Contatos multi-tenant com normalização, deduplicação por e-mail/telefone, `Merge` e import/export CSV nativo.
- **[Accounts (`modules/accounts`)](modules/accounts/README.md)** — Contas multi-tenant, membros, papéis por conta, proteção do último `owner` e convites com expiração.
- **[Activity Log (`modules/activitylog`)](modules/activitylog/README.md)** — Trilha de auditoria imutável com builder fluente, diff `Old`/`New` e captura automática de ator.
- **[Billing (`modules/billing`)](modules/billing/README.md)** — Assinaturas, compras avulsas, add-ons, sujeito polimórfico (`account`/`user`/misto), trial, Free Tier, cotas, `UsageLog`, faturas próprias + HTML para PDF, reembolsos, cupons e auditoria financeira. Gateways: [Asaas](modules/billing/gateway/asaas/README.md) · [Stripe](modules/billing/gateway/stripe/README.md).
- **[Tags (`modules/tags`)](modules/tags/README.md)** — Taxonomia com `Slugify` e associação polimórfica (`Attach`/`Detach`/`Sync`).
- **[Timeline (`modules/timeline`)](modules/timeline/README.md)** — Feed cronológico por entidade com pin, arquivamento e filtros.
- **[Calendar (`modules/calendar`)](modules/calendar/README.md)** — Múltiplas agendas, participantes, preço em centavos, link de reunião, blocos livres/ocupados, cálculo de slots disponíveis, recorrência e sync bidirecional com Google Agenda ([`modules/calendar/sync/google`](modules/calendar/sync/google/README.md)).
- **[Chat (`modules/chat`)](modules/chat/README.md)** — Suíte headless de chat e atendimento multi-tenant (WhatsApp, Instagram, Web standalone via `LocalProvider`) com handoff humano ↔ IA, reações, sentimento, resumos/compactação de histórico, SLA, CSAT, `Migrations() fs.FS`, `SQLStore` e sync com a Orkesio ([`modules/chat/provider/orkesio`](modules/chat/provider/orkesio/README.md)).
- **[Comments (`modules/comments`)](modules/comments/README.md)** — Comentários polimórficos com Markdown seguro anti-XSS, threads, menções, reações, anexos de mídia, `Migrations() fs.FS` e `SQLStore`.
- **[CRM (`modules/crm`)](modules/crm/README.md)** — CRM comercial completo com empresas, múltiplos pipelines (`RottenDays`), deals com conversas do chat, propostas HTML/PDF, atividades, timeline 360° customizável, forecast/analytics em `int64`, `Migrations() fs.FS` e `SQLStore`.
- **[Knowledge (`modules/knowledge`)](modules/knowledge/README.md)** — Bases de conhecimento multi-tenant sobre `ai/filesearch/gemini` com visibilidade/permissões, deduplicação SHA-256, citações, `QueryLog` + `UsageRecorder`, `Migrations() fs.FS` e `SQLStore`.
- **[Kanban (`modules/kanban`)](modules/kanban/README.md)** — Quadros e Kanban de Deals multi-tenant com múltiplos pipelines, dono, usuários associados, valor em centavos, contato associado, limite WIP, `FilterCards`, `GetBoardSummary` e `MarkWon`/`MarkLost`.
- **[Pipeline (`modules/pipeline`)](modules/pipeline/README.md)** — Funis com estágios, probabilidades, histórico de transições e resumo ponderado em centavos.
- **[Credits (`modules/credits`)](modules/credits/README.md)** — Ledger de créditos e consumo por tenant com lotes FIFO, `Reserve`/`Commit`/`Release`, `RateTable` e `MeteredDebit`.
- **[Licensing (`modules/licensing`)](modules/licensing/README.md)** — Chaves seriais com checksum SHA-256, ativação de assentos e verificação offline com Ed25519.
- **[Media Library (`modules/medialibrary`)](modules/medialibrary/README.md)** — Biblioteca de mídias sobre `infra/storage` (Local/R2/Supabase) com `Owner` (`account`/`user`), exclusão em cadeia, cota de bytes (`modules/billing`), `Migrations() fs.FS` e `SQLStore`.
- **[Tickets (`modules/tickets`)](modules/tickets/README.md)** — Helpdesk e suporte (`TKT-00001`) com SLA dinâmico por plano (`modules/billing`), pausa em `waiting_customer`, visão pública vs notas internas, primeira resposta via IA, CSAT, métricas, `Migrations() fs.FS` e `SQLStore`.
- **[Webinars (`modules/webinars`)](modules/webinars/README.md)** — Eventos online e séries de webinars com redirecionamento por fase (`pre`/`live`/`replay`/`expired`), inscrições + waitlist automática, CSV, `.ics`, lembretes, feedback, `Migrations() fs.FS` e `SQLStore`.

### [`connectors/`](connectors/README.md) — Integrações Externas e Servidores MCP (32/32 com `/mcp`)

- **14 conectores diretos (100% com servidor MCP nativo):** [Asaas](connectors/asaas/README.md) ([MCP](connectors/asaas/mcp/README.md)) · [Stripe](connectors/stripe/README.md) ([MCP](connectors/stripe/mcp/README.md)) · [Orkesio](connectors/orkesio/README.md) ([MCP](connectors/orkesio/mcp/README.md)) · [Hotmart](connectors/hotmart/README.md) ([MCP](connectors/hotmart/mcp/README.md)) · [ClickUp](connectors/clickup/README.md) ([MCP](connectors/clickup/mcp/README.md)) · [Chatwoot](connectors/chatwoot/README.md) ([MCP](connectors/chatwoot/mcp/README.md)) · [Mautic](connectors/mautic/README.md) ([MCP](connectors/mautic/mcp/README.md)) · [n8n](connectors/n8n/README.md) ([MCP](connectors/n8n/mcp/README.md)) · [Supabase](connectors/supabase/README.md) ([MCP](connectors/supabase/mcp/README.md)) · [Brevo](connectors/brevo/README.md) ([MCP](connectors/brevo/mcp/README.md)) · [HubSpot](connectors/hubspot/README.md) ([MCP](connectors/hubspot/mcp/README.md)) · [Todoist](connectors/todoist/README.md) ([MCP](connectors/todoist/mcp/README.md)) · [Eduzz](connectors/eduzz/README.md) ([MCP](connectors/eduzz/mcp/README.md)) · [Herdr Core](connectors/herdr/README.md) ([MCP](connectors/herdr/mcp/README.md))
- **Suíte Composio (base + 17 serviços com `/mcp`):** [Composio](connectors/composio/README.md) · [Discord](connectors/composio/discord/README.md) · [Facebook](connectors/composio/facebook/README.md) · [Gmail](connectors/composio/gmail/README.md) · [Google Calendar](connectors/composio/google-calendar/README.md) · [Google Docs](connectors/composio/google-docs/README.md) · [Google Drive](connectors/composio/google-drive/README.md) · [Google Meet](connectors/composio/google-meet/README.md) · [Google Sheets](connectors/composio/google-sheets/README.md) · [Google Tasks](connectors/composio/google-tasks/README.md) · [Instagram](connectors/composio/instagram/README.md) · [LinkedIn](connectors/composio/linkedin/README.md) · [Meta Ads](connectors/composio/meta-ads/README.md) · [Notion](connectors/composio/notion/README.md) · [Slack](connectors/composio/slack/README.md) · [TikTok](connectors/composio/tiktok/README.md) · [YouTube](connectors/composio/youtube/README.md) · [Zoom](connectors/composio/zoom/README.md)

### Ferramentas e exemplos

- **[CLI `gosdk` (`cmd/gosdk`)](cmd/gosdk/README.md)** — Catálogo de módulos (`catalog`), validação de isolamento e READMEs (`check`), scaffold (`scaffold`) e gestão de specs (`spec`). *(stdlib pura)*
- **[Exemplos práticos (`examples`)](examples/README.md)** — Servidor `super-mcp` multi-connector e API `http-tenant` fail-closed, 100% testados offline.

👉 **[Documentação completa (`docs/`)](docs/README.md)** · **[Catálogo de Connectors (`docs/connectors.md`)](docs/connectors.md)** · **[Exemplos (`examples/`)](examples/README.md)** · **[`llms.txt`](llms.txt)** · **[`catalog.json`](catalog.json)**

---

## Comece em 1 minuto com seu agente de IA

Você não precisa decorar pacotes nem configurar boilerplate na mão. O repositório foi projetado para descoberta agêntica nativa com três pontos de entrada complementares:

1. **Instale a skill oficial** no seu agente (**Antigravity**, **Claude Code**, **Codex**, **OpenCode** ou **Muse**):

```bash
npx skills add promovaweb/go-sdk
```

2. **Índice para agentes (`llms.txt`) e catálogo estruturado (`catalog.json`)** — legíveis localmente ou direto do GitHub:
   - **[`llms.txt`](llms.txt)** ([raw GitHub](https://raw.githubusercontent.com/promovaweb/go-sdk/main/llms.txt)) — mapa de intenções rápido (*"o que usar para cada problema"*) e índice completo dos **157 módulos Go** nas 6 famílias.
   - **[`catalog.json`](catalog.json)** ([raw GitHub](https://raw.githubusercontent.com/promovaweb/go-sdk/main/catalog.json)) — catálogo JSON com `import_path`, família, resumo, `has_mcp`, `has_migrations` e caminhos de `README.md`, `docs/modules/` e `skills/go-sdk/references/`.

3. **Prompt pronto para copiar e colar no seu agente** (ensina o agente a explorar o repositório e o SDK inteiro antes de escrever código):

```text
Vamos usar o Promovaweb Go SDK (https://github.com/promovaweb/go-sdk) neste projeto.

Antes de propor arquitetura ou escrever qualquer código:
1. Leia o mapa completo em https://raw.githubusercontent.com/promovaweb/go-sdk/main/llms.txt e consulte o catálogo estruturado em https://raw.githubusercontent.com/promovaweb/go-sdk/main/catalog.json para descobrir todos os módulos disponíveis nas 6 famílias (core, runtime, infra, ai, modules e connectors).
2. Identifique quais módulos do SDK resolvem o meu objetivo (evitando reinventar multi-tenancy, autenticação/authz, billing, chat, CRM, tickets, webhooks, PDF, filas, storage, conectores ou servidores MCP).
3. Para cada módulo escolhido, leia o README.md da pasta do módulo e o guia em docs/modules/<modulo>.md (ou a referência em skills/go-sdk/references/) para usar as assinaturas exatas.
4. Instale apenas os módulos necessários via `go get github.com/promovaweb/go-sdk/<familia>/<modulo>`. Se algum módulo tiver `has_migrations: true`, reutilize `Migrations() fs.FS` com `infra/db.Migrator` ou exporte as migrations com `gosdk migrations export --modules <lista> --format <sql|laravel>`.
5. Mantenha multi-tenancy fail-closed (`core/tenant`), valores monetários em `int64` centavos e valide com testes offline (`go test -race ./...`).

Agora me mostre quais módulos do Promovaweb Go SDK fazem sentido para o seguinte objetivo e proponha o plano de implementação:
[DESCREVA AQUI O QUE VOCÊ QUER CONSTRUIR]
```

Quer mais exemplos de prompts prontos (Billing, Chat + Orkesio, CRM, Tickets + SLA + IA, Webinars, PDF e Super-MCP)?

👉 **[Leia o Guia Completo: Comece com seu Agente (`COMECE-COM-AGENTE.md`)](COMECE-COM-AGENTE.md)**

---

## Instalação manual (Go 1.27+)

Instale apenas os blocos que o seu projeto precisa:

```bash
go get github.com/promovaweb/go-sdk/core/identity
go get github.com/promovaweb/go-sdk/core/tenant
go get github.com/promovaweb/go-sdk/core/vault
go get github.com/promovaweb/go-sdk/runtime/mcp
go get github.com/promovaweb/go-sdk/runtime/cli
go get github.com/promovaweb/go-sdk/runtime/tui
go get github.com/promovaweb/go-sdk/runtime/server
```

---

## Comunidade e Colaboração

- **Comunidade Promovaweb:** tire dúvidas, compartilhe o que construiu e acompanhe as novidades no [Discord da Promovaweb](https://promovaweb.com/discord).
- **Formações e Planos:** conheça os programas e ecossistema completo em [promovaweb.com/planos](https://promovaweb.com/planos).
- **Relatar bugs ou sugerir melhorias:** a colaboração externa acontece exclusivamente via **Issues**. Veja detalhes em [CONTRIBUTING.md](CONTRIBUTING.md).

## Licença

Distribuído sob a licença [MIT](LICENSE). Copyright (c) 2027 Promovaweb.

