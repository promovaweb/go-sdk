# `github.com/promovaweb/go-sdk/cli`

Pacote Go para construção de CLIs declarativas com registro único de comandos, parser determinístico, árvore Cobra, renderização de `--help`, geração de especificação OpenCLI 0.1 (`--opencli`), autocompletar standalone para Bash/Zsh/Fish, documentação embutida (`--skill`), helpers de entrada de terminal (`ReadSecret`, `Confirm`), formatação ANSI/JSON e códigos de saída semânticos fixos.

Inclui também o subpacote `github.com/promovaweb/go-sdk/cli/skill` para servir documentação embutida e gerar referência Markdown a partir do registro de comandos.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/cli@latest
```

Requer Go `1.27+`.

## Exemplo completo

```go
package main

import (
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/cli"
	"github.com/promovaweb/go-sdk/cli/skill"
)

func main() {
	cli.SetManifest(cli.Manifest{
		Bin:         "acme",
		Title:       "Acme CLI",
		Version:     "1.0.0",
		Description: "Ferramenta de linha de comando da Acme.",
		Author:      "Promovaweb",
		Site:        "https://promovaweb.com",
		License:     "MIT",
	})

	root := &cli.Command{
		Name:        "acme",
		Description: "CLI de exemplo construída com go-sdk/cli.",
		Subcommands: []*cli.Command{
			{
				Name:        "greet",
				Aliases:     []string{"hi"},
				Description: "Cumprimenta um usuário.",
				Arguments: []cli.ArgumentDefinition{
					{
						Name:        "name",
						Description: "Nome da pessoa.",
						Required:    true,
					},
				},
				Options: []cli.OptionDefinition{
					{
						Name:        "--loud",
						Aliases:     []string{"-l"},
						Description: "Imprime a saudação em maiúsculas.",
					},
				},
				Examples: []string{
					"acme greet Maria",
					"acme greet Maria --loud --json",
				},
				ExitCodes: []cli.ExitCode{cli.ExitUsage},
				Run: func(ctx *cli.Context) (cli.Result, error) {
					msg := fmt.Sprintf("Olá, %s!", ctx.Args[0])
					if ctx.Options.Bool("loud") {
						msg = fmt.Sprintf("OLÁ, %s!", ctx.Args[0])
					}
					return cli.Result{
						Data: map[string]any{"message": msg},
						Text: cli.Color.OK(msg),
						Code: cli.ExitSuccess,
					}, nil
				},
			},
			{
				Name:        "completion",
				Description: "Gera script de autocompletar para bash, zsh ou fish.",
				Arguments: []cli.ArgumentDefinition{
					{
						Name:        "shell",
						Description: "Shell de destino.",
						Required:    true,
						Values:      cli.CompletionShells(),
					},
				},
				Run: func(ctx *cli.Context) (cli.Result, error) {
					script := cli.GenerateCompletion(nil, cli.CompletionShell(ctx.Args[0]))
					return cli.Result{
						Data: map[string]any{"shell": ctx.Args[0], "script": script},
						Text: script,
						Code: cli.ExitSuccess,
					}, nil
				},
			},
		},
	}

	// Em produção, passe o próprio root para GenerateCompletion no subcomando completion.
	code := cli.RunCLI(root, os.Args[1:], skill.SkillText)
	os.Exit(int(code))
}
```

## Opções globais

Todas as opções retornadas por `GlobalOptions()` são aceitas antes ou depois de qualquer subcomando (antes de `--`):

| Opção | Alias | Argumento | Descrição |
| --- | --- | --- | --- |
| `--help` | `-h` | — | Exibe ajuda do comando atual e retorna código `0`. |
| `--version` | `-V` | — | Imprime a versão do binário e retorna código `0`. |
| `--json` | — | — | Emite saída JSON no envelope `{ "ok": true, "command": "...", "data": ... }` ou `{ "ok": false, "command": "...", "error": ... }`. |
| `--skill` | — | `[topic]` (opcional: `cli`, `tui`, `mcp`, `web`, `config`, `exit-codes`, `reference`) | Imprime documentação embutida para agentes de IA (completa ou de um tópico). |
| `--opencli` | — | — | Imprime a descrição OpenCLI 0.1 (JSON) de toda a árvore de comandos. |
| `--no-color` | — | — | Desativa cores ANSI na saída de texto (equivalente a `NO_COLOR=1`). |

## Exit codes

Códigos de saída semânticos fixos definidos em `exitcodes.go` (tipo `ExitCode`):

| Código | Constante | Nome | Descrição |
| ---: | --- | --- | --- |
| `0` | `ExitSuccess` | `SUCCESS` | Operação concluída. |
| `1` | `ExitGenericError` | `GENERIC_ERROR` | Falha inesperada sem classificação específica. |
| `2` | `ExitUsage` | `USAGE` | Argumentos, opções ou subcomando inválidos. |
| `3` | `ExitConfig` | `CONFIG` | Configuração ausente, inválida ou chave desconhecida. |
| `4` | `ExitCredentials` | `CREDENTIALS` | Credenciais ilegíveis, chave mestra ausente ou credencial não encontrada. |
| `5` | `ExitNetworkOrAPI` | `NETWORK_OR_API` | Falha de rede ou resposta inesperada da API. |
| `6` | `ExitNotFound` | `NOT_FOUND` | Recurso solicitado não existe. |
| `7` | `ExitPermission` | `PERMISSION` | Permissão negada no sistema de arquivos. |
| `8` | `ExitNoTTY` | `NO_TTY` | Terminal interativo (TTY) obrigatório. |
| `9` | `ExitMCP` | `MCP` | Servidor MCP falhou ao iniciar ou perdeu o transporte stdio. |
| `10` | `ExitServer` | `SERVER` | Servidor web falhou ao iniciar (porta em uso, host ou URL pública inválida). |
| `11` | `ExitAuth` | `AUTH` | Autenticação ou autorização falhou. |
| `130` | `ExitInterrupted` | `INTERRUPTED` | Entrada cancelada ou processo interrompido. |

## Tipos exportados (`package cli`)

### Registro, parser e execução

| Tipo | Campos / Definição | Descrição |
| --- | --- | --- |
| `ArgumentDefinition` | `Name string`, `Description string`, `Required bool`, `Variadic bool`, `Values []string` | Define um argumento posicional de comando. |
| `OptionArgument` | `Name string`, `Values []string`, `Optional bool` | Define o valor aceito por uma opção nomeada. |
| `OptionDefinition` | `Name string`, `Aliases []string`, `Description string`, `Argument *OptionArgument`, `Recursive bool`, `Default any`, `Hidden bool` | Define uma opção de linha de comando (`--flag` ou `--key value`). |
| `Options` | `map[string]any` | Mapa de nomes longos de opções (sem hifens) para valores parseados (`bool` ou `string`). |
| `Context` | `Args []string`, `Options Options`, `JSON bool`, `Path []string`, `Stdout func(string)`, `Stderr func(string)`, `Stdin *os.File`, `StderrRaw io.Writer`, `Interactive bool` | Contexto entregue à função `Run` de um comando. |
| `Result` | `Data any`, `Text string`, `TextFunc func() string`, `Code ExitCode`, `SuppressOutput bool` | Resultado padrão retornado pela execução de um comando. |
| `Command` | `Name string`, `Aliases []string`, `Description string`, `LongDescription string`, `Arguments []ArgumentDefinition`, `Options []OptionDefinition`, `Subcommands []*Command`, `Examples []string`, `ExitCodes []ExitCode`, `Interactive bool`, `Hidden bool`, `Run func(ctx *Context) (Result, error)` | Define um comando ou subcomando no registro declarativo. |
| `Parsed` | `Command *Command`, `Path []string`, `Args []string`, `Options Options` | Resultado do parsing de `argv` contra a árvore de comandos. |
| `IO` | `Stdin *os.File`, `Stdout io.Writer`, `Stderr io.Writer` | Conjunto de streams usados por `Run` e `RunCLIWithIO`. |
| `SkillProvider` | `func(root *Command, topic string) (string, error)` | Provedor de texto de documentação para `--skill [topic]`. |
| `RunOptions` | `Manifest *Manifest`, `IO IO`, `Skill SkillProvider`, `PrefersJSON func() bool` | Opções de configuração para uma execução via `Run`. |

### Manifesto, erros, exit codes e completion

| Tipo | Campos / Definição | Descrição |
| --- | --- | --- |
| `Link` | `Label string`, `URL string` | Link externo associado ao binário (somente `https://` é mantido). |
| `Manifest` | `Stack string`, `Bin string`, `Title string`, `Version string`, `Description string`, `Author string`, `Site string`, `Repository string`, `License string`, `StarterKit string`, `Links []Link`, `EnvPrefix string` | Metadados estáticos de identidade do executável. |
| `ExitCode` | `int` | Código de saída semântico do processo. |
| `ExitCodeDescription` | `Code ExitCode`, `Name string`, `Description string` | Descrição estruturada de um código de saída. |
| `Error` | `Code ExitCode`, `Message string`, `Details map[string]any` | Erro de domínio com código de saída e detalhes opcionais. |
| `ErrorJSON` | `Code ExitCode`, `Name string`, `Message string`, `Details map[string]any` | Representação JSON estável de `*Error` no envelope `--json`. |
| `CompletionShell` | `string` (`ShellBash = "bash"`, `ShellZsh = "zsh"`, `ShellFish = "fish"`) | Shell suportado para geração de script de autocompletar. |

