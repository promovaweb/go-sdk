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
| Servidor MCP (stdio, Streamable HTTP, OAuth 2.1, permissões, confirmação, `Catalog()`, `CallTool`, SQLite) | [references/mcp.md](references/mcp.md) |
| Motor CLI (Cobra, OpenCLI, `--json`, `--skill`, exit codes) | [references/cli.md](references/cli.md) |
| Motor visual TUI em Bubble Tea v2 (shell, componentes, overlays, tema, frame harness) | [references/tui.md](references/tui.md) |
| Servidor HTTP (`/api/v1`, OpenAPI, SPA embutido via `fs.FS`) sobre `go-sdk/mcp` | [references/server.md](references/server.md) |
| Connector Asaas (API v3 + MCP com isolamento financeiro) | [references/connectors/asaas.md](references/connectors/asaas.md) |
| Connector Orkesio (API nova `*.orkesio.dev` + SSE + Webhooks + MCP) | [references/connectors/orkesio.md](references/connectors/orkesio.md) |
| Connector Hotmart (Developers API + OAuth 2.0 + Webhooks v2 + MCP) | [references/connectors/hotmart.md](references/connectors/hotmart.md) |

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
