# Módulo `cli` (`github.com/promovaweb/go-sdk/runtime/cli`)

O módulo `cli` fornece uma fundação declarativa para construir binários de linha de comando em Go: você declara uma única árvore `*cli.Command` e obtém automaticamente:

- Árvore `*cobra.Command` via `BuildCobraTree`
- Parser determinístico (`Parse`) com suporte a `--key value`, `--key=value`, valores opcionais (`--skill [topic]`), opções globais em qualquer posição e `--` para encerrar opções (agrupamento de flags curtas como `-abc` é rejeitado intencionalmente)
- Renderização de `--help` (`RenderHelp`, `RenderHelpFor`)
- Especificação OpenCLI 0.1 em JSON (`--opencli`, `GenerateOpenCLI`)
- Scripts de autocompletar standalone para Bash, Zsh e Fish (`GenerateCompletion`)
- Envelope JSON estável para saída e erros (`--json`, `PrintJSON`, `PrintErrorJSON`)
- Códigos de saída semânticos fixos (`ExitCode`) e erros tipados (`*Error`)
- Leitura segura de segredos e confirmações (`ReadSecret`, `Confirm`)
- Documentação embutida para agentes de IA (`--skill`, subpacote `cli/skill`)

## Instalação

```bash
go get github.com/promovaweb/go-sdk/cli@latest
```

## Exemplo completo de integração

```go
package main

import (
	"embed"
	"os"

	"github.com/promovaweb/go-sdk/runtime/cli"
	"github.com/promovaweb/go-sdk/runtime/cli/skill"
)

//go:embed docs/*.md
var docsFS embed.FS

func main() {
	cli.SetManifest(cli.Manifest{
		Bin:         "minhacli",
		Title:       "Minha CLI",
		Version:     "0.6.1",
		Description: "CLI declarativa construída com go-sdk/cli.",
		License:     "MIT",
	})
	skill.SetEmbeddedDocs(docsFS)

	root := &cli.Command{
		Name:        "minhacli",
		Description: "Comando raiz.",
		Subcommands: []*cli.Command{
			{
				Name:        "ping",
				Description: "Verifica disponibilidade.",
				Run: func(ctx *cli.Context) (cli.Result, error) {
					return cli.Result{
						Data: map[string]any{"pong": true},
						Text: cli.Color.OK("pong"),
						Code: cli.ExitSuccess,
					}, nil
				},
			},
		},
	}

	code := cli.Run(root, os.Args[1:], cli.RunOptions{
		IO:    cli.DefaultIO(),
		Skill: skill.SkillText,
	})
	os.Exit(int(code))
}
```

## Códigos de saída (`ExitCode`)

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
| `10` | `ExitServer` | `SERVER` | Servidor web falhou ao iniciar. |
| `11` | `ExitAuth` | `AUTH` | Autenticação ou autorização falhou. |
| `130` | `ExitInterrupted` | `INTERRUPTED` | Entrada cancelada ou processo interrompido. |

## Referência completa de tipos exportados

