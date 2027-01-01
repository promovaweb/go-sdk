# 0001 Bootstrap do monorepo e fundação inicial

Status: done
Release: v0.1.0

## Objetivo

Inicializar o monorepo multi-módulo `github.com/promovaweb/go-sdk` (MIT) com governança, CI, script de release em Node.js e os três primeiros pacotes de fundação: `identity`, `tenant` e `vault`.

## Módulos afetados

- Raiz (`README.md`, `LICENSE`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, `Makefile`, `go.work`, `scripts/release.mjs`, `.github/workflows/ci.yml`)
- `identity/go.mod`
- `tenant/go.mod`
- `vault/go.mod`

## Requisitos

- R1: `identity` expõe `Actor`, `ActorType`, helpers de `context.Context`, roles, scopes e clonagem defensiva em stdlib pura.
- R2: `tenant` expõe validação de tenant ID, contexto fail-closed e middleware `net/http` em stdlib pura.
- R3: `vault` expõe resolução de caminhos, criptografia AES-256-GCM, rotação de chave mestra, `Mask()` e `settings.toml`.
- R4: `make test` (`go test -race ./...`) e `make vet` (`go vet ./...`) passam em todos os módulos.

## Uso

```go
ctx, _ := tenant.WithTenant(context.Background(), "acme-prod")
ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_1", Type: identity.TypeUser})
```

## Superfície

| Módulo / Nome | Mudança | Descrição |
| --- | --- | --- |
| `identity.Actor` | novo | Modelo imutável de ator em `context.Context` |
| `tenant.Middleware` | novo | Middleware HTTP fail-closed com extratores plugáveis |
| `vault.Store` / `vault.Mask` | novo | Cofre cifrado AES-256-GCM e `settings.toml` |

## Operação / HTTP

Middleware `tenant.Middleware` retorna HTTP 400 por padrão quando o tenant está ausente ou inválido.

## Variáveis

Overrides opcionais de diretório de configuração suportados por `vault.NewPaths`.

## Erros

| Situação | Erro |
| --- | --- |
| Tenant ausente no contexto | `tenant.ErrMissingTenant` |
| Tenant inválido | `tenant.ErrInvalidTenant` |

## Testes

- [x] R1: `identity` unit tests (`go test -race ./...`)
- [x] R2: `tenant` context & middleware tests (`go test -race ./...`)
- [x] R3: `vault` encryption, key rotation & settings tests (`go test -race ./...`)
- [x] R4: `make test && make vet`

## Tarefas

- [x] Bootstrap do monorepo (`fdb2aa2`)
- [x] Módulo `identity` (`ce5974d`)
- [x] Módulo `tenant` (`a0513aa`)
- [x] Módulo `vault` (`d4826df`)
- [x] Release `v0.1.0` publicada (`f434a56`)

## Notas

- 2027-01-01: Registrada retroativamente na adoção do `sdk-spec` logo após a publicação da `v0.1.0`.
