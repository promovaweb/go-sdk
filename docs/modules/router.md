# `runtime/router` — Roteador Ergonômico sobre `http.ServeMux`

## Visão Geral e Casos de Uso

O pacote `runtime/router` adiciona ergonomia moderna sobre o `http.ServeMux` nativo do Go: grupos aninhados com prefixo e middlewares herdados, registro RESTful com `Resource`, rotas nomeadas com geração reversa de URL (`URL()`), middlewares utilitários e helpers JSON. É **stdlib pura**.

- **Termfy Go**: monta endpoints HTTP locais para webhooks, healthchecks e dashboards embutidos sem puxar frameworks externos.
- **Full-Stack Go**: organiza rotas `/api/v1` em grupos autenticados, multi-tenant e auditados combinando `core/identity`, `core/tenant` e `core/authz`.
- **Laravel Go**: oferece `ResourceController` (`Index`, `Create`, `Show`, `Update`, `Patch`, `Delete`) e `Route.Name(...)` para URLs reversas seguras.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/router
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Cadeia de middlewares determinística**: middlewares globais (`Use` no raiz) envolvem o `http.ServeMux` na ordem de registro; middlewares de grupo e de rota são aplicados de fora para dentro sem mutar o slice do grupo pai.
- **Escape automático em URLs reversas**: `Router.URL(name, params...)` aplica `url.PathEscape` nos parâmetros `{nome}`, prevenindo injeção de caminho.
- **Inspeção segura**: `Routes()` retorna snapshot com `Method`, `Pattern` e `Name` de todas as rotas registradas.
- **Concorrência segura**: o registro de rotas, nomes e middlewares globais é protegido por `sync.RWMutex`.

## Exemplos Completos de Código em Go

### Exemplo 1: Grupos aninhados, `Resource` e rotas nomeadas

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/router"
)

func main() {
	r := router.New()

	r.Group("/api/v1", func(v1 *router.Router) {
		v1.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}).Name("api.health")

		v1.Resource("/items", router.ResourceController{
			Index: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) },
			Show:  func(w http.ResponseWriter, req *http.Request) { _, _ = w.Write([]byte(req.PathValue("id"))) },
		})
	})

	u, _ := r.URL("api.health")
	fmt.Println("health URL:", u)
	_ = http.ListenAndServe(":8080", r)
}
```

### Exemplo 2: Integrando com `http.ServeMux` existente

```go
package main

import (
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/router"
)

func main() {
	mux := http.NewServeMux()
	r := router.New(router.WithMux(mux))
	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		_, _ = w.Write([]byte("user=" + req.PathValue("id")))
	}).Name("users.show")

	_ = http.ListenAndServe(":8080", mux)
}
```

## Referência Completa da API

### Erros sentinela

- `ErrRouteNotFound` — rota nomeada não encontrada.
- `ErrInvalidParams` — parâmetros de `URL()` não foram passados em pares chave/valor.
- `ErrMissingParam` — parâmetro obrigatório ausente ao montar URL reversa.

### Tipos e métodos principais

- `Middleware`: `func(http.Handler) http.Handler`.
- `Option`: `WithMux(mux *http.ServeMux)`.
- `RouteInfo`: `{Method, Pattern, Name}`.
- `Route`: `Name(name string) *Route`.
- `ResourceController`: `{Index, Create, Show, Update, Patch, Delete http.HandlerFunc}`.
- `Router`:
  - `New(opts ...Option) *Router`
  - `ServeHTTP(w http.ResponseWriter, req *http.Request)`
  - `Use(mws ...Middleware)`
  - `Group(prefix string, fn func(r *Router), mws ...Middleware)`
  - `Handle(method, pattern string, h http.Handler, mws ...Middleware) *Route`
  - `Get`, `Post`, `Put`, `Patch`, `Delete(pattern string, h http.HandlerFunc, mws ...Middleware) *Route`
  - `Resource(prefix string, ctrl ResourceController, mws ...Middleware)`
  - `URL(name string, params ...string) (string, error)`

## Testes Offline

```bash
cd runtime/router && go test -race ./...
```

- Use `httptest.NewRequest` + `httptest.NewRecorder` diretamente contra `r.ServeHTTP(rec, req)` para testar grupos, precedência de middlewares e `ResourceController` sem abrir sockets TCP.
