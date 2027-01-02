# Changelog

Todas as mudanças relevantes deste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/),
e este projeto adere ao [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [Unreleased]

## [0.42.0] - 2027-01-02

### Added
- **6 novos módulos Go (total: 188 módulos sincronizados, 100% com `API.md` AST e `api-catalog.json` atualizado):**
  - `ai/assistants/v0.42.0` (Spec 0088): `ScheduledAssistant` (cron + deduplicação *alert-only-on-change* + `infra/notify`), `EventAssistant` (`runtime/events.Bus`), `AgentTeam` (Supervisor paralelo + Maker-Checker + `HandoffSummary`) e `ComplexityRouter` (`TierFast` vs `TierStrong`).
  - `infra/search/v0.42.0` (Spec 0102): busca global unificada `Ctrl+K` com BM25 PT-BR, prefix/autocomplete, fuzzy Levenshtein ≤ 1, highlight anti-XSS, facetas, ACL (`AllowedRoles` + `AccessFilter`), `EventIndexer`, `SQLIndex` e `Migrations() fs.FS`.
  - `modules/customfields/v0.42.0` (Spec 0092): campos personalizados polimórficos tipados (15 tipos incluindo `money_cents` `int64`), `GetPublicValues`, `FindEntityIDs` (`AND`/`OR`), `ExportJSONSchema`, `SQLStore` e `Migrations() fs.FS`.
  - `modules/datatables/v0.42.0` (Spec 0093): tabelas dinâmicas e coleções JSON em tempo real (`ModeStructured` + `ModeDocument`), queries *dot-notation*, JSON Merge Patch (RFC 7396), `InferColumns`, `UpsertRow`, `Aggregate` + `GroupBy`, CSV anti Formula Injection, multi-banco `WithDialect`, `SQLStore` e `Migrations() fs.FS`.
  - `modules/forms/v0.42.0` (Spec 0101): formulários multi-step, lógica condicional `ShowWhen`, honeypot anti-spam, UTM, cálculo oficial de NPS e quiz score, `ExportSubmissionsCSV`, `SQLStore` e `Migrations() fs.FS`.
  - `modules/onboarding/v0.42.0` (Spec 0103): onboarding dinâmico ponderado por `Weight` e `RuleEvaluator` em tempo real + motor de Setup Wizard passo a passo com ramificação condicional, rascunho persistente e `CompleteWizard` idempotente, `SQLStore` e `Migrations() fs.FS`.

## [0.41.0] - 2027-01-02

### Added
- **14 novos módulos Go (total: 182 módulos sincronizados, 100% com `API.md` AST e `api-catalog.json` atualizado):**
  - `core/i18n/v0.41.0` (Spec 0114): catálogos JSON via `embed.FS`, fallback de locale, pluralização `zero`/`one`/`other`, middleware HTTP `Accept-Language` e `FormatMoneyCents` em `int64`.
  - `core/sharelinks/v0.41.0` (Spec 0111): links públicos assinados com escopo, senha, `MaxViews`, expiração, revogação, `AccessLog`, middleware `RequireShareLink`, `SQLStore` e `Migrations() fs.FS`.
  - `core/template/v0.41.0` (Spec 0119): motor Mustache em stdlib pura com *dot-notation*, seções/loops/invertidas, partials com guarda de ciclo, filtros (`money_brl`, `date_br`, `truncate`, `upper`, `lower`, `default`), `ExtractVariables` e anti-XSS.
  - `runtime/ratelimit/v0.41.0` (Spec 0099): Token Bucket, Sliding Window, `PolicyResolver` dinâmico por plano, headers RFC + 429, `IdempotencyMiddleware` e `TurnstileVerifier`.
  - `runtime/supervisor/v0.41.0` (Spec 0109): supervisor de serviços/workers com backoff exponencial, *circuit breaker*, recuperação de `panic`, *graceful shutdown* reverso e `FileLock` cross-process.
  - `infra/backup/v0.41.0` (Spec 0104): snapshots `.tar.gz` com manifesto SHA-256, criptografia AES-256-GCM, retenção GFS sobre `infra/storage`, `Verify` e `Restore` anti *path traversal*.
  - `infra/docker/v0.41.0` (Spec 0116): cliente Docker Engine e Docker Swarm em stdlib pura via Unix Socket/HTTP, logs streaming demux 8-bytes, imagens, redes, volumes e `ScaleService`.
  - `infra/git/v0.41.0` (Spec 0115): automação Git segura via `os/exec` direto, redação de tokens em URLs, validação anti *flag injection*, worktrees e `FakeRunner`.
  - `infra/proxmox/v0.41.0` (Spec 0117): cliente REST da API do Proxmox VE em stdlib pura com `PVEAPIToken` redigido, nós, `WaitTask`, VMs QEMU, LXC, snapshots, `vzdump`, storages e firewall.
  - `infra/sysservice/v0.41.0` (Spec 0106): instalador e gestor de serviço `systemd` (Linux) e `launchd` (macOS) com `DryRun` e `FakeRunner`.
  - `infra/updater/v0.41.0` (Spec 0105): auto-update assinado de binários Go via GitHub Releases / Manifest com verificação SHA-256 + Ed25519 e troca atômica com rollback.
  - `modules/companycontext/v0.41.0` (Spec 0112): perfil institucional, políticas, matriz "quem cuida de quê" (`ResolveOwner`), respostas padrão, `BuildAgentContext`, `SQLStore` e `Migrations() fs.FS`.
  - `modules/shortlinks/v0.41.0` (Spec 0120): links curtos via `core/slug`, domínios, UTMs, `StartsAt`/`ExpiresAt` (`410 Gone`)/`MaxClicks`/senha, A/B + device targeting, QR Code SVG/PNG em stdlib pura, Link Tracking por contato vs anônimo (`IssueContactLink`/`ListContactClicks`), `SQLStore` e `Migrations() fs.FS`.
  - `modules/trash/v0.41.0` (Spec 0108): lixeira universal polimórfica multi-tenant com snapshot JSON, retenção, `Restore`/`PurgeExpired` com callbacks, `runtime/events`, `SQLStore` e `Migrations() fs.FS`.

## [0.40.0] - 2027-01-02

### Added
- **Gerador AST de Referência Completa de API (Spec 0122 — `cmd/gosdk/v0.40.0`):**
  - `gosdk apidoc --write`: analisa 100% da AST Go (`go/parser`, `go/ast`, `go/doc`) e gera `API.md` em **100% dos 168 módulos** com todos os pacotes, constantes, variáveis/erros, funções, tipos, campos com struct tags, construtores e métodos com parâmetros e retornos exatos.
  - `api-catalog.json`: catálogo JSON 100% completo na raiz com toda a assinatura AST do SDK; `catalog.json` enriquecido com `api_doc_path` e contadores; `llms.txt` atualizado; trava permanente no `gosdk check`.
- **5 novos módulos Go (total: 168 módulos sincronizados):**
  - `ai/traces/v0.40.0` (Spec 0086): `PricingTable` em `int64` micro-cents, `TracedProvider` (chat/stream com TTFT), `ToolCallLog`, `GetUsageSummary` (média/P95/agrupamentos), `SQLStore` e `Migrations() fs.FS`.
  - `ai/approvals/v0.40.0` (Spec 0087): inbox HITL persistente multi-tenant, políticas com wildcards (`PolicyAutoApprove`, `PolicyRequireApproval`, `PolicyDeny`), payload editável (`EditedArguments`), `runtime/events`, `ApprovalGate`, `SQLStore` e `Migrations() fs.FS`.
  - `core/flags/v0.40.0` (Spec 0100): feature flags multi-tenant, kill switch, regras de segmentação, rollout determinístico SHA-256, ponte `WithEntitlementChecker`, middleware `RequireFlag`, `EvaluateAll`, `SQLStore` e `Migrations() fs.FS`.
  - `core/id/v0.40.0` (Spec 0107): ULID monotônico Crockford Base32, UUIDv7 (RFC 9562) e `PrefixID` (`<prefix>_<ulid>`) em stdlib pura com JSON + `database/sql`.
  - `core/markdown/v0.40.0` (Spec 0118): processador Markdown em stdlib pura com Frontmatter YAML, HTML anti-XSS + tabelas GFM + task lists, `ExtractTOC`, `ExtractLinks`, `ExtractCodeBlocks`, `PlainText`, `ReadingTime` e `ChunkByHeadings` para RAG.

## [0.39.0] - 2027-01-02

### Added
- **`ai/prompts/v0.39.0` (Spec 0085 — Prompts Versionados, Playbooks e Personas por Canal, 163 módulos Go):**
  - **Templates Versionados & A/B Testing:** `PromptTemplate`, `PromptVersion` imutável (`draft`, `published`, `archived`), `PublishVersion`, `RollbackVersion`, validação de variáveis obrigatórias/opcionais e `Experiment` com seleção determinística por `subjectKey`.
  - **Playbooks / SOPs sob Demanda:** `Playbook` com `Triggers`, `Steps` ordenados, `EscalationRules` e `MatchPlaybooks(ctx, intent, tags, limit)`.
  - **Personas por Canal & Composição:** `Persona` com `ChannelRules` (`whatsapp`, `email`, `ticket`, `web`, `discord`) e `ComposeSystemPrompt`.
  - **Persistência SQL + `Migrations() fs.FS`:** `MemoryStore` thread-safe, `SQLStore` sobre `*sql.DB` (zero CGO, `?` e `$1`) e `migrations/0001_create_prompts_tables.sql` (24 módulos com migrations SQL no SDK).

## [0.38.0] - 2027-01-02

### Added
- **`ai/guardrails/v0.38.0` (Spec 0084 — Guardrails e Segurança de IA, 162 módulos Go, stdlib pura + `ai`):**
  - **Redação e Restauração de PII (`PIIRedactor`):** detectores nativos com validação real para CPF (mod 11), CNPJ (mod 11), e-mail, telefone BR/E.164, cartão de crédito (Luhn) e chaves/tokens de API, com placeholders determinísticos (`[CPF_1]`, `[EMAIL_1]`) e `RestoreOnOutput` opcional.
  - **Anti-Injection (`InjectionGuard`):** detecção determinística PT-BR/EN de override de instruções, exfiltração de prompt e delimitadores maliciosos + `ClassifierFunc` opcional, com ações `ActionBlock`, `ActionSanitize` e `ActionWarn`.
  - **Validação de Saída e Auto-Retry (`OutputGuard`):** `ForbiddenTerms`, `BlockSystemPromptLeak`, `MaxOutputChars`, `RequireJSON`, `CustomValidator` e `MaxRetries` automático.
  - **Pipeline Composto & `GuardedProvider`:** middleware *fail-closed* implementando `ai.Provider` com `InputRule`, `OutputRule`, `GuardReport` e `AuditHook`.

## [0.37.0] - 2027-01-02

### Added
- **`ai/memory/v0.37.0` (Spec 0083 — Memória em 3 Camadas para Agentes, 161 módulos Go):**
  - **Memória de Longo Prazo por Sujeito (`Subject`: `user`, `contact`, `company`, `account`, `agent`):** `Remember` (com upsert por `Key`), `Recall` (filtros por sujeito, tipos, tags, busca textual e ordenação por relevância/recência), `Update`, `Forget`, `ForgetSubject` (direito ao esquecimento LGPD) e `PruneExpired`.
  - **Memória Episódica / Correções:** `RecordCorrection`, `ListCorrections` e `BuildContextPrompt` pronto para injeção no system prompt do `ai/agents`.
  - **Extrator Automático Plugável:** interface `Extractor`, `LLMExtractor` sobre `ai.Provider` + `ai.StructuredOutput` e `ExtractFromSession`.
  - **Persistência SQL + `Migrations() fs.FS`:** `MemoryStore` thread-safe em RAM, `SQLStore` (`*sql.DB`, zero CGO, `?` e `$1`) e `migrations/0001_create_memory_tables.sql` (23 módulos com migrations SQL no SDK).

## [0.36.0] - 2027-01-02

### Added
- **`ai/agents/v0.36.0` (Spec 0082 — Motor de Agentes v2, 100% retrocompatível):**
  - **Streaming em tempo real (`RunStream`) + `runtime/events` SSE:** eventos `thinking`, `tool_call`, `tool_result`, `delta`, `handoff`, `done`, `error` com `WithEventBus`.
  - **Persistência SQL + `Migrations() fs.FS`:** `SQLSessionStore` (`*sql.DB`, zero CGO, `?` e `$1`) e `migrations/0001_create_agents_tables.sql` (22 módulos com migrations SQL no SDK).
  - **Compactação automática de contexto:** `ContextCompactor`, `SummaryCompactor`, `EstimateTokens` e `WithContextCompaction`.
  - **Budget Guard:** `MaxCostMicroCents`, `MaxTokens`, `ErrBudgetExceeded` e `BudgetChecker` plugável em `modules/billing`/`credits`.
  - **Pré-processamento multimodal:** `InputAttachment` (`image`, `audio`, `pdf`, `file`), `AttachmentProcessor` e `WithAttachmentProcessor`.
  - **Lifecycle Hooks:** `RunHooks` (`BeforeModel`, `AfterModel`, `BeforeTool`, `AfterTool`, `OnError`) e `WithRunHooks`.

## [0.35.0] - 2027-01-02

### Added
- **Novos Provedores Diretos de IA (Spec 0081 — 160 módulos Go, stdlib pura, retry exponencial com `Retry-After` e redação automática de chaves):**
  - `ai/provider/anthropic/v0.35.0`: Anthropic Messages API (Claude), `Chat`, `Stream` SSE, tool calling, `WithPromptCaching` (`cache_control: ephemeral`) e `WithThinkingBudget` (*extended thinking*).
  - `ai/provider/gemini/v0.35.0`: Google Gemini API, `Chat`, `Stream` SSE, `Embed` (`ai.Embedder`), entrada multimodal (texto, imagem, áudio), `JSONSchema`/`StructuredOutput[T]` e `WithCachedContent`.
  - `ai/provider/ollama/v0.35.0`: Ollama API (`/api/chat`, `/api/embed`, streaming NDJSON, tool calling e `BaseURL`/`APIKey` configuráveis para modelos self-hosted na VPS StayCloud).

## [0.34.1] - 2027-01-02

### Documentation
- Passada final de documentação em todos os módulos restantes de `infra/`, `ai/`, `runtime/`, `core/`, `examples/` e `modules/billing/gateway/`: **100% dos 157 módulos Go** do SDK agora possuem `README.md` completo com 200+ linhas em PT-BR, bloco de Apoio preservado após a primeira seção, exemplos reais de código, referência da API e comandos de teste offline.

## [0.34.0] - 2027-01-02

### Added
- **Descoberta Agêntica Total** (Spec 0076):
  - `llms.txt` na raiz do repositório seguindo o padrão [llmstxt.org](https://llmstxt.org/), com mapa de intenções rápido e links diretos GitHub (`blob/main` e `raw.githubusercontent.com`) para todos os **157 módulos Go** nas 6 famílias.
  - `catalog.json` na raiz gerado automaticamente por `gosdk catalog --write` com metadados estruturados de todos os 157 módulos (`import_path`, `family`, `summary`, `has_mcp`, `has_migrations`, `readme_path`, `doc_path`, `skill_ref_path`, `github_url`, `raw_readme_url`).
  - Novo subcomando `gosdk llms [--root <dir>] [--write] [--out <file>]` e travas permanentes de CI em `gosdk check` garantindo 100% de cobertura em `catalog.json`, `llms.txt` e `skills/go-sdk/SKILL.md`.
  - Roteador agêntico completo em `skills/go-sdk/SKILL.md` (mapa de decisão rápida por problema + descoberta local e GitHub) e novos prompts práticos em `COMECE-COM-AGENTE.md`.

## [0.33.0] - 2027-01-02

### Added
- **Migrations SQL (`Migrations() fs.FS`) e `SQLStore` (`*sql.DB`, zero CGO, `?`/`$1`) em 100% dos módulos de domínio (`modules/*`)** (Spec 0075): adicionados a `modules/users`, `modules/accounts`, `modules/contacts`, `modules/activitylog`, `modules/tags`, `modules/timeline`, `modules/calendar`, `modules/kanban`, `modules/pipeline`, `modules/credits`, `modules/licensing` e `modules/billing` (somando **21 módulos** com migrations SQL embutidas no SDK).
- **`cmd/gosdk/v0.33.0`**: novos subcomandos `gosdk migrations list [--json]` e `gosdk migrations export --modules <lista|all> --format <sql|laravel> --out <dir>` gerando migrations SQL ordenadas ou migrations nativas do Laravel (`YYYY_MM_DD_HHMMSS_create_gosdk_<modulo>_tables.php` com `up()` via `DB::unprepared` e `down()` com `DROP TABLE IF EXISTS` em ordem reversa).

### Documentation
- Expansão completa e aprofundada da documentação em PT-BR em todos os módulos do SDK: **100+ `README.md`** internos (incluindo todos os 32 servidores MCP e módulos de domínio), **80+ guias em `docs/modules/*.md`**, **`docs/connectors.md`** (32/32 MCP) e **60 referências em `skills/go-sdk/references/`** (6.875 linhas com exemplos reais e links GitHub).

## [0.32.0] - 2027-01-02

### Added
- `modules/chat/v0.32.0` (Spec 0073): evolução completa para suíte de atendimento multi-tenant com `SQLStore` + `Migrations() fs.FS`, `LocalProvider` para chat web standalone, handoff humano ↔ IA (`AssignmentRecord`, `Transfer`, `HandoffToHuman`, `HandoffToAI`, `Watchers`), reações, edição/exclusão suave, busca, `Analyzer` (sentimento, resumos e `CompactHistory`), SLA, `AutoAssign` (`round_robin`/`least_load`), respostas rápidas (`/atalho`), horário de expediente, CSAT e `GetMetrics`.
- `modules/webinars/v0.32.0` (Spec 0074): eventos online e séries com apresentadores, `ResolveRedirect` + `RedirectHandler` (fases `pre`/`live`/`replay`/`expired`), inscrições + lista de espera com promoção automática, exportação CSV (`infra/csv`) e `.ics` (RFC 5545), lembretes, feedback, estatísticas, `Migrations() fs.FS` e `SQLStore`.
- `modules/tickets/v0.32.0` (Spec 0077): helpdesk e suporte (`TKT-00001`) com SLA dinâmico por plano (`SLAResolver` integrável ao `modules/billing`, pausa em `waiting_customer`, `warning`/`breached`, `Escalate`), `PublicView` ocultando notas e metadados internos, `AIResponder`, CSAT, métricas, `Migrations() fs.FS` e `SQLStore`.
- `modules/knowledge/v0.32.0` (Spec 0078): bases de conhecimento multi-tenant sobre `ai/filesearch/gemini` (`GeminiBackend` + `MemoryBackend`) com visibilidade/permissões (`core/authz`), deduplicação SHA-256, citações, `QueryLog` + `UsageRecorder`, `Migrations() fs.FS` e `SQLStore`.
- `ai/agents/v0.32.0` (Spec 0079): runtime de agentes de IA conectando `ai`, servidores MCP (`runtime/mcp` via `Catalog()`/`CallTool()`), busca automática em base de conhecimento (`search_knowledge` + citações), `AllowedTools`, `PermissionChecker` *fail-closed*, `UsageHook`, `MaxSteps` e memória de sessão multi-tenant.
- `modules/crm/v0.32.0` (Spec 0080): suíte completa de CRM comercial com empresas, múltiplos pipelines e estágios (`RottenDays`), deals com `ConversationIDs` e `MoveToPipeline`/`CloneToPipeline`, propostas/orçamentos (`PROP-AAAA-00001` + `RenderProposalHTML` para `infra/pdf`), atividades, timeline 360° customizável, forecast/analytics em `int64`, `Migrations() fs.FS` e `SQLStore`.

## [0.31.0] - 2027-01-02

### Added
- `infra/scheduler/v0.31.0` (Spec 0067): histórico de execuções persistível (`ExecutionStore`, `MemoryExecutionStore`, `SQLExecutionStore`, `Migrations() fs.FS`), `ListTasks`, `ListRuns`, `GetTaskStats`, `PauseTask`/`ResumeTask`, `TriggerNow`, retries com backoff e alertas `OnFailure`/`OnRecovery`.
- `infra/notify/v0.31.0` + 4 drivers (Spec 0067): `NotificationStore` (`MemoryStore` + `SQLStore` + `Migrations() fs.FS`), sino in-app (`ReadAt`, `MarkRead`, `MarkAllRead`, `UnreadCount`), severidades e drivers isolados `infra/notify/driver/{mail,orkesio,discord,googlechat}`.
- `infra/pdf/v0.31.0` + 3 renderers (Spec 0068): motor programático de PDF (`Cover`, `Header`/`Footer`, `Section`, `Columns`, `Table`, `Image`, `Callout`, `PageBreak`) + layouts HTML/CSS e drivers `infra/pdf/renderer/{browserless,chromium,cloudflare}`.
- `modules/medialibrary/v0.31.0` (Spec 0070): biblioteca de mídias e gestão de cota de armazenamento em `int64` bytes sobre `infra/storage`, `Owner` polimórfico (`account`/`user`), associações em cadeia (`DeleteByTarget`), variantes, `QuotaChecker` para `modules/billing`, `Migrations() fs.FS` e `SQLStore`.

## [0.30.0] - 2027-01-02

### Added
- `modules/comments/v0.30.0` (Spec 0065): comentários polimórficos multi-tenant *fail-closed* com Markdown seguro anti-XSS em stdlib pura, extração de `@menções`, threads (`ParentID`/`RootID`/`ReplyCount`), reações, `EditHistory`, anexos de mídia (`AttachmentUploader`), `Migrations() fs.FS` (`embed.FS` Postgres/SQLite) e `SQLStore`.
- `core/authz/v0.30.0` (Spec 0066): evolução completa (100% retrocompatível) com `Scope` polimórfico (`global`/`account`/`resource`/`custom`), `Allow` + `Deny` explícito (`Deny` sempre vence `*`), `ExpiresAt`, herança de papéis (`Inherits` + `SystemRole`), `PermissionCatalog`, `Gate.Decide` explicável com `WithAuditHook`, `EffectivePermissions` e pontes para `modules/accounts` e `modules/billing`.
- `infra/tools/v0.30.0` (Spec 0069): camada unificada e segura de ferramentas CLI de servidor Linux (`Registry`, `CheckAll`, `ExecRunner` sem `sh -c`, `FakeRunner`, `WhisperTool`, `LibreOfficeTool`, `PandocTool`, `GhostscriptTool`, `PopplerTool`, `ImageOptTool` com `InstallHints` apt/apk/brew).
- `infra/tempdir/v0.30.0` (Spec 0071): gestão automática de diretórios temporários em disco com limpeza em 4 camadas (`Close`/`WithScope`, cancelamento de contexto, `runtime.AddCleanup` no GC do Go 1.27 e `Sweep`/Reaper pós-crash via TTL e PID) + limites de espaço.
- `core/slug/v0.30.0` (Spec 0072): framework de slugs PT-BR/Unicode, códigos curtos aleatórios (`ShortID`), palavras reservadas, unicidade plugável (`CheckerFunc` + `SQLChecker` anti-SQLi) e histórico de slugs para redirects HTTP 301.

## [0.29.0] - 2027-01-02

### Added
- Evolução completa de `modules/calendar/v0.29.0` (100% retrocompatível):
  - `EventType` (tipos de evento/serviços agendáveis com `Slug`, `Duration`, `SlotInterval`, `MinNotice`, `MaxAdvanceDays`, `MaxBookingsPerDay`/`Week`, `MaxSeats` para aulas/grupos, `RequiresConfirmation`, `PriceCents`, `Questions` e `CancellationMinNotice`).
  - Reserva atômica com `HoldSlot` (TTL anti *double-booking* para agendamentos pagos), `ConfirmHold`, `Book`, `Reschedule`, `Cancel`, `MarkAttended` e `MarkNoShow`.
  - `TeamScheduling` nos modos **Round-Robin** (união de horários + distribuição por menor carga) e **Collective** (interseção de horários de todos os anfitriões).
  - `DateOverride` (feriados e horários especiais por data) e `ExcludedDates` em recorrências (`ExcludeOccurrence`).
  - `ScheduledReminder` + `ProcessDueReminders` + eventos em tempo real no `runtime/events` (`calendar.booking.*`, `calendar.reminder.due`), exportação iCalendar **`.ics` (RFC 5545)** em stdlib pura (`ExportEventICS`/`ExportCalendarICS`) e hook `MeetingLinkProvider`.

### Changed
- Bloco oficial de **Apoio (StayCloud + Orkesio)** reposicionado para o topo-médio (logo após a primeira seção) em todos os `README.md` do repositório para maior visibilidade.

## [0.28.0] - 2027-01-02

### Added
- `connectors/stripe/v0.28.0`: cliente HTTP em biblioteca padrão pura para a Stripe REST API v1 (Customers, Products, Prices, Checkout Sessions, Billing Portal, Subscriptions, Invoices, PaymentIntents, Refunds, Coupons, `Idempotency-Key`, redação de `APIKey` e verificação HMAC-SHA256 de `Stripe-Signature`).
- `connectors/stripe/mcp/v0.28.0`: servidor MCP isolado (*fail-closed* por padrão, 16 tools de leitura + 6 tools de escrita opt-in), mantendo **100% dos 32 conectores do SDK com servidor MCP**.
- `modules/billing/gateway/stripe/v0.28.0`: driver oficial de `billing.Gateway` sobre `connectors/stripe` com Checkout Session, Customer Portal (`CreatePortalURL`), assinaturas, reembolsos e `WebhookHandler` com verificação `Stripe-Signature` e idempotência.

## [0.27.0] - 2027-01-02

### Added
- `modules/billing/v0.27.0`: suíte financeira headless multi-tenant *fail-closed* em biblioteca padrão pura (valores monetários 100% em `int64` centavos) com sujeito cobrável polimórfico (`account`/`user`/`custom` + `Resolver` para modelo misto), catálogo completo (ciclos diário/semanal/mensal/trimestral/semestral/anual/vitalício, separação entre ciclo de cobrança e reset de cota, add-ons, compras avulsas), Trial (com/sem cartão, cotas de trial, `TrialUsed`, `ExtendTrial`, `TrialEndBehavior`), Free Tier nativo (`PriceCents: 0`) e `AllowanceGrant`, entitlements/cotas (`hard_cap`, `soft_cap`, `overage`, `rollover`), `UsageLog` + `SummarizeUsage`, faturas próprias + `RenderInvoiceHTML` (pronto para `infra/reports`), reembolsos, `CreditNote`, cupons, auditoria financeira, `GetBillingOverview`, `ManualGateway`, middlewares HTTP e hooks de ciclo.
- `modules/billing/gateway/asaas/v0.27.0`: driver oficial de `billing.Gateway` sobre `connectors/asaas` cobrindo clientes, cobranças avulsas (PIX/Boleto/Cartão), assinaturas recorrentes, atualizações, cancelamentos, reembolsos e `WebhookHandler` idempotente com verificação em tempo constante.

## [0.26.0] - 2027-01-02

### Added
- `modules/chat/v0.26.0`: motor headless de chat omnichannel multi-tenant *fail-closed* (`ChannelWhatsApp`, `ChannelInstagram`, `ChannelWeb`, `ChannelCustom`) com multi-inbox, conversas, mensagens (`text`, `image`, `audio`, `video`, `document`, `story_reply`, `note`, `reaction`), idempotência por `ExternalID`, hook `ContactSyncFunc`, eventos em tempo real via `runtime/events` (SSE), `MemoryStore` e contrato plugável `Provider`.
- `modules/chat/provider/orkesio/v0.26.0`: provider oficial sobre `connectors/orkesio` (API nova `*.orkesio.dev`, `inbox`, headers `token` e `inboxid`) com `Provider`, `Syncer` (sincronização inicial e incremental idempotente), `WebhookHandler` (validação de segredo e resolução *fail-closed* de tenant) e `SSEBridge` (consumo do stream SSE da Orkesio em tempo real).

## [0.25.0] - 2027-01-02

### Added
- `infra/reports/v0.25.0`: motor de composição de relatórios HTML em biblioteca padrão pura (`go 1.27`, zero dependências, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/reports.md` e referência na skill `go-sdk`) com `Composer` (`html/template` + `fs.FS`, `DefaultFuncMap` com `formatBRL`/`formatMoney`/`formatDateBR`, `@page` CSS), `HTMLInput`, `PDFOptions`, `ScreenshotOptions`, `Renderer`, `Service` e `MemoryRenderer`.
- `infra/reports/renderer/cloudflare/v0.25.0`: driver oficial em stdlib pura para a **Cloudflare Browser Rendering REST API** (`/accounts/{account_id}/browser-rendering/pdf` e `/screenshot`) com redação automática de `APIToken` em `*APIError` e testes 100% offline via `httptest`.

## [0.24.0] - 2027-01-02

### Added
- 5 novos servidores MCP isolados para conectores diretos (Lote 2 — fechando **100% dos 31 conectores do SDK com servidor MCP dedicado**, todos *fail-closed* com escrita desligada por padrão, `go 1.27`, zero `replace`, testes 100% offline com `-race` e `README.md` com Apoio):
  - `connectors/brevo/mcp/v0.24.0`
  - `connectors/hubspot/mcp/v0.24.0`
  - `connectors/todoist/mcp/v0.24.0`
  - `connectors/eduzz/mcp/v0.24.0`
  - `connectors/herdr/mcp/v0.24.0`

## [0.23.0] - 2027-01-01

### Added
- 5 novos servidores MCP isolados para conectores diretos (Lote 1 — todos *fail-closed* com escrita desligada por padrão, `go 1.27`, zero `replace`, testes 100% offline com `-race` e `README.md` com Apoio):
  - `connectors/clickup/mcp/v0.23.0`
  - `connectors/chatwoot/mcp/v0.23.0`
  - `connectors/mautic/mcp/v0.23.0`
  - `connectors/n8n/mcp/v0.23.0`
  - `connectors/supabase/mcp/v0.23.0`

## [0.22.0] - 2027-01-01

### Added
- `core/collections/v0.22.0`: biblioteca genérica de estruturas de dados em biblioteca padrão pura (`go 1.27`, zero dependências, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/collections.md` e referência na skill `go-sdk`) com `Queue[T]`, `Stack[T]`, `List[T]`, `Deque[T]`, `PriorityQueue[T]`, `RingBuffer[T]` e `Set[T]`.

## [0.21.0] - 2027-01-01

### Added
- 3 novos drivers isolados para `infra/mail` em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio e `docs/modules/`):
  - `infra/mail/driver/resend/v0.21.0`: driver Resend REST API com anexos base64, cabeçalhos customizados e redação de `APIKey`.
  - `infra/mail/driver/mailersend/v0.21.0`: driver MailerSend REST API v1 com anexos base64, `X-Message-Id` e redação de `APIKey`.
  - `infra/mail/driver/ses/v0.21.0`: driver AWS SES v2 com assinatura AWS SigV4 em biblioteca padrão pura, suporte a `Simple` e `Raw` MIME com anexos e redação de credenciais.

## [0.20.0] - 2027-01-01

### Added
- `modules/kanban/v0.20.0`: evolução completa para **Kanban de Deals** multi-tenant com múltiplos pipelines/quadros (`ListBoards`, `Currency`, `Kind`), colunas com probabilidade e tipo de estágio (`StageOpen`, `StageWon`, `StageLost`), cards com dono (`OwnerID`), usuários associados (`AssigneeIDs`), valor em centavos (`ValueCents`/`Currency`), contato associado (`ContactID`), tags, prioridade, prazo (`DueAt`), `FilterCards`, `GetBoardSummary` (totais e forecast ponderado em `int64`) e `MarkWon`/`MarkLost`.

## [0.19.0] - 2027-01-01

### Added
- 2 novos módulos independentes em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `infra/csv/v0.19.0`: processamento CSV em streaming (`Import[T]`, `Export[T]`) com `DetectDelimiter`, suporte a BOM UTF-8, `MaxRows`, `StopOnError` e `SanitizeCell` contra CSV Formula Injection.
  - `modules/contacts/v0.19.0`: gestão de contatos multi-tenant *fail-closed* com normalização de e-mail/telefone, `@usuario`, deduplicação (`UpsertByEmail`, `UpsertByPhone`), `Merge` e importação/exportação CSV integrada com `infra/csv`.

## [0.18.0] - 2027-01-01

### Added
- `modules/calendar/v0.18.0`: evolução completa para motor de agendamento multi-tenant com múltiplas agendas (`Calendar`, `WorkingHours`, `BufferBefore`/`BufferAfter`), eventos com participantes, preço em centavos (`PriceCents`/`Currency`), link de reunião (`MeetingURL`), blocos livres e ocupados (`AvailabilityBlock`), cálculo de `AvailableSlots` e busca idempotente `FindByExternalID`.
- `modules/calendar/sync/google/v0.18.0`: módulo isolado de sincronização bidirecional (`PushEvent`, `PullRange`, `Sync`) com Google Calendar através do connector oficial `connectors/composio/google-calendar`.

## [0.17.0] - 2027-01-01

### Added
- 3 novos módulos independentes em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `core/brand/v0.17.0`: tokens de marca, luminância e contraste WCAG AA/AAA (`ContrastRatio`, `MeetsAA`, `MeetsAAA`) e exportação CSS `:root` e JSON.
  - `infra/media/v0.17.0`: validação por magic bytes, edição nativa de imagens em Go (`Resize`, `Fit`, `Thumbnail`, `Crop`, `Rotate90`, `FlipHorizontal`, `Overlay`, PNG/JPEG) + wrappers para vídeo/áudio/imagem (`ffmpeg`, `ffprobe`, `magick`) com `CommandRunner` injetável, `CheckDependencies()` e documentação explícita das dependências do servidor (`apt`, `apk`, `brew`).
  - `core/scaffold/v0.17.0`: motor de templates sobre `fs.FS` + `text/template` com `DryRun`, helpers de casing e gravação atômica protegida contra path traversal.

## [0.16.0] - 2027-01-01

### Added
- 3 novos módulos independentes em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `runtime/openapi/v0.16.0`: builder, parser e validador OpenAPI 3.1 com catálogo de operações e handler HTTP `/openapi.json` com ETag.
  - `runtime/proxy/v0.16.0`: reverse proxy / gateway HTTP com bloqueio anti-SSRF, injeção de credenciais sem vazamento e hook de auditoria.
  - `core/doctor/v0.16.0`: motor de diagnóstico de ambiente com execução paralela/sequencial, recuperação de panic, checks embutidos (`EnvCheck`, `BinaryCheck`, `DirWritableCheck`, `HTTPCheck`) e saída JSON/Texto.

## [0.15.0] - 2027-01-01

### Added
- 3 novos módulos independentes em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `runtime/events/v0.15.0`: Event Bus multi-tenant *fail-closed* com wildcards, replay buffer e `SSEHandler` (`Last-Event-ID` + keepalive).
  - `runtime/agentrun/v0.15.0`: executor headless de processos/agentes CLI com streaming linha a linha, `Timeout`/`IdleTimeout`, `RunParallel` e `FakeBackend`.
  - `core/spec/v0.15.0`: parser, validador, calculador de progresso de checklists e gerador de índice para especificações Markdown + frontmatter YAML.

## [0.14.0] - 2027-01-01

### Added
- 2 novos módulos na família **`ai/`** em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `ai/filesearch/gemini/v0.14.0`: integração com Gemini File Search (RAG/vetor) + persistência local de metadados em banco (`SQLMetadataStore` e `MemoryMetadataStore`), isolamento multi-tenant *fail-closed*, deduplicação SHA-256 e `Query` com citações.
  - `ai/media/v0.14.0`: geração/edição/visão de imagens, transcrição de áudio com segmentos e síntese de voz (TTS), com `OpenAIClient` em stdlib pura e `MockClient`.

## [0.13.0] - 2027-01-01

### Added
- Inaugurada a família **`ai/`** com 4 módulos independentes em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referência na skill `go-sdk`):
  - `ai/v0.13.0`: contratos `Provider`, `StreamProvider`, `Embedder`, `StructuredOutput[T]`, `Router` com fallback e `MockProvider`.
  - `ai/provider/openai/v0.13.0`: provedor OpenAI (`/chat/completions`, tool calling, `response_format`, SSE e `/embeddings`) com redação automática de `APIKey`.
  - `ai/provider/openrouter/v0.13.0`: provedor OpenRouter com `HTTP-Referer`, `X-Title`, `FallbackModels`, SSE e `ListModels`.
  - `ai/provider/opencode/v0.13.0`: provedor OpenCode com modo HTTP (sessões/mensagens/SSE) e modo CLI (`CommandRunner` injetável).

