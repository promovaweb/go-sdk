# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/media`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 19 tipo(s), 3 função(ões), 38 método(s), 1 constante(s), 6 variável(is)

## Pacote `media`

```go
import "github.com/promovaweb/go-sdk/ai/media"
```

Package media fornece contratos agnosticos e implementacao OpenAI-compativel
em biblioteca padrao pura para geracao e edicao de imagens, analise de visao,
transcricao de audio e sintese de voz (Text-to-Speech).

### Constantes

- `DefaultBaseURL` = `"https://api.openai.com/v1"`: DefaultBaseURL e o endpoint padrao compativel com a API OpenAI.

### Variáveis e Erros

- `ErrEmptyAPIKey`: Erros sentinela retornados pelo pacote media.
- `ErrEmptyAudio`: Erros sentinela retornados pelo pacote media.
- `ErrEmptyImage`: Erros sentinela retornados pelo pacote media.
- `ErrEmptyPrompt`: Erros sentinela retornados pelo pacote media.
- `ErrEmptyText`: Erros sentinela retornados pelo pacote media.
- `ErrInvalidRequest`: Erros sentinela retornados pelo pacote media.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Type       string
	Code       string
	Param      string
	Message    string
	RequestID  string
	Err        error
}
```

APIError representa um erro retornado por uma API de midia ou de transporte,
com redacao automatica de credenciais sensiveis.

**Campos:**

- `StatusCode` (`int`)
- `Type` (`string`)
- `Code` (`string`)
- `Param` (`string`)
- `Message` (`string`)
- `RequestID` (`string`)
- `Err` (`error`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error.

```go
func (e *APIError) Retryable() bool
```

- **Retornos:** `bool`

Retryable indica se o erro e transitorio (HTTP 429 ou 5xx).

```go
func (e *APIError) Unwrap() error
```

- **Retornos:** `error`

Unwrap retorna o erro subjacente para uso com errors.Is e errors.As.

#### `type AudioTranscriber` (interface)

```go
type AudioTranscriber interface {
	Transcribe(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)
}
```

AudioTranscriber transcreve arquivos de audio em texto e segmentos temporais.

**Métodos da interface:**

- `Transcribe` (`func(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)`)

#### `type Config` (struct)

```go
type Config struct {
	APIKey                 ai.Secret
	BaseURL                string
	Organization           string
	DefaultImageModel      string
	DefaultVisionModel     string
	DefaultTranscribeModel string
	DefaultSpeechModel     string
}
```

Config define a configuracao do OpenAIClient.

**Campos:**

- `APIKey` (`ai.Secret`)
- `BaseURL` (`string`)
- `Organization` (`string`)
- `DefaultImageModel` (`string`)
- `DefaultVisionModel` (`string`)
- `DefaultTranscribeModel` (`string`)
- `DefaultSpeechModel` (`string`)

#### `type ImageEditRequest` (struct)

```go
type ImageEditRequest struct {
	Model          string            `json:"model,omitempty"`
	Prompt         string            `json:"prompt"`
	Image          []byte            `json:"image,omitempty"`
	ImageFilename  string            `json:"image_filename,omitempty"`
	Mask           []byte            `json:"mask,omitempty"`
	MaskFilename   string            `json:"mask_filename,omitempty"`
	Size           string            `json:"size,omitempty"`
	ResponseFormat string            `json:"response_format,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}
```

ImageEditRequest descreve uma solicitacao de edicao de imagem existente.

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Prompt` (`string`) — tag ``json:"prompt"``
- `Image` (`[]byte`) — tag ``json:"image,omitempty"``
- `ImageFilename` (`string`) — tag ``json:"image_filename,omitempty"``
- `Mask` (`[]byte`) — tag ``json:"mask,omitempty"``
- `MaskFilename` (`string`) — tag ``json:"mask_filename,omitempty"``
- `Size` (`string`) — tag ``json:"size,omitempty"``
- `ResponseFormat` (`string`) — tag ``json:"response_format,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (r ImageEditRequest) Clone() ImageEditRequest
```

- **Retornos:** `ImageEditRequest`

Clone retorna uma copia defensiva da requisicao de edicao.

#### `type ImageGenerator` (interface)

```go
type ImageGenerator interface {
	Generate(ctx context.Context, req ImageRequest) (ImageResult, error)
	Edit(ctx context.Context, req ImageEditRequest) (ImageResult, error)
}
```

ImageGenerator define operacoes de geracao e edicao de imagens por IA.

**Métodos da interface:**

- `Generate` (`func(ctx context.Context, req ImageRequest) (ImageResult, error)`)
- `Edit` (`func(ctx context.Context, req ImageEditRequest) (ImageResult, error)`)

#### `type ImageRequest` (struct)

```go
type ImageRequest struct {
	Model          string            `json:"model,omitempty"`
	Prompt         string            `json:"prompt"`
	Size           string            `json:"size,omitempty"`
	Quality        string            `json:"quality,omitempty"`
	Style          string            `json:"style,omitempty"`
	ResponseFormat string            `json:"response_format,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}
```

ImageRequest descreve uma solicitacao de geracao de imagem.

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Prompt` (`string`) — tag ``json:"prompt"``
- `Size` (`string`) — tag ``json:"size,omitempty"``
- `Quality` (`string`) — tag ``json:"quality,omitempty"``
- `Style` (`string`) — tag ``json:"style,omitempty"``
- `ResponseFormat` (`string`) — tag ``json:"response_format,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (r ImageRequest) Clone() ImageRequest
```

- **Retornos:** `ImageRequest`

Clone retorna uma copia defensiva da requisicao.

#### `type ImageResult` (struct)

```go
type ImageResult struct {
	Bytes         []byte `json:"bytes,omitempty"`
	URL           string `json:"url,omitempty"`
	RevisedPrompt string `json:"revised_prompt,omitempty"`
	MimeType      string `json:"mime_type,omitempty"`
	Width         int    `json:"width,omitempty"`
	Height        int    `json:"height,omitempty"`
}
```

ImageResult representa uma imagem gerada ou editada.

**Campos:**

- `Bytes` (`[]byte`) — tag ``json:"bytes,omitempty"``
- `URL` (`string`) — tag ``json:"url,omitempty"``
- `RevisedPrompt` (`string`) — tag ``json:"revised_prompt,omitempty"``
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``
- `Width` (`int`) — tag ``json:"width,omitempty"``
- `Height` (`int`) — tag ``json:"height,omitempty"``

**Métodos:**

```go
func (r ImageResult) Clone() ImageResult
```

- **Retornos:** `ImageResult`

Clone retorna uma copia defensiva do resultado de imagem.

#### `type MockClient` (struct)

```go
type MockClient struct {
	mu sync.Mutex

	imageResult      ImageResult
	imageEditResult  ImageResult
	visionResult     VisionResult
	transcribeResult TranscribeResult
	speechResult     SpeechResult
	err              error

	generateFunc   func(ctx context.Context, req ImageRequest) (ImageResult, error)
	editFunc       func(ctx context.Context, req ImageEditRequest) (ImageResult, error)
	analyzeFunc    func(ctx context.Context, req VisionRequest) (VisionResult, error)
	transcribeFunc func(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)
	synthesizeFunc func(ctx context.Context, req SpeechRequest) (SpeechResult, error)

	generateCalls   []ImageRequest
	editCalls       []ImageEditRequest
	analyzeCalls    []VisionRequest
	transcribeCalls []TranscribeRequest
	synthesizeCalls []SpeechRequest
}
```

MockClient e uma implementacao thread-safe em memoria das interfaces
ImageGenerator, VisionAnalyzer, AudioTranscriber e SpeechSynthesizer
para testes offline de aplicacoes consumidoras.

**Construtores:**

```go
func NewMockClient() *MockClient
```

- **Retornos:** `*MockClient`

NewMockClient cria um novo MockClient vazio pronto para configuracao fluente.

**Métodos:**

```go
func (m *MockClient) Analyze(ctx context.Context, req VisionRequest) (VisionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req VisionRequest`
- **Retornos:** `VisionResult`, `error`

Analyze implementa VisionAnalyzer.

```go
func (m *MockClient) AnalyzeCalls() []VisionRequest
```

- **Retornos:** `[]VisionRequest`

AnalyzeCalls retorna uma copia das chamadas registradas em Analyze.

```go
func (m *MockClient) Edit(ctx context.Context, req ImageEditRequest) (ImageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ImageEditRequest`
- **Retornos:** `ImageResult`, `error`

Edit implementa ImageGenerator.

```go
func (m *MockClient) EditCalls() []ImageEditRequest
```

- **Retornos:** `[]ImageEditRequest`

EditCalls retorna uma copia das chamadas registradas em Edit.

```go
func (m *MockClient) Generate(ctx context.Context, req ImageRequest) (ImageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ImageRequest`
- **Retornos:** `ImageResult`, `error`

Generate implementa ImageGenerator.

```go
func (m *MockClient) GenerateCalls() []ImageRequest
```

- **Retornos:** `[]ImageRequest`

GenerateCalls retorna uma copia das chamadas registradas em Generate.

```go
func (m *MockClient) Reset()
```

Reset limpa o historico de chamadas registradas.

```go
func (m *MockClient) Synthesize(ctx context.Context, req SpeechRequest) (SpeechResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req SpeechRequest`
- **Retornos:** `SpeechResult`, `error`

Synthesize implementa SpeechSynthesizer.

```go
func (m *MockClient) SynthesizeCalls() []SpeechRequest
```

- **Retornos:** `[]SpeechRequest`

SynthesizeCalls retorna uma copia das chamadas registradas em Synthesize.

```go
func (m *MockClient) Transcribe(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req TranscribeRequest`
- **Retornos:** `TranscribeResult`, `error`

Transcribe implementa AudioTranscriber.

```go
func (m *MockClient) TranscribeCalls() []TranscribeRequest
```

- **Retornos:** `[]TranscribeRequest`

TranscribeCalls retorna uma copia das chamadas registradas em Transcribe.

```go
func (m *MockClient) WithAnalyzeFunc(fn func(ctx context.Context, req VisionRequest) (VisionResult, error)) *MockClient
```

- **Parâmetros:** `fn func(ctx context.Context, req VisionRequest) (VisionResult, error)`
- **Retornos:** `*MockClient`

WithAnalyzeFunc define um callback customizado para Analyze.

```go
func (m *MockClient) WithEditFunc(fn func(ctx context.Context, req ImageEditRequest) (ImageResult, error)) *MockClient
```

- **Parâmetros:** `fn func(ctx context.Context, req ImageEditRequest) (ImageResult, error)`
- **Retornos:** `*MockClient`

WithEditFunc define um callback customizado para Edit.

```go
func (m *MockClient) WithError(err error) *MockClient
```

- **Parâmetros:** `err error`
- **Retornos:** `*MockClient`

WithError configura um erro padrao retornado por qualquer metodo sem callback.

```go
func (m *MockClient) WithGenerateFunc(fn func(ctx context.Context, req ImageRequest) (ImageResult, error)) *MockClient
```

- **Parâmetros:** `fn func(ctx context.Context, req ImageRequest) (ImageResult, error)`
- **Retornos:** `*MockClient`

WithGenerateFunc define um callback customizado para Generate.

```go
func (m *MockClient) WithImageEditResult(res ImageResult) *MockClient
```

- **Parâmetros:** `res ImageResult`
- **Retornos:** `*MockClient`

WithImageEditResult configura o resultado padrao de Edit.

```go
func (m *MockClient) WithImageResult(res ImageResult) *MockClient
```

- **Parâmetros:** `res ImageResult`
- **Retornos:** `*MockClient`

WithImageResult configura o resultado padrao de Generate.

```go
func (m *MockClient) WithSpeechResult(res SpeechResult) *MockClient
```

- **Parâmetros:** `res SpeechResult`
- **Retornos:** `*MockClient`

WithSpeechResult configura o resultado padrao de Synthesize.

```go
func (m *MockClient) WithSynthesizeFunc(fn func(ctx context.Context, req SpeechRequest) (SpeechResult, error)) *MockClient
```

- **Parâmetros:** `fn func(ctx context.Context, req SpeechRequest) (SpeechResult, error)`
- **Retornos:** `*MockClient`

WithSynthesizeFunc define um callback customizado para Synthesize.

```go
func (m *MockClient) WithTranscribeFunc(fn func(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)) *MockClient
```

- **Parâmetros:** `fn func(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)`
- **Retornos:** `*MockClient`

WithTranscribeFunc define um callback customizado para Transcribe.

```go
func (m *MockClient) WithTranscribeResult(res TranscribeResult) *MockClient
```

- **Parâmetros:** `res TranscribeResult`
- **Retornos:** `*MockClient`

WithTranscribeResult configura o resultado padrao de Transcribe.

```go
func (m *MockClient) WithVisionResult(res VisionResult) *MockClient
```

- **Parâmetros:** `res VisionResult`
- **Retornos:** `*MockClient`

WithVisionResult configura o resultado padrao de Analyze.

#### `type OpenAIClient` (struct)

```go
type OpenAIClient struct {
	apiKey                 ai.Secret
	baseURL                string
	organization           string
	defaultImageModel      string
	defaultVisionModel     string
	defaultTranscribeModel string
	defaultSpeechModel     string
	httpClient             *http.Client
}
```

OpenAIClient implementa ImageGenerator, VisionAnalyzer, AudioTranscriber e
SpeechSynthesizer usando apenas a biblioteca padrao do Go.

**Construtores:**

```go
func NewOpenAIClient(cfg Config, opts ...Option) (*OpenAIClient, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*OpenAIClient`, `error`

NewOpenAIClient cria um cliente pronto para uso concorrente.

**Métodos:**

```go
func (c *OpenAIClient) Analyze(ctx context.Context, req VisionRequest) (VisionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req VisionRequest`
- **Retornos:** `VisionResult`, `error`

Analyze envia uma imagem (bytes como data URI base64 ou URL) para POST /chat/completions.

```go
func (c *OpenAIClient) Edit(ctx context.Context, req ImageEditRequest) (ImageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ImageEditRequest`
- **Retornos:** `ImageResult`, `error`

Edit edita uma imagem existente via POST /images/edits (multipart/form-data).

```go
func (c *OpenAIClient) Generate(ctx context.Context, req ImageRequest) (ImageResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req ImageRequest`
- **Retornos:** `ImageResult`, `error`

Generate gera uma imagem via POST /images/generations.

```go
func (c *OpenAIClient) Synthesize(ctx context.Context, req SpeechRequest) (SpeechResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req SpeechRequest`
- **Retornos:** `SpeechResult`, `error`

Synthesize converte texto em audio via POST /audio/speech.

```go
func (c *OpenAIClient) Transcribe(ctx context.Context, req TranscribeRequest) (TranscribeResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req TranscribeRequest`
- **Retornos:** `TranscribeResult`, `error`

Transcribe transcreve audio via POST /audio/transcriptions (multipart/form-data).

#### `type Option` (named)

```go
type Option func(*OpenAIClient)
```

Option configura opcoes adicionais do OpenAIClient.

**Construtores:**

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient injeta um *http.Client customizado no OpenAIClient.

#### `type SpeechRequest` (struct)

```go
type SpeechRequest struct {
	Model          string            `json:"model,omitempty"`
	Input          string            `json:"input"`
	Voice          string            `json:"voice,omitempty"`
	ResponseFormat string            `json:"response_format,omitempty"`
	Speed          *float64          `json:"speed,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}
```

SpeechRequest descreve uma solicitacao de sintese de voz (Text-to-Speech).

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Input` (`string`) — tag ``json:"input"``
- `Voice` (`string`) — tag ``json:"voice,omitempty"``
- `ResponseFormat` (`string`) — tag ``json:"response_format,omitempty"``
- `Speed` (`*float64`) — tag ``json:"speed,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (r SpeechRequest) Clone() SpeechRequest
```

- **Retornos:** `SpeechRequest`

Clone retorna uma copia defensiva da requisicao de sintese de voz.

#### `type SpeechResult` (struct)

```go
type SpeechResult struct {
	Bytes    []byte `json:"bytes,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
}
```

SpeechResult contem o audio sintetizado e o seu MIME type.

**Campos:**

- `Bytes` (`[]byte`) — tag ``json:"bytes,omitempty"``
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``

**Métodos:**

```go
func (r SpeechResult) Clone() SpeechResult
```

- **Retornos:** `SpeechResult`

Clone retorna uma copia defensiva do resultado de sintese de voz.

#### `type SpeechSynthesizer` (interface)

```go
type SpeechSynthesizer interface {
	Synthesize(ctx context.Context, req SpeechRequest) (SpeechResult, error)
}
```

SpeechSynthesizer converte texto em audio sintetizado (Text-to-Speech).

**Métodos da interface:**

- `Synthesize` (`func(ctx context.Context, req SpeechRequest) (SpeechResult, error)`)

#### `type TranscribeRequest` (struct)

```go
type TranscribeRequest struct {
	Model          string            `json:"model,omitempty"`
	Audio          []byte            `json:"audio,omitempty"`
	Filename       string            `json:"filename,omitempty"`
	Language       string            `json:"language,omitempty"`
	Prompt         string            `json:"prompt,omitempty"`
	ResponseFormat string            `json:"response_format,omitempty"`
	Temperature    *float64          `json:"temperature,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}
```

TranscribeRequest descreve uma solicitacao de transcricao de audio.

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Audio` (`[]byte`) — tag ``json:"audio,omitempty"``
- `Filename` (`string`) — tag ``json:"filename,omitempty"``
- `Language` (`string`) — tag ``json:"language,omitempty"``
- `Prompt` (`string`) — tag ``json:"prompt,omitempty"``
- `ResponseFormat` (`string`) — tag ``json:"response_format,omitempty"``
- `Temperature` (`*float64`) — tag ``json:"temperature,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (r TranscribeRequest) Clone() TranscribeRequest
```

- **Retornos:** `TranscribeRequest`

Clone retorna uma copia defensiva da requisicao de transcricao.

#### `type TranscribeResult` (struct)

```go
type TranscribeResult struct {
	Text            string              `json:"text"`
	Language        string              `json:"language,omitempty"`
	DurationSeconds float64             `json:"duration_seconds,omitempty"`
	Segments        []TranscribeSegment `json:"segments,omitempty"`
}
```

TranscribeResult contem o texto transcrito, idioma, duracao e segmentos.

**Campos:**

- `Text` (`string`) — tag ``json:"text"``
- `Language` (`string`) — tag ``json:"language,omitempty"``
- `DurationSeconds` (`float64`) — tag ``json:"duration_seconds,omitempty"``
- `Segments` (`[]TranscribeSegment`) — tag ``json:"segments,omitempty"``

**Métodos:**

```go
func (r TranscribeResult) Clone() TranscribeResult
```

- **Retornos:** `TranscribeResult`

Clone retorna uma copia defensiva do resultado de transcricao.

#### `type TranscribeSegment` (struct)

```go
type TranscribeSegment struct {
	ID    int     `json:"id,omitempty"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}
```

TranscribeSegment representa um trecho temporizado da transcricao.

**Campos:**

- `ID` (`int`) — tag ``json:"id,omitempty"``
- `Start` (`float64`) — tag ``json:"start"``
- `End` (`float64`) — tag ``json:"end"``
- `Text` (`string`) — tag ``json:"text"``

#### `type VisionAnalyzer` (interface)

```go
type VisionAnalyzer interface {
	Analyze(ctx context.Context, req VisionRequest) (VisionResult, error)
}
```

VisionAnalyzer analisa imagens a partir de bytes ou URL com um prompt textual.

**Métodos da interface:**

- `Analyze` (`func(ctx context.Context, req VisionRequest) (VisionResult, error)`)

#### `type VisionRequest` (struct)

```go
type VisionRequest struct {
	Model      string            `json:"model,omitempty"`
	Prompt     string            `json:"prompt"`
	ImageBytes []byte            `json:"image_bytes,omitempty"`
	ImageURL   string            `json:"image_url,omitempty"`
	MimeType   string            `json:"mime_type,omitempty"`
	Detail     string            `json:"detail,omitempty"`
	MaxTokens  int               `json:"max_tokens,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}
```

VisionRequest descreve uma solicitacao de analise visual de imagem.

**Campos:**

- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Prompt` (`string`) — tag ``json:"prompt"``
- `ImageBytes` (`[]byte`) — tag ``json:"image_bytes,omitempty"``
- `ImageURL` (`string`) — tag ``json:"image_url,omitempty"``
- `MimeType` (`string`) — tag ``json:"mime_type,omitempty"``
- `Detail` (`string`) — tag ``json:"detail,omitempty"``
- `MaxTokens` (`int`) — tag ``json:"max_tokens,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (r VisionRequest) Clone() VisionRequest
```

- **Retornos:** `VisionRequest`

Clone retorna uma copia defensiva da requisicao de visao.

#### `type VisionResult` (struct)

```go
type VisionResult struct {
	Text  string   `json:"text"`
	Model string   `json:"model,omitempty"`
	Usage ai.Usage `json:"usage"`
}
```

VisionResult contem a resposta textual e o uso de tokens da analise visual.

**Campos:**

- `Text` (`string`) — tag ``json:"text"``
- `Model` (`string`) — tag ``json:"model,omitempty"``
- `Usage` (`ai.Usage`) — tag ``json:"usage"``

