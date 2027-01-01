# Documentação — Promovaweb Go SDK

Bem-vindo à documentação técnica do **Promovaweb Go SDK**, o kit de desenvolvimento em Go com baterias inclusas para construir CLIs, TUIs, servidores MCP seguros, APIs REST/OpenAPI e integrações com sistemas externos.

## Índice

- **[Arquitetura (`architecture.md`)](architecture.md)** — Como o repositório é organizado em módulos Go independentes (`go.mod` isolados), grafo de dependências, princípios de segurança (*fail-closed*, zero peso morto) e compatibilidade com **Termfy Go**, **Full-Stack Go** e **Laravel Go**.
- **[Catálogo de Connectors (`connectors.md`)](connectors.md)** — Lista completa dos **13 connectors diretos** e da **suíte Composio** (base + 17 serviços), com *import paths*, quantidade de operações/escopo e indicação de quais módulos possuem servidor `/mcp`.

## Guias na raiz do repositório

- **[README principal](../README.md)** — Visão geral, blocos disponíveis e instalação rápida.
- **[Comece com seu Agente (`COMECE-COM-AGENTE.md`)](../COMECE-COM-AGENTE.md)** — Como usar a skill oficial `skills/go-sdk` no Antigravity, Claude Code e Codex.
- **[Contribuindo (`CONTRIBUTING.md`)](../CONTRIBUTING.md)** — Regras de colaboração via Issues e padrões de qualidade.
- **[Segurança (`SECURITY.md`)](../SECURITY.md)** — Política de reporte de vulnerabilidades.

## Exemplos práticos (`examples/`)

Os exemplos em `examples/` são testados 100% offline com `go test -race ./...`:

- **`examples/super-mcp`** — Servidor unificado **Super-MCP + HTTP** (`/api/v1/tools`, `/api/v1/openapi.json`, `/mcp`) combinando `go-sdk/mcp`, `go-sdk/server`, `connectors/asaas/mcp` e `connectors/hotmart/mcp`.
- **`examples/http-tenant`** — Middleware HTTP multi-tenant *fail-closed* (`tenant.Middleware`) combinado com propagação de ator autenticado (`identity.Actor`), pronto para APIs Go puras ou backends **Laravel Go**.
