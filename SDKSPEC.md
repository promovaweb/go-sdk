# Promovaweb Go SDK — SDKSPEC

Especificação viva do monorepo multi-módulo `github.com/promovaweb/go-sdk`. Toda modificação, melhoria, novidade, novo módulo ou connector é registrado primeiro em `sdkspec/NNNN-slug.md`.

## Monorepo

| Campo | Valor |
| --- | --- |
| Repositório | `github.com/promovaweb/go-sdk` |
| Go mínimo | `1.27` |
| Licença | MIT |
| Isolamento | `go.mod` independente por módulo e connector |
| Alvos oficiais | Termfy Go, Full-Stack Go Starter Kit e Laravel Go |

## Objetivo

Unificar a fundação Go da Promovaweb (`identity`, `tenant`, `vault`, `mcp`, `cli`, `tui`, `server`), os módulos de domínio (`modules/`), os connectors externos (`connectors/`), as skills para agentes (`skills/`) e o CLI `gosdk` (`cmd/gosdk`) em um único monorepo multi-módulo com versionamento sincronizado.

## Requisitos

- P1: cada módulo e cada connector possui `go.mod` próprio, sem diretivas `replace` em commits publicados.
- P2: `identity/`, `tenant/` e todos os clients em `connectors/<sistema>` usam apenas stdlib pura.
- P3: `mcp/` nunca puxa Bubble Tea (`tui/`) nem Cobra (`cli/`).
- P4: 100% dos testes rodam offline (`go test -race ./...` e `go vet ./...`), sem chamar APIs reais nem ler credenciais do usuário.
- P5: toda alteração no repositório possui uma spec em `sdkspec/NNNN-slug.md`, registrada neste arquivo e citada no `CHANGELOG.md`.
- P6: código Go e comentários em inglês; README, docs, skills e specs em português.

## Fora do escopo

- Componentes React/SPA/Inertia (vivem em repositório/registry próprio de front-end).
- Scripts auxiliares em Python (somente Node.js para automação).

## Módulos

| Módulo | Import path | Dependências | Spec | Status |
| --- | --- | --- | --- | --- |
| `identity` | `github.com/promovaweb/go-sdk/identity` | stdlib pura | 0001 | pronto |
| `tenant` | `github.com/promovaweb/go-sdk/tenant` | stdlib pura | 0001 | pronto |
| `vault` | `github.com/promovaweb/go-sdk/vault` | `toml`, `x/crypto` | 0001 | pronto |
| `mcp` | `github.com/promovaweb/go-sdk/mcp` | `modelcontextprotocol/go-sdk`, `jwt`, `x/crypto` | 0003 | planejado |
| `mcp/store/sqlite` | `github.com/promovaweb/go-sdk/mcp/store/sqlite` | `modernc.org/sqlite` | 0003 | planejado |
| `cli` | `github.com/promovaweb/go-sdk/cli` | `spf13/cobra` | 0003 | planejado |
| `tui` | `github.com/promovaweb/go-sdk/tui` | `charm.land/*` v2 | 0003 | planejado |
| `server` | `github.com/promovaweb/go-sdk/server` | `go-sdk/mcp` | 0003 | planejado |

## Specs

| ID | Título | Release | Status |
| --- | --- | --- | --- |
| 0001 | Bootstrap do monorepo e fundação inicial (identity, tenant, vault) | v0.1.0 | done |
| 0002 | Marca oficial Brandfy (logo, ícones, social card) e mascote Gopher | v0.2.0 | done |
| 0003 | Fundação MCP, CLI, TUI e Server | v0.2.0 | in_progress |
| 0004 | Histórico transcrito do motor MCP (`go-sdk-mcp`) | v0.2.0 | done |

## Notas

- 2027-01-01: Contrato `sdk-spec` adotado por orientação do Luiz como porta obrigatória para 100% das mudanças do repositório, evoluído a partir do `pkgspec` de `go-sdk-skills`.
