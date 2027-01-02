# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/cli`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 2 pacote(s), 29 tipo(s), 59 função(ões), 6 método(s), 0 constante(s), 2 variável(is)

## Pacote `cli`

```go
import "github.com/promovaweb/go-sdk/runtime/cli"
```

Cobra command tree builder mounted from the declarative registry.

Constructs the *cobra.Command hierarchy directly from *cli.Command so that
Cobra owns the command tree structure while Parse enforces the exact option
and argument contract (space-separated optional values for --skill, no
short-flag grouping, global options in any position).

Standalone shell completion script generator backed by the command registry.

Generates pure Bash, native Zsh (compdef + compadd, without bashcompinit)
and Fish completion scripts covering nested subcommands, global and local
options, and enum values for options and positional arguments.

Domain error carrying an exit code and structured details.

Every expected failure is returned as *cli.Error with a code from
exitcodes.go. The CLI entry layer turns it into a text or JSON message and
exits with that code. Errors of any other type fall back to GENERIC_ERROR.

Process exit codes with fixed semantic meanings.

Text output formatting and JSON marshaling helpers.

Centralizes ANSI colors, two-column tables and section titles. Colors honor,
in order: --no-color, NO_COLOR, absence of a TTY and an optional color
preference hook. JSON output uses SetEscapeHTML(false) so characters like
< > & match standard JSON output without HTML escaping.

--help rendering built from the declarative command registry.

Produces help for the root and any subcommand including usage, description,
arguments, local options, global options, subcommands, examples and the
exit-code table.

Reading secrets and confirmations from the terminal or stdin.

ReadSecret hides typing when stdin is a TTY (via golang.org/x/term) and
reads the first line of stdin otherwise. Confirm asks a yes/no question on
a TTY and returns the fallback otherwise. Neither function logs secrets.

Binary identity metadata used by help, OpenCLI, version and skill rendering.

OpenCLI 0.1 description generator backed by the declarative registry.

