---
name: go-sdk
description: Guia oficial do Promovaweb Go SDK (github.com/promovaweb/go-sdk). Use para escolher e integrar módulos de fundação (identity, tenant, vault, mcp, cli, tui, server), módulos de domínio e connectors em projetos Go, Termfy Go, Full-Stack Go ou Laravel Go.
---

# Promovaweb Go SDK

Skill única do monorepo multi-módulo `github.com/promovaweb/go-sdk`. Carregue apenas a referência do módulo necessário para a tarefa atual.

## Leitura sob demanda (`references/`)

| Necessidade | Referência |
| --- | --- |
| Ator autenticado e multi-tenancy fail-closed (stdlib pura) | [references/identity-tenant.md](references/identity-tenant.md) |
| Cofre cifrado AES-256-GCM, rotação de chave, `Mask()` e `settings.toml` | [references/vault.md](references/vault.md) |
| Cliente HTTP REST reutilizável (`Secret`, `APIError`, `Page[T]`, retry seguro) | [references/api.md](references/api.md) |
| Webhooks inbound/outbound (HMAC-SHA256, replay, deduper, `Dispatcher`) | [references/webhooks.md](references/webhooks.md) |
| E-mails transacionais (`Message`, MIME, templates, `SMTPMailer`, `MemoryMailer`) | [references/mail.md](references/mail.md) |
| Notificações multi-canal (`Router`, `Channel`, `WebhookChannel`, `MemoryChannel`) | [references/notify.md](references/notify.md) |
| Banco de dados (`Migrator`, `WithTx`, `HealthCheck`, `TenantScope`, stdlib) | [references/db.md](references/db.md) |
| Cache com TTL/LRU (`MemoryStore`, `NamespacedStore`, `Remember[T]`) | [references/cache.md](references/cache.md) |
| Fila de jobs e workers (`MemoryQueue`, dead-letter, `WorkerPool`) | [references/queue.md](references/queue.md) |
| Workflows sequenciais/paralelos com compensação Saga (`Engine`, `StateStore`) | [references/workflow.md](references/workflow.md) |
| Módulo Users multi-tenant com ponte para `identity.Actor` | [references/modules/users.md](references/modules/users.md) |
| Módulo Teams multi-tenant (papéis, proteção de último owner, convites) | [references/modules/teams.md](references/modules/teams.md) |
| Módulo Activity Log (auditoria imutável estilo Spatie com diff `Old`/`New`) | [references/modules/activitylog.md](references/modules/activitylog.md) |
| Módulo Tags (taxonomia polimórfica multi-tenant estilo Spatie) | [references/modules/tags.md](references/modules/tags.md) |
| Módulo Timeline (feed cronológico por entidade com pin e arquivamento) | [references/modules/timeline.md](references/modules/timeline.md) |
| Módulo Calendar (agenda multi-tenant com recorrência, intervalo e conflitos) | [references/modules/calendar.md](references/modules/calendar.md) |
| Módulo Kanban (quadros, colunas com WIP limit e movimentação atômica) | [references/modules/kanban.md](references/modules/kanban.md) |
| Módulo Pipeline (funis, estágios, probabilidades e resumo em centavos) | [references/modules/pipeline.md](references/modules/pipeline.md) |
| Servidor MCP (stdio, Streamable HTTP, OAuth 2.1, permissões, confirmação, `Catalog()`, `CallTool`, SQLite) | [references/mcp.md](references/mcp.md) |
| Motor CLI (Cobra, OpenCLI, `--json`, `--skill`, exit codes) | [references/cli.md](references/cli.md) |
| Motor visual TUI em Bubble Tea v2 (shell, componentes, overlays, tema, frame harness) | [references/tui.md](references/tui.md) |
| Servidor HTTP (`/api/v1`, OpenAPI, SPA embutido via `fs.FS`) sobre `go-sdk/mcp` | [references/server.md](references/server.md) |
| Connector Asaas (API v3 + MCP com isolamento financeiro) | [references/connectors/asaas.md](references/connectors/asaas.md) |
| Connector Orkesio (API nova `*.orkesio.dev` + SSE + Webhooks + MCP) | [references/connectors/orkesio.md](references/connectors/orkesio.md) |
| Connector Hotmart (Developers API + OAuth 2.0 + Webhooks v2 + MCP) | [references/connectors/hotmart.md](references/connectors/hotmart.md) |
| Connector ClickUp (APIs v2 e v3, 211 operações, anexos e webhooks) | [references/connectors/clickup.md](references/connectors/clickup.md) |
| Connector Chatwoot (Application, Platform e Public APIs, 163 operações) | [references/connectors/chatwoot.md](references/connectors/chatwoot.md) |
| Connector Mautic (API REST completa, 363 rotas, webhooks e arquivos) | [references/connectors/mautic.md](references/connectors/mautic.md) |
| Connector n8n (API pública, 227 operações e disparo de webhooks) | [references/connectors/n8n.md](references/connectors/n8n.md) |
| Connector Supabase (Management API, 176 operações, filas e Edge Functions) | [references/connectors/supabase.md](references/connectors/supabase.md) |
| Connector Brevo (API v3, 326 operações e conferência de webhooks) | [references/connectors/brevo.md](references/connectors/brevo.md) |
| Connector HubSpot (CRM essencial, 53 operações, arquivos, OAuth e webhooks) | [references/connectors/hubspot.md](references/connectors/hubspot.md) |
| Connector Todoist (API v1, 126 operações, sync em lote e webhooks) | [references/connectors/todoist.md](references/connectors/todoist.md) |
| Connector Eduzz (113 operações, OAuth e 70 eventos de webhook) | [references/connectors/eduzz.md](references/connectors/eduzz.md) |
| Connector Herdr Core (terminais, eventos e tela ao vivo) | [references/connectors/herdr.md](references/connectors/herdr.md) |
| Connectors Composio (base v3.1 + 17 serviços + 18 módulos MCP) | [references/connectors/composio.md](references/connectors/composio.md) |
| CLI `gosdk` (`catalog`, `spec`, `scaffold`, `check`) | [references/gosdk.md](references/gosdk.md) |

