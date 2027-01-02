# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/provider/opencode`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 23 função(ões), 7 método(s), 4 constante(s), 0 variável(is)

## Pacote `opencode`

```go
import "github.com/promovaweb/go-sdk/ai/provider/opencode"
```

Package opencode implementa um provedor de IA para o OpenCode (servidor HTTP
nativo, endpoint compativel com OpenAI e execucao headless via CLI), aderente
aos contratos ai.Provider e ai.StreamProvider usando apenas a stdlib do Go.

### Constantes

- `DefaultBaseURL` = `"http://127.0.0.1:4096"`: DefaultBaseURL e o endereco padrao do servidor local do OpenCode.
- `DefaultCLIBinary` = `"opencode"`: DefaultCLIBinary e o nome padrao do binario do OpenCode.
- `DefaultProviderName` = `"opencode"`: DefaultProviderName e o nome padrao reportado pelo provedor.
- `DefaultTimeout` = `60 * time.Second`: DefaultTimeout e o timeout padrao do cliente HTTP.

### Tipos

#### `type CLIClient` (struct)

```go
type CLIClient struct {
	name         string
	binary       string
	defaultModel string
	sessionID    string
	agent        string
	dir          string
	extraArgs    []string
	env          []string
	secrets      []ai.Secret
	runner       CommandRunner
}
```

CLIClient implementa ai.Provider e ai.StreamProvider acionando o binario
opencode em modo headless (padrao: opencode run --format json).

**Construtores:**

```go
func NewCLIClient(opts ...CLIOption) *CLIClient
```

- **Parâmetros:** `opts ...CLIOption`
- **Retornos:** `*CLIClient`

NewCLIClient cria um provedor OpenCode baseado em CLI headless.

**Métodos:**

```go
func (c *CLIClient) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa o binario opencode em modo headless e decodifica a saida JSON.

```go
func (c *CLIClient) Name() string
```

- **Retornos:** `string`

Name retorna o nome do provedor.

```go
func (c *CLIClient) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream executa o binario opencode e emite os eventos textuais no canal de streaming.

#### `type CLIOption` (named)

```go
type CLIOption func(*CLIClient)
```

CLIOption configura um CLIClient.

**Construtores:**

```go
func WithBinary(binary string) CLIOption
```

- **Parâmetros:** `binary string`
- **Retornos:** `CLIOption`

WithBinary define o caminho ou nome do binario do OpenCode.

```go
func WithCLIAgent(agent string) CLIOption
```

- **Parâmetros:** `agent string`
- **Retornos:** `CLIOption`

WithCLIAgent define o parametro --agent nas execucoes CLI.

```go
func WithCLIDefaultModel(model string) CLIOption
```

- **Parâmetros:** `model string`
- **Retornos:** `CLIOption`

WithCLIDefaultModel define o modelo padrao passado em --model quando req.Model estiver vazio.

```go
func WithCLIDir(dir string) CLIOption
```

- **Parâmetros:** `dir string`
- **Retornos:** `CLIOption`

WithCLIDir define o diretorio de trabalho do processo opencode.

```go
func WithCLIEnv(env ...string) CLIOption
```

- **Parâmetros:** `env ...string`
- **Retornos:** `CLIOption`

WithCLIEnv adiciona variaveis de ambiente (formato KEY=VALUE) ao processo.

```go
func WithCLIExtraArgs(args ...string) CLIOption
```

- **Parâmetros:** `args ...string`
- **Retornos:** `CLIOption`

WithCLIExtraArgs adiciona argumentos extras ao comando opencode run.

```go
func WithCLIName(name string) CLIOption
```

- **Parâmetros:** `name string`
- **Retornos:** `CLIOption`

WithCLIName define o nome reportado por Name().

```go
func WithCLISecrets(secrets ...ai.Secret) CLIOption
```

- **Parâmetros:** `secrets ...ai.Secret`
- **Retornos:** `CLIOption`

WithCLISecrets registra segredos que devem ser redigidos em mensagens de erro.

```go
func WithCLISessionID(sessionID string) CLIOption
```

- **Parâmetros:** `sessionID string`
- **Retornos:** `CLIOption`

WithCLISessionID fixa o parametro --session nas execucoes CLI.

