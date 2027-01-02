# `runtime/openapi` — Builder, Parser, Validador e Handler OpenAPI 3.1

## Visão Geral e Casos de Uso

O pacote `runtime/openapi` permite construir, decodificar (`ParseJSON`), validar (`Validate`) e servir documentos **OpenAPI 3.1.0** diretamente em Go, sem geradores externos nem anotações mágicas. É **stdlib pura**.

- **Termfy Go**: inspeciona contratos OpenAPI 3.1 em CLIs e ferramentas de automação.
- **Full-Stack Go**: publica `/openapi.json` com validação estrutural e catálogo de operações gerado em tempo de compilação.
- **Laravel Go**: documenta schemas reutilizáveis (`components.schemas`) e operações HTTP de forma tipada.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/openapi
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Versão explícita**: `NewDocument` inicializa `OpenAPI` com `DefaultVersion` (`"3.1.0"`).
- **Validação estrutural**: `Validate(doc)` verifica nulidade, prefixo `3.1.*` e consistência de metadados, retornando slice de `ValidationError`.
- **Leitura segura**: `ParseJSON` rejeita `io.Reader` nulo com `ErrNilReader` e encapsula erros de decodificação JSON.
- **Imutabilidade fluente**: `AddServer`, `AddOperation` e `AddSchema` inicializam mapas sob demanda quando nulos.

## Exemplos Completos de Código em Go

### Exemplo 1: Construir e validar um documento OpenAPI 3.1

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/promovaweb/go-sdk/runtime/openapi"
)

func main() {
	doc := openapi.NewDocument("Minha API", "1.0.0").
		AddServer("https://api.example.com", "Produção").
		AddSchema("Health", &openapi.Schema{
			Type: "object",
			Properties: map[string]*openapi.Schema{
				"ok": {Type: "boolean"},
			},
			Required: []string{"ok"},
		}).
		AddOperation(http.MethodGet, "/health", &openapi.Operation{
			OperationID: "getHealth",
			Summary:     "Verifica saúde da API",
			Tags:        []string{"system"},
			Responses: map[string]*openapi.Response{
				"200": {
					Description: "OK",
					Content: map[string]*openapi.MediaType{
						"application/json": {
							Schema: &openapi.Schema{Ref: "#/components/schemas/Health"},
						},
					},
				},
			},
		})

	if errs := openapi.Validate(doc); len(errs) > 0 {
		panic(errs[0])
	}
	fmt.Println("OpenAPI válido:", doc.OpenAPI, doc.Info.Title)
}
```

### Exemplo 2: Parse de JSON existente e validação

```go
package main

import (
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/runtime/openapi"
)

func main() {
	raw := `{"openapi":"3.1.0","info":{"title":"Demo","version":"0.1.0"},"paths":{}}`
	doc, err := openapi.ParseJSON(strings.NewReader(raw))
	if err != nil {
		panic(err)
	}
	fmt.Printf("doc=%s errs=%d\n", doc.Info.Title, len(openapi.Validate(doc)))
}
```

## Referência Completa da API

### Constantes e erros sentinela

- `DefaultVersion = "3.1.0"`.
- `ErrNilReader` — reader passado para `ParseJSON` é `nil`.

### Tipos principais

- `Document`: `{OpenAPI, Info, Servers, Paths, Components, Tags}` com `AddServer`, `AddOperation`, `AddSchema`.
- `Info`, `Server`, `Tag`, `PathItem`, `Operation`, `Parameter`, `RequestBody`, `Response`, `MediaType`, `Schema`, `Components`.
- `OperationSummary`: `{Method, Path, OperationID, Summary, Tags}`.
- `ValidationError`: `{Path, Message}` com `Error() string`.
- `NewDocument(title, version string) *Document`.
- `ParseJSON(r io.Reader) (*Document, error)`.
- `Validate(doc *Document) []ValidationError`.

## Testes Offline

```bash
cd runtime/openapi && go test -race ./...
```

- Valide round-trip de serialização JSON (`json.Marshal` → `ParseJSON` → `Validate`) e casos de erro como `ParseJSON(nil)` e versão diferente de `3.1.*`.
