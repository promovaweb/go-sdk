# Referência Completa de API — `github.com/promovaweb/go-sdk/ai`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 21 tipo(s), 12 função(ões), 39 método(s), 0 constante(s), 5 variável(is)

## Pacote `ai`

```go
import "github.com/promovaweb/go-sdk/ai"
```

Package ai fornece contratos unificados para provedores de modelos de linguagem,
streaming, embeddings, structured outputs, roteamento com fallback e contabilidade
de uso em inteiros, usando exclusivamente a biblioteca padrao do Go.

### Variáveis e Erros

- `ErrAllRoutesFailed`: Sentinel errors retornados pelo pacote ai.
- `ErrInvalidJSON`: Sentinel errors retornados pelo pacote ai.
- `ErrNilProvider`: Sentinel errors retornados pelo pacote ai.
- `ErrNoRoutes`: Sentinel errors retornados pelo pacote ai.
- `ErrProviderNotFound`: Sentinel errors retornados pelo pacote ai.

### Funções

```go
func RedactSecrets(text string, secrets ...Secret) string
```

- **Parâmetros:** `text string`, `secrets ...Secret`
- **Retornos:** `string`

RedactSecrets substitui segredos explicitos e padroes comuns de chaves de API
por [REDACTED].

### Tipos

#### `type ChatRequest` (struct)

```go
type ChatRequest struct {
	Model       string            `json:"model,omitempty"`
	Messages    []Message         `json:"messages"`
	Tools       []ToolDefinition  `json:"tools,omitempty"`
	Temperature *float64          `json:"temperature,omitempty"`
	MaxTokens   int               `json:"max_tokens,omitempty"`
	JSONSchema  json.RawMessage   `json:"json_schema,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}
```

ChatRequest define os parametros de uma chamada de chat completion.

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Messages` (`[]Message`) — tag ``json:"messages"``
- `Tools` (`[]ToolDefinition`) — tag ``json:"tools,omitempty"``
- `Temperature` (`*float64`) — tag ``json:"temperature,omitempty"``
- `MaxTokens` (`int`) — tag ``json:"max_tokens,omitempty"``
- `JSONSchema` (`json.RawMessage`) — tag ``json:"json_schema,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (r ChatRequest) Clone() ChatRequest
```

- **Retornos:** `ChatRequest`

Clone retorna uma copia defensiva da requisicao de chat.

#### `type ChatResponse` (struct)

```go
type ChatResponse struct {
	ID           string  `json:"id,omitempty"`
	Model        string  `json:"model,omitempty"`
	Provider     string  `json:"provider,omitempty"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason,omitempty"`
	Usage        Usage   `json:"usage"`
}
```

ChatResponse representa a resposta de uma chamada de chat completion.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``
- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Provider` (`string`) — tag ``json:"provider,omitempty"``
- `Message` (`Message`) — tag ``json:"message"``
- `FinishReason` (`string`) — tag ``json:"finish_reason,omitempty"``
- `Usage` (`Usage`) — tag ``json:"usage"``

**Construtores:**

```go
func StructuredOutput[T any](ctx context.Context, p Provider, req ChatRequest) (T, ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `p Provider`, `req ChatRequest`
- **Retornos:** `T`, `ChatResponse`, `error`

StructuredOutput executa uma chamada de chat no provedor informado, extrai o
payload JSON da resposta (removendo cercas markdown como ```json quando presentes)
e decodifica o resultado no tipo generico T. Em caso de falha na extracao ou
decodificacao JSON, retorna erro envolvendo ErrInvalidJSON.

**Métodos:**

```go
func (r ChatResponse) Clone() ChatResponse
```

- **Retornos:** `ChatResponse`

Clone retorna uma copia defensiva da resposta de chat.

#### `type EmbedRequest` (struct)

```go
type EmbedRequest struct {
	Model    string            `json:"model,omitempty"`
	Inputs   []string          `json:"inputs"`
	Metadata map[string]string `json:"metadata,omitempty"`
}
```

EmbedRequest define os parametros para geracao de embeddings.

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Inputs` (`[]string`) — tag ``json:"inputs"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (r EmbedRequest) Clone() EmbedRequest
```

- **Retornos:** `EmbedRequest`

