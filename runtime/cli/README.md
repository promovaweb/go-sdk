# `github.com/promovaweb/go-sdk/runtime/cli`

Pacote Go para construção de CLIs declarativas com registro único de comandos, parser determinístico, árvore Cobra, renderização de `--help`, geração de especificação OpenCLI 0.1 (`--opencli`), autocompletar standalone para Bash/Zsh/Fish, documentação embutida (`--skill`), helpers de entrada de terminal (`ReadSecret`, `Confirm`), formatação ANSI/JSON e códigos de saída semânticos fixos.

Inclui também o subpacote `github.com/promovaweb/go-sdk/runtime/cli/skill` para servir documentação embutida e gerar referência Markdown a partir do registro de comandos.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/cli@latest
```

Requer Go `1.27+`.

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

## Exemplo completo

```go
package main

import (
	"fmt"
	"os"

	"github.com/promovaweb/go-sdk/runtime/cli"
	"github.com/promovaweb/go-sdk/runtime/cli/skill"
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

- `--help`, `-h` — Exibe ajuda do comando atual e retorna código `0`.
- `--version`, `-V` — Imprime a versão do binário e retorna código `0`.
- `--json` — Emite saída JSON no envelope `{ "ok": true, "command": "...", "data": ... }` ou `{ "ok": false, "command": "...", "error": ... }`.
- `--skill [topic]` — Imprime documentação embutida para agentes de IA (completa ou de um tópico). Argumento opcional: `cli`, `tui`, `mcp`, `web`, `config`, `exit-codes`, `reference`.
- `--opencli` — Imprime a descrição OpenCLI 0.1 (JSON) de toda a árvore de comandos.
- `--no-color` — Desativa cores ANSI na saída de texto (equivalente a `NO_COLOR=1`).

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

- **`ArgumentDefinition`** — Define um argumento posicional de comando.
  - Campos: `Name string`, `Description string`, `Required bool`, `Variadic bool`, `Values []string`
- **`OptionArgument`** — Define o valor aceito por uma opção nomeada.
  - Campos: `Name string`, `Values []string`, `Optional bool`
- **`OptionDefinition`** — Define uma opção de linha de comando (`--flag` ou `--key value`).
  - Campos: `Name string`, `Aliases []string`, `Description string`, `Argument *OptionArgument`, `Recursive bool`, `Default any`, `Hidden bool`
- **`Options`** (`map[string]any`) — Mapa de nomes longos de opções (sem hifens) para valores parseados (`bool` ou `string`).
- **`Context`** — Contexto entregue à função `Run` de um comando.
  - Campos: `Args []string`, `Options Options`, `JSON bool`, `Path []string`, `Stdout func(string)`, `Stderr func(string)`, `Stdin *os.File`, `StderrRaw io.Writer`, `Interactive bool`
- **`Result`** — Resultado padrão retornado pela execução de um comando.
  - Campos: `Data any`, `Text string`, `TextFunc func() string`, `Code ExitCode`, `SuppressOutput bool`
- **`Command`** — Define um comando ou subcomando no registro declarativo.
  - Campos: `Name string`, `Aliases []string`, `Description string`, `LongDescription string`, `Arguments []ArgumentDefinition`, `Options []OptionDefinition`, `Subcommands []*Command`, `Examples []string`, `ExitCodes []ExitCode`, `Interactive bool`, `Hidden bool`, `Run func(ctx *Context) (Result, error)`
- **`Parsed`** — Resultado do parsing de `argv` contra a árvore de comandos.
  - Campos: `Command *Command`, `Path []string`, `Args []string`, `Options Options`
- **`IO`** — Conjunto de streams usados por `Run` e `RunCLIWithIO`.
  - Campos: `Stdin *os.File`, `Stdout io.Writer`, `Stderr io.Writer`
- **`SkillProvider`** (`func(root *Command, topic string) (string, error)`) — Provedor de texto de documentação para `--skill [topic]`.
- **`RunOptions`** — Opções de configuração para uma execução via `Run`.
  - Campos: `Manifest *Manifest`, `IO IO`, `Skill SkillProvider`, `PrefersJSON func() bool`

### Manifesto, erros, exit codes e completion

- **`Link`** — Link externo associado ao binário (somente `https://` é mantido).
  - Campos: `Label string`, `URL string`
- **`Manifest`** — Metadados estáticos de identidade do executável.
  - Campos: `Stack string`, `Bin string`, `Title string`, `Version string`, `Description string`, `Author string`, `Site string`, `Repository string`, `License string`, `StarterKit string`, `Links []Link`, `EnvPrefix string`
- **`ExitCode`** (`int`) — Código de saída semântico do processo.
- **`ExitCodeDescription`** — Descrição estruturada de um código de saída.
  - Campos: `Code ExitCode`, `Name string`, `Description string`
- **`Error`** — Erro de domínio com código de saída e detalhes opcionais.
  - Campos: `Code ExitCode`, `Message string`, `Details map[string]any`
- **`ErrorJSON`** — Representação JSON estável de `*Error` no envelope `--json`.
  - Campos: `Code ExitCode`, `Name string`, `Message string`, `Details map[string]any`
- **`CompletionShell`** (`string`: `ShellBash = "bash"`, `ShellZsh = "zsh"`, `ShellFish = "fish"`) — Shell suportado para geração de script de autocompletar.

### OpenCLI 0.1

- **`OpenCLIArity`** — Aridade mínima e máxima opcional de um argumento.
  - Campos: `Minimum int`, `Maximum *int`
- **`OpenCLIArgument`** — Argumento posicional ou de opção no formato OpenCLI 0.1.
  - Campos: `Name string`, `Description string`, `Required bool`, `Arity *OpenCLIArity`, `AcceptedValues []string`
- **`OpenCLIMetadata`** — Entrada de extensão de metadados (ex.: `x-default`).
  - Campos: `Name string`, `Value any`
- **`OpenCLIOption`** — Opção CLI no formato OpenCLI 0.1.
  - Campos: `Name string`, `Aliases []string`, `Description string`, `Required bool`, `Recursive bool`, `Arguments []OpenCLIArgument`, `Metadata []OpenCLIMetadata`
- **`OpenCLIExitCode`** — Par código/descrição de saída em OpenCLI 0.1.
  - Campos: `Code ExitCode`, `Description string`
- **`OpenCLICommand`** — Nó de comando no documento OpenCLI 0.1.
  - Campos: `Name string`, `Aliases []string`, `Description string`, `Arguments []OpenCLIArgument`, `Options []OpenCLIOption`, `Commands []OpenCLICommand`, `ExitCodes []OpenCLIExitCode`, `Examples []string`, `Interactive bool`, `Hidden bool`
- **`OpenCLIContact`** — Contato do mantenedor no documento OpenCLI 0.1.
  - Campos: `Name string`, `URL string`
- **`OpenCLILicense`** — Licença do projeto no documento OpenCLI 0.1.
  - Campos: `Name string`
- **`OpenCLIInfo`** — Metadados de topo do documento OpenCLI 0.1.
  - Campos: `Title string`, `Version string`, `Summary string`, `Description string`, `Contact *OpenCLIContact`, `License *OpenCLILicense`
- **`OpenCLIConventions`** — Convenções de parsing de opções em OpenCLI 0.1.
  - Campos: `GroupOptions bool`, `OptionSeparator string`
- **`OpenCLIDocument`** — Documento raiz OpenCLI 0.1 JSON.
  - Campos: `Schema string`, `OpenCLI string`, `Info OpenCLIInfo`, `Conventions OpenCLIConventions`, `Command OpenCLICommand`

## Funções, métodos e variáveis exportadas (`package cli`)

### Execução e parsing

- `func Run(root *Command, argv []string, opts RunOptions) ExitCode` — Executa a CLI com opções explícitas, monta árvore Cobra, processa opções globais e formata saída texto/JSON sem chamar `os.Exit`.
- `func RunCLI(root *Command, argv []string, skillFn SkillProvider) ExitCode` — Atalho para `Run` usando `DefaultIO()`.
- `func RunCLIWithIO(root *Command, argv []string, skillFn SkillProvider, streams IO) ExitCode` — Atalho para `Run` com streams `IO` explícitos (útil em testes).
- `func DefaultIO() IO` — Retorna `IO` apontando para `os.Stdin`, `os.Stdout` e `os.Stderr`.
- `func Parse(root *Command, argv []string) (Parsed, error)` — Resolve `argv` contra a árvore de comandos, valida opções e argumentos posicionais.
- `func BuildCobraTree(root *Command) *cobra.Command` — Constrói árvore `*cobra.Command` espelhando `root` e subcomandos.
- `func GlobalOptions() []OptionDefinition` — Retorna a lista de opções globais suportadas.
- `func FindSubcommand(parent *Command, name string) *Command` — Busca subcomando direto por nome ou alias.
- `func OptionKey(name string) string` — Remove hifens iniciais (`--` ou `-`) de um nome de opção.
- `func (o Options) Bool(key string) bool` — Informa se uma opção booleana está `true`.
- `func (o Options) String(key string) string` — Retorna valor `string` da opção ou `""`.
- `func (o Options) Has(key string) bool` — Informa se a opção foi passada explicitamente.
- `func (r Result) RenderText() string` — Retorna `r.TextFunc()` quando definido ou `r.Text`.

### Manifesto, ajuda, OpenCLI e completion

- `func SetManifest(m Manifest)` — Define o manifesto padrão do binário (normalizado).
- `func GetManifest() Manifest` — Retorna o manifesto padrão atual.
- `func UsageLine(path []string, command *Command) string` — Monta a linha de uso com o manifesto padrão.
- `func UsageLineFor(m Manifest, path []string, command *Command) string` — Monta a linha de uso com manifesto explícito.
- `func RenderHelp(root *Command, path []string, command *Command) string` — Renderiza ajuda completa usando o manifesto padrão.
- `func RenderHelpFor(m Manifest, root *Command, path []string, command *Command) string` — Renderiza ajuda completa usando manifesto explícito.
- `func ExitCodeTable(filter []ExitCode) string` — Renderiza tabela de exit codes (filtrada ou completa).
- `func ExitCodeDescriptions() []ExitCodeDescription` — Retorna cópia das descrições de todos os exit codes.
- `func ExitCodeName(code ExitCode) string` — Retorna o nome simbólico do exit code ou `"UNKNOWN"`.
- `func GenerateOpenCLI(root *Command) OpenCLIDocument` — Gera documento OpenCLI 0.1 usando o manifesto padrão.
- `func GenerateOpenCLIFor(m Manifest, root *Command) OpenCLIDocument` — Gera documento OpenCLI 0.1 usando manifesto explícito.
- `func CompletionShells() []string` — Retorna `["bash", "zsh", "fish"]`.
- `func GenerateCompletion(root *Command, shell CompletionShell) string` — Gera script standalone de autocompletar para Bash, Zsh ou Fish.

### Erros

- `func NewError(code ExitCode, message string, details ...map[string]any) *Error` — Cria `*Error` com código e mapa opcional de detalhes.
- `func (e *Error) Error() string` — Implementa a interface `error`.
- `func (e *Error) ToJSON() ErrorJSON` — Converte `*Error` para `ErrorJSON`.
- `func ErrUsage(message string, details ...map[string]any) *Error` — Cria erro `ExitUsage` (2).
- `func ErrConfig(message string, details ...map[string]any) *Error` — Cria erro `ExitConfig` (3).
- `func ErrCredentials(message string, details ...map[string]any) *Error` — Cria erro `ExitCredentials` (4).
- `func ErrNetwork(message string, details ...map[string]any) *Error` — Cria erro `ExitNetworkOrAPI` (5).
- `func ErrNotFound(message string, details ...map[string]any) *Error` — Cria erro `ExitNotFound` (6).
- `func ErrPermission(message string, details ...map[string]any) *Error` — Cria erro `ExitPermission` (7).
- `func ErrNoTTY(message string) *Error` — Cria erro `ExitNoTTY` (8).
- `func ErrMCP(message string, details ...map[string]any) *Error` — Cria erro `ExitMCP` (9).
- `func ErrServer(message string, details ...map[string]any) *Error` — Cria erro `ExitServer` (10).
- `func ErrAuth(message string, details ...map[string]any) *Error` — Cria erro `ExitAuth` (11).
- `func ErrInterrupted(message string) *Error` — Cria erro `ExitInterrupted` (130).
- `func AsError(err error) *Error` — Extrai `*Error` de qualquer `error` (ou `nil`).
- `func ClassifyFSError(err error, fallback ExitCode, context string) *Error` — Converte erros de FS (`EACCES`/`EPERM` -> `ExitPermission`, `ENOENT` -> `ExitNotFound`, demais -> `fallback`).

### Formatação, JSON e entrada de terminal

- `func ForceColors(enabled *bool)` — Força habilitação/desabilitação de cores ANSI (`nil` restaura automático).
- `func SetColorPreference(fn func() (enabled bool, ok bool))` — Registra callback consultado após detecção de TTY.
- `func UseColors() bool` — Informa se a saída de texto deve emitir códigos ANSI.
- `var Color struct { Title, Strong, Dim, OK, Warn, Error, Code func(string) string }` — Funções semânticas de estilização ANSI.
- `func StripANSI(text string) string` — Remove sequências de escape ANSI.
- `func Table(rows [][2]string, indent ...int) string` — Formata tabela chave/valor de duas colunas alinhada.
- `func Section(title string) string` — Renderiza título de seção.
- `func Blocks(parts ...string) string` — Junta blocos não vazios separados por linha em branco.
- `func MarshalJSONIndent(v any) (string, error)` — Serializa JSON indentado (2 espaços) sem escape HTML.
- `func MarshalJSONCompact(v any) string` — Serializa JSON compacto sem escape HTML.
- `func PrintJSON(w io.Writer, command string, data any)` — Escreve envelope JSON de sucesso em `w`.
- `func PrintErrorJSON(w io.Writer, command string, err *Error)` — Escreve envelope JSON de erro em `w`.
- `func OnInterrupt(fn func()) func()` — Registra cleanup para SIGINT e retorna função de desregistro.
- `func RunInterruptCleanups()` — Executa todos os cleanups de interrupção ativos.
- `func IsTTY(f *os.File) bool` — Informa se `f` está conectado a um terminal interativo.
- `func ReadStdin(r io.Reader) (string, error)` — Lê todo o conteúdo de `r` como texto UTF-8.
- `func FirstLine(text string) string` — Retorna a primeira linha de `text`, removendo `\r`/`\n`.
- `func ReadSecret(label string, stdin *os.File, stderr io.Writer) (string, error)` — Lê segredo sem eco em TTY ou da primeira linha de stdin.
- `func Confirm(question string, fallback bool, stdin *os.File, stderr io.Writer) bool` — Pergunta sim/não em TTY; fora de TTY retorna `fallback`.

## Subpacote `github.com/promovaweb/go-sdk/runtime/cli/skill`

Serve documentação embutida (`--skill [topic]`) e gera a referência Markdown diretamente do registro `*cli.Command`.

- `var Topics = []string{"cli", "tui", "mcp", "web", "config", "exit-codes", "reference"}` — Lista de tópicos aceitos por `--skill <topic>`.
- `func SetEmbeddedDocs(docsFS fs.FS)` — Registra um `fs.FS` (ex.: `embed.FS`) contendo os arquivos Markdown em `docs/`.
- `func CommandReference(root *cli.Command) string` — Gera referência Markdown de comandos usando `cli.GetManifest()`.
- `func CommandReferenceFor(m cli.Manifest, root *cli.Command) string` — Gera referência Markdown de comandos com manifesto explícito.
- `func SkillText(root *cli.Command, topic string) (string, error)` — Retorna a seção solicitada ou a documentação completa embutida (compatível com `cli.SkillProvider`).
- `func SkillTextFor(m cli.Manifest, docsFS fs.FS, root *cli.Command, topic string) (string, error)` — Versão de `SkillText` com manifesto e `fs.FS` explícitos.

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

