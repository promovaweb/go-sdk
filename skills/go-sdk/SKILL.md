---
name: go-sdk
description: Roteador principal do Promovaweb Go SDK (github.com/promovaweb/go-sdk). Use quando a pessoa quiser escolher módulos de fundação, estruturar módulos de domínio ou connectors, integrar o SDK em Termfy Go, Full-Stack Go ou Laravel Go, ou iniciar qualquer alteração no monorepo.
---

# Usar o Promovaweb Go SDK

Esta skill direciona o trabalho no monorepo multi-módulo
`github.com/promovaweb/go-sdk` e ajuda a escolher a skill certa para cada camada
da arquitetura.

## Arquitetura multi-módulo e isolamento

Cada pacote do monorepo mantém seu próprio `go.mod` com versionamento
sincronizado (`<módulo>/vX.Y.Z`). Ao importar um módulo, o projeto recebe apenas
as dependências daquele pacote:

- `identity/` e `tenant/`: biblioteca padrão do Go pura, sem dependências externas.
- `vault/`: cofre cifrado AES-256-GCM com dependências mínimas (`toml` e `x/crypto`).
- `mcp/`: servidor MCP sem acoplamento com Bubble Tea (`tui/`) nem Cobra (`cli/`).
- `mcp/store/sqlite/`: persistência SQLite separada em submódulo próprio.
- `cli/`: motor CLI sobre Cobra, OpenCLI, `--json`, `--skill` e códigos de saída.
- `tui/`: motor visual Bubble Tea v2 com shell, overlays e harness por frame.
- `server/`: servidor HTTP (`/api/v1`, OpenAPI e SPA embutido) construído sobre `go-sdk/mcp`.
- `modules/`: módulos de domínio reutilizáveis.
- `connectors/`: integrações externas com clients em biblioteca padrão pura e submódulo `/mcp` separado quando houver ferramentas MCP.

Nunca adicione diretivas `replace` em commits publicados. Para desenvolvimento
local no monorepo, use `go.work`.

## Mapa de skills

Escolha a skill conforme o objetivo da tarefa:

| Objetivo | Skill |
| --- | --- |
| Alterar código, docs, marca ou adicionar módulo/connector no `go-sdk` | `sdk-spec` |
| Propagar ator autenticado e contexto multi-tenant *fail-closed* | `go-sdk-identity-tenant` |
| Armazenar segredos cifrados, rotacionar chave mestra e ler `settings.toml` | `go-sdk-vault` |
| Construir CLIs com Cobra, OpenCLI, `--json`, `--skill` e exit codes | `go-sdk-cli` |
| Construir interfaces de terminal com Bubble Tea v2 | `go-sdk-tui` |
| Construir servidores MCP (stdio, HTTP, OAuth 2.1, permissões, confirmação) | `go-sdk-mcp` |
| Expor servidor HTTP (`/api/v1`, OpenAPI e SPA) sobre `go-sdk/mcp` | `go-sdk-server` |

## Uso nos alvos oficiais

- **Termfy Go**: combine `cli`, `tui`, `vault`, `identity`, `tenant` e `mcp` conforme o perfil do comando (headless só puxa `cli` e `vault`; modo interativo puxa `tui`).
- **Full-Stack Go Starter Kit**: combine `identity`, `tenant`, `mcp`, `mcp/store/sqlite` e `server` para entregar API `/api/v1`, OpenAPI, SPA embutido e endpoint `/mcp` no mesmo binário.
- **Laravel Go**: integre `identity` e `tenant` nos middlewares `net/http`, e exponha ferramentas de domínio via `mcp` e `server`.

## Obrigatoriedade do `sdk-spec` e fluxo de branches

No repositório `promovaweb/go-sdk`, toda alteração nasce em uma spec numerada em
`sdkspec/NNNN-slug.md` antes de editar código, documentação ou ativos visuais,
mantendo uma linha do tempo única e sequencial (sem subpasta `imported/`).
Consulte a skill `sdk-spec` e o índice `SDKSPEC.md` antes de iniciar qualquer
mudança.

Regras operacionais de entrega:

- **Branches e CI:** desenvolva em `dev` (1 commit por módulo ou connector), abra PR de `dev` para `staging` (aguarde a CI verde e faça merge) e depois abra PR de `staging` para `main` (aguarde a CI verde, faça merge e publique as tags sincronizadas e a GitHub Release). Nunca desenvolva direto na `main`.
- **Skills sempre atualizadas:** toda capacidade nova ou modificada recebe ou atualiza sua skill em `skills/`, compatível com Antigravity (`agy`), Claude Code e Codex.
- **Marca e mascote:** ativos institucionais ficam em `brand/logo/` e o mascote fica separado em `brand/mascot/`.
- **Automação:** scripts auxiliares usam exclusivamente Node.js.

## Verificação padrão

Antes de concluir qualquer entrega no monorepo, rode a suíte offline completa:

```bash
make test && make vet
```

Todos os testes rodam 100% offline, sem acessar APIs reais nem ler credenciais
da máquina local.