### OpenCLI 0.1

| Tipo | Campos / Definição | Descrição |
| --- | --- | --- |
| `OpenCLIArity` | `Minimum int`, `Maximum *int` | Aridade mínima e máxima opcional de um argumento. |
| `OpenCLIArgument` | `Name string`, `Description string`, `Required bool`, `Arity *OpenCLIArity`, `AcceptedValues []string` | Argumento posicional ou de opção no formato OpenCLI 0.1. |
| `OpenCLIMetadata` | `Name string`, `Value any` | Entrada de extensão de metadados (ex.: `x-default`). |
| `OpenCLIOption` | `Name string`, `Aliases []string`, `Description string`, `Required bool`, `Recursive bool`, `Arguments []OpenCLIArgument`, `Metadata []OpenCLIMetadata` | Opção CLI no formato OpenCLI 0.1. |
| `OpenCLIExitCode` | `Code ExitCode`, `Description string` | Par código/descrição de saída em OpenCLI 0.1. |
| `OpenCLICommand` | `Name string`, `Aliases []string`, `Description string`, `Arguments []OpenCLIArgument`, `Options []OpenCLIOption`, `Commands []OpenCLICommand`, `ExitCodes []OpenCLIExitCode`, `Examples []string`, `Interactive bool`, `Hidden bool` | Nó de comando no documento OpenCLI 0.1. |
| `OpenCLIContact` | `Name string`, `URL string` | Contato do mantenedor no documento OpenCLI 0.1. |
| `OpenCLILicense` | `Name string` | Licença do projeto no documento OpenCLI 0.1. |
| `OpenCLIInfo` | `Title string`, `Version string`, `Summary string`, `Description string`, `Contact *OpenCLIContact`, `License *OpenCLILicense` | Metadados de topo do documento OpenCLI 0.1. |
| `OpenCLIConventions` | `GroupOptions bool`, `OptionSeparator string` | Convenções de parsing de opções em OpenCLI 0.1. |
| `OpenCLIDocument` | `Schema string`, `OpenCLI string`, `Info OpenCLIInfo`, `Conventions OpenCLIConventions`, `Command OpenCLICommand` | Documento raiz OpenCLI 0.1 JSON. |

