# `runtime/openapi`: Modelo, Validação e Handler OpenAPI 3.1

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/runtime/openapi.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/openapi)

O pacote `openapi` oferece um modelo estruturado OpenAPI 3.1, builder ergonômico, leitura de JSON, validação estrutural, catálogo ordenado de operações e um `http.Handler` pronto para servir `/openapi.json` com `Content-Type: application/json` e cache condicional via `ETag` (`304 Not Modified`).

Construído **exclusivamente com a biblioteca padrão do Go** (zero dependências externas).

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

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/openapi
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/openapi`
- **Versão mínima do Go:** `go 1.27`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Arquitetura e Segurança

- **Pré-serialização e concorrência:** `Handler(doc)` serializa o JSON uma única vez na inicialização e calcula o hash `ETag` SHA-256, evitando alocações por requisição e corridas de dados.
- **Cache HTTP condicional:** responde `304 Not Modified` quando o cabeçalho `If-None-Match` coincide com o `ETag`, e suporta `GET` e `HEAD`.
- **Validação estrutural rigorosa:** `Validate` detecta versão fora de `3.1.x`, metadados ausentes, caminhos sem `/`, `operationId` duplicado, respostas vazias e parâmetros malformados.
- **Catálogo determinístico:** `Operations()` retorna sempre a lista ordenada por caminho e método HTTP, ideal para gerar SDKs, testes de contrato ou UIs de documentação.

---

## Exemplos de Uso

### 1. Construir Documento e Servir `/openapi.json`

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

### 2. Ler, Validar e Inspecionar Operações em CI

```go
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/promovaweb/go-sdk/runtime/openapi"
)

func main() {
	raw := `{"openapi":"3.1.0","info":{"title":"Demo","version":"1.0.0"},"paths":{"/ping":{"get":{"operationId":"ping","responses":{"200":{"description":"ok"}}}}}}`
	doc, err := openapi.ParseJSON(strings.NewReader(raw))
	if err != nil {
		log.Fatal(err)
	}
	if errs := openapi.Validate(doc); len(errs) > 0 {
		log.Fatalf("documento inválido: %v", errs)
	}
	for _, op := range doc.Operations() {
		fmt.Printf("%s %s (%s)\n", op.Method, op.Path, op.OperationID)
	}
}
```

---

## Referência Completa da API

### Modelo e Builder

| Símbolo | Descrição |
| --- | --- |
| `NewDocument(title, version string) *Document` | Cria documento OpenAPI `3.1.0` |
| `(*Document) AddServer(url, description string)` | Adiciona servidor |
| `(*Document) AddOperation(method, path string, op *Operation)` | Registra operação HTTP |
| `(*Document) AddSchema(name string, schema *Schema)` | Registra schema em `components.schemas` |
| `(*Document) Operations() []OperationSummary` | Lista operações ordenadas |
| `(*Document) FindOperation(operationID string)` | Busca operação por `operationId` |

### Leitura, Validação e Handler HTTP

- **`ParseJSON(r io.Reader) (*Document, error)`**: decodifica documento OpenAPI 3.1 a partir de JSON.
- **`Validate(doc *Document) []ValidationError`**: valida estrutura, versão, paths, parâmetros e respostas.
- **`Handler(doc *Document) http.Handler`**: serve JSON pré-serializado com `ETag` SHA-256 e `304 Not Modified`.

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd runtime/openapi && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `runtime/openapi` (`github.com/promovaweb/go-sdk/runtime/openapi`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `Document`, `Info`, `Server`, `Tag`, `PathItem`, `Operation`, `Parameter`, `RequestBody`, `Response`, `MediaType`, `Schema`, `Components`, `OperationSummary`, `ValidationError`.
- **Construtores e funções:** `NewDocument`, `ParseJSON`, `Validate`, `Handler`.
- **Métodos principais:** `Error`, `AddServer`, `AddOperation`, `AddSchema`, `Operations`, `FindOperation`.
- **Erros sentinela:** `ErrNilReader`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/runtime/openapi`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd runtime/openapi && GOWORK=off go vet ./...
cd runtime/openapi && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
