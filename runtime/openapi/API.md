# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/openapi`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 14 tipo(s), 4 função(ões), 6 método(s), 1 constante(s), 1 variável(is)

## Pacote `openapi`

```go
import "github.com/promovaweb/go-sdk/runtime/openapi"
```

### Constantes

- `DefaultVersion` = `"3.1.0"`: DefaultVersion é a versão padrão da especificação OpenAPI usada por NewDocument.

### Variáveis e Erros

- `ErrNilReader`: ErrNilReader indica que um io.Reader nulo foi passado para ParseJSON.

### Funções

```go
func Handler(doc *Document) http.Handler
```

- **Parâmetros:** `doc *Document`
- **Retornos:** `http.Handler`

Handler retorna um http.Handler imutável que serve o documento OpenAPI em JSON
com Content-Type application/json e suporte a ETag / If-None-Match (304).

### Tipos

#### `type Components` (struct)

```go
type Components struct {
	Schemas map[string]*Schema `json:"schemas,omitempty"`
}
```

Components agrupa objetos reutilizáveis do documento.

**Campos:**

- `Schemas` (`map[string]*Schema`) — tag ``json:"schemas,omitempty"``

#### `type Document` (struct)

```go
type Document struct {
	OpenAPI    string               `json:"openapi"`
	Info       Info                 `json:"info"`
	Servers    []Server             `json:"servers,omitempty"`
	Paths      map[string]*PathItem `json:"paths,omitempty"`
	Components *Components          `json:"components,omitempty"`
	Tags       []Tag                `json:"tags,omitempty"`
}
```

Document representa a raiz de um documento OpenAPI 3.1.

**Campos:**

- `OpenAPI` (`string`) — tag ``json:"openapi"``
- `Info` (`Info`) — tag ``json:"info"``
- `Servers` (`[]Server`) — tag ``json:"servers,omitempty"``
- `Paths` (`map[string]*PathItem`) — tag ``json:"paths,omitempty"``
- `Components` (`*Components`) — tag ``json:"components,omitempty"``
- `Tags` (`[]Tag`) — tag ``json:"tags,omitempty"``

**Construtores:**

```go
func NewDocument(title, version string) *Document
```

- **Parâmetros:** `title string`, `version string`
- **Retornos:** `*Document`

NewDocument cria um documento OpenAPI 3.1 com título e versão informados.

```go
func ParseJSON(r io.Reader) (*Document, error)
```

- **Parâmetros:** `r io.Reader`
- **Retornos:** `*Document`, `error`

ParseJSON lê e decodifica um documento OpenAPI 3.1 a partir de JSON.

**Métodos:**

```go
func (d *Document) AddOperation(method, path string, op *Operation) *Document
```

- **Parâmetros:** `method string`, `path string`, `op *Operation`
- **Retornos:** `*Document`

AddOperation registra uma operação para o método HTTP e caminho informados.

```go
func (d *Document) AddSchema(name string, schema *Schema) *Document
```

- **Parâmetros:** `name string`, `schema *Schema`
- **Retornos:** `*Document`

AddSchema registra um schema reutilizável em components.schemas.

```go
func (d *Document) AddServer(url, description string) *Document
```

- **Parâmetros:** `url string`, `description string`
- **Retornos:** `*Document`

AddServer adiciona um servidor ao documento e retorna o próprio documento.

```go
func (d *Document) FindOperation(operationID string) (OperationSummary, *Operation, bool)
```

- **Parâmetros:** `operationID string`
- **Retornos:** `OperationSummary`, `*Operation`, `bool`

FindOperation localiza uma operação pelo seu operationId.

```go
func (d *Document) Operations() []OperationSummary
```

- **Retornos:** `[]OperationSummary`

Operations retorna todas as operações do documento ordenadas por Path e Method.

#### `type Info` (struct)

```go
type Info struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
}
```

Info descreve metadados da API.

**Campos:**

- `Title` (`string`) — tag ``json:"title"``
- `Version` (`string`) — tag ``json:"version"``
- `Summary` (`string`) — tag ``json:"summary,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``

#### `type MediaType` (struct)

```go
type MediaType struct {
	Schema *Schema `json:"schema,omitempty"`
}
```

MediaType descreve o schema de um tipo de mídia (ex.: application/json).

**Campos:**

- `Schema` (`*Schema`) — tag ``json:"schema,omitempty"``

#### `type Operation` (struct)

```go
type Operation struct {
	OperationID string               `json:"operationId,omitempty"`
	Summary     string               `json:"summary,omitempty"`
	Description string               `json:"description,omitempty"`
	Tags        []string             `json:"tags,omitempty"`
	Parameters  []Parameter          `json:"parameters,omitempty"`
	RequestBody *RequestBody         `json:"requestBody,omitempty"`
	Responses   map[string]*Response `json:"responses,omitempty"`
	Deprecated  bool                 `json:"deprecated,omitempty"`
}
```

Operation descreve uma operação HTTP em um caminho.

**Campos:**

- `OperationID` (`string`) — tag ``json:"operationId,omitempty"``
- `Summary` (`string`) — tag ``json:"summary,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Parameters` (`[]Parameter`) — tag ``json:"parameters,omitempty"``
- `RequestBody` (`*RequestBody`) — tag ``json:"requestBody,omitempty"``
- `Responses` (`map[string]*Response`) — tag ``json:"responses,omitempty"``
- `Deprecated` (`bool`) — tag ``json:"deprecated,omitempty"``