| Tipo | Campos / Definição | Descrição |
| --- | --- | --- |
| `ArgumentDefinition` | `Name string`, `Description string`, `Required bool`, `Variadic bool`, `Values []string` | Definição de argumento posicional. |
| `OptionArgument` | `Name string`, `Values []string`, `Optional bool` | Definição de valor de opção. |
| `OptionDefinition` | `Name string`, `Aliases []string`, `Description string`, `Argument *OptionArgument`, `Recursive bool`, `Default any`, `Hidden bool` | Definição de opção CLI. |
| `Options` | `map[string]any` | Opções parseadas por nome longo sem hifens. |
| `Context` | `Args []string`, `Options Options`, `JSON bool`, `Path []string`, `Stdout func(string)`, `Stderr func(string)`, `Stdin *os.File`, `StderrRaw io.Writer`, `Interactive bool` | Contexto de execução do comando. |
| `Result` | `Data any`, `Text string`, `TextFunc func() string`, `Code ExitCode`, `SuppressOutput bool` | Resultado retornado pelo comando. |
| `Command` | `Name string`, `Aliases []string`, `Description string`, `LongDescription string`, `Arguments []ArgumentDefinition`, `Options []OptionDefinition`, `Subcommands []*Command`, `Examples []string`, `ExitCodes []ExitCode`, `Interactive bool`, `Hidden bool`, `Run func(ctx *Context) (Result, error)` | Nó da árvore declarativa de comandos. |
| `Parsed` | `Command *Command`, `Path []string`, `Args []string`, `Options Options` | Saída de `Parse`. |
| `IO` | `Stdin *os.File`, `Stdout io.Writer`, `Stderr io.Writer` | Streams de entrada/saída. |
| `SkillProvider` | `func(root *Command, topic string) (string, error)` | Função provedora de `--skill`. |
| `RunOptions` | `Manifest *Manifest`, `IO IO`, `Skill SkillProvider`, `PrefersJSON func() bool` | Configuração de `Run`. |
| `Link` | `Label string`, `URL string` | Link externo (`https://`) no manifesto. |
| `Manifest` | `Stack string`, `Bin string`, `Title string`, `Version string`, `Description string`, `Author string`, `Site string`, `Repository string`, `License string`, `StarterKit string`, `Links []Link`, `EnvPrefix string` | Identidade estática do binário. |
| `ExitCode` | `int` | Código de saída do processo. |
| `ExitCodeDescription` | `Code ExitCode`, `Name string`, `Description string` | Metadados de um `ExitCode`. |
| `Error` | `Code ExitCode`, `Message string`, `Details map[string]any` | Erro de domínio com exit code. |
| `ErrorJSON` | `Code ExitCode`, `Name string`, `Message string`, `Details map[string]any` | Payload de erro em `--json`. |
| `CompletionShell` | `string` (`ShellBash`, `ShellZsh`, `ShellFish`) | Shell alvo para autocompletar. |
| `OpenCLIArity` | `Minimum int`, `Maximum *int` | Aridade de argumento OpenCLI 0.1. |
| `OpenCLIArgument` | `Name string`, `Description string`, `Required bool`, `Arity *OpenCLIArity`, `AcceptedValues []string` | Argumento OpenCLI 0.1. |
| `OpenCLIMetadata` | `Name string`, `Value any` | Extensão de metadados OpenCLI 0.1. |
| `OpenCLIOption` | `Name string`, `Aliases []string`, `Description string`, `Required bool`, `Recursive bool`, `Arguments []OpenCLIArgument`, `Metadata []OpenCLIMetadata` | Opção OpenCLI 0.1. |
| `OpenCLIExitCode` | `Code ExitCode`, `Description string` | Exit code OpenCLI 0.1. |
| `OpenCLICommand` | `Name string`, `Aliases []string`, `Description string`, `Arguments []OpenCLIArgument`, `Options []OpenCLIOption`, `Commands []OpenCLICommand`, `ExitCodes []OpenCLIExitCode`, `Examples []string`, `Interactive bool`, `Hidden bool` | Comando OpenCLI 0.1. |
| `OpenCLIContact` | `Name string`, `URL string` | Contato OpenCLI 0.1. |
| `OpenCLILicense` | `Name string` | Licença OpenCLI 0.1. |
| `OpenCLIInfo` | `Title string`, `Version string`, `Summary string`, `Description string`, `Contact *OpenCLIContact`, `License *OpenCLILicense` | Cabeçalho `info` OpenCLI 0.1. |
| `OpenCLIConventions` | `GroupOptions bool`, `OptionSeparator string` | Convenções OpenCLI 0.1. |
| `OpenCLIDocument` | `Schema string`, `OpenCLI string`, `Info OpenCLIInfo`, `Conventions OpenCLIConventions`, `Command OpenCLICommand` | Documento raiz OpenCLI 0.1. |