## Funções, métodos e variáveis exportadas (`package cli`)

### Execução e parsing

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `Run` | `func Run(root *Command, argv []string, opts RunOptions) ExitCode` | Executa a CLI com opções explícitas, monta árvore Cobra, processa opções globais e formata saída texto/JSON sem chamar `os.Exit`. |
| `RunCLI` | `func RunCLI(root *Command, argv []string, skillFn SkillProvider) ExitCode` | Atalho para `Run` usando `DefaultIO()`. |
| `RunCLIWithIO` | `func RunCLIWithIO(root *Command, argv []string, skillFn SkillProvider, streams IO) ExitCode` | Atalho para `Run` com streams `IO` explícitos (útil em testes). |
| `DefaultIO` | `func DefaultIO() IO` | Retorna `IO` apontando para `os.Stdin`, `os.Stdout` e `os.Stderr`. |
| `Parse` | `func Parse(root *Command, argv []string) (Parsed, error)` | Resolve `argv` contra a árvore de comandos, valida opções e argumentos posicionais. |
| `BuildCobraTree` | `func BuildCobraTree(root *Command) *cobra.Command` | Constrói árvore `*cobra.Command` espelhando `root` e subcomandos. |
| `GlobalOptions` | `func GlobalOptions() []OptionDefinition` | Retorna a lista de opções globais suportadas. |
| `FindSubcommand` | `func FindSubcommand(parent *Command, name string) *Command` | Busca subcomando direto por nome ou alias. |
| `OptionKey` | `func OptionKey(name string) string` | Remove hifens iniciais (`--` ou `-`) de um nome de opção. |
| `(Options).Bool` | `func (o Options) Bool(key string) bool` | Informa se uma opção booleana está `true`. |
| `(Options).String` | `func (o Options) String(key string) string` | Retorna valor `string` da opção ou `""`. |
| `(Options).Has` | `func (o Options) Has(key string) bool` | Informa se a opção foi passada explicitamente. |
| `(Result).RenderText` | `func (r Result) RenderText() string` | Retorna `r.TextFunc()` quando definido ou `r.Text`. |

