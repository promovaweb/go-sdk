# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/router`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 9 tipo(s), 11 função(ões), 13 método(s), 0 constante(s), 4 variável(is)

## Pacote `router`

```go
import "github.com/promovaweb/go-sdk/runtime/router"
```

### Variáveis e Erros

- `ErrEmptyBody`: ErrEmptyBody indica que a requisição não possui corpo para decodificação JSON.
- `ErrInvalidParams`: ErrInvalidParams indica que os parâmetros de URL não foram passados em pares chave/valor.
- `ErrMissingParam`: ErrMissingParam indica que um parâmetro obrigatório do padrão da rota não foi fornecido.
- `ErrRouteNotFound`: ErrRouteNotFound indica que nenhuma rota foi registrada com o nome informado.

### Funções

```go
func DecodeJSON[T any](r *http.Request, maxBytes int64, opts ...DecodeOption) (T, error)
```

- **Parâmetros:** `r *http.Request`, `maxBytes int64`, `opts ...DecodeOption`
- **Retornos:** `T`, `error`

DecodeJSON lê e decodifica o corpo JSON da requisição para o tipo T.
Quando maxBytes > 0, aplica http.MaxBytesReader para limitar o tamanho lido.

```go
func Error(w http.ResponseWriter, status int, code, message string) error
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `code string`, `message string`
- **Retornos:** `error`

Error escreve uma resposta de erro JSON estruturada no formato {"error":{"code":...,"message":...}}.

```go
func JSON(w http.ResponseWriter, status int, data any) error
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `data any`
- **Retornos:** `error`

JSON serializa data como JSON e escreve a resposta com o status HTTP informado.

```go
func NoContent(w http.ResponseWriter)
```

- **Parâmetros:** `w http.ResponseWriter`

NoContent escreve o status HTTP 204 No Content sem corpo.

```go
func Param(r *http.Request, name string) string
```

- **Parâmetros:** `r *http.Request`, `name string`
- **Retornos:** `string`

Param retorna o valor de um parâmetro de caminho (r.PathValue(name)).

