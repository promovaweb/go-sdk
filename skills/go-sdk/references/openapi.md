# `openapi`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/openapi`, Go 1.27, stdlib pura) para construção, leitura, validação e exposição HTTP de documentos OpenAPI 3.1.

## API Principal

- **Modelo 3.1:** `Document`, `Info`, `Server`, `Tag`, `PathItem`, `Operation`, `Parameter`, `RequestBody`, `Response`, `MediaType`, `Schema`, `Components`.
- **Builder:** `openapi.NewDocument(title, version)` com `.AddServer(url, description)`, `.AddOperation(method, path, op)` e `.AddSchema(name, schema)`.
- **Leitura:** `openapi.ParseJSON(r io.Reader) (*Document, error)` (retorna `ErrNilReader` se `r == nil`).
- **Validação:** `openapi.Validate(doc *Document) []ValidationError` verifica prefixo `3.1.`, `info.title`, `info.version`, URLs de `servers`, caminhos com `/`, `operationId` duplicado, respostas obrigatórias e validade de `parameters` (`in` e `required` para `path`).
- **Consulta:** `doc.Operations() []OperationSummary` (ordenado por `Path` e `Method`, com cópia defensiva de `Tags`) e `doc.FindOperation(operationID) (OperationSummary, *Operation, bool)`.

## Handler HTTP

- `openapi.Handler(doc *Document) http.Handler`:
  - Pré-serializa o JSON e calcula `ETag` SHA-256 na criação (imutável e *thread-safe*).
  - Serve `GET` e `HEAD` com `Content-Type: application/json; charset=utf-8` e `ETag`; retorna `304 Not Modified` quando `If-None-Match` coincide e `405 Method Not Allowed` para demais métodos.
