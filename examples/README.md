# `github.com/promovaweb/go-sdk/examples`

Exemplos executaveis e testaveis demonstrando como combinar os modulos do **Promovaweb Go SDK** em
cenarios reais de APIs HTTP multi-tenant, servidores Super-MCP unificados, autenticacao fail-closed
e integracao com agentes de IA.

## Pre-requisitos e Execucao

Requer **Go 1.27+**. A partir do diretorio `examples/`:

```bash
cd examples
go vet ./...
go test -race -count=1 ./...
```

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Visao Geral de Seguranca dos Exemplos

Todos os exemplos seguem os mesmos principios de producao do SDK:

- **Fail-closed por padrao**: requisicoes sem tenant valido ou sem autenticacao sao bloqueadas antes
  de alcancar a logica de negocio.
- **Segredos tipados**: chaves de API usam tipos dedicados (`NewSecret`) que evitam vazamento em logs.
- **Encerramento gracioso**: servidores HTTP escutam sinais do sistema via `signal.NotifyContext`.
- **Testaveis offline**: nenhum exemplo exige acesso real a internet durante `go test`.

## Exemplos Disponiveis

### 1. `http-tenant` — API HTTP Multi-Tenant Fail-Closed

Localizacao: [`examples/http-tenant/main.go`](./http-tenant/main.go)

Demonstra como montar um roteador HTTP padrao (`net/http.ServeMux`) com:

- Extracao e validacao fail-closed de tenant via `tenant.Middleware(tenant.HeaderExtractor(tenant.DefaultHeader))`.
- Requisicoes sem `X-Tenant-ID` valido sao rejeitadas com `400 Bad Request`.
- Propagacao de `identity.Actor` no `context.Context` a partir de `X-Actor-ID` e `X-Actor-Email`.
- Rota `GET /api/v1/me` exigindo tenant (`tenant.Require`) e ator autenticado (`actor.IsAuthenticated()`).

Execucao e teste rapido:

```bash
cd examples
go run ./http-tenant
```

```bash
curl -H "X-Tenant-ID: acme" \
     -H "X-Actor-ID: user-42" \
     -H "X-Actor-Email: maria@acme.com" \
     http://127.0.0.1:8081/api/v1/me
```

### 2. `super-mcp` — Servidor Unificado Super-MCP + HTTP (Asaas + Hotmart)

Localizacao: [`examples/super-mcp/main.go`](./super-mcp/main.go)

Demonstra como compor multiplos conectores em um unico `*server.Server`:

- Registro de contas sandbox em `connectors/asaas/mcp` e `connectors/hotmart/mcp`.
- Montagem do `*mcp.Server` unificado com `sdkmcp.WithBranding` e `sdkmcp.WithModule(...)`.
- Exposicao simultanea de endpoints REST e MCP:
  - `GET /healthz` e `GET /api/v1/status`
  - `GET /api/v1/tools`, `POST /api/v1/tools/{name}` e `GET /api/v1/openapi.json`
  - Endpoint MCP sobre HTTP em `/mcp` protegido por Bearer (`auth.SafeEqual`) em modo `Stateless: true`.
- Encerramento gracioso via `signal.NotifyContext` e `srv.Shutdown`.

Execucao e teste rapido:

```bash
cd examples
go run ./super-mcp
```

```bash
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/api/v1/tools
curl http://127.0.0.1:8080/api/v1/openapi.json
```

## Padrao de Composicao Recomendado

### Como adicionar um novo conector ao Super-MCP

```go
package main

import (
	"context"
	"net/http"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
)

func buildServer(ctx context.Context, mods ...sdkmcp.Module) *server.Server {
	_ = ctx
	_ = mods
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return server.New(server.Config{Addr: ":8080"}, mux)
}
```

### Checklist de Webhooks em Producao

- Valide assinaturas HMAC ou tokens secretos em tempo constante (`crypto/subtle`).
- Resolva o tenant explicitamente e rejeite com `403 Forbidden` se ausente ou invalido.
- Persista o ID do evento processado para garantir idempotencia em reentregas.
- Responda `200 OK` rapidamente apos validar e enfileirar o processamento pesado.
- Nunca logue payloads completos contendo CPF/CNPJ, tokens ou dados de cartao.

## Modulos Utilizados

- `http-tenant`: `identity`, `tenant`.
- `super-mcp`: `connectors/asaas`, `connectors/asaas/mcp`, `connectors/hotmart`, `connectors/hotmart/mcp`, `mcp`, `mcp/auth`, `mcp/httpserver`, `server`.

## Testes Automatizados

```bash
cd examples
go vet ./...
go test -race -v ./...
```

## Licenca

Distribuido sob a licenca **MIT**. Consulte [LICENSE](../LICENSE) na raiz do repositorio.
