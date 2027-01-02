# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/tools`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 15 tipo(s), 10 função(ões), 26 método(s), 0 constante(s), 6 variável(is)

## Pacote `tools`

```go
import "github.com/promovaweb/go-sdk/infra/tools"
```

Package tools fornece uma camada unificada, segura e 100% testavel offline
para executar ferramentas CLI de servidor Linux (whisper, soffice, pandoc,
gs, pdftotext, pdfinfo, cwebp e avifenc).

Todos os comandos sao executados diretamente via os/exec sem invocar shell
intermediario (sem sh -c), com suporte a timeout total, timeout de
inatividade (idle timeout), limite de bytes de saida e injecao de
CommandRunner para testes offline deterministicos.

### Variáveis e Erros

- `ErrBinaryNotFound`: ErrBinaryNotFound indica que o binario externo nao foi encontrado no PATH.
- `ErrIdleTimeout`: ErrIdleTimeout indica que o processo ficou sem emitir saida acima do limite de inatividade.
- `ErrInvalidInput`: ErrInvalidInput indica que os parametros fornecidos para execucao sao invalidos.
- `ErrOutputLimitExceeded`: ErrOutputLimitExceeded indica que a saida do processo excedeu MaxOutputBytes.
- `ErrTimeout`: ErrTimeout indica que a execucao excedeu o tempo limite total configurado.
- `ErrToolNotRegistered`: ErrToolNotRegistered indica que a ferramenta solicitada nao esta registrada no Registry.

### Tipos

#### `type BinaryNotFoundError` (struct)

```go
type BinaryNotFoundError struct {
	Tool         string
	Binary       string
	InstallHints map[string]string
}
```

BinaryNotFoundError detalha um binario ausente junto com dicas de instalacao.

**Campos:**

- `Tool` (`string`)
- `Binary` (`string`)
- `InstallHints` (`map[string]string`)

**Métodos:**

```go
func (e *BinaryNotFoundError) Error() string
```

- **Retornos:** `string`

Error formata a mensagem incluindo o nome do binario e comandos de instalacao.

```go
func (e *BinaryNotFoundError) Unwrap() error
```

- **Retornos:** `error`

Unwrap permite usar errors.Is(err, ErrBinaryNotFound).

#### `type CheckStatus` (struct)

```go
type CheckStatus struct {
	Name         string
	Binary       string
	Path         string
	Version      string
	Available    bool
	InstallHints map[string]string
	Error        string
}
```

CheckStatus representa o resultado da verificacao de disponibilidade de uma ferramenta.

**Campos:**

- `Name` (`string`)
- `Binary` (`string`)
- `Path` (`string`)
- `Version` (`string`)
- `Available` (`bool`)
- `InstallHints` (`map[string]string`)
- `Error` (`string`)

#### `type CommandRunner` (interface)

```go
type CommandRunner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, req RunRequest) (RunResult, error)
}
```

CommandRunner abstrai a localizacao e execucao de binarios externos.

**Métodos da interface:**

- `LookPath` (`func(file string) (string, error)`)
- `Run` (`func(ctx context.Context, req RunRequest) (RunResult, error)`)

#### `type ExecRunner` (struct)

```go
type ExecRunner struct{}
```

ExecRunner executa comandos reais do sistema via os/exec, sempre sem sh -c.

**Construtores:**

```go
func NewExecRunner() *ExecRunner
```

- **Retornos:** `*ExecRunner`

NewExecRunner retorna um ExecRunner pronto para uso em producao.

**Métodos:**

```go
func (r *ExecRunner) LookPath(file string) (string, error)
```

- **Parâmetros:** `file string`
- **Retornos:** `string`, `error`

LookPath localiza o binario no PATH do sistema operacional.

```go
func (r *ExecRunner) Run(ctx context.Context, req RunRequest) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req RunRequest`
- **Retornos:** `RunResult`, `error`

Run executa req diretamente via exec.CommandContext sem invocar shell.

#### `type FakeRunner` (struct)

```go
type FakeRunner struct {
	mu      sync.RWMutex
	paths   map[string]string
	results map[string]fakeResponse
	handler func(ctx context.Context, req RunRequest) (RunResult, error)
	calls   []RunRequest
}
```

FakeRunner e uma implementacao thread-safe de CommandRunner para testes 100% offline.

**Construtores:**

```go
func NewFakeRunner() *FakeRunner
```

- **Retornos:** `*FakeRunner`

NewFakeRunner cria um FakeRunner vazio e pronto para configuracao em testes.

**Métodos:**

```go
func (f *FakeRunner) Calls() []RunRequest
```

- **Retornos:** `[]RunRequest`

Calls retorna uma copia das requisicoes registradas pelo FakeRunner.

```go
func (f *FakeRunner) LookPath(file string) (string, error)
```

- **Parâmetros:** `file string`
- **Retornos:** `string`, `error`

LookPath consulta o mapa interno de binarios disponiveis.

