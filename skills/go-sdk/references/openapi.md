# `openapi`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/openapi`, Go 1.27, biblioteca padrão pura) para construção, leitura, validação, consulta e exposição HTTP de documentos OpenAPI 3.1.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/openapi
```

## Quando usar e integrações

Use `runtime/openapi` quando precisar publicar contratos OpenAPI 3.1.0 diretamente a partir do código Go, sem geradores externos ou anotações.

- **`runtime/router`**: registre `openapi.Handler(doc)` em `r.Handle(http.MethodGet, "/openapi.json", openapi.Handler(doc))` junto com suas rotas de API.
- **`runtime/proxy`**: valide e documente os endpoints expostos atrás do gateway.
- **`runtime/events`**: mantenha o contrato HTTP documentado no mesmo serviço que transmite SSE.

## Exemplo completo de uso

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/promovaweb/go-sdk/runtime/openapi"
)

func main() {
	doc := openapi.NewDocument("API de Pedidos", "1.0.0").
		AddServer("https://api.example.com/v1", "Produção").
		AddSchema("Order", &openapi.Schema{
			Type:     "object",
			Required: []string{"id", "status"},
			Properties: map[string]*openapi.Schema{
				"id":     {Type: "string"},
				"status": {Type: "string"},
			},
		}).
		AddOperation(http.MethodGet, "/orders/{id}", &openapi.Operation{
			OperationID: "getOrder",
			Summary:     "Consulta um pedido por ID",
			Tags:        []string{"orders"},
			Parameters: []openapi.Parameter{
				{Name: "id", In: "path", Required: true, Schema: &openapi.Schema{Type: "string"}},
			},
			Responses: map[string]*openapi.Response{
				"200": {
					Description: "Pedido encontrado",
					Content: map[string]*openapi.MediaType{
						"application/json": {
							Schema: &openapi.Schema{Ref: "#/components/schemas/Order"},
						},
					},
				},
			},
		})

	if errs := openapi.Validate(doc); len(errs) > 0 {
		log.Fatalf("documento inválido: %v", errs[0])
	}

	if summary, _, ok := doc.FindOperation("getOrder"); ok {
		fmt.Printf("operação: %s %s (%s)\n", summary.Method, summary.Path, summary.OperationID)
	}

	// Leitura de JSON externo
	parsed, err := openapi.ParseJSON(strings.NewReader(`{"openapi":"3.1.0","info":{"title":"Demo","version":"0.1.0"},"paths":{}}`))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("parseado:", parsed.Info.Title, len(openapi.Validate(parsed)))

	mux := http.NewServeMux()
	mux.Handle("/openapi.json", openapi.Handler(doc))
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

## API principal

### Constantes e erros sentinela

- `DefaultVersion = "3.1.0"` — versão padrão atribuída por `NewDocument`.
- `ErrNilReader` — retornado por `ParseJSON` quando `io.Reader` é `nil`.

### Tipos do modelo 3.1

- `Document`: `{OpenAPI, Info, Servers, Paths, Components, Tags}`
- `Info`, `Server`, `Tag`, `PathItem`, `Operation`, `Parameter`, `RequestBody`, `Response`, `MediaType`, `Schema`, `Components`
- `OperationSummary`: `{Method, Path, OperationID, Summary, Tags}`
- `ValidationError`: `{Path, Message}` com `Error() string`

### Funções e métodos

- `NewDocument(title, version string) *Document` — inicializa `OpenAPI` com `DefaultVersion`.
- `(d *Document) AddServer(url, description string) *Document`
- `(d *Document) AddOperation(method, path string, op *Operation) *Document`
- `(d *Document) AddSchema(name string, schema *Schema) *Document`
- `ParseJSON(r io.Reader) (*Document, error)` — decodifica JSON com verificação de reader nulo.
- `Validate(doc *Document) []ValidationError` — valida prefixo `3.1.`, `info.title`, `info.version`, URLs de `servers`, caminhos iniciando com `/`, `operationId` duplicado, respostas obrigatórias e `parameters` (`in` e `required` para `path`).
- `(d *Document) Operations() []OperationSummary` — lista ordenada por `Path` e `Method`, com cópia defensiva de `Tags`.
- `(d *Document) FindOperation(operationID string) (OperationSummary, *Operation, bool)`
- `Handler(doc *Document) http.Handler` — pré-serializa o JSON e calcula `ETag` SHA-256 na criação; responde `GET`/`HEAD` com `Content-Type: application/json; charset=utf-8`, `304 Not Modified` quando `If-None-Match` coincide e `405 Method Not Allowed` para demais métodos.

## Persistência e verificação

Módulo *stateless* (sem migrations SQL nem `SQLStore`).

```bash
cd runtime/openapi && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/openapi/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/openapi.md
