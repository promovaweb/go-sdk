# `openapi`: Modelo, Validação e Handler OpenAPI 3.1

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/runtime/openapi.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/openapi)

O pacote `openapi` oferece um modelo estruturado OpenAPI 3.1, builder ergonômico, leitura de JSON, validação estrutural, catálogo ordenado de operações e um `http.Handler` pronto para servir `/openapi.json` com `Content-Type: application/json` e cache condicional via `ETag` (`304 Not Modified`).

Construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/openapi
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/openapi`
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

	"github.com/promovaweb/go-sdk/runtime/openapi"
)

func main() {
	doc := openapi.NewDocument("Billing API", "1.0.0").
		AddServer("https://api.exemplo.com/v1", "Produção").
		AddSchema("Invoice", &openapi.Schema{
			Type: "object",
			Properties: map[string]*openapi.Schema{
				"id":     {Type: "string"},
				"amount": {Type: "integer", Format: "int64"},
			},
			Required: []string{"id", "amount"},
		}).
		AddOperation(http.MethodGet, "/invoices/{id}", &openapi.Operation{
			OperationID: "getInvoice",
			Summary:     "Obtém uma fatura por ID",
			Tags:        []string{"billing"},
			Parameters: []openapi.Parameter{
				{Name: "id", In: "path", Required: true, Schema: &openapi.Schema{Type: "string"}},
			},
			Responses: map[string]*openapi.Response{
				"200": {Description: "Fatura encontrada"},
			},
		})

	mux := http.NewServeMux()
	mux.Handle("/openapi.json", openapi.Handler(doc))

	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

---

## Referência da API

### Modelo e Builder

- **`NewDocument(title, version string) *Document`**: cria um documento OpenAPI `3.1.0` inicializado.
- **`(d *Document) AddServer(url, description string) *Document`**: adiciona um servidor ao documento.
- **`(d *Document) AddOperation(method, path string, op *Operation) *Document`**: registra uma operação HTTP no caminho informado.
- **`(d *Document) AddSchema(name string, schema *Schema) *Document`**: registra um schema reutilizável em `components.schemas`.

### Leitura, Validação e Consulta

- **`ParseJSON(r io.Reader) (*Document, error)`**: decodifica um documento OpenAPI 3.1 a partir de JSON.
- **`Validate(doc *Document) []ValidationError`**: valida versão `3.1.x`, metadados obrigatórios, servidores, caminhos com `/`, `operationId` duplicado, respostas e parâmetros.
- **`(d *Document) Operations() []OperationSummary`**: retorna todas as operações ordenadas por caminho e método HTTP.
- **`(d *Document) FindOperation(operationID string) (OperationSummary, *Operation, bool)`**: localiza uma operação pelo `operationId`.

### Handler HTTP

- **`Handler(doc *Document) http.Handler`**: pré-serializa o documento em JSON, calcula `ETag` SHA-256, responde `304 Not Modified` quando `If-None-Match` coincide e aceita `GET` e `HEAD` com segurança para acesso concorrente.

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