Clone retorna uma copia defensiva da requisicao de embeddings.

#### `type EmbedResponse` (struct)

```go
type EmbedResponse struct {
	Model      string      `json:"model,omitempty"`
	Provider   string      `json:"provider,omitempty"`
	Embeddings [][]float32 `json:"embeddings"`
	Usage      Usage       `json:"usage"`
}
```

EmbedResponse representa o resultado de uma geracao de embeddings.

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Provider` (`string`) — tag ``json:"provider,omitempty"``
- `Embeddings` (`[][]float32`) — tag ``json:"embeddings"``
- `Usage` (`Usage`) — tag ``json:"usage"``

#### `type Embedder` (interface)

```go
type Embedder interface {
	Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error)
}
```

Embedder define o contrato para geracao de vetores de embedding.

**Métodos da interface:**

- `Embed` (`func(ctx context.Context, req EmbedRequest) (EmbedResponse, error)`)

#### `type Message` (struct)

```go
type Message struct {
	Role       Role       `json:"role"`
	Content    string     `json:"content,omitempty"`
	Parts      []Part     `json:"parts,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
}
```

Message representa uma mensagem trocada com o modelo.

**Campos:**

- `Role` (`Role`) — tag ``json:"role"``
- `Content` (`string`) — tag ``json:"content,omitempty"``
- `Parts` (`[]Part`) — tag ``json:"parts,omitempty"``
- `ToolCallID` (`string`) — tag ``json:"tool_call_id,omitempty"``
- `ToolCalls` (`[]ToolCall`) — tag ``json:"tool_calls,omitempty"``

**Construtores:**

```go
func AssistantMessage(content string) Message
```

- **Parâmetros:** `content string`
- **Retornos:** `Message`

AssistantMessage cria uma mensagem de assistente.

```go
func SystemMessage(content string) Message
```

- **Parâmetros:** `content string`
- **Retornos:** `Message`

SystemMessage cria uma mensagem de sistema.

```go
func ToolMessage(toolCallID, content string) Message
```

- **Parâmetros:** `toolCallID string`, `content string`
- **Retornos:** `Message`

ToolMessage cria uma mensagem de resultado de ferramenta.

```go
func UserMessage(content string) Message
```

- **Parâmetros:** `content string`
- **Retornos:** `Message`

UserMessage cria uma mensagem de usuario.

**Métodos:**

```go
func (m Message) Clone() Message
```

- **Retornos:** `Message`

Clone retorna uma copia defensiva da mensagem.

```go
func (m Message) Text() string
```

- **Retornos:** `string`

Text retorna o conteudo textual consolidado da mensagem.
Quando Content esta preenchido, retorna Content; caso contrario, concatena
todas as partes do tipo PartText.

#### `type MockProvider` (struct)

```go
type MockProvider struct {
	mu         sync.Mutex
	name       string
	steps      []mockStep
	calls      []ChatRequest
	chatFunc   func(ctx context.Context, req ChatRequest) (ChatResponse, error)
	streamFunc func(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
	embedFunc  func(ctx context.Context, req EmbedRequest) (EmbedResponse, error)
}
```

MockProvider e um provedor em memoria, seguro para concorrencia e 100% offline,
destinado a testes unitarios de Chat, Stream, Embed, StructuredOutput e Router.

**Construtores:**

```go
func NewMockProvider(name string) *MockProvider
```

- **Parâmetros:** `name string`
- **Retornos:** `*MockProvider`

NewMockProvider cria um MockProvider com o nome informado.

**Métodos:**

```go
func (m *MockProvider) CallCount() int
```

- **Retornos:** `int`

CallCount retorna o numero total de chamadas registradas em Chat.

```go
func (m *MockProvider) Calls() []ChatRequest
```

- **Retornos:** `[]ChatRequest`

Calls retorna uma copia defensiva de todas as requisicoes recebidas em Chat.

```go
func (m *MockProvider) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ChatRequest`
- **Retornos:** `ChatResponse`, `error`

Chat registra a requisicao e executa a funcao customizada ou consome o proximo
item da fila FIFO configurada.

```go
func (m *MockProvider) Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req EmbedRequest`
- **Retornos:** `EmbedResponse`, `error`

Embed implementa Embedder usando a funcao customizada ou retornando um vetor
deterministico por entrada.

```go
func (m *MockProvider) Name() string
```

- **Retornos:** `string`

Name retorna o nome do provedor mock.

```go
func (m *MockProvider) Reset()
```

Reset limpa o historico de chamadas e a fila de respostas/erros do MockProvider.

```go
func (m *MockProvider) Stream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ChatRequest`
- **Retornos:** `<-chan StreamChunk`, `error`

Stream implementa StreamProvider usando a funcao customizada ou emitindo a
resposta de Chat como um unico fragmento seguido de encerramento.

```go
func (m *MockProvider) WithChatFunc(fn func(ctx context.Context, req ChatRequest) (ChatResponse, error)) *MockProvider
```

- **Parâmetros:** `fn func(ctx context.Context, req ChatRequest) (ChatResponse, error)`
- **Retornos:** `*MockProvider`

WithChatFunc define uma funcao customizada para responder chamadas a Chat.

```go
func (m *MockProvider) WithEmbedFunc(fn func(ctx context.Context, req EmbedRequest) (EmbedResponse, error)) *MockProvider
```

- **Parâmetros:** `fn func(ctx context.Context, req EmbedRequest) (EmbedResponse, error)`
- **Retornos:** `*MockProvider`

WithEmbedFunc define uma funcao customizada para responder chamadas a Embed.

```go
func (m *MockProvider) WithErrors(errs ...error) *MockProvider
```

- **Parâmetros:** `errs ...error`
- **Retornos:** `*MockProvider`

WithErrors enfileira erros FIFO que serao retornados pelas proximas chamadas a Chat.

```go
func (m *MockProvider) WithResponses(responses ...ChatResponse) *MockProvider
```

- **Parâmetros:** `responses ...ChatResponse`
- **Retornos:** `*MockProvider`

WithResponses enfileira respostas FIFO que serao retornadas pelas proximas chamadas a Chat.

```go
func (m *MockProvider) WithStreamFunc(fn func(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)) *MockProvider
```

- **Parâmetros:** `fn func(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)`
- **Retornos:** `*MockProvider`

WithStreamFunc define uma funcao customizada para responder chamadas a Stream.

#### `type Part` (struct)

```go
type Part struct {
	Type     PartType `json:"type"`
	Text     string   `json:"text,omitempty"`
	URL      string   `json:"url,omitempty"`
	MIMEType string   `json:"mime_type,omitempty"`
	Data     []byte   `json:"data,omitempty"`
}
```

Part representa um bloco multimodal dentro de uma Message.

**Campos:**

- `Type` (`PartType`) — tag ``json:"type"``
- `Text` (`string`) — tag ``json:"text,omitempty"``
- `URL` (`string`) — tag ``json:"url,omitempty"``
- `MIMEType` (`string`) — tag ``json:"mime_type,omitempty"``
- `Data` (`[]byte`) — tag ``json:"data,omitempty"``

**Construtores:**

```go
func AudioPart(mimeType string, data []byte) Part
```

- **Parâmetros:** `mimeType string`, `data []byte`
- **Retornos:** `Part`

AudioPart cria uma parte de audio com copia defensiva dos bytes.

```go
func ImageURLPart(url string) Part
```

- **Parâmetros:** `url string`
- **Retornos:** `Part`

ImageURLPart cria uma parte de imagem referenciada por URL.

```go
func TextPart(text string) Part
```

- **Parâmetros:** `text string`
- **Retornos:** `Part`

TextPart cria uma parte textual.

**Métodos:**

```go
func (p Part) Clone() Part
```

- **Retornos:** `Part`

Clone retorna uma copia defensiva da parte.

#### `type PartType` (named)

```go
type PartType string
```

PartType identifica o tipo de conteudo em uma parte multimodal.

#### `type Provider` (interface)

```go
type Provider interface {
	Name() string
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
}
```

Provider define o contrato base de um provedor de chat completion.

**Métodos da interface:**

- `Name` (`func() string`)
- `Chat` (`func(ctx context.Context, req ChatRequest) (ChatResponse, error)`)

#### `type ProviderError` (struct)

```go
type ProviderError struct {
	Provider   string
	Model      string
	StatusCode int
	Code       string
	Message    string
	Retryable  bool
	Err        error
	secrets    []Secret
}
```

ProviderError representa um erro retornado por um provedor de IA, com redacao
automatica de chaves e credenciais na mensagem formatada.

**Campos:**

- `Provider` (`string`)
- `Model` (`string`)
- `StatusCode` (`int`)
- `Code` (`string`)
- `Message` (`string`)
- `Retryable` (`bool`)
- `Err` (`error`)

**Construtores:**

```go
func NewProviderError(
	provider, model string,
	statusCode int,
	code, message string,
	err error,
	secrets ...Secret,
) *ProviderError
```

- **Parâmetros:** `provider string`, `model string`, `statusCode int`, `code string`, `message string`, `err error`, `secrets ...Secret`
- **Retornos:** `*ProviderError`

NewProviderError cria um ProviderError redigindo imediatamente os segredos informados
na mensagem e preservando a lista de segredos para redacao tambem no erro encadeado.

**Métodos:**

```go
func (e *ProviderError) Error() string
```

- **Retornos:** `string`

Error retorna uma representacao textual segura do erro, sem vazar chaves.

```go
func (e *ProviderError) Unwrap() error
```

- **Retornos:** `error`

Unwrap retorna o erro subjacente para compatibilidade com errors.Is e errors.As.

```go
func (e *ProviderError) WithRetryable(retryable bool) *ProviderError
```

- **Parâmetros:** `retryable bool`
- **Retornos:** `*ProviderError`

WithRetryable marca se o erro e elegivel para nova tentativa ou fallback.

```go
func (e *ProviderError) WithSecrets(secrets ...Secret) *ProviderError
```

- **Parâmetros:** `secrets ...Secret`
- **Retornos:** `*ProviderError`

WithSecrets adiciona segredos que devem ser redigidos na mensagem e na saida de Error().

#### `type Role` (named)

```go
type Role string
```

Role identifica o papel de uma mensagem na conversa.

#### `type Route` (struct)

```go
type Route struct {
	Provider string
	Model    string
}
```

Route identifica um destino (provedor e modelo) para execucao no Router.

**Campos:**

- `Provider` (`string`)
- `Model` (`string`)

#### `type Router` (struct)

```go
type Router struct {
	mu            sync.RWMutex
	providers     map[string]Provider
	order         []string
	defaultRoutes []Route
	usageHooks    []UsageHook
}
```

Router orquestra chamadas entre multiplos provedores de IA com fallback
ordenado e hooks de contabilidade de uso.

**Construtores:**

```go
func NewRouter(providers ...Provider) *Router
```

- **Parâmetros:** `providers ...Provider`
- **Retornos:** `*Router`

NewRouter cria um Router registrando os provedores informados.

**Métodos:**

```go
func (r *Router) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ChatRequest`
- **Retornos:** `ChatResponse`, `error`

Chat implementa Provider usando as rotas padrao configuradas no Router
(ou os provedores na ordem de registro quando nenhuma rota padrao foi definida).

```go
func (r *Router) ChatWithFallback(ctx context.Context, req ChatRequest, routes []Route) (ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ChatRequest`, `routes []Route`
- **Retornos:** `ChatResponse`, `error`

ChatWithFallback tenta executar a requisicao seguindo a lista de rotas em
ordem. Em caso de sucesso, executa os hooks de uso registrados e retorna a
resposta. Se o contexto for cancelado, interrompe imediatamente.

```go
func (r *Router) Name() string
```

- **Retornos:** `string`

Name retorna o nome do Router como Provider.

```go
func (r *Router) Provider(name string) (Provider, bool)
```

- **Parâmetros:** `name string`
- **Retornos:** `Provider`, `bool`

Provider retorna o provedor registrado sob o nome informado.

```go
func (r *Router) Register(p Provider) *Router
```

- **Parâmetros:** `p Provider`
- **Retornos:** `*Router`

Register adiciona ou substitui um provedor no Router.

```go
func (r *Router) WithDefaultRoutes(routes ...Route) *Router
```

- **Parâmetros:** `routes ...Route`
- **Retornos:** `*Router`

WithDefaultRoutes define a ordem padrao de rotas usada pelo metodo Chat.

```go
func (r *Router) WithUsageHook(fn UsageHook) *Router
```

- **Parâmetros:** `fn UsageHook`
- **Retornos:** `*Router`

WithUsageHook registra um hook executado apos cada chamada bem-sucedida.

#### `type Secret` (named)

```go
type Secret string
```

Secret encapsula uma credencial sensivel (como API keys) e impede vazamento
acidental em fmt, logs estruturados (slog) e serializacao JSON/texto.

**Métodos:**

```go
func (s Secret) GoString() string
```

- **Retornos:** `string`

GoString mascara o segredo ao ser formatado com %#v.

```go
func (s Secret) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se o segredo esta vazio.

```go
func (s Secret) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue mascara o segredo ao ser registrado com log/slog.

```go
func (s Secret) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON impede vazamento ao serializar em JSON.

```go
func (s Secret) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText impede vazamento ao serializar como texto.

```go
func (s Secret) String() string
```

- **Retornos:** `string`

String mascara o segredo ao ser formatado com fmt.

```go
func (s Secret) Value() string
```

- **Retornos:** `string`

Value retorna o valor bruto do segredo para uso explicito em chamadas autenticadas.

#### `type StreamChunk` (struct)

```go
type StreamChunk struct {
	Delta        string     `json:"delta,omitempty"`
	ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
	FinishReason string     `json:"finish_reason,omitempty"`
	Usage        *Usage     `json:"usage,omitempty"`
	Err          error      `json:"-"`
}
```

StreamChunk representa um fragmento incremental recebido em streaming.

**Campos:**

- `Delta` (`string`) — tag ``json:"delta,omitempty"``
- `ToolCalls` (`[]ToolCall`) — tag ``json:"tool_calls,omitempty"``
- `FinishReason` (`string`) — tag ``json:"finish_reason,omitempty"``
- `Usage` (`*Usage`) — tag ``json:"usage,omitempty"``
- `Err` (`error`) — tag ``json:"-"``

#### `type StreamProvider` (interface)

```go
type StreamProvider interface {
	Stream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
}
```

StreamProvider define o contrato opcional de streaming de respostas.

**Métodos da interface:**

- `Stream` (`func(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)`)

#### `type ToolCall` (struct)

```go
type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}
```

ToolCall representa uma chamada de ferramenta solicitada pelo modelo.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Name` (`string`) — tag ``json:"name"``
- `Arguments` (`json.RawMessage`) — tag ``json:"arguments,omitempty"``

**Métodos:**

```go
func (tc ToolCall) Clone() ToolCall
```

- **Retornos:** `ToolCall`

Clone retorna uma copia defensiva da chamada de ferramenta.

#### `type ToolDefinition` (struct)

```go
type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}
```

ToolDefinition descreve uma ferramenta disponivel para o modelo.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Parameters` (`json.RawMessage`) — tag ``json:"parameters,omitempty"``

