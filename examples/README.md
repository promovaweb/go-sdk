# `github.com/promovaweb/go-sdk/examples`

Exemplos executáveis e testáveis demonstrando como combinar os módulos do `go-sdk` em cenários reais de HTTP multi-tenant e servidores Super-MCP unificados.

## Pré-requisitos e execução

Requer Go `1.27+`. A partir do diretório `examples/`:

```bash
cd examples
go test ./...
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

## Exemplos disponíveis

### 1. `http-tenant` — API HTTP multi-tenant fail-closed com `identity` e `tenant`

Localização: [`examples/http-tenant/main.go`](./http-tenant/main.go)

Demonstra como montar um roteador HTTP padrão (`net/http.ServeMux`) com:
- Extração e validação fail-closed de tenant via `tenant.Middleware(tenant.HeaderExtractor(tenant.DefaultHeader))` — requisições sem `X-Tenant-ID` válido são rejeitadas com `400 Bad Request` antes de chegar aos handlers de negócio.
- Propagação de `identity.Actor` no `context.Context` a partir dos cabeçalhos `X-Actor-ID` e `X-Actor-Email` (ou `identity.Anonymous()` quando ausente).
- Rota `GET /api/v1/me` exigindo tenant (`tenant.Require`) e ator autenticado (`actor.IsAuthenticated()`), retornando JSON com `tenant_id` e `actor`.

Como executar:

```bash
cd examples
go run ./http-tenant
```

Teste rápido com `curl`:

```bash
curl -H "X-Tenant-ID: acme" \
     -H "X-Actor-ID: user-42" \
     -H "X-Actor-Email: maria@acme.com" \
     http://127.0.0.1:8081/api/v1/me
```

### 2. `super-mcp` — Servidor unificado Super-MCP + HTTP combinando Asaas e Hotmart

Localização: [`examples/super-mcp/main.go`](./super-mcp/main.go)

Demonstra como compor múltiplos conectores em um único `*server.Server`:
- Registro de contas sandbox nos conectores `connectors/asaas/mcp` e `connectors/hotmart/mcp` com segredos tipados (`asaas.NewSecret`, `hotmart.NewSecret`).
- Montagem do `*mcp.Server` unificado com `sdkmcp.WithBranding` e `sdkmcp.WithModule(...)`.
- Exposição simultânea de:
  - `GET /healthz` e `GET /api/v1/status`
  - `GET /api/v1/tools`, `POST /api/v1/tools/{name}` e `GET /api/v1/openapi.json`
  - Endpoint MCP sobre HTTP em `/mcp` protegido por `httpserver.Config` com verificador Bearer (`auth.SafeEqual`) e modo `Stateless: true`, `JSONResponse: true`.
- Encerramento gracioso via `signal.NotifyContext` e `srv.Shutdown`.

Como executar:

```bash
cd examples
go run ./super-mcp
```

Teste rápido com `curl`:

```bash
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/api/v1/tools
curl http://127.0.0.1:8080/api/v1/openapi.json
```

## Módulos utilizados

| Exemplo | Módulos do `go-sdk` |
| --- | --- |
| `http-tenant` | `identity`, `tenant` |
| `super-mcp` | `connectors/asaas`, `connectors/asaas/mcp`, `connectors/hotmart`, `connectors/hotmart/mcp`, `mcp`, `mcp/auth`, `mcp/httpserver`, `server` |

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

