# `router`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/router`, Go 1.27, biblioteca padrão pura) para roteamento HTTP sobre `http.ServeMux`.

## API Principal

- **Criação:** `router.New(opts ...Option) *Router` (implementa `http.Handler`, suporta `WithMux`).
- **Middlewares:** `r.Use(mws ...Middleware)` onde `type Middleware func(http.Handler) http.Handler`.
- **Verbos:** `Get`, `Post`, `Put`, `Patch`, `Delete`, `Handle` retornando `*Route` com `.Name("...")`.
- **Grupos:** `r.Group(prefix, func(g *router.Router) { ... }, mws...)` com aninhamento e herança ordenada de middlewares.
- **Recursos RESTful:** `r.Resource(prefix, router.ResourceController{Index, Create, Show, Update, Patch, Delete}, mws...)` registra apenas handlers não-nil.
- **Rotas nomeadas e inspeção:** `r.URL(name, k1, v1, ...)` (com `url.PathEscape` e erros `ErrRouteNotFound`, `ErrInvalidParams`, `ErrMissingParam`) e `r.Routes() []RouteInfo`.

## Helpers e Middlewares Prontos

- `router.Param(r, "id")`: atalho para `r.PathValue("id")`.
- `router.DecodeJSON[T](r, maxBytes, router.DisallowUnknownFields())`: decodifica JSON com `http.MaxBytesReader`.
- `router.JSON(w, status, data)`, `router.Error(w, status, code, message)` (`{"error":{"code":...,"message":...}}`), `router.NoContent(w)`.
- `router.Recover()`: captura panics e devolve 500 JSON.
- `router.RequestID(header)` e `router.RequestIDFromContext(ctx)`: gera ou propaga ID de requisição (padrão `X-Request-ID`).
