# 0004 Histórico transcrito do motor MCP (`go-sdk-mcp`)

Status: done
Release: v0.2.0

## Objetivo

Transcrever na linha do tempo oficial de `sdkspec/` os contratos, requisitos e entregas consolidadas do motor MCP (`mcp/` e `mcp/store/sqlite/`), originalmente especificados em `go-sdk-mcp` (specs 0001 a 0008).

## Módulos afetados

- `mcp/go.mod`
- `mcp/store/sqlite/go.mod`

## Requisitos

- R1 (base stdio): servidor MCP stdio sobre `modelcontextprotocol/go-sdk`, registro tipado de tools, validação estrita de JSON Schema (`additionalProperties` rejeitado por padrão) e respostas estruturadas de erro.
- R2 (HTTP e Auth): transporte Streamable HTTP (`/mcp`), autenticação por API Key com rate limiter, OAuth 2.1 completo (PKCE, CIMD, JWKS, client assertions, redirect allowlist, login HTML, External OAuth) e lojas de estado (`store/memory` e `store/sqlite`).
- R3 (ergonomia e segurança): sistema de módulos (`Module`), registro multiconta (`accounts.Registry`), permissões em duas camadas (servidor + por requisição), validação de URLs (`urlcheck`) e rate limit por principal.
- R4 (confirmação vinculada à prévia): confirmação obrigatória para operações destrutivas/financeiras com prévia vinculada (`preview` + `confirm` com deduplicação e detecção de alteração entre prévia e confirmação).
- R5 (documentação e redação): geração de documentação de tools (`tooldocs`), redação de segredos em prévias e logs, e harness de testes (`mcptest`).

## Uso

```go
srv := sdkmcp.NewServer(sdkmcp.Config{
    Name:    "promovaweb-mcp",
    Version: "0.2.0",
})
```

## Superfície

| Módulo / Nome | Mudança | Descrição |
| --- | --- | --- |
| `mcp` | novo | Servidor MCP, schema, permissões, preview/confirm, ratelimit, module, stdio |
| `mcp/auth` e `mcp/auth/oauth` | novo | API Key, OAuth 2.1, CIMD, JWKS, client assertion, rate limiter |
| `mcp/httpserver` | novo | Transporte Streamable HTTP com hooks de middleware e sessão |
| `mcp/accounts` | novo | Registro multiconta para connectors |
| `mcp/store/memory` e `mcp/store/sqlite` | novo | Persistência de tokens/sessões OAuth e confirmações |
| `mcp/mcptest` e `mcp/tooldocs` | novo | Harness de testes de contrato MCP e gerador de docs de tools |

## Operação / HTTP

Transporte stdio e Streamable HTTP (`/mcp`, `/.well-known/oauth-*`, `/oauth/*`).

## Variáveis

Configuração via structs Go (sem leitura implícita de credenciais do ambiente em testes).

## Erros

| Situação | Erro |
| --- | --- |
| Argumentos fora do JSON Schema | erro de validação estruturado |
| Permissão negada | erro de autorização estruturado |
| Confirmação ausente ou prévia alterada | erro de confirmação/prévia pendente |

## Testes

- [x] R1..R5: `go test -race ./...` em `mcp/` (`mcp`, `accounts`, `auth`, `auth/oauth`, `httpserver`, `mcptest`, `store/memory`, `tooldocs`)
- [x] R2: `go test -race ./...` em `mcp/store/sqlite/`

## Tarefas

- [x] Migrar código e testes de `go-sdk-mcp` para `mcp/` e `mcp/store/sqlite/` (`847960f`)
- [x] Integrar `identity/` e `tenant/` + adicionar Resources, Prompts, Completion, `Catalog()` e `CallTool` in-process
- [x] Transcrever histórico de specs diretamente na linha do tempo de `sdkspec/`

## Notas

- 2027-01-01: Consolida na linha do tempo de `sdkspec/` as entregas 0001-base-stdio, 0002-http-auth, 0003-sdk-ergonomics-and-safety, 0004-preview-bound-confirmation, 0005-confirmacao-inteira, 0006-tooldocs-previas-redacao, 0007-documentacao-marca-colaboracao-ci e 0008-guia-agentes.
