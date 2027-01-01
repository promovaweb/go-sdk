---
name: go-sdk-server
description: Guia de uso de github.com/promovaweb/go-sdk/server para expor servidor HTTP com rotas /api/v1, especificação OpenAPI e SPA embutido diretamente sobre github.com/promovaweb/go-sdk/mcp.
---

# Usar `server`

O módulo `github.com/promovaweb/go-sdk/server` expõe um servidor HTTP completo
construído diretamente sobre `github.com/promovaweb/go-sdk/mcp`, reunindo no
mesmo binário o endpoint `/mcp`, a API REST `/api/v1`, a especificação OpenAPI
e o SPA embutido.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/server
go get github.com/promovaweb/go-sdk/mcp
```

## Arquitetura sobre `go-sdk/mcp`

Em vez de duplicar regras de negócio entre REST e MCP, `go-sdk/server` consome
o catálogo (`Catalog()`) e a invocação in-process (`CallTool`) do servidor MCP:

- **`/mcp`**: Streamable HTTP MCP com autenticação OAuth 2.1 e sessões gerenciadas pelo `go-sdk/mcp`.
- **`/api/v1`**: rotas HTTP tipadas que executam operações pelo mesmo pipeline de validação, permissões e auditoria.
- **OpenAPI**: documentação OpenAPI gerada a partir dos contratos registrados, mantendo REST e MCP alinhados.
- **SPA embutido**: serve os ativos de front-end (`embed.FS`) com fallback para `index.html`, sem acoplar código React/TypeScript dentro do monorepo Go.

## Middlewares e segurança

- Combine `tenant.Middleware` (`github.com/promovaweb/go-sdk/tenant`) e autenticação com `identity.WithActor` (`github.com/promovaweb/go-sdk/identity`) antes de encaminhar requisições para `/api/v1` e `/mcp`.
- Mantenha a política *fail-closed*: requisição sem tenant válido ou sem ator autorizado retorna erro HTTP adequado antes de alcançar qualquer handler de negócio.
- Configure bind, porta e origens permitidas por opções explícitas ou variáveis de ambiente documentadas.

## Uso nos alvos oficiais

- **Full-Stack Go Starter Kit**: ponto de entrada único para servir API `/api/v1`, OpenAPI, SPA embutido e `/mcp` no mesmo processo.
- **Laravel Go**: integra os handlers `net/http` de `server` e `mcp` ao roteamento e autenticação da aplicação.

## Verificação

Valide rotas `/api/v1`, OpenAPI, fallback de SPA, autenticação e isolamento de
tenant com `httptest.NewServer` ou `httptest.NewRecorder`, garantindo
`go test -race ./...` e `go vet ./...` 100% offline.