```go
func (f *FakeRunner) RemovePath(binary string)
```

- **Parâmetros:** `binary string`

RemovePath remove um binario do mapa de caminhos disponiveis.

```go
func (f *FakeRunner) Reset()
```

Reset limpa o historico de chamadas registradas.

```go
func (f *FakeRunner) Run(ctx context.Context, req RunRequest) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req RunRequest`
- **Retornos:** `RunResult`, `error`

Run registra a chamada e retorna a resposta configurada de forma thread-safe.

```go
func (f *FakeRunner) SetHandler(fn func(ctx context.Context, req RunRequest) (RunResult, error))
```

- **Parâmetros:** `fn func(ctx context.Context, req RunRequest) (RunResult, error)`

SetHandler define um callback customizado para responder chamadas de Run.

```go
func (f *FakeRunner) SetPath(binary, path string)
```

- **Parâmetros:** `binary string`, `path string`

SetPath registra um binario como disponivel no caminho informado.

```go
func (f *FakeRunner) SetResult(binary string, res RunResult, err error)
```

- **Parâmetros:** `binary string`, `res RunResult`, `err error`

SetResult define o resultado e erro padrao retornados para um binario.

#### `type GhostscriptTool` (struct)

```go
type GhostscriptTool struct {
	runner CommandRunner
}
```

GhostscriptTool encapsula compressao e mesclagem de PDFs via gs.

**Construtores:**

```go
func NewGhostscriptTool(runner CommandRunner) *GhostscriptTool
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*GhostscriptTool`

NewGhostscriptTool cria um wrapper para o binario gs.

**Métodos:**

```go
func (g *GhostscriptTool) CompressPDF(ctx context.Context, inputPath, outputPath, quality string) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `inputPath string`, `outputPath string`, `quality string`
- **Retornos:** `RunResult`, `error`

CompressPDF comprime inputPath para outputPath usando quality (screen, ebook, printer ou prepress).

```go
func (g *GhostscriptTool) MergePDFs(ctx context.Context, inputs []string, outputPath string) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `inputs []string`, `outputPath string`
- **Retornos:** `RunResult`, `error`

MergePDFs mescla dois ou mais PDFs em outputPath.

#### `type ImageOptTool` (struct)

```go
type ImageOptTool struct {
	runner CommandRunner
}
```

ImageOptTool encapsula conversao de imagens para WebP e AVIF via cwebp e avifenc.

**Construtores:**

```go
func NewImageOptTool(runner CommandRunner) *ImageOptTool
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*ImageOptTool`

NewImageOptTool cria um wrapper para cwebp e avifenc.

**Métodos:**

```go
func (i *ImageOptTool) ToAVIF(ctx context.Context, inputPath, outputPath string, quality int) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `inputPath string`, `outputPath string`, `quality int`
- **Retornos:** `RunResult`, `error`

ToAVIF converte inputPath para AVIF em outputPath com qualidade entre 1 e 100 (0 usa 60).

```go
func (i *ImageOptTool) ToWebP(ctx context.Context, inputPath, outputPath string, quality int) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `inputPath string`, `outputPath string`, `quality int`
- **Retornos:** `RunResult`, `error`

ToWebP converte inputPath para WebP em outputPath com qualidade entre 1 e 100 (0 usa 80).

#### `type LibreOfficeTool` (struct)

```go
type LibreOfficeTool struct {
	runner CommandRunner
}
```

LibreOfficeTool encapsula conversoes headless via soffice.

**Construtores:**

```go
func NewLibreOfficeTool(runner CommandRunner) *LibreOfficeTool
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*LibreOfficeTool`

NewLibreOfficeTool cria um wrapper para o binario soffice.

**Métodos:**

```go
func (l *LibreOfficeTool) ConvertTo(ctx context.Context, inputPath, targetFormat, outDir string) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `inputPath string`, `targetFormat string`, `outDir string`
- **Retornos:** `RunResult`, `error`

ConvertTo converte inputPath para pdf, docx ou xlsx gravando o resultado em outDir.

#### `type PandocTool` (struct)

```go
type PandocTool struct {
	runner CommandRunner
}
```

PandocTool encapsula conversoes de documentos via pandoc.

**Construtores:**

```go
func NewPandocTool(runner CommandRunner) *PandocTool
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*PandocTool`

NewPandocTool cria um wrapper para o binario pandoc.

**Métodos:**

```go
func (p *PandocTool) Convert(ctx context.Context, inputPath, fromFormat, toFormat, outputPath string) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `inputPath string`, `fromFormat string`, `toFormat string`, `outputPath string`
- **Retornos:** `RunResult`, `error`

Convert converte inputPath de fromFormat (opcional) para toFormat gravando em outputPath.

#### `type PopplerTool` (struct)

```go
type PopplerTool struct {
	runner CommandRunner
}
```

PopplerTool encapsula extracao de texto e metadados de PDFs via pdftotext e pdfinfo.

**Construtores:**