## Referência completa de funções e métodos exportados

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `Run` | `func Run(root *Command, argv []string, opts RunOptions) ExitCode` | Executa a CLI com `RunOptions` e retorna `ExitCode`. |
| `RunCLI` | `func RunCLI(root *Command, argv []string, skillFn SkillProvider) ExitCode` | Executa a CLI usando `DefaultIO()`. |
| `RunCLIWithIO` | `func RunCLIWithIO(root *Command, argv []string, skillFn SkillProvider, streams IO) ExitCode` | Executa a CLI com streams explícitos. |
| `DefaultIO` | `func DefaultIO() IO` | Streams padrão do processo. |
| `Parse` | `func Parse(root *Command, argv []string) (Parsed, error)` | Faz parsing e validação de `argv`. |
| `BuildCobraTree` | `func BuildCobraTree(root *Command) *cobra.Command` | Constrói árvore Cobra a partir do registro. |
| `GlobalOptions` | `func GlobalOptions() []OptionDefinition` | Retorna as opções globais. |
| `FindSubcommand` | `func FindSubcommand(parent *Command, name string) *Command` | Localiza subcomando por nome ou alias. |
| `OptionKey` | `func OptionKey(name string) string` | Normaliza nome de opção removendo hifens. |
| `(Options).Bool` | `func (o Options) Bool(key string) bool` | Lê flag booleana. |
| `(Options).String` | `func (o Options) String(key string) string` | Lê opção textual. |
| `(Options).Has` | `func (o Options) Has(key string) bool` | Verifica presença da opção. |
| `(Result).RenderText` | `func (r Result) RenderText() string` | Renderiza texto final do resultado. |
| `SetManifest` / `GetManifest` | `func SetManifest(m Manifest)` / `func GetManifest() Manifest` | Configura e lê o manifesto padrão. |
| `UsageLine` / `UsageLineFor` | `func UsageLine(path []string, command *Command) string` / `func UsageLineFor(m Manifest, path []string, command *Command) string` | Monta linha `Usage`. |
| `RenderHelp` / `RenderHelpFor` | `func RenderHelp(root *Command, path []string, command *Command) string` / `func RenderHelpFor(m Manifest, root *Command, path []string, command *Command) string` | Renderiza `--help`. |
| `ExitCodeTable` | `func ExitCodeTable(filter []ExitCode) string` | Formata tabela de exit codes. |
| `ExitCodeDescriptions` | `func ExitCodeDescriptions() []ExitCodeDescription` | Lista todos os exit codes documentados. |
| `ExitCodeName` | `func ExitCodeName(code ExitCode) string` | Nome simbólico do exit code. |
| `GenerateOpenCLI` / `GenerateOpenCLIFor` | `func GenerateOpenCLI(root *Command) OpenCLIDocument` / `func GenerateOpenCLIFor(m Manifest, root *Command) OpenCLIDocument` | Gera documento OpenCLI 0.1. |
| `CompletionShells` | `func CompletionShells() []string` | Lista shells suportados (`bash`, `zsh`, `fish`). |
| `GenerateCompletion` | `func GenerateCompletion(root *Command, shell CompletionShell) string` | Gera script de completion. |
| `NewError`, `ErrUsage`, `ErrConfig`, `ErrCredentials`, `ErrNetwork`, `ErrNotFound`, `ErrPermission`, `ErrNoTTY`, `ErrMCP`, `ErrServer`, `ErrAuth`, `ErrInterrupted` | Construtores de `*Error` | Criam erros tipados com `ExitCode` correspondente. |
| `(*Error).Error` / `(*Error).ToJSON` | `func (e *Error) Error() string` / `func (e *Error) ToJSON() ErrorJSON` | Mensagem e serialização JSON do erro. |
| `AsError` | `func AsError(err error) *Error` | Extrai `*Error`. |
| `ClassifyFSError` | `func ClassifyFSError(err error, fallback ExitCode, context string) *Error` | Classifica erros de filesystem. |
| `ForceColors`, `SetColorPreference`, `UseColors`, `Color`, `StripANSI` | Helpers ANSI | Controle e aplicação de cores no terminal. |
| `Table`, `Section`, `Blocks` | Helpers de layout textual | Formatação de tabelas e seções. |
| `MarshalJSONIndent`, `MarshalJSONCompact`, `PrintJSON`, `PrintErrorJSON` | Helpers JSON | Serialização sem escape HTML e envelopes `--json`. |
| `OnInterrupt`, `RunInterruptCleanups`, `IsTTY`, `ReadStdin`, `FirstLine`, `ReadSecret`, `Confirm` | Helpers de entrada/TTY | Leitura segura de segredos, confirmação e cleanup de SIGINT. |
| `skill.Topics`, `skill.SetEmbeddedDocs`, `skill.CommandReference`, `skill.CommandReferenceFor`, `skill.SkillText`, `skill.SkillTextFor` | Pacote `cli/skill` | Documentação embutida e referência Markdown gerada do registro. |