## Arquitetura multi-módulo e isolamento

Cada pacote possui seu próprio `go.mod` com versionamento sincronizado (`<módulo>/vX.Y.Z`):

- `identity/` e `tenant/`: biblioteca padrão do Go pura, sem dependências externas.
- `vault/`: cofre cifrado AES-256-GCM com dependências mínimas (`toml`, `x/crypto`).
- `mcp/`: servidor MCP sem acoplamento com Bubble Tea (`tui/`) nem Cobra (`cli/`).
- `mcp/store/sqlite/`: persistência SQLite em submódulo independente.
- `cli/`: motor CLI sobre Cobra, OpenCLI, `--json`, `--skill` e exit codes.
- `tui/`: motor visual Bubble Tea v2 com shell, overlays e harness por frame.
- `server/`: servidor HTTP (`/api/v1`, OpenAPI e SPA embutido) construído sobre `go-sdk/mcp`.
- `connectors/`: integrações externas com clients em biblioteca padrão pura e submódulo `/mcp` separado quando houver ferramentas MCP.

## Uso nos alvos oficiais

- **Termfy Go:** combine `cli`, `tui`, `vault`, `identity`, `tenant` e `mcp` conforme o perfil do comando (headless usa `cli` e `vault`; modo interativo adiciona `tui`).
- **Full-Stack Go Starter Kit:** combine `identity`, `tenant`, `mcp`, `mcp/store/sqlite` e `server` para entregar `/api/v1`, OpenAPI, SPA embutido e `/mcp` no mesmo binário.
- **Laravel Go:** conecte `identity` e `tenant` nos middlewares `net/http` e exponha ferramentas e connectors via `mcp` e `server`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/<modulo>
```

Para instalar esta skill no seu agente (Antigravity, Claude Code ou Codex):

```bash
npx skills add promovaweb/go-sdk
```