```go
func NewPopplerTool(runner CommandRunner) *PopplerTool
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*PopplerTool`

NewPopplerTool cria um wrapper para os binarios pdftotext e pdfinfo.

**Métodos:**

```go
func (p *PopplerTool) ExtractText(ctx context.Context, pdfPath string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `pdfPath string`
- **Retornos:** `string`, `error`

ExtractText extrai o texto completo de pdfPath usando pdftotext.

```go
func (p *PopplerTool) Info(ctx context.Context, pdfPath string) (map[string]string, error)
```

- **Parâmetros:** `ctx context.Context`, `pdfPath string`
- **Retornos:** `map[string]string`, `error`

Info extrai os metadados chave/valor de pdfPath usando pdfinfo.

#### `type Registry` (struct)

```go
type Registry struct {
	mu    sync.RWMutex
	specs map[string]ToolSpec
}
```

Registry mantem o catalogo thread-safe de ferramentas CLI conhecidas.

**Construtores:**

```go
func DefaultRegistry() *Registry
```

- **Retornos:** `*Registry`

DefaultRegistry retorna um Registry pre-populado com as 8 ferramentas CLI padrao.

```go
func NewRegistry() *Registry
```

- **Retornos:** `*Registry`

NewRegistry cria um Registry vazio.

**Métodos:**

```go
func (r *Registry) Check(ctx context.Context, runner CommandRunner, name string) (CheckStatus, error)
```

- **Parâmetros:** `ctx context.Context`, `runner CommandRunner`, `name string`
- **Retornos:** `CheckStatus`, `error`

Check verifica se a ferramenta esta disponivel no servidor e tenta obter sua versao.

```go
func (r *Registry) CheckAll(ctx context.Context, runner CommandRunner) []CheckStatus
```

- **Parâmetros:** `ctx context.Context`, `runner CommandRunner`
- **Retornos:** `[]CheckStatus`

CheckAll verifica todas as ferramentas registradas em ordem alfabetica.

```go
func (r *Registry) Get(name string) (ToolSpec, error)
```

- **Parâmetros:** `name string`
- **Retornos:** `ToolSpec`, `error`

Get retorna a especificacao registrada pelo nome.

```go
func (r *Registry) List() []ToolSpec
```

- **Retornos:** `[]ToolSpec`

List retorna todas as ferramentas registradas ordenadas por nome.

```go
func (r *Registry) Register(spec ToolSpec) error
```

- **Parâmetros:** `spec ToolSpec`
- **Retornos:** `error`

Register adiciona ou atualiza uma especificacao de ferramenta no Registry.

#### `type RunRequest` (struct)

```go
type RunRequest struct {
	Binary         string
	Args           []string
	WorkDir        string
	Env            []string
	Stdin          io.Reader
	Timeout        time.Duration
	IdleTimeout    time.Duration
	MaxOutputBytes int64
}
```

RunRequest descreve uma invocacao segura de binario externo sem shell.

**Campos:**

- `Binary` (`string`)
- `Args` (`[]string`)
- `WorkDir` (`string`)
- `Env` (`[]string`)
- `Stdin` (`io.Reader`)
- `Timeout` (`time.Duration`)
- `IdleTimeout` (`time.Duration`)
- `MaxOutputBytes` (`int64`)

#### `type RunResult` (struct)

```go
type RunResult struct {
	ExitCode  int
	Stdout    []byte
	Stderr    []byte
	Duration  time.Duration
	Truncated bool
}
```

RunResult contem o resultado da execucao de um comando.

**Campos:**

- `ExitCode` (`int`)
- `Stdout` (`[]byte`)
- `Stderr` (`[]byte`)
- `Duration` (`time.Duration`)
- `Truncated` (`bool`)

#### `type ToolSpec` (struct)

```go
type ToolSpec struct {
	Name         string
	Binary       string
	Description  string
	VersionArgs  []string
	InstallHints map[string]string
}
```

ToolSpec descreve uma ferramenta CLI suportada e como instala-la.

**Campos:**

- `Name` (`string`)
- `Binary` (`string`)
- `Description` (`string`)
- `VersionArgs` (`[]string`)
- `InstallHints` (`map[string]string`)

#### `type WhisperTool` (struct)

```go
type WhisperTool struct {
	runner CommandRunner
}
```

WhisperTool encapsula a transcricao de audio via binario whisper.

**Construtores:**

```go
func NewWhisperTool(runner CommandRunner) *WhisperTool
```

- **Parâmetros:** `runner CommandRunner`
- **Retornos:** `*WhisperTool`

NewWhisperTool cria um wrapper para o binario whisper.

**Métodos:**

```go
func (w *WhisperTool) Transcribe(ctx context.Context, inputPath, model, language, outputFormat string) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `inputPath string`, `model string`, `language string`, `outputFormat string`
- **Retornos:** `RunResult`, `error`

Transcribe transcreve inputPath para txt, srt ou json usando o modelo e idioma informados.