Converts the command tree into the JSON document defined by the OpenCLI
Specification 0.1 (https://opencli.org).

Command-line argv parser backed by the declarative registry.

Walks the command tree consuming subcommands, separates options from
positional arguments and validates against the definitions. Supports
--key value, --key=value, optional option arguments (--skill [topic]),
global options in any position and -- to terminate option parsing.
Short flag grouping (-abc) is intentionally rejected.

Package cli provides a reusable declarative command registry, parser, Cobra
tree builder, help renderer, OpenCLI generator, shell completion, input
helpers, typed exit codes and execution loop.

Every command is declared as a *Command describing name, arguments, options,
subcommands, examples and exit codes. The Cobra tree, parser, --help,
--opencli, completion and --skill all read this single registry.

CLI execution engine.

Run mounts the Cobra command tree from the registry, parses argv, handles
global options (--help, --version, --skill, --opencli, --json, --no-color),
runs the resolved command and formats text or --json output without calling
os.Exit.

### Variáveis e Erros

- `Color`: Color provides semantic ANSI styling functions for text output.

### Funções

```go
func Blocks(parts ...string) string
```

- **Parâmetros:** `parts ...string`
- **Retornos:** `string`

Blocks joins non-empty text blocks with a blank line between them.

```go
func BuildCobraTree(root *Command) *cobra.Command
```

- **Parâmetros:** `root *Command`
- **Retornos:** `*cobra.Command`

BuildCobraTree constructs a *cobra.Command tree mirroring root and all its subcommands.

```go
func CompletionShells() []string
```

- **Retornos:** `[]string`

CompletionShells returns the accepted shell names in order.

```go
func Confirm(question string, fallback bool, stdin *os.File, stderr io.Writer) bool
```

- **Parâmetros:** `question string`, `fallback bool`, `stdin *os.File`, `stderr io.Writer`
- **Retornos:** `bool`

Confirm asks a yes/no question on a TTY; off a TTY it returns fallback.

```go
func ExitCodeName(code ExitCode) string
```

- **Parâmetros:** `code ExitCode`
- **Retornos:** `string`

ExitCodeName returns the symbolic name of an exit code, or "UNKNOWN".

```go
func ExitCodeTable(filter []ExitCode) string
```

- **Parâmetros:** `filter []ExitCode`
- **Retornos:** `string`

ExitCodeTable renders the exit-code table, optionally filtered to base + command codes.

```go
func FirstLine(text string) string
```

- **Parâmetros:** `text string`
- **Retornos:** `string`

FirstLine returns the first line from text, stripping trailing CR/LF.

```go
func ForceColors(enabled *bool)
```

- **Parâmetros:** `enabled *bool`

ForceColors overrides color detection (--no-color sets false; nil restores auto).

```go
func GenerateCompletion(root *Command, shell CompletionShell) string
```

- **Parâmetros:** `root *Command`, `shell CompletionShell`
- **Retornos:** `string`

GenerateCompletion builds a standalone completion script for the given shell.

```go
func IsTTY(f *os.File) bool
```

- **Parâmetros:** `f *os.File`
- **Retornos:** `bool`

IsTTY reports whether f is connected to an interactive terminal.

```go
func MarshalJSONCompact(v any) string
```

- **Parâmetros:** `v any`
- **Retornos:** `string`

MarshalJSONCompact serializes v as compact JSON without HTML escaping.

```go
func MarshalJSONIndent(v any) (string, error)
```

- **Parâmetros:** `v any`
- **Retornos:** `string`, `error`

MarshalJSONIndent serializes v as 2-space indented JSON without HTML escaping.

```go
func OnInterrupt(fn func()) func()
```

- **Parâmetros:** `fn func()`
- **Retornos:** `func()`

OnInterrupt registers a cleanup function invoked if the process exits on
SIGINT, and returns an unregister function to defer once the protected
section finishes.

```go
func OptionKey(name string) string
```

- **Parâmetros:** `name string`
- **Retornos:** `string`

OptionKey returns the long option name without leading hyphens.

```go
func PrintErrorJSON(w io.Writer, command string, err *Error)
```

- **Parâmetros:** `w io.Writer`, `command string`, `err *Error`

PrintErrorJSON writes the stable JSON error envelope to w.

```go
func PrintJSON(w io.Writer, command string, data any)
```

- **Parâmetros:** `w io.Writer`, `command string`, `data any`

PrintJSON writes the stable JSON success envelope to w.

```go
func ReadSecret(label string, stdin *os.File, stderr io.Writer) (string, error)
```

- **Parâmetros:** `label string`, `stdin *os.File`, `stderr io.Writer`
- **Retornos:** `string`, `error`

ReadSecret reads a secret without echo on a TTY, or from the first line of stdin.

```go
func ReadStdin(r io.Reader) (string, error)
```

- **Parâmetros:** `r io.Reader`
- **Retornos:** `string`, `error`

ReadStdin reads all data from r as UTF-8 text.

```go
func RenderHelp(root *Command, path []string, command *Command) string
```

- **Parâmetros:** `root *Command`, `path []string`, `command *Command`
- **Retornos:** `string`

RenderHelp renders the full help output for the command at path using the default manifest.

```go
func RenderHelpFor(m Manifest, root *Command, path []string, command *Command) string
```

- **Parâmetros:** `m Manifest`, `root *Command`, `path []string`, `command *Command`
- **Retornos:** `string`

RenderHelpFor renders the full help output for the command at path using the given manifest.

```go
func RunInterruptCleanups()
```

RunInterruptCleanups invokes all active interrupt cleanup callbacks.

```go
func Section(title string) string
```

- **Parâmetros:** `title string`
- **Retornos:** `string`

Section renders a section heading.

```go
func SetColorPreference(fn func() (enabled bool, ok bool))
```

- **Parâmetros:** `fn func() (enabled bool, ok bool)`

SetColorPreference registers an optional callback consulted after TTY
detection (e.g. to honor a user's output.colors setting). Pass nil to clear.

```go
func SetManifest(m Manifest)
```

- **Parâmetros:** `m Manifest`

SetManifest sets the default binary manifest used when no per-run manifest is supplied.

```go
func StripANSI(text string) string
```

- **Parâmetros:** `text string`
- **Retornos:** `string`

StripANSI removes ANSI escape sequences from a string.

```go
func Table(rows [][2]string, indent ...int) string
```

- **Parâmetros:** `rows [][2]string`, `indent ...int`
- **Retornos:** `string`

Table formats two-column key/value rows aligned to the widest key.

```go
func UsageLine(path []string, command *Command) string
```

- **Parâmetros:** `path []string`, `command *Command`
- **Retornos:** `string`

UsageLine builds the usage line for a command using the default manifest.

```go
func UsageLineFor(m Manifest, path []string, command *Command) string
```

- **Parâmetros:** `m Manifest`, `path []string`, `command *Command`
- **Retornos:** `string`

UsageLineFor builds the usage line for a command using the given manifest.

```go
func UseColors() bool
```

- **Retornos:** `bool`

UseColors reports whether text output should emit ANSI escape codes.

### Tipos

#### `type ArgumentDefinition` (struct)

```go
type ArgumentDefinition struct {
	Name        string
	Description string
	Required    bool
	Variadic    bool
	Values      []string
}
```

ArgumentDefinition describes a positional argument.

**Campos:**

- `Name` (`string`)
- `Description` (`string`)
- `Required` (`bool`)
- `Variadic` (`bool`)
- `Values` (`[]string`)

#### `type Command` (struct)

```go
type Command struct {
	Name            string
	Aliases         []string
	Description     string
	LongDescription string
	Arguments       []ArgumentDefinition
	Options         []OptionDefinition
	Subcommands     []*Command
	Examples        []string
	ExitCodes       []ExitCode
	Interactive     bool
	Hidden          bool
	Run             func(ctx *Context) (Result, error)
}
```

Command defines a CLI command or subcommand in the declarative registry.

**Campos:**

- `Name` (`string`)
- `Aliases` (`[]string`)
- `Description` (`string`)
- `LongDescription` (`string`)
- `Arguments` (`[]ArgumentDefinition`)
- `Options` (`[]OptionDefinition`)
- `Subcommands` (`[]*Command`)
- `Examples` (`[]string`)
- `ExitCodes` (`[]ExitCode`)
- `Interactive` (`bool`)
- `Hidden` (`bool`)
- `Run` (`func(ctx *Context) (Result, error)`)

**Construtores:**

```go
func FindSubcommand(parent *Command, name string) *Command
```

- **Parâmetros:** `parent *Command`, `name string`
- **Retornos:** `*Command`

FindSubcommand looks up a direct subcommand by name or alias.

#### `type CompletionShell` (named)

```go
type CompletionShell string
```

CompletionShell identifies a supported shell for completion scripts.

#### `type Context` (struct)

```go
type Context struct {
	Args        []string
	Options     Options
	JSON        bool
	Path        []string
	Stdout      func(string)
	Stderr      func(string)
	Stdin       *os.File
	StderrRaw   io.Writer
	Interactive bool
}
```

Context is handed to a command's Run function.

**Campos:**

- `Args` (`[]string`)
- `Options` (`Options`)
- `JSON` (`bool`)
- `Path` (`[]string`)
- `Stdout` (`func(string)`)
- `Stderr` (`func(string)`)
- `Stdin` (`*os.File`)
- `StderrRaw` (`io.Writer`)
- `Interactive` (`bool`)

#### `type Error` (struct)

```go
type Error struct {
	Code    ExitCode
	Message string
	Details map[string]any
}
```

Error is a domain error with a process exit code and optional safe details.

**Campos:**

- `Code` (`ExitCode`)
- `Message` (`string`)
- `Details` (`map[string]any`)

**Construtores:**

```go
func AsError(err error) *Error
```

- **Parâmetros:** `err error`
- **Retornos:** `*Error`

AsError extracts a *cli.Error from any error, returning nil if absent.

```go
func ClassifyFSError(err error, fallback ExitCode, context string) *Error
```

- **Parâmetros:** `err error`, `fallback ExitCode`, `context string`
- **Retornos:** `*Error`

ClassifyFSError converts a file-system error into a *cli.Error.
EACCES and EPERM become PERMISSION; ENOENT becomes NOT_FOUND; any other
error receives the provided fallback exit code.

```go
func ErrAuth(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrAuth creates an AUTH (exit code 11) error.

```go
func ErrConfig(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrConfig creates a CONFIG (exit code 3) error.

```go
func ErrCredentials(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrCredentials creates a CREDENTIALS (exit code 4) error.

```go
func ErrInterrupted(message string) *Error
```

- **Parâmetros:** `message string`
- **Retornos:** `*Error`

ErrInterrupted creates an INTERRUPTED (exit code 130) error.

```go
func ErrMCP(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrMCP creates an MCP (exit code 9) error.

```go
func ErrNetwork(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrNetwork creates a NETWORK_OR_API (exit code 5) error.

```go
func ErrNoTTY(message string) *Error
```

- **Parâmetros:** `message string`
- **Retornos:** `*Error`

ErrNoTTY creates a NO_TTY (exit code 8) error.

```go
func ErrNotFound(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrNotFound creates a NOT_FOUND (exit code 6) error.

```go
func ErrPermission(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrPermission creates a PERMISSION (exit code 7) error.

```go
func ErrServer(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrServer creates a SERVER (exit code 10) error.

```go
func ErrUsage(message string, details ...map[string]any) *Error
```

- **Parâmetros:** `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

ErrUsage creates a USAGE (exit code 2) error.

```go
func NewError(code ExitCode, message string, details ...map[string]any) *Error
```

- **Parâmetros:** `code ExitCode`, `message string`, `details ...map[string]any`
- **Retornos:** `*Error`

NewError creates a domain error with an optional details map.

**Métodos:**

```go
func (e *Error) Error() string
```

- **Retornos:** `string`

Error implements the standard error interface.

```go
func (e *Error) ToJSON() ErrorJSON
```

- **Retornos:** `ErrorJSON`

ToJSON converts the error into its stable JSON envelope payload.

#### `type ErrorJSON` (struct)

```go
type ErrorJSON struct {
	Code    ExitCode       `json:"code"`
	Name    string         `json:"name"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}
```

ErrorJSON is the stable JSON representation used by the --json error envelope.

**Campos:**

- `Code` (`ExitCode`) — tag ``json:"code"``
- `Name` (`string`) — tag ``json:"name"``
- `Message` (`string`) — tag ``json:"message"``
- `Details` (`map[string]any`) — tag ``json:"details,omitempty"``

#### `type ExitCode` (named)

```go
type ExitCode int
```

ExitCode is a process exit code with a fixed semantic meaning.

**Construtores:**

```go
func Run(root *Command, argv []string, opts RunOptions) ExitCode
```

- **Parâmetros:** `root *Command`, `argv []string`, `opts RunOptions`
- **Retornos:** `ExitCode`

Run executes the CLI with explicit options and returns the exit code.

```go
func RunCLI(root *Command, argv []string, skillFn SkillProvider) ExitCode
```

- **Parâmetros:** `root *Command`, `argv []string`, `skillFn SkillProvider`
- **Retornos:** `ExitCode`

RunCLI executes the CLI using standard process streams and returns the exit code.

```go
func RunCLIWithIO(root *Command, argv []string, skillFn SkillProvider, streams IO) ExitCode
```

- **Parâmetros:** `root *Command`, `argv []string`, `skillFn SkillProvider`, `streams IO`
- **Retornos:** `ExitCode`

RunCLIWithIO executes the CLI using explicit IO streams and returns the exit code.

#### `type ExitCodeDescription` (struct)

```go
type ExitCodeDescription struct {
	Code        ExitCode `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
}
```

ExitCodeDescription documents a single exit code in the public contract.

**Campos:**

- `Code` (`ExitCode`) — tag ``json:"code"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description"``

**Construtores:**

```go
func ExitCodeDescriptions() []ExitCodeDescription
```

- **Retornos:** `[]ExitCodeDescription`

ExitCodeDescriptions returns a copy of all documented exit codes in display order.

#### `type IO` (struct)

```go
type IO struct {
	Stdin  *os.File
	Stdout io.Writer
	Stderr io.Writer
}
```

IO bundles streams used by Run and RunCLIWithIO for production or tests.

**Campos:**

- `Stdin` (`*os.File`)
- `Stdout` (`io.Writer`)
- `Stderr` (`io.Writer`)

**Construtores:**

```go
func DefaultIO() IO
```

- **Retornos:** `IO`

DefaultIO returns the standard process streams.

#### `type Link` (struct)

```go
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}
```

Link is an external link associated with the binary.

**Campos:**

- `Label` (`string`) — tag ``json:"label"``
- `URL` (`string`) — tag ``json:"url"``

#### `type Manifest` (struct)

```go
type Manifest struct {
	Stack       string
	Bin         string
	Title       string
	Version     string
	Description string
	Author      string
	Site        string
	Repository  string
	License     string
	StarterKit  string
	Links       []Link
	EnvPrefix   string
}
```

Manifest holds the static identity of the executable.

**Campos:**

- `Stack` (`string`)
- `Bin` (`string`)
- `Title` (`string`)
- `Version` (`string`)
- `Description` (`string`)
- `Author` (`string`)
- `Site` (`string`)
- `Repository` (`string`)
- `License` (`string`)
- `StarterKit` (`string`)
- `Links` (`[]Link`)
- `EnvPrefix` (`string`)

**Construtores:**

```go
func GetManifest() Manifest
```

- **Retornos:** `Manifest`

GetManifest returns the currently configured binary manifest.

#### `type OpenCLIArgument` (struct)

```go
type OpenCLIArgument struct {
	Name           string        `json:"name"`
	Description    string        `json:"description,omitempty"`
	Required       bool          `json:"required"`
	Arity          *OpenCLIArity `json:"arity,omitempty"`
	AcceptedValues []string      `json:"acceptedValues,omitempty"`
}
```

OpenCLIArgument describes a positional or option argument in OpenCLI 0.1.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Required` (`bool`) — tag ``json:"required"``
- `Arity` (`*OpenCLIArity`) — tag ``json:"arity,omitempty"``
- `AcceptedValues` (`[]string`) — tag ``json:"acceptedValues,omitempty"``

#### `type OpenCLIArity` (struct)

```go
type OpenCLIArity struct {
	Minimum int  `json:"minimum"`
	Maximum *int `json:"maximum,omitempty"`
}
```

OpenCLIArity describes minimum and optional maximum occurrences of an argument.

**Campos:**

- `Minimum` (`int`) — tag ``json:"minimum"``
- `Maximum` (`*int`) — tag ``json:"maximum,omitempty"``

#### `type OpenCLICommand` (struct)

```go
type OpenCLICommand struct {
	Name        string            `json:"name"`
	Aliases     []string          `json:"aliases,omitempty"`
	Description string            `json:"description,omitempty"`
	Arguments   []OpenCLIArgument `json:"arguments,omitempty"`
	Options     []OpenCLIOption   `json:"options,omitempty"`
	Commands    []OpenCLICommand  `json:"commands,omitempty"`
	ExitCodes   []OpenCLIExitCode `json:"exitCodes,omitempty"`
	Examples    []string          `json:"examples,omitempty"`
	Interactive bool              `json:"interactive,omitempty"`
	Hidden      bool              `json:"hidden,omitempty"`
}
```

OpenCLICommand describes a command node in OpenCLI 0.1.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Aliases` (`[]string`) — tag ``json:"aliases,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Arguments` (`[]OpenCLIArgument`) — tag ``json:"arguments,omitempty"``
- `Options` (`[]OpenCLIOption`) — tag ``json:"options,omitempty"``
- `Commands` (`[]OpenCLICommand`) — tag ``json:"commands,omitempty"``
- `ExitCodes` (`[]OpenCLIExitCode`) — tag ``json:"exitCodes,omitempty"``
- `Examples` (`[]string`) — tag ``json:"examples,omitempty"``
- `Interactive` (`bool`) — tag ``json:"interactive,omitempty"``
- `Hidden` (`bool`) — tag ``json:"hidden,omitempty"``

#### `type OpenCLIContact` (struct)

```go
type OpenCLIContact struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
```

OpenCLIContact identifies the project maintainer.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `URL` (`string`) — tag ``json:"url"``

#### `type OpenCLIConventions` (struct)

```go
type OpenCLIConventions struct {
	GroupOptions    bool   `json:"groupOptions"`
	OptionSeparator string `json:"optionSeparator"`
}
```

OpenCLIConventions documents option parsing conventions.

**Campos:**

- `GroupOptions` (`bool`) — tag ``json:"groupOptions"``
- `OptionSeparator` (`string`) — tag ``json:"optionSeparator"``

#### `type OpenCLIDocument` (struct)

```go
type OpenCLIDocument struct {
	Schema      string             `json:"$schema"`
	OpenCLI     string             `json:"opencli"`
	Info        OpenCLIInfo        `json:"info"`
	Conventions OpenCLIConventions `json:"conventions"`
	Command     OpenCLICommand     `json:"command"`
}
```

OpenCLIDocument is the root OpenCLI 0.1 JSON document.

**Campos:**

- `Schema` (`string`) — tag ``json:"$schema"``
- `OpenCLI` (`string`) — tag ``json:"opencli"``
- `Info` (`OpenCLIInfo`) — tag ``json:"info"``
- `Conventions` (`OpenCLIConventions`) — tag ``json:"conventions"``
- `Command` (`OpenCLICommand`) — tag ``json:"command"``

**Construtores:**

```go
func GenerateOpenCLI(root *Command) OpenCLIDocument
```

- **Parâmetros:** `root *Command`
- **Retornos:** `OpenCLIDocument`

GenerateOpenCLI builds the OpenCLI 0.1 document from the registry root using the default manifest.

```go
func GenerateOpenCLIFor(m Manifest, root *Command) OpenCLIDocument
```

- **Parâmetros:** `m Manifest`, `root *Command`
- **Retornos:** `OpenCLIDocument`

GenerateOpenCLIFor builds the OpenCLI 0.1 document from the registry root using the given manifest.

#### `type OpenCLIExitCode` (struct)

```go
type OpenCLIExitCode struct {
	Code        ExitCode `json:"code"`
	Description string   `json:"description"`
}
```

OpenCLIExitCode pairs an exit code with its description.

**Campos:**

- `Code` (`ExitCode`) — tag ``json:"code"``
- `Description` (`string`) — tag ``json:"description"``

#### `type OpenCLIInfo` (struct)

```go
type OpenCLIInfo struct {
	Title       string          `json:"title"`
	Version     string          `json:"version"`
	Summary     string          `json:"summary"`
	Description string          `json:"description"`
	Contact     *OpenCLIContact `json:"contact,omitempty"`
	License     *OpenCLILicense `json:"license,omitempty"`
}
```

OpenCLIInfo holds top-level metadata in the OpenCLI document.

**Campos:**

- `Title` (`string`) — tag ``json:"title"``
- `Version` (`string`) — tag ``json:"version"``
- `Summary` (`string`) — tag ``json:"summary"``
- `Description` (`string`) — tag ``json:"description"``
- `Contact` (`*OpenCLIContact`) — tag ``json:"contact,omitempty"``
- `License` (`*OpenCLILicense`) — tag ``json:"license,omitempty"``

#### `type OpenCLILicense` (struct)

```go
type OpenCLILicense struct {
	Name string `json:"name"`
}
```

OpenCLILicense identifies the project license.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``

#### `type OpenCLIMetadata` (struct)

```go
type OpenCLIMetadata struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}
```

OpenCLIMetadata stores vendor extension entries such as x-default.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Value` (`any`) — tag ``json:"value"``

#### `type OpenCLIOption` (struct)

```go
type OpenCLIOption struct {
	Name        string            `json:"name"`
	Aliases     []string          `json:"aliases,omitempty"`
	Description string            `json:"description"`
	Required    bool              `json:"required,omitempty"`
	Recursive   bool              `json:"recursive,omitempty"`
	Arguments   []OpenCLIArgument `json:"arguments,omitempty"`
	Metadata    []OpenCLIMetadata `json:"metadata,omitempty"`
}
```

OpenCLIOption describes a CLI option in OpenCLI 0.1.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Aliases` (`[]string`) — tag ``json:"aliases,omitempty"``
- `Description` (`string`) — tag ``json:"description"``
- `Required` (`bool`) — tag ``json:"required,omitempty"``
- `Recursive` (`bool`) — tag ``json:"recursive,omitempty"``
- `Arguments` (`[]OpenCLIArgument`) — tag ``json:"arguments,omitempty"``
- `Metadata` (`[]OpenCLIMetadata`) — tag ``json:"metadata,omitempty"``

#### `type OptionArgument` (struct)

```go
type OptionArgument struct {
	Name     string
	Values   []string
	Optional bool
}
```

OptionArgument describes the value accepted by a named option.

**Campos:**

- `Name` (`string`)
- `Values` (`[]string`)
- `Optional` (`bool`)

#### `type OptionDefinition` (struct)

```go
type OptionDefinition struct {
	Name        string
	Aliases     []string
	Description string
	Argument    *OptionArgument
	Recursive   bool
	Default     any
	Hidden      bool
}
```

OptionDefinition describes a named CLI option (--flag or --key value).

**Campos:**

- `Name` (`string`)
- `Aliases` (`[]string`)
- `Description` (`string`)
- `Argument` (`*OptionArgument`)
- `Recursive` (`bool`)
- `Default` (`any`)
- `Hidden` (`bool`)

**Construtores:**

```go
func GlobalOptions() []OptionDefinition
```

- **Retornos:** `[]OptionDefinition`

GlobalOptions returns the global options accepted before or after any subcommand.

#### `type Options` (named)

```go
type Options map[string]any
```

Options maps long option names (without leading hyphens) to parsed values.
Boolean flags hold bool(true); value options hold string (or bool(true) when
an optional value was omitted).

**Métodos:**

```go
func (o Options) Bool(key string) bool
```

- **Parâmetros:** `key string`
- **Retornos:** `bool`

Bool reports whether a boolean option was set to true.

```go
func (o Options) Has(key string) bool
```

- **Parâmetros:** `key string`
- **Retornos:** `bool`

Has reports whether an option was explicitly passed.

```go
func (o Options) String(key string) string
```

- **Parâmetros:** `key string`
- **Retornos:** `string`

String returns the string value of an option, or empty string if absent.

#### `type Parsed` (struct)

```go
type Parsed struct {
	Command *Command
	Path    []string
	Args    []string
	Options Options
}
```

Parsed holds the resolved command, path, positional arguments and options.

**Campos:**

- `Command` (`*Command`)
- `Path` (`[]string`)
- `Args` (`[]string`)
- `Options` (`Options`)

**Construtores:**

```go
func Parse(root *Command, argv []string) (Parsed, error)
```

- **Parâmetros:** `root *Command`, `argv []string`
- **Retornos:** `Parsed`, `error`

Parse resolves argv (without the executable name) against the registry root.

#### `type Result` (struct)

```go
type Result struct {
	Data           any
	Text           string
	TextFunc       func() string
	Code           ExitCode
	SuppressOutput bool
}
```

Result is the standard output returned by a command.

**Campos:**

- `Data` (`any`)
- `Text` (`string`)
- `TextFunc` (`func() string`)
- `Code` (`ExitCode`)
- `SuppressOutput` (`bool`)

**Métodos:**

```go
func (r Result) RenderText() string
```

- **Retornos:** `string`

RenderText returns the human-readable text for the result.

#### `type RunOptions` (struct)

```go
type RunOptions struct {
	// Manifest overrides the default manifest for this run.
	Manifest *Manifest
	// IO overrides standard streams. Zero-value fields fall back to os.Stdin/Stdout/Stderr.
	IO IO
	// Skill resolves --skill [topic] documentation.
	Skill SkillProvider
	// PrefersJSON optionally returns true when default output should be JSON even without --json.
	PrefersJSON func() bool
}
```

RunOptions configures a single CLI execution.

**Campos:**

- `Manifest` (`*Manifest`): Manifest overrides the default manifest for this run.
- `IO` (`IO`): IO overrides standard streams. Zero-value fields fall back to os.Stdin/Stdout/Stderr.
- `Skill` (`SkillProvider`): Skill resolves --skill [topic] documentation.
- `PrefersJSON` (`func() bool`): PrefersJSON optionally returns true when default output should be JSON even without --json.

#### `type SkillProvider` (named)

```go
type SkillProvider func(root *Command, topic string) (string, error)
```

SkillProvider resolves embedded documentation text for --skill [topic].

## Pacote `skill`

```go
import "github.com/promovaweb/go-sdk/runtime/cli/skill"
```

Package skill serves embedded documentation (--skill) and generates
the Markdown command reference directly from the CLI registry.

### Variáveis e Erros

- `Topics`: Topics lists all topics accepted by --skill <topic> and the `skill` command.

### Funções

```go
func CommandReference(root *cli.Command) string
```

- **Parâmetros:** `root *cli.Command`
- **Retornos:** `string`

CommandReference generates the Markdown command reference from the registry
using the default manifest.

```go
func CommandReferenceFor(m cli.Manifest, root *cli.Command) string
```

- **Parâmetros:** `m cli.Manifest`, `root *cli.Command`
- **Retornos:** `string`

CommandReferenceFor generates the Markdown command reference from the
registry using the given manifest.

```go
func SetEmbeddedDocs(docsFS fs.FS)
```

- **Parâmetros:** `docsFS fs.FS`

SetEmbeddedDocs registers the embedded docs/ filesystem.

```go
func SkillText(root *cli.Command, topic string) (string, error)
```

- **Parâmetros:** `root *cli.Command`, `topic string`
- **Retornos:** `string`, `error`

SkillText returns the requested documentation section or the complete embedded documentation.

```go
func SkillTextFor(m cli.Manifest, docsFS fs.FS, root *cli.Command, topic string) (string, error)
```

- **Parâmetros:** `m cli.Manifest`, `docsFS fs.FS`, `root *cli.Command`, `topic string`
- **Retornos:** `string`, `error`

SkillTextFor returns the requested documentation section using an explicit manifest and docs FS.

