# Família `runtime/` — Superfícies de Entrada e Saída

Superfícies de execução e rede do **Promovaweb Go SDK** para construir servidores HTTP, APIs REST, servidores MCP, CLIs, interfaces de terminal (TUI), barramentos SSE, executores de agentes headless, especificações OpenAPI 3.1, gateways anti-SSRF e receptores/despachantes de webhooks.

Quase todos os pacotes de transporte e protocolo desta família utilizam apenas a biblioteca padrão do Go (*stdlib pura*), mantendo binários enxutos e testáveis offline em **Termfy Go**, **Full-Stack Go** e **Laravel Go**.

---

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

---

## Módulos disponíveis

- **[`runtime/mcp`](mcp/README.md)** + **[`runtime/mcp/store/sqlite`](mcp/store/sqlite/README.md)** — Servidor MCP (STDIO e Streamable HTTP) com OAuth 2.1, permissões em duas camadas, confirmações com prévia, Resources, Prompts, Completion, `Catalog()` e execução in-process.
- **[`runtime/cli`](cli/README.md)** — Motor de CLIs com saída `--json`, OpenCLI, documentação embutida `--skill`, autocomplete e exit codes padronizados.
- **[`runtime/tui`](tui/README.md)** — Motor visual em Bubble Tea v2 com shell, componentes, overlays, tema e testes por frame.
- **[`runtime/server`](server/README.md)** — Servidor HTTP unificado com `/api/v1`, OpenAPI 3.1 automático, SPA embutida e endpoint `/mcp`.
- **[`runtime/router`](router/README.md)** — Roteador ergonômico sobre `http.ServeMux` com grupos aninhados, `Resource`, rotas nomeadas e helpers JSON. *(stdlib pura)*
- **[`runtime/api`](api/README.md)** — Cliente HTTP REST reutilizável com `Secret` redigido, `APIError`, `Page[T]` e retry seguro em `GET`/`HEAD`. *(stdlib pura)*
- **[`runtime/webhooks`](webhooks/README.md)** — Assinatura/verificação HMAC-SHA256 em tempo constante, proteção contra replay, deduplicação e `Dispatcher` outbound. *(stdlib pura)*
- **[`runtime/events`](events/README.md)** — Barramento de eventos multi-tenant *fail-closed* com wildcards, ring buffer de replay e `SSEHandler` (`Last-Event-ID` + keepalive). *(stdlib pura)*
- **[`runtime/agentrun`](agentrun/README.md)** — Executor headless de processos e agentes CLI com streaming linha a linha, `Timeout`/`IdleTimeout`, `RunParallel` e `FakeBackend`. *(stdlib pura)*
- **[`runtime/openapi`](openapi/README.md)** — Builder, parser e validador OpenAPI 3.1 com catálogo de operações e handler HTTP `/openapi.json` com ETag. *(stdlib pura)*
- **[`runtime/proxy`](proxy/README.md)** — Reverse proxy / gateway HTTP com bloqueio anti-SSRF, injeção de credenciais sem vazamento e hook de auditoria. *(stdlib pura)*

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/mcp
go get github.com/promovaweb/go-sdk/runtime/cli
go get github.com/promovaweb/go-sdk/runtime/tui
go get github.com/promovaweb/go-sdk/runtime/server
go get github.com/promovaweb/go-sdk/runtime/router
go get github.com/promovaweb/go-sdk/runtime/api
go get github.com/promovaweb/go-sdk/runtime/webhooks
go get github.com/promovaweb/go-sdk/runtime/events
go get github.com/promovaweb/go-sdk/runtime/agentrun
go get github.com/promovaweb/go-sdk/runtime/openapi
go get github.com/promovaweb/go-sdk/runtime/proxy
```

- **Versão mínima do Go:** `go 1.27`
- **Isolamento:** cada pacote possui `go.mod` independente.

---

## Como Escolher a Superfície Certa

| Cenário | Combinação recomendada |
| --- | --- |
| CLI / automação local | `runtime/cli` + `runtime/agentrun` |
| Interface interativa no terminal | `runtime/tui` + `runtime/cli` |
| Ferramentas para agentes de IA | `runtime/mcp` (+ `runtime/mcp/store/sqlite`) |
| Web / API SaaS | `runtime/server` + `runtime/router` + `runtime/openapi` + `runtime/events` |
| Integrações externas seguras | `runtime/api` + `runtime/webhooks` + `runtime/proxy` |

---

## Arquitetura e Segurança

- **Verificação criptográfica em tempo constante:** `runtime/webhooks` usa `hmac.Equal`, janela de tolerância contra replay e rotação de múltiplos segredos ativos.
- **Anti-SSRF nativo:** `runtime/proxy` bloqueia destinos privados, *loopback*, *link-local* e metadados de nuvem tanto na configuração quanto na discagem DNS.
- **Multi-tenancy *fail-closed*:** `runtime/events` exige tenant válido via `core/tenant` e isola assinantes e replay por tenant.
- **Limites de recursos:** `runtime/agentrun` aplica `MaxOutputBytes`, `Timeout` e `IdleTimeout`; `runtime/webhooks` aplica `MaxBodyBytes`; `runtime/proxy` aplica `MaxBodyBytes` e `Timeout`.
- **Cache condicional:** `runtime/openapi` pré-serializa o schema e serve `ETag` SHA-256 com suporte a `304 Not Modified`.

---

## Exemplos de Composição

### 1. API HTTP com OpenAPI 3.1 + SSE Multi-Tenant

```go
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/runtime/events"
	"github.com/promovaweb/go-sdk/runtime/openapi"
)

func main() {
	bus := events.NewBus(events.WithReplaySize(128))
	defer bus.Close()

	doc := openapi.NewDocument("Demo API", "1.0.0").
		AddServer("http://localhost:8080", "Local")

	mux := http.NewServeMux()
	mux.Handle("/openapi.json", openapi.Handler(doc))
	mux.Handle("/events", events.SSEHandler(bus, "app.*", events.WithKeepAlive(15*time.Second)))

	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

### 2. Gateway Seguro + Receptor de Webhooks

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/runtime/proxy"
	"github.com/promovaweb/go-sdk/runtime/webhooks"
)

func main() {
	gw, err := proxy.New(proxy.Config{
		TargetURL:   "https://api.exemplo.com",
		StripPrefix: "/bridge",
		AuthType:    proxy.AuthBearer,
		AuthSecret:  os.Getenv("UPSTREAM_TOKEN"),
		Timeout:     10 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}

	wh := webhooks.NewHandler(webhooks.ReceiverConfig{
		Secret:    os.Getenv("WEBHOOK_SECRET"),
		Tolerance: 5 * time.Minute,
		Deduper:   webhooks.NewMemoryDeduper(),
	}, func(_ context.Context, ev webhooks.Event) error {
		log.Printf("webhook recebido: id=%s type=%s", ev.ID, ev.Type)
		return nil
	})

	mux := http.NewServeMux()
	mux.Handle("/bridge/", gw)
	mux.Handle("/webhooks", wh)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

---

## Testes Offline

```bash
for m in runtime/*/; do
  if [ -f "$m/go.mod" ]; then
    echo "=== $m ==="
    (cd "$m" && GOWORK=off go vet ./... && GOWORK=off go test -race ./...)
  fi
done
```

---

## Licença

Distribuído sob a licença [MIT](../LICENSE). Copyright (c) 2027 Promovaweb.
