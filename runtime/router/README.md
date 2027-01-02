# `router`: Sistema de Rotas sobre `http.ServeMux`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/router.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/router)

O pacote `router` oferece ergonomia para roteamento HTTP, grupos aninhados, composição de middlewares, recursos RESTful, rotas nomeadas e helpers de JSON sobre o `http.ServeMux` nativo do Go 1.27, construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

Ele mantém compatibilidade total com `http.Handler` e `http.HandlerFunc`, permitindo compor facilmente middlewares de autenticação, isolamento multi-tenant (`tenant`) e controle de acesso (`authz`) sem acoplar o domínio a roteadores de terceiros.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/router
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/router`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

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

## Uso Básico

```go
package main

import (
	"log"
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/router"
)

func main() {
	r := router.New()
	r.Use(router.RequestID("X-Request-ID"), router.Recover())

	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		_ = router.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}).Name("health")

	log.Fatal(http.ListenAndServe(":8080", r))
}
```

---

## Exemplos Completos

### Grupos Aninhados, Middlewares com `tenant`/`authz` e Rotas Nomeadas

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/router"
)

func TenantMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Tenant-ID") == "" {
			_ = router.Error(w, http.StatusBadRequest, "missing_tenant", "cabeçalho X-Tenant-ID obrigatório")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequirePermission(permission string) router.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Permission") != permission {
				_ = router.Error(w, http.StatusForbidden, "forbidden", "permissão insuficiente")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func buildRouter() *router.Router {
	r := router.New()
	r.Use(router.RequestID(""), router.Recover())

	r.Group("/api/v1", func(v1 *router.Router) {
		v1.Group("/billing", func(billing *router.Router) {
			billing.Get("/invoices/{id}", func(w http.ResponseWriter, req *http.Request) {
				id := router.Param(req, "id")
				_ = router.JSON(w, http.StatusOK, map[string]string{"invoice_id": id})
			}).Name("invoices.show")
		}, RequirePermission("invoices:read"))
	}, TenantMiddleware)

	// Geração reversa de URL com escape automático de parâmetros.
	path, _ := r.URL("invoices.show", "id", "inv_01")
	fmt.Println(path) // /api/v1/billing/invoices/inv_01

	return r
}
```

### Recurso RESTful (`Resource`) e Decodificação de JSON

```go
type CreateInvoiceInput struct {
	CustomerID string `json:"customer_id"`
	Amount     int64  `json:"amount"`
}

func registerInvoices(r *router.Router) {
	r.Resource("/api/v1/invoices", router.ResourceController{
		Index: func(w http.ResponseWriter, req *http.Request) {
			_ = router.JSON(w, http.StatusOK, []string{})
		},
		Create: func(w http.ResponseWriter, req *http.Request) {
			input, err := router.DecodeJSON[CreateInvoiceInput](req, 1<<20, router.DisallowUnknownFields())
			if err != nil {
				_ = router.Error(w, http.StatusBadRequest, "invalid_json", err.Error())
				return
			}
			_ = router.JSON(w, http.StatusCreated, input)
		},
		Show: func(w http.ResponseWriter, req *http.Request) {
			_ = router.JSON(w, http.StatusOK, map[string]string{"id": router.Param(req, "id")})
		},
		Delete: func(w http.ResponseWriter, req *http.Request) {
			router.NoContent(w)
		},
	})
}
```

---

## Referência da API

### Criação e Roteamento

- **`New(opts ...Option) *Router`**: cria um novo roteador apoiado por `http.ServeMux`.
- **`WithMux(mux *http.ServeMux) Option`**: injeta um `http.ServeMux` customizado.
- **`(r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request)`**: implementa `http.Handler` aplicando middlewares globais em ordem.
- **`(r *Router) Use(mws ...Middleware)`**: registra middlewares globais (no router raiz) ou no grupo atual.
- **`(r *Router) Group(prefix string, fn func(r *Router), mws ...Middleware)`**: cria subgrupo com prefixo e herança de middlewares.
- **`(r *Router) Get/Post/Put/Patch/Delete(pattern string, h http.HandlerFunc, mws ...Middleware) *Route`**: registra rotas para cada verbo HTTP.
- **`(r *Router) Handle(method, pattern string, h http.Handler, mws ...Middleware) *Route`**: registra um `http.Handler` para método e padrão arbitrários.
- **`(r *Router) Resource(prefix string, ctrl ResourceController, mws ...Middleware)`**: registra `GET /`, `POST /`, `GET /{id}`, `PUT /{id}`, `PATCH /{id}` e `DELETE /{id}` para cada handler não-nil.
- **`(rt *Route) Name(name string) *Route`**: associa um nome à rota para geração reversa.
- **`(r *Router) URL(name string, params ...string) (string, error)`**: resolve uma rota nomeada escapando parâmetros com `url.PathEscape`.
- **`(r *Router) Routes() []RouteInfo`**: retorna cópia defensiva das rotas registradas (método, padrão e nome).

### Helpers de Requisição e Resposta

- **`Param(r *http.Request, name string) string`**: lê o parâmetro de rota via `r.PathValue(name)`.
- **`DecodeJSON[T any](r *http.Request, maxBytes int64, opts ...DecodeOption) (T, error)`**: decodifica o corpo JSON com limite opcional via `http.MaxBytesReader`.
- **`DisallowUnknownFields() DecodeOption`**: rejeita campos desconhecidos no JSON.
- **`JSON(w http.ResponseWriter, status int, data any) error`**: serializa e envia resposta JSON com `Content-Type: application/json; charset=utf-8`.
- **`Error(w http.ResponseWriter, status int, code, message string) error`**: escreve erro estruturado `{"error":{"code":...,"message":...}}`.
- **`NoContent(w http.ResponseWriter)`**: envia HTTP `204 No Content`.

### Middlewares Prontos

- **`Recover() Middleware`**: captura panics e responde `500 Internal Server Error` em JSON estruturado sem encerrar o servidor.
- **`RequestID(header string) Middleware`**: propaga ou gera um identificador único no cabeçalho (padrão `X-Request-ID`) e no contexto da requisição.
- **`RequestIDFromContext(ctx context.Context) string`**: recupera o identificador armazenado pelo middleware `RequestID`.

### Erros Sentinela

- **`ErrRouteNotFound`**: rota nomeada inexistente em `URL`.
- **`ErrInvalidParams`**: parâmetros em `URL` fora do formato chave/valor.
- **`ErrMissingParam`**: parâmetro obrigatório do padrão ausente na chamada a `URL`.
- **`ErrEmptyBody`**: requisição ou corpo `nil` passado a `DecodeJSON`.

---

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