## [0.12.0] - 2027-01-01

### Added
- 2 novos módulos de monetização e licenciamento multi-tenant *fail-closed* em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `modules/credits/v0.12.0`: ledger de créditos por tenant com lotes FIFO por expiração, idempotência, `Reserve`/`Commit`/`Release`, `RateTable` e `MeteredDebit` em `int64`.
  - `modules/licensing/v0.12.0`: chaves seriais (`PREFIX-XXXX-XXXX-XXXX-CCCC`) com checksum SHA-256 em tempo constante, controle de assentos/ativações e verificação offline assinada com `crypto/ed25519`.

## [0.11.0] - 2027-01-01

### Added
- 5 novos módulos independentes em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `infra/storage/v0.11.0`: `Store`, `Signer`, `MemoryStore`, `TenantStore` *fail-closed* e validação de chaves/limites.
  - `infra/storage/driver/local/v0.11.0`: filesystem local com gravação atômica e proteção contra path traversal e symlinks.
  - `infra/storage/driver/cloudflare/v0.11.0`: Cloudflare R2 S3-compatível com assinatura AWS SigV4 em stdlib pura e URLs pré-assinadas.
  - `infra/storage/driver/supabase/v0.11.0`: Supabase Storage REST API com `x-upsert`, `List`, `SignedURL` e redação de `APIKey`.
  - `infra/scheduler/v0.11.0`: agendador cron de 5 campos com fuso horário, `MemoryLocker`, `CacheLocker` e disparo de jobs em `infra/queue`.

