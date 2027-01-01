# Changelog

Todas as mudanças relevantes deste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/),
e este projeto adere ao [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [Unreleased]

## [0.2.0] - 2027-01-01

### Added
- Marca institucional Brandfy (`brand/logo/`) com logos light/dark, ícones e social card, separada do mascote Go Gopher (`brand/mascot/gopher-promovaweb.png`).
- Skill única orquestradora `skills/go-sdk/` com referências sob demanda em `skills/go-sdk/references/` (`identity-tenant`, `vault`, `mcp`, `cli`, `tui`, `server`), compatível com Antigravity (`agy`), Claude Code e Codex.
- `mcp/v0.2.0` e `mcp/store/sqlite/v0.2.0`: servidor MCP com OAuth 2.1, permissões, confirmação vinculada à prévia, integração com `identity/` e `tenant/`, Resources, Prompts, Completion, `Catalog()`, `CallTool` in-process e hooks HTTP/OAuth.
- `cli/v0.2.0`: motor reutilizável de CLI (Cobra, OpenCLI, `--json`, `--skill`, exit codes).
- `tui/v0.2.0`: motor visual Bubble Tea v2 (shell, componentes, overlays, tema e frame harness).
- `server/v0.2.0`: servidor HTTP (`/api/v1`, OpenAPI, SPA `fs.FS`) construído diretamente sobre `go-sdk/mcp`.

## [0.1.0] - 2027-01-01

### Added
- Bootstrap inicial do monorepo multi-módulo `github.com/promovaweb/go-sdk` (licença MIT, `Makefile`, `go.work`, `scripts/release.mjs`, CI multi-módulo).
- Logo oficial do mascote Go Gopher com os óculos da Promovaweb (`brand/logo/gopher-promovaweb.png`).
- `identity` (`github.com/promovaweb/go-sdk/identity`): modelo imutável de `Actor` e helpers de `context.Context` em stdlib pura.
- `tenant` (`github.com/promovaweb/go-sdk/tenant`): contexto multi-tenant *fail-closed*, validação de ID e middleware `net/http` em stdlib pura.
- `vault` (`github.com/promovaweb/go-sdk/vault`): cofre cifrado AES-256-GCM, rotação de chave mestra, `Mask()` e `settings.toml` extraídos e generalizados do Termfy Go.
