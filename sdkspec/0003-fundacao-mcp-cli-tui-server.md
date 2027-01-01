# 0003 Fundação MCP, CLI, TUI e Server

Status: done
Release: v0.2.0

## Objetivo

Consolidar os quatro blocos restantes da fundação (`mcp/`, `mcp/store/sqlite/`, `cli/`, `tui/` e `server/`) dentro do monorepo `github.com/promovaweb/go-sdk`, integrados a `identity/` e `tenant/`, prontos para consumo por Termfy Go, Full-Stack Go e Laravel Go.

## Módulos afetados

- `mcp/go.mod` e `mcp/store/sqlite/go.mod`
- `cli/go.mod`
- `tui/go.mod`
- `server/go.mod`
- `go.work`, `README.md`, `CHANGELOG.md`, `SDKSPEC.md`

## Requisitos

- R1: `mcp/` e `mcp/store/sqlite/` migrados de `go-sdk-mcp`, integrados com `identity/` e `tenant/`, sem depender de Bubble Tea nem Cobra.
- R2: `mcp/` expõe Resources, Prompts, Completion, `Catalog()`, invocação in-process `CallTool` e hooks limpos de `http.Handler` / sessão OAuth.
- R3: `cli/` extrai o motor reutilizável de CLI (Cobra, OpenCLI, `--json`, `--skill`, exit codes) sem acoplar comandos de negócio.
- R4: `tui/` extrai o motor visual Bubble Tea v2 (shell, componentes, overlays, tema, harness por frame) sem acoplar telas de negócio.
- R5: `server/` extrai servidor HTTP (`/api/v1`, OpenAPI, SPA embutido) construído diretamente sobre `go-sdk/mcp`.

## Uso

```go
srv := mcp.NewServer(mcp.Config{Name: "my-app", Version: "1.0.0"})
catalog := srv.Catalog()
_ = catalog
```

## Superfície

| Módulo / Nome | Mudança | Descrição |
| --- | --- | --- |
| `mcp` / `mcp/store/sqlite` | novo | Servidor MCP + OAuth 2.1 + permissões + Resources/Prompts/Completion/Catalog/CallTool |
| `cli` | novo | Motor CLI com OpenCLI, `--json`, `--skill` e exit codes |
| `tui` | novo | Motor visual Bubble Tea v2 com harness por frame |
| `server` | novo | Servidor HTTP + `/api/v1` + OpenAPI + SPA sobre `go-sdk/mcp` |

## Operação / HTTP

Rotas `/mcp`, OAuth 2.1, `/api/v1` e OpenAPI servidas por `mcp/` e `server/`.

## Variáveis

Configurações de porta/bind/env opcionais documentadas em cada pacote.

## Erros

| Situação | Erro |
| --- | --- |
| Tool inexistente em `CallTool` | erro estruturado de ferramenta não encontrada |
| Permissão negada ou confirmação pendente | erro estruturado do pipeline `mcp` |

## Testes

- [x] R1, R2: `go test -race ./...` e `go vet ./...` em `mcp/` e `mcp/store/sqlite/`
- [x] R3: `go test -race ./...` e `go vet ./...` em `cli/`
- [x] R4: `go test -race ./...` e `go vet ./...` em `tui/`
- [x] R5: `go test -race ./...` e `go vet ./...` em `server/`

## Tarefas

- [x] Migrar e evoluir `mcp/` e `mcp/store/sqlite/` (`847960f`)
- [x] Extrair motor `cli/` (`031029a`)
- [x] Extrair motor `tui/` (`4900727`)
- [x] Extrair `server/` sobre `go-sdk/mcp` (`f1139fb`)
- [x] Validar `make test && make vet` e publicar release `v0.2.0`

## Notas

- 2027-01-01: Execução paralela em até 3 agentes (`mcp`, `cli`, `tui`) seguida de `server` sobre `mcp`.
