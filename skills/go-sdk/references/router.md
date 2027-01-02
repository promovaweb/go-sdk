# `router`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/router`, Go 1.27, biblioteca padrão pura) que adiciona grupos aninhados, middlewares herdados, registro RESTful, rotas nomeadas e helpers JSON sobre `http.ServeMux`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/router
```

## Quando usar e integrações

Use `runtime/router` para estruturar APIs HTTP em Go sem dependências de frameworks externos, mantendo compatibilidade total com `http.Handler` e `http.ServeMux`.

- **`core/tenant`**: aplique o middleware de resolução de tenant em um grupo `/api/v1`.
- **`runtime/openapi`**: exponha `/openapi.json` com `openapi.Handler(doc)`.
- **`runtime/events`**: monte `events.SSEHandler(...)` dentro de um grupo autenticado.
- **`runtime/webhooks`**: registre `webhooks.NewHandler(...)` em rota pública dedicada com assinatura HMAC.

## Exemplo completo de uso

```go
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/router"
)

type createItemInput struct {
	Name string `json:"name"`
}

func main() {
	r := router.New()
	r.Use(router.Recover(), router.RequestID("X-Request-ID"))

	r.Group("/api/v1", func(v1 *router.Router) {
		v1.Get("/health", func(w http.ResponseWriter, req *http.Request) {
			router.JSON(w, http.StatusOK, map[string]any{
				"ok":         true,
				"request_id": router.RequestIDFromContext(req.Context()),
			})
		}).Name("api.health")

		v1.Resource("/items", router.ResourceController{
			Index: func(w http.ResponseWriter, _ *http.Request) {
				router.JSON(w, http.StatusOK, []string{})
			},
			Create: func(w http.ResponseWriter, req *http.Request) {
				in, err := router.DecodeJSON[createItemInput](req, 1<<20, router.DisallowUnknownFields())
				if err != nil {
					router.Error(w, http.StatusBadRequest, "invalid_json", err.Error())
					return
				}
				router.JSON(w, http.StatusCreated, in)
			},
			Show: func(w http.ResponseWriter, req *http.Request) {
				router.JSON(w, http.StatusOK, map[string]string{"id": router.Param(req, "id")})
			},
			Delete: func(w http.ResponseWriter, _ *http.Request) {
				router.NoContent(w)
			},
		})
	})

	u, err := r.URL("api.health")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("health URL:", u)
	log.Fatal(http.ListenAndServe(":8080", r))
}
```

## API principal

### Erros sentinela

- `ErrRouteNotFound` — nome de rota não registrado em `URL()`.
- `ErrInvalidParams` — argumentos de `URL()` não formam pares chave/valor.
- `ErrMissingParam` — parâmetro `{nome}` obrigatório ausente ao gerar URL reversa.

### Tipos e opções

- `Middleware`: `func(http.Handler) http.Handler`.
- `Option`: `WithMux(mux *http.ServeMux)` — integra sobre um `ServeMux` existente.
- `RouteInfo`: `{Method, Pattern, Name}`.
- `Route`: `Name(name string) *Route`.
- `ResourceController`: `{Index, Create, Show, Update, Patch, Delete http.HandlerFunc}` (registra apenas handlers não-nil).

### Métodos do `Router`

- `New(opts ...Option) *Router` (implementa `http.Handler`).
- `Use(mws ...Middleware)` — aplica middlewares globais em ordem determinística.
- `Group(prefix string, fn func(r *Router), mws ...Middleware)` — aninha prefixos e herda middlewares sem mutar o pai.
- `Handle(method, pattern string, h http.Handler, mws ...Middleware) *Route`
- `Get`, `Post`, `Put`, `Patch`, `Delete(pattern string, h http.HandlerFunc, mws ...Middleware) *Route`
- `Resource(prefix string, ctrl ResourceController, mws ...Middleware)`
- `URL(name string, params ...string) (string, error)` — aplica `url.PathEscape` nos parâmetros.
- `Routes() []RouteInfo` — snapshot das rotas registradas.

### Helpers e middlewares prontos

- `Param(r *http.Request, name string) string` — atalho para `r.PathValue(name)`.
- `DecodeJSON[T](r *http.Request, maxBytes int64, opts ...DecodeOption) (T, error)` — usa `http.MaxBytesReader` (suporta `DisallowUnknownFields()`).
- `JSON(w http.ResponseWriter, status int, data any)`
- `Error(w http.ResponseWriter, status int, code, message string)` — envelope `{"error":{"code":...,"message":...}}`.
- `NoContent(w http.ResponseWriter)` — responde `204 No Content`.
- `Recover() Middleware` — captura panics e responde `500` JSON.
- `RequestID(header string) Middleware` e `RequestIDFromContext(ctx context.Context) string` — padrão `X-Request-ID`.

## Persistência e verificação

Módulo *stateless* (sem migrations SQL nem `SQLStore`).

```bash
cd runtime/router && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/router/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/router.md
