# Changelog

Todas as mudanças relevantes deste projeto serão documentadas neste arquivo.

O formato é baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/),
e este projeto adere ao [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [Unreleased]

## [0.1.0] - 2027-01-01

### Added
- Bootstrap inicial do monorepo multi-módulo `github.com/promovaweb/go-sdk` (MIT, `Makefile`, `go.work`, `scripts/release.mjs`, CI em `staging` e `main`, política de colaboração somente Issues, logo e mascote em `assets/`).
- `identity/v0.1.0`: modelo imutável de `Actor` e helpers de `context.Context` em stdlib pura.
- `tenant/v0.1.0`: contexto multi-tenant *fail-closed*, validação de ID e middleware `net/http` em stdlib pura.
- `vault/v0.1.0`: cofre cifrado AES-256-GCM, rotação de chave mestra, `Mask()` e `settings.toml`.