**Métodos:**

```go
func (t ToolDefinition) Clone() ToolDefinition
```

- **Retornos:** `ToolDefinition`

Clone retorna uma copia defensiva da definicao de ferramenta.

#### `type Usage` (struct)

```go
type Usage struct {
	InputTokens    int64 `json:"input_tokens"`
	OutputTokens   int64 `json:"output_tokens"`
	TotalTokens    int64 `json:"total_tokens"`
	CostMicroCents int64 `json:"cost_micro_cents"`
}
```

Usage contabiliza tokens e custo em microcentavos inteiros (sem float64).

**Campos:**

- `InputTokens` (`int64`) — tag ``json:"input_tokens"``
- `OutputTokens` (`int64`) — tag ``json:"output_tokens"``
- `TotalTokens` (`int64`) — tag ``json:"total_tokens"``
- `CostMicroCents` (`int64`) — tag ``json:"cost_micro_cents"``

**Métodos:**

```go
func (u Usage) Add(other Usage) Usage
```

- **Parâmetros:** `other Usage`
- **Retornos:** `Usage`

Add soma os contadores de uso de duas medicoes.

#### `type UsageHook` (named)

```go
type UsageHook func(ctx context.Context, usage Usage, resp ChatResponse)
```

UsageHook e chamado apos cada chamada bem-sucedida do Router, permitindo
contabilizar tokens e custos (por exemplo, integrando com modules/credits).