### Changed
- CI shardado em 4 runners paralelos (`matrix.shard`) + job dedicado `gosdk check`.

## [0.10.1] - 2027-01-01

### Added
- `runtime/server/v0.10.1`: modos independentes de superfície (`ModeAPI`, `ModeWeb`, `ModeMCP`, `ModeAll`), `ParseModes(raw)` e `WithModes(...)`, permitindo iniciar o mesmo binário Go expondo apenas API REST, apenas painel Web/SPA, apenas MCP ou tudo combinado, com `GET /healthz` reportando `status` e `modes` ativos.
- `modules/accounts/v0.10.1`: gestão de contas multi-tenant (`Account`, `Member`, `Invitation`, papéis, proteção do último `owner` e convites com expiração), substituindo `modules/teams`.

### Changed
- CI paralelizado (`xargs -P 4`) com `gosdk check --root ../..` embutido em `.github/workflows/ci.yml`.
- Removido `modules/teams` em favor da nomenclatura multi-tenant `modules/accounts`.

## [0.10.0] - 2027-01-01

### Changed
- **Hierarquia oficial em 6 famílias:** módulos reorganizados sob `core/`, `runtime/`, `infra/`, `ai/`, `modules/` e `connectors/` (+ `cmd/` e `examples/`), com `README.md` índice em cada família e trava automática em `gosdk check` proibindo `go.mod` soltos fora das famílias oficiais.