```go
func RequestIDFromContext(ctx context.Context) string
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `string`

RequestIDFromContext retorna o identificador de requisição armazenado no contexto pelo middleware RequestID.

### Tipos

#### `type DecodeOption` (named)

```go
type DecodeOption func(*decodeConfig)
```

DecodeOption configura o comportamento de DecodeJSON.

**Construtores:**

```go
func DisallowUnknownFields() DecodeOption
```

- **Retornos:** `DecodeOption`

DisallowUnknownFields rejeita campos JSON desconhecidos que não existem no tipo destino.

#### `type ErrorBody` (struct)

```go
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
```

ErrorBody descreve o payload de erro padronizado em respostas JSON.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``
- `Message` (`string`) — tag ``json:"message"``

#### `type ErrorResponse` (struct)

```go
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}
```

ErrorResponse encapsula um ErrorBody sob a chave "error".

**Campos:**

- `Error` (`ErrorBody`) — tag ``json:"error"``

#### `type Middleware` (named)

```go
type Middleware func(http.Handler) http.Handler
```

Middleware envolve um http.Handler adicionando comportamento antes ou depois da execução.

**Construtores:**

```go
func Recover() Middleware
```

- **Retornos:** `Middleware`

Recover captura panics em handlers subsequentes e responde 500 JSON sem derrubar o servidor.

```go
func RequestID(header string) Middleware
```

- **Parâmetros:** `header string`
- **Retornos:** `Middleware`

RequestID garante um identificador único por requisição no cabeçalho informado e no contexto.
Se header for vazio, utiliza "X-Request-ID".

#### `type Option` (named)

```go
type Option func(*Router)
```

Option configura uma instância de Router criada com New.

**Construtores:**

```go
func WithMux(mux *http.ServeMux) Option
```

- **Parâmetros:** `mux *http.ServeMux`
- **Retornos:** `Option`

WithMux define um http.ServeMux customizado como roteador subjacente.

#### `type ResourceController` (struct)

```go
type ResourceController struct {
	Index  http.HandlerFunc
	Create http.HandlerFunc
	Show   http.HandlerFunc
	Update http.HandlerFunc
	Patch  http.HandlerFunc
	Delete http.HandlerFunc
}
```

ResourceController agrupa handlers RESTful opcionais para Router.Resource.
Campos nil são ignorados durante o registro automático.

**Campos:**

- `Index` (`http.HandlerFunc`)
- `Create` (`http.HandlerFunc`)
- `Show` (`http.HandlerFunc`)
- `Update` (`http.HandlerFunc`)
- `Patch` (`http.HandlerFunc`)
- `Delete` (`http.HandlerFunc`)

#### `type Route` (struct)

```go
type Route struct {
	root  *Router
	index int
}
```

Route representa uma rota recém-registrada e permite encadear metadados como Name.

**Métodos:**

```go
func (rt *Route) Name(name string) *Route
```

- **Parâmetros:** `name string`
- **Retornos:** `*Route`

Name associa um nome único à rota para geração reversa de URLs via Router.URL.

#### `type RouteInfo` (struct)

```go
type RouteInfo struct {
	Method  string `json:"method"`
	Pattern string `json:"pattern"`
	Name    string `json:"name,omitempty"`
}
```

RouteInfo descreve uma rota registrada para inspeção e diagnóstico.

**Campos:**

- `Method` (`string`) — tag ``json:"method"``
- `Pattern` (`string`) — tag ``json:"pattern"``
- `Name` (`string`) — tag ``json:"name,omitempty"``

#### `type Router` (struct)

```go
type Router struct {
	root      *Router
	mux       *http.ServeMux
	prefix    string
	groupMws  []Middleware
	mu        sync.RWMutex
	globalMws []Middleware
	routes    []RouteInfo
	named     map[string]string
}
```

Router oferece ergonomia de rotas, grupos, middlewares e rotas nomeadas sobre http.ServeMux.

**Construtores:**

```go
func New(opts ...Option) *Router
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Router`

New cria um novo Router apoiado pelo http.ServeMux da biblioteca padrão.

**Métodos:**

```go
func (r *Router) Delete(pattern string, h http.HandlerFunc, mws ...Middleware) *Route
```

- **Parâmetros:** `pattern string`, `h http.HandlerFunc`, `mws ...Middleware`
- **Retornos:** `*Route`

Delete registra uma rota HTTP DELETE.

```go
func (r *Router) Get(pattern string, h http.HandlerFunc, mws ...Middleware) *Route
```

- **Parâmetros:** `pattern string`, `h http.HandlerFunc`, `mws ...Middleware`
- **Retornos:** `*Route`

Get registra uma rota HTTP GET.

```go
func (r *Router) Group(prefix string, fn func(r *Router), mws ...Middleware)
```

- **Parâmetros:** `prefix string`, `fn func(r *Router)`, `mws ...Middleware`

Group cria um subgrupo de rotas com prefixo e middlewares herdados do router atual.

```go
func (r *Router) Handle(method, pattern string, h http.Handler, mws ...Middleware) *Route
```

- **Parâmetros:** `method string`, `pattern string`, `h http.Handler`, `mws ...Middleware`
- **Retornos:** `*Route`

Handle registra um http.Handler para o método e padrão informados.

```go
func (r *Router) Patch(pattern string, h http.HandlerFunc, mws ...Middleware) *Route
```

- **Parâmetros:** `pattern string`, `h http.HandlerFunc`, `mws ...Middleware`
- **Retornos:** `*Route`

Patch registra uma rota HTTP PATCH.

```go
func (r *Router) Post(pattern string, h http.HandlerFunc, mws ...Middleware) *Route
```

- **Parâmetros:** `pattern string`, `h http.HandlerFunc`, `mws ...Middleware`
- **Retornos:** `*Route`

Post registra uma rota HTTP POST.

```go
func (r *Router) Put(pattern string, h http.HandlerFunc, mws ...Middleware) *Route
```

- **Parâmetros:** `pattern string`, `h http.HandlerFunc`, `mws ...Middleware`
- **Retornos:** `*Route`

Put registra uma rota HTTP PUT.

```go
func (r *Router) Resource(prefix string, ctrl ResourceController, mws ...Middleware)
```

- **Parâmetros:** `prefix string`, `ctrl ResourceController`, `mws ...Middleware`

Resource registra automaticamente rotas RESTful para os métodos não-nil de ctrl.

```go
func (r *Router) Routes() []RouteInfo
```

- **Retornos:** `[]RouteInfo`

Routes retorna uma cópia defensiva de todas as rotas registradas no router.

```go
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request)
```

- **Parâmetros:** `w http.ResponseWriter`, `req *http.Request`

ServeHTTP implementa http.Handler, aplicando os middlewares globais em ordem de registro.

```go
func (r *Router) URL(name string, params ...string) (string, error)
```

- **Parâmetros:** `name string`, `params ...string`
- **Retornos:** `string`, `error`

URL gera o caminho de uma rota nomeada substituindo parâmetros {nome} com url.PathEscape.

```go
func (r *Router) Use(mws ...Middleware)
```

- **Parâmetros:** `mws ...Middleware`

Use registra middlewares globais (no router raiz) ou middlewares do grupo atual.