#### `type OperationSummary` (struct)

```go
type OperationSummary struct {
	Method      string
	Path        string
	OperationID string
	Summary     string
	Tags        []string
}
```

OperationSummary resume uma operação registrada no documento.

**Campos:**

- `Method` (`string`)
- `Path` (`string`)
- `OperationID` (`string`)
- `Summary` (`string`)
- `Tags` (`[]string`)

#### `type Parameter` (struct)

```go
type Parameter struct {
	Name        string  `json:"name"`
	In          string  `json:"in"`
	Description string  `json:"description,omitempty"`
	Required    bool    `json:"required,omitempty"`
	Schema      *Schema `json:"schema,omitempty"`
}
```

Parameter descreve um parâmetro de entrada de uma operação.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `In` (`string`) — tag ``json:"in"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Required` (`bool`) — tag ``json:"required,omitempty"``
- `Schema` (`*Schema`) — tag ``json:"schema,omitempty"``

#### `type PathItem` (struct)

```go
type PathItem struct {
	Summary     string      `json:"summary,omitempty"`
	Description string      `json:"description,omitempty"`
	Get         *Operation  `json:"get,omitempty"`
	Put         *Operation  `json:"put,omitempty"`
	Post        *Operation  `json:"post,omitempty"`
	Delete      *Operation  `json:"delete,omitempty"`
	Options     *Operation  `json:"options,omitempty"`
	Head        *Operation  `json:"head,omitempty"`
	Patch       *Operation  `json:"patch,omitempty"`
	Trace       *Operation  `json:"trace,omitempty"`
	Parameters  []Parameter `json:"parameters,omitempty"`
}
```

PathItem agrupa as operações HTTP disponíveis em um caminho.

**Campos:**

- `Summary` (`string`) — tag ``json:"summary,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Get` (`*Operation`) — tag ``json:"get,omitempty"``
- `Put` (`*Operation`) — tag ``json:"put,omitempty"``
- `Post` (`*Operation`) — tag ``json:"post,omitempty"``
- `Delete` (`*Operation`) — tag ``json:"delete,omitempty"``
- `Options` (`*Operation`) — tag ``json:"options,omitempty"``
- `Head` (`*Operation`) — tag ``json:"head,omitempty"``
- `Patch` (`*Operation`) — tag ``json:"patch,omitempty"``
- `Trace` (`*Operation`) — tag ``json:"trace,omitempty"``
- `Parameters` (`[]Parameter`) — tag ``json:"parameters,omitempty"``

#### `type RequestBody` (struct)

```go
type RequestBody struct {
	Description string                `json:"description,omitempty"`
	Required    bool                  `json:"required,omitempty"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}
```

RequestBody descreve o corpo de uma requisição HTTP.

**Campos:**

- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Required` (`bool`) — tag ``json:"required,omitempty"``
- `Content` (`map[string]*MediaType`) — tag ``json:"content,omitempty"``

#### `type Response` (struct)

```go
type Response struct {
	Description string                `json:"description"`
	Content     map[string]*MediaType `json:"content,omitempty"`
}
```

Response descreve uma resposta HTTP de uma operação.

**Campos:**

- `Description` (`string`) — tag ``json:"description"``
- `Content` (`map[string]*MediaType`) — tag ``json:"content,omitempty"``

#### `type Schema` (struct)

```go
type Schema struct {
	Ref                  string             `json:"$ref,omitempty"`
	Type                 string             `json:"type,omitempty"`
	Format               string             `json:"format,omitempty"`
	Title                string             `json:"title,omitempty"`
	Description          string             `json:"description,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	Required             []string           `json:"required,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	Enum                 []any              `json:"enum,omitempty"`
	Nullable             bool               `json:"nullable,omitempty"`
	AdditionalProperties *Schema            `json:"additionalProperties,omitempty"`
}
```

Schema representa um JSON Schema compatível com OpenAPI 3.1.

**Campos:**

- `Ref` (`string`) — tag ``json:"$ref,omitempty"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `Format` (`string`) — tag ``json:"format,omitempty"``
- `Title` (`string`) — tag ``json:"title,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Properties` (`map[string]*Schema`) — tag ``json:"properties,omitempty"``
- `Required` (`[]string`) — tag ``json:"required,omitempty"``
- `Items` (`*Schema`) — tag ``json:"items,omitempty"``
- `Enum` (`[]any`) — tag ``json:"enum,omitempty"``
- `Nullable` (`bool`) — tag ``json:"nullable,omitempty"``
- `AdditionalProperties` (`*Schema`) — tag ``json:"additionalProperties,omitempty"``

#### `type Server` (struct)

```go
type Server struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}
```

Server descreve um servidor onde a API está disponível.

**Campos:**

- `URL` (`string`) — tag ``json:"url"``
- `Description` (`string`) — tag ``json:"description,omitempty"``

#### `type Tag` (struct)

```go
type Tag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}
```

Tag agrupa operações por categoria.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``

#### `type ValidationError` (struct)

```go
type ValidationError struct {
	Path    string
	Message string
}
```

ValidationError representa uma inconsistência encontrada por Validate.

**Campos:**

- `Path` (`string`)
- `Message` (`string`)

**Construtores:**

```go
func Validate(doc *Document) []ValidationError
```

- **Parâmetros:** `doc *Document`
- **Retornos:** `[]ValidationError`

Validate verifica a conformidade estrutural básica de um documento OpenAPI 3.1.

**Métodos:**

```go
func (e ValidationError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error.