### Added
- 4 novos módulos independentes em biblioteca padrão pura (`go 1.27`, zero `replace`, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `core/authz/v0.10.0`: permissões com wildcards, papéis multi-tenant, `Gate`, `Policy` e middlewares `net/http`.
  - `core/config/v0.10.0`: configuração em camadas (defaults → `.env` → env → banco por tenant) com redação de `Secret`.
  - `runtime/router/v0.10.0`: roteador ergonômico sobre `http.ServeMux` com grupos aninhados, `Resource`, rotas nomeadas e helpers JSON.
  - `infra/jobs/v0.10.0`: `Dispatcher`, `Chain` e `Batch` (`Then`/`Catch`/`Finally`) sobre `infra/queue`.

## [0.9.0] - 2027-01-01

### Added
- 8 módulos de domínio multi-tenant *fail-closed* em biblioteca padrão pura sobre `identity/` e `tenant/` (`go 1.27`, zero dependências externas, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `modules/users/v0.9.0`: gestão de usuários, status, papéis e ponte `ToActor()`.
  - `modules/teams/v0.9.0`: equipes, papéis, proteção do último `owner` e convites com expiração.
  - `modules/activitylog/v0.9.0`: trilha de auditoria imutável com builder fluente, diff `Old`/`New` e captura automática de `identity.Actor`.
  - `modules/tags/v0.9.0`: taxonomia com `Slugify` e associação polimórfica `Attach`/`Detach`/`Sync`.
  - `modules/timeline/v0.9.0`: feed cronológico por entidade com `PinnedFirst`, arquivamento e filtros.
  - `modules/calendar/v0.9.0`: agenda multi-tenant com recorrência, expansão `Range` e detecção `Conflicts`.
  - `modules/kanban/v0.9.0`: quadros, colunas com `WIPLimit` e movimentação atômica `MoveCard`.
  - `modules/pipeline/v0.9.0`: funis comerciais/operacionais com estágios, probabilidades, histórico de transições e resumo em centavos (`int64`).

## [0.8.0] - 2027-01-01

### Added
- 8 novos módulos de fundação independentes em biblioteca padrão pura do Go (`go 1.27`, zero dependências externas, testes 100% offline com `-race`, `README.md` com Apoio, `docs/modules/` e referências na skill `go-sdk`):
  - `api/v0.8.0`: cliente HTTP REST com `Secret` redigido, `APIError`, `Page[T]` e retries seguros em `GET`/`HEAD`.
  - `webhooks/v0.8.0`: assinatura/verificação HMAC-SHA256 em tempo constante, janela de replay, `MemoryDeduper`, `http.Handler` e `Dispatcher` outbound.
  - `mail/v0.8.0`: `Message`, `BuildMIME`, proteção contra header injection CRLF, `TemplateRenderer`, `MemoryMailer` e `SMTPMailer`.
  - `notify/v0.8.0`: roteador multi-canal (`Router`, `FuncChannel`, `MemoryChannel`, `WebhookChannel`) com agregação de falhas parciais.
  - `db/v0.8.0`: migrador SQL (`Migrator`), `WithTx` com rollback em erro/panic, `HealthCheck` e `TenantScope` *fail-closed* (zero CGO). Drivers opcionais: `db/driver/cloudflare` (Cloudflare D1) e `db/driver/supabase` (Postgres/Supavisor Pooler + Data API PostgREST).
  - `cache/v0.8.0`: `Store`, `MemoryStore` com TTL/LRU, `NamespacedStore` e `Remember[T]`. Driver opcional: `cache/store/cloudflare` (Cloudflare Workers KV).
  - `queue/v0.8.0`: `Queue`, `MemoryQueue` com agendamento e dead-letter, e `WorkerPool` com backoff exponencial e shutdown gracioso. Drivers persistentes opcionais: `queue/store/sql` (PostgreSQL/SQLite/MySQL), `queue/store/redis` (RESP2/RESP3), `queue/store/rabbitmq` (AMQP 0-9-1), `queue/store/cloudflare` (Cloudflare Queues) e `queue/store/supabase` (Supabase Queues `pgmq` via API PostgREST + Postgres SQL).
  - `workflow/v0.8.0`: motor de workflows sequenciais e paralelos com compensação Saga (`Compensate`), timeout por etapa e `StateStore`. Driver opcional: `workflow/store/cloudflare` (Cloudflare Workflows + KV StateStore).

## [0.6.2] - 2027-01-01

### Changed
- `README.md` principal reformulado: tabela extensa substituída por seções temáticas limpas (**Fundação**, **Superfícies de entrega**, **Conectores prontos**, **Ferramentas e exemplos**) com links diretos para todos os módulos.
- Tabelas muito largas em `identity/README.md`, `tenant/README.md`, `vault/README.md`, `mcp/README.md`, `cli/README.md`, `tui/README.md` e `server/README.md` convertidas em subtítulos, listas estruturadas e blocos `<details>` para leitura confortável no GitHub sem rolagem horizontal.

## [0.6.1] - 2027-01-01

### Added
- Documentação completa por módulo (`README.md` com exemplos, métodos, descrições, parâmetros e tipos + referência em `docs/modules/*.md`) para `identity`, `tenant`, `vault`, `mcp`, `mcp/store/sqlite`, `cli`, `tui`, `server`, `cmd/gosdk` e `examples`.
- Seção oficial **Apoio** (StayCloud e Orkesio) incluída em todos os 63 `README.md` do repositório (raiz + todos os 62 módulos Go).
- `gosdk check` agora exige `README.md` não vazio em todo diretório com `go.mod` e `gosdk scaffold` gera `README.md` automaticamente.

### Fixed
- Corrigidos todos os 129 `README.md` de conectores e `/mcp`: logos quebrados (`brand/logo/icon.svg`), badges, links de issues/documentação, referências residuais a `*-sdk-go` e versão mínima `Go 1.27`.

## [0.6.0] - 2027-01-01

### Added
- `cmd/gosdk/v0.6.0`: CLI `gosdk` em biblioteca padrão pura com `catalog`, `spec` (`list`, `new`, `status`, `check`), `scaffold` e `check`.
- `docs/`: documentação completa em português (`docs/README.md`, `docs/architecture.md`, `docs/connectors.md` com catálogo dos 31 connectors e 21 módulos MCP).
- `examples/v0.6.0`: exemplos práticos testados offline (`examples/super-mcp` multi-connector e `examples/http-tenant` fail-closed).
- Referência `skills/go-sdk/references/gosdk.md` adicionada na skill única `go-sdk`.

## [0.5.0] - 2027-01-01

### Added
- Suíte completa Composio (36 módulos Go — base + 17 serviços + 18 módulos `/mcp` sobre `go-sdk/mcp`):
  - `connectors/composio/v0.5.0` e `connectors/composio/mcp/v0.5.0` (API v3.1, 110 operações, stdlib pura)
  - 17 serviços com seus respectivos `/mcp`: `discord`, `facebook`, `gmail`, `google-calendar`, `google-docs`, `google-drive`, `google-meet`, `google-sheets`, `google-tasks`, `instagram`, `linkedin`, `meta-ads`, `notion`, `slack`, `tiktok`, `youtube`, `zoom`.
- Referência `skills/go-sdk/references/connectors/composio.md` na skill `go-sdk`.

## [0.4.0] - 2027-01-01

### Added
- 10 novos connectors diretos em biblioteca padrão pura (zero dependências externas):
  - `connectors/clickup/v0.4.0` (APIs v2 e v3, 211 operações)
  - `connectors/chatwoot/v0.4.0` (APIs Application, Platform e Public, 163 operações)
  - `connectors/mautic/v0.4.0` (API REST, 363 rotas)
  - `connectors/n8n/v0.4.0` (API pública, 227 operações)
  - `connectors/supabase/v0.4.0` (Management API, 176 operações, filas e Edge Functions)
  - `connectors/brevo/v0.4.0` (API v3, 326 operações)
  - `connectors/hubspot/v0.4.0` (CRM essencial, 53 operações)
  - `connectors/todoist/v0.4.0` (API v1, 126 operações)
  - `connectors/eduzz/v0.4.0` (113 operações, OAuth e webhooks)
  - `connectors/herdr/v0.4.0` (cliente do herdr-core para terminais, eventos e tela)
- Referências sob demanda na skill `skills/go-sdk/references/connectors/` para todos os 10 connectors.

## [0.3.0] - 2027-01-01

### Added
- Novo `README.md` amigável focado em benefícios e recursos + guia completo [COMECE-COM-AGENTE.md](COMECE-COM-AGENTE.md).
- `connectors/asaas/v0.3.0` e `connectors/asaas/mcp/v0.3.0`: SDK Asaas v3 em stdlib pura (224 operações) + módulo MCP sobre `go-sdk/mcp`.
- `connectors/orkesio/v0.3.0` e `connectors/orkesio/mcp/v0.3.0`: SDK da API nova da Orkesio em stdlib pura (156 operações) + módulo MCP sobre `go-sdk/mcp`.
- `connectors/hotmart/v0.3.0` e `connectors/hotmart/mcp/v0.3.0`: SDK Hotmart Developers em stdlib pura (55 operações) + módulo MCP sobre `go-sdk/mcp`.
- Referências sob demanda na skill `skills/go-sdk/references/connectors/{asaas,orkesio,hotmart}.md`.

## [0.2.0] - 2027-01-01

### Added
- Skill única orquestradora `skills/go-sdk/` com referências sob demanda em `skills/go-sdk/references/` (`identity-tenant`, `vault`, `mcp`, `cli`, `tui`, `server`), compatível com Antigravity (`agy`), Claude Code e Codex.
- `mcp/v0.2.0` e `mcp/store/sqlite/v0.2.0`: servidor MCP com OAuth 2.1, permissões, confirmação vinculada à prévia, integração com `identity/` e `tenant/`, Resources, Prompts, Completion, `Catalog()`, `CallTool` in-process e hooks HTTP/OAuth.
- `cli/v0.2.0`: motor reutilizável de CLI (Cobra, OpenCLI, `--json`, `--skill`, exit codes).
- `tui/v0.2.0`: motor visual Bubble Tea v2 (shell, componentes, overlays, tema e frame harness).
- `server/v0.2.0`: servidor HTTP (`/api/v1`, OpenAPI, SPA `fs.FS`) construído diretamente sobre `go-sdk/mcp`.

## [0.1.0] - 2027-01-01

### Added
- Bootstrap inicial do monorepo multi-módulo `github.com/promovaweb/go-sdk` (licença MIT, `Makefile`, `go.work`, `scripts/release.mjs`, CI multi-módulo).
- Logo oficial do mascote Go Gopher com os óculos da Promovaweb (`brand/logo/gopher-promovaweb.png`).
- `identity` (`github.com/promovaweb/go-sdk/core/identity`): modelo imutável de `Actor` e helpers de `context.Context` em stdlib pura.
- `tenant` (`github.com/promovaweb/go-sdk/core/tenant`): contexto multi-tenant *fail-closed*, validação de ID e middleware `net/http` em stdlib pura.
- `vault` (`github.com/promovaweb/go-sdk/core/vault`): cofre cifrado AES-256-GCM, rotação de chave mestra, `Mask()` e `settings.toml` extraídos e generalizados do Termfy Go.