### Manifesto, ajuda, OpenCLI e completion

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `SetManifest` | `func SetManifest(m Manifest)` | Define o manifesto padrão do binário (normalizado). |
| `GetManifest` | `func GetManifest() Manifest` | Retorna o manifesto padrão atual. |
| `UsageLine` | `func UsageLine(path []string, command *Command) string` | Monta a linha de uso com o manifesto padrão. |
| `UsageLineFor` | `func UsageLineFor(m Manifest, path []string, command *Command) string` | Monta a linha de uso com manifesto explícito. |
| `RenderHelp` | `func RenderHelp(root *Command, path []string, command *Command) string` | Renderiza ajuda completa usando o manifesto padrão. |
| `RenderHelpFor` | `func RenderHelpFor(m Manifest, root *Command, path []string, command *Command) string` | Renderiza ajuda completa usando manifesto explícito. |
| `ExitCodeTable` | `func ExitCodeTable(filter []ExitCode) string` | Renderiza tabela de exit codes (filtrada ou completa). |
| `ExitCodeDescriptions` | `func ExitCodeDescriptions() []ExitCodeDescription` | Retorna cópia das descrições de todos os exit codes. |
| `ExitCodeName` | `func ExitCodeName(code ExitCode) string` | Retorna o nome simbólico do exit code ou `"UNKNOWN"`. |
| `GenerateOpenCLI` | `func GenerateOpenCLI(root *Command) OpenCLIDocument` | Gera documento OpenCLI 0.1 usando o manifesto padrão. |
| `GenerateOpenCLIFor` | `func GenerateOpenCLIFor(m Manifest, root *Command) OpenCLIDocument` | Gera documento OpenCLI 0.1 usando manifesto explícito. |
| `CompletionShells` | `func CompletionShells() []string` | Retorna `["bash", "zsh", "fish"]`. |
| `GenerateCompletion` | `func GenerateCompletion(root *Command, shell CompletionShell) string` | Gera script standalone de autocompletar para Bash, Zsh ou Fish. |

### Erros

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `NewError` | `func NewError(code ExitCode, message string, details ...map[string]any) *Error` | Cria `*Error` com código e mapa opcional de detalhes. |
| `(*Error).Error` | `func (e *Error) Error() string` | Implementa a interface `error`. |
| `(*Error).ToJSON` | `func (e *Error) ToJSON() ErrorJSON` | Converte `*Error` para `ErrorJSON`. |
| `ErrUsage` | `func ErrUsage(message string, details ...map[string]any) *Error` | Cria erro `ExitUsage` (2). |
| `ErrConfig` | `func ErrConfig(message string, details ...map[string]any) *Error` | Cria erro `ExitConfig` (3). |
| `ErrCredentials` | `func ErrCredentials(message string, details ...map[string]any) *Error` | Cria erro `ExitCredentials` (4). |
| `ErrNetwork` | `func ErrNetwork(message string, details ...map[string]any) *Error` | Cria erro `ExitNetworkOrAPI` (5). |
| `ErrNotFound` | `func ErrNotFound(message string, details ...map[string]any) *Error` | Cria erro `ExitNotFound` (6). |
| `ErrPermission` | `func ErrPermission(message string, details ...map[string]any) *Error` | Cria erro `ExitPermission` (7). |
| `ErrNoTTY` | `func ErrNoTTY(message string) *Error` | Cria erro `ExitNoTTY` (8). |
| `ErrMCP` | `func ErrMCP(message string, details ...map[string]any) *Error` | Cria erro `ExitMCP` (9). |
| `ErrServer` | `func ErrServer(message string, details ...map[string]any) *Error` | Cria erro `ExitServer` (10). |
| `ErrAuth` | `func ErrAuth(message string, details ...map[string]any) *Error` | Cria erro `ExitAuth` (11). |
| `ErrInterrupted` | `func ErrInterrupted(message string) *Error` | Cria erro `ExitInterrupted` (130). |
| `AsError` | `func AsError(err error) *Error` | Extrai `*Error` de qualquer `error` (ou `nil`). |
| `ClassifyFSError` | `func ClassifyFSError(err error, fallback ExitCode, context string) *Error` | Converte erros de FS (`EACCES`/`EPERM` -> `ExitPermission`, `ENOENT` -> `ExitNotFound`, demais -> `fallback`). |