```go
func WithRunner(runner CommandRunner) CLIOption
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `CLIOption`

WithRunner injeta um CommandRunner customizado (ex: FakeRunner em testes).

#### `type Client` (struct)

```go
type Client struct {
	name         string
	baseURL      string
	mode         EndpointMode
	defaultModel string
	sessionID    string
	directory    string
	agent        string

	bearerToken ai.Secret
	basicUser   string
	basicPass   ai.Secret

	httpClient *http.Client
}
```

Client implementa ai.Provider e ai.StreamProvider sobre HTTP contra um
servidor OpenCode local/remoto ou endpoint compativel com OpenAI.

**Construtores:**

```go
func New(opts ...Option) *Client
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`

New cria um novo Client HTTP para o OpenCode.

**Métodos:**

```go
func (c *Client) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa uma chamada sincrona de chat completion.

```go
func (c *Client) Name() string
```

- **Retornos:** `string`

Name retorna o nome do provedor.

```go
func (c *Client) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream executa uma chamada de chat em streaming incremental.

#### `type CommandRunner` (interface)

```go
type CommandRunner interface {
	Run(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) (stdout []byte, stderr []byte, err error)
}
```

CommandRunner abstrai a execucao de comandos externos para permitir testes
100% offline sem depender do binario opencode instalado.

**Métodos da interface:**

- `Run` (`func(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) (stdout []byte, stderr []byte, err error)`)

#### `type EndpointMode` (named)

```go
type EndpointMode string
```

EndpointMode define qual protocolo HTTP o cliente utiliza para falar com o servidor.

#### `type ExecRunner` (struct)

```go
type ExecRunner struct{}
```

ExecRunner e a implementacao padrao de CommandRunner baseada em os/exec.

**Métodos:**

```go
func (ExecRunner) Run(ctx context.Context, name string, args []string, stdin []byte, env []string, dir string) ([]byte, []byte, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `args []string`, `stdin []byte`, `env []string`, `dir string`
- **Retornos:** `[]byte`, `[]byte`, `error`

Run executa o comando externo respeitando o cancelamento de contexto.

#### `type Option` (named)

```go
type Option func(*Client)
```

Option configura um Client HTTP do OpenCode.

**Construtores:**

```go
func WithAgent(agent string) Option
```

- **Parâmetros:** `agent string`
- **Retornos:** `Option`

WithAgent define o nome do agente do OpenCode enviado nas mensagens de sessao.

```go
func WithBaseURL(rawURL string) Option
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `Option`

WithBaseURL define a URL base do servidor OpenCode (ex: http://127.0.0.1:4096).

```go
func WithBasicAuth(username, password string) Option
```

- **Parâmetros:** `username string`, `password string`
- **Retornos:** `Option`

WithBasicAuth configura autenticacao HTTP Basic com senha protegida via ai.Secret.

```go
func WithBearerToken(token string) Option
```

- **Parâmetros:** `token string`
- **Retornos:** `Option`

WithBearerToken configura autenticacao Bearer com protecao via ai.Secret.

```go
func WithDefaultModel(model string) Option
```

- **Parâmetros:** `model string`
- **Retornos:** `Option`

WithDefaultModel define o modelo padrao utilizado quando req.Model estiver vazio.

```go
func WithDirectory(dir string) Option
```

- **Parâmetros:** `dir string`
- **Retornos:** `Option`

WithDirectory envia o cabecalho x-opencode-directory nas requisicoes HTTP.

```go
func WithEndpointMode(mode EndpointMode) Option
```

- **Parâmetros:** `mode EndpointMode`
- **Retornos:** `Option`

WithEndpointMode escolhe entre a API nativa de sessoes (ModeSession) e
o endpoint compativel com OpenAI (ModeOpenAI).

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient injeta um *http.Client customizado.

```go
func WithName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithName define o nome reportado por Name().

```go
func WithOpenAICompatible(enabled bool) Option
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `Option`

WithOpenAICompatible ativa ou desativa o modo compativel com /v1/chat/completions.

```go
func WithSessionID(sessionID string) Option
```

- **Parâmetros:** `sessionID string`
- **Retornos:** `Option`

WithSessionID fixa um identificador de sessao existente no modo ModeSession,
evitando a criacao de uma nova sessao via POST /session a cada chamada.

