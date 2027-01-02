# Módulo `router`

O módulo `github.com/promovaweb/go-sdk/runtime/router` oferece roteamento HTTP ergonômico sobre o `http.ServeMux` nativo do Go 1.27, sem dependências externas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/router
```

- **Import path:** `github.com/promovaweb/go-sdk/runtime/router`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (biblioteca padrão pura do Go).

## Recursos Principais

- **Compatibilidade nativa:** `Router` implementa `http.Handler` diretamente sobre `http.ServeMux`.
- **Verbos HTTP fluentes:** `Get`, `Post`, `Put`, `Patch`, `Delete` e `Handle` retornam `*Route` para encadear `.Name(...)`.
- **Grupos aninhados e middlewares:** `Group(prefix, fn, mws...)` herda prefixo e middlewares na ordem de declaração (globais, grupo externo, grupo interno, rota).
- **Recursos RESTful:** `Resource(prefix, ctrl, mws...)` registra automaticamente apenas os handlers não-nil (`Index`, `Create`, `Show`, `Update`, `Patch`, `Delete`).
- **Rotas nomeadas:** `URL(name, params...)` gera URLs escapando valores com `url.PathEscape` e valida parâmetros ausentes.
- **Inspeção:** `Routes()` devolve uma cópia defensiva de todas as rotas registradas.
- **Helpers HTTP:** `Param`, `DecodeJSON[T]` (com `http.MaxBytesReader` e `DisallowUnknownFields`), `JSON`, `Error` e `NoContent`.
- **Middlewares prontos:** `Recover()` (responde 500 JSON sem derrubar o servidor) e `RequestID(header)` (com leitura via `RequestIDFromContext`).

## Exemplo Prático

```go
package main

import (
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/router"
)

func newHandler() http.Handler {
	r := router.New()
	r.Use(router.RequestID("X-Request-ID"), router.Recover())

	r.Group("/api/v1", func(v1 *router.Router) {
		v1.Get("/invoices/{id}", func(w http.ResponseWriter, req *http.Request) {
			_ = router.JSON(w, http.StatusOK, map[string]string{
				"id":         router.Param(req, "id"),
				"request_id": router.RequestIDFromContext(req.Context()),
			})
		}).Name("invoices.show")
	})

	return r
}
```
