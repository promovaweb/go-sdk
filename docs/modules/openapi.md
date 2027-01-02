# Módulo `openapi`

O módulo `github.com/promovaweb/go-sdk/runtime/openapi` fornece representação tipada de documentos OpenAPI 3.1, builder fluente, leitura de JSON, validação estrutural, listagem ordenada de operações e um `http.Handler` pronto para servir `/openapi.json` com `ETag`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/openapi
```

- **Import path:** `github.com/promovaweb/go-sdk/runtime/openapi`
- **Go:** `1.27+`
- **Dependências:** nenhuma (biblioteca padrão pura do Go).

## Recursos Principais

- **Modelo OpenAPI 3.1:** structs tipadas para `Document`, `Info`, `Server`, `PathItem`, `Operation`, `Parameter`, `RequestBody`, `Response`, `MediaType`, `Schema` e `Components`.
- **Builder ergonômico:** `NewDocument`, `AddServer`, `AddOperation` e `AddSchema` encadeáveis.
- **Leitura e validação:** `ParseJSON(r io.Reader)` e `Validate(doc *Document) []ValidationError` verificando versão `3.1.x`, metadados, caminhos iniciados por `/`, `operationId` únicos, respostas e parâmetros.
- **Catálogo de operações:** `doc.Operations()` retorna `[]OperationSummary` ordenado por caminho e método HTTP; `doc.FindOperation(operationID)` busca diretamente por `operationId`.
- **Handler HTTP imutável:** `Handler(doc)` serve `/openapi.json` com `Content-Type: application/json; charset=utf-8`, `ETag` SHA-256 e suporte a `If-None-Match` (`304 Not Modified`), seguro para concorrência.

## Exemplo Prático

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/openapi"
)

func buildOpenAPIHandler() (http.Handler, error) {
	doc := openapi.NewDocument("Pedidos API", "1.0.0").
		AddServer("https://api.exemplo.com", "Produção").
		AddOperation(http.MethodGet, "/orders", &openapi.Operation{
			OperationID: "listOrders",
			Summary:     "Lista pedidos",
			Tags:        []string{"orders"},
			Responses: map[string]*openapi.Response{
				"200": {Description: "Lista retornada com sucesso"},
			},
		})

	if errs := openapi.Validate(doc); len(errs) > 0 {
		return nil, fmt.Errorf("documento inválido: %v", errs[0])
	}

	return openapi.Handler(doc), nil
}
```