### Formatação, JSON e entrada de terminal

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `ForceColors` | `func ForceColors(enabled *bool)` | Força habilitação/desabilitação de cores ANSI (`nil` restaura automático). |
| `SetColorPreference` | `func SetColorPreference(fn func() (enabled bool, ok bool))` | Registra callback consultado após detecção de TTY. |
| `UseColors` | `func UseColors() bool` | Informa se a saída de texto deve emitir códigos ANSI. |
| `Color` | `var Color struct { Title, Strong, Dim, OK, Warn, Error, Code func(string) string }` | Funções semânticas de estilização ANSI. |
| `StripANSI` | `func StripANSI(text string) string` | Remove sequências de escape ANSI. |
| `Table` | `func Table(rows [][2]string, indent ...int) string` | Formata tabela chave/valor de duas colunas alinhada. |
| `Section` | `func Section(title string) string` | Renderiza título de seção. |
| `Blocks` | `func Blocks(parts ...string) string` | Junta blocos não vazios separados por linha em branco. |
| `MarshalJSONIndent` | `func MarshalJSONIndent(v any) (string, error)` | Serializa JSON indentado (2 espaços) sem escape HTML. |
| `MarshalJSONCompact` | `func MarshalJSONCompact(v any) string` | Serializa JSON compacto sem escape HTML. |
| `PrintJSON` | `func PrintJSON(w io.Writer, command string, data any)` | Escreve envelope JSON de sucesso em `w`. |
| `PrintErrorJSON` | `func PrintErrorJSON(w io.Writer, command string, err *Error)` | Escreve envelope JSON de erro em `w`. |
| `OnInterrupt` | `func OnInterrupt(fn func()) func()` | Registra cleanup para SIGINT e retorna função de desregistro. |
| `RunInterruptCleanups` | `func RunInterruptCleanups()` | Executa todos os cleanups de interrupção ativos. |
| `IsTTY` | `func IsTTY(f *os.File) bool` | Informa se `f` está conectado a um terminal interativo. |
| `ReadStdin` | `func ReadStdin(r io.Reader) (string, error)` | Lê todo o conteúdo de `r` como texto UTF-8. |
| `FirstLine` | `func FirstLine(text string) string` | Retorna a primeira linha de `text`, removendo `\r`/`\n`. |
| `ReadSecret` | `func ReadSecret(label string, stdin *os.File, stderr io.Writer) (string, error)` | Lê segredo sem eco em TTY ou da primeira linha de stdin. |
| `Confirm` | `func Confirm(question string, fallback bool, stdin *os.File, stderr io.Writer) bool` | Pergunta sim/não em TTY; fora de TTY retorna `fallback`. |

## Subpacote `github.com/promovaweb/go-sdk/cli/skill`

Serve documentação embutida (`--skill [topic]`) e gera a referência Markdown diretamente do registro `*cli.Command`.

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `Topics` | `var Topics = []string{"cli", "tui", "mcp", "web", "config", "exit-codes", "reference"}` | Lista de tópicos aceitos por `--skill <topic>`. |
| `SetEmbeddedDocs` | `func SetEmbeddedDocs(docsFS fs.FS)` | Registra um `fs.FS` (ex.: `embed.FS`) contendo os arquivos Markdown em `docs/`. |
| `CommandReference` | `func CommandReference(root *cli.Command) string` | Gera referência Markdown de comandos usando `cli.GetManifest()`. |
| `CommandReferenceFor` | `func CommandReferenceFor(m cli.Manifest, root *cli.Command) string` | Gera referência Markdown de comandos com manifesto explícito. |
| `SkillText` | `func SkillText(root *cli.Command, topic string) (string, error)` | Retorna a seção solicitada ou a documentação completa embutida (compatível com `cli.SkillProvider`). |
| `SkillTextFor` | `func SkillTextFor(m cli.Manifest, docsFS fs.FS, root *cli.Command, topic string) (string, error)` | Versão de `SkillText` com manifesto e `fs.FS` explícitos. |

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

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.
