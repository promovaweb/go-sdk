# Changelog

Todas as mudanças relevantes deste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/),
e este projeto adere ao [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [Unreleased]

## [0.1.0] - 2027-01-01

### Added
- Bootstrap inicial do monorepo multi-módulo `github.com/promovaweb/go-sdk` (licença MIT, `Makefile`, `go.work`, `scripts/release.mjs`, CI multi-módulo).
- Logo oficial do mascote Go Gopher com os óculos da Promovaweb (`brand/logo/gopher-promovaweb.png`).
- `identity` (`github.com/promovaweb/go-sdk/identity`): modelo imutável de `Actor` e helpers de `context.Context` em stdlib pura.
- `tenant` (`github.com/promovaweb/go-sdk/tenant`): contexto multi-tenant *fail-closed*, validação de ID e middleware `net/http` em stdlib pura.
- `vault` (`github.com/promovaweb/go-sdk/vault`): cofre cifrado AES-256-GCM, rotação de chave mestra, `Mask()` e `settings.toml` extraídos e generalizados do Termfy Go.
