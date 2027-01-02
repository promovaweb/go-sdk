# Usar `cli`

O módulo `github.com/promovaweb/go-sdk/runtime/cli` entrega uma fundação declarativa para construir binários CLI em Go: a partir de uma única árvore `*cli.Command`, gera árvore Cobra (`BuildCobraTree`), parser determinístico (`Parse`), `--help`, OpenCLI 0.1 (`--opencli`), autocompletar (`bash`/`zsh`/`fish`), envelope `--json`, flag `--skill` e códigos de saída padronizados.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/cli
```

## Quando usar e integrações recomendadas

Use `runtime/cli` para padronizar comandos, parsing, saída estruturada e documentação para humanos e agentes no mesmo registro.

- **`runtime/tui`**: mantenha o motor CLI desacoplado da TUI; carregue a interface interativa apenas no subcomando ou flag correspondente.
- **`core/identity` e `core/tenant`**: monte o contexto nos handlers e delegue a regra de negócio para serviços ou ferramentas MCP.
- **`core/vault`**: combine `ReadSecret` e `Confirm` para entrada segura de credenciais em terminais interativos.

## Exemplo completo de uso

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
| `1` | `ExitGenericError` | `GENERIC_ERROR` | Falha inesperada. |
| `2` | `ExitUsage` | `USAGE` | Argumentos, opções ou subcomando inválidos. |
| `3` | `ExitConfig` | `CONFIG` | Configuração ausente ou inválida. |
| `4` | `ExitCredentials` | `CREDENTIALS` | Credenciais ilegíveis ou chave mestra ausente. |
| `5` | `ExitNetworkOrAPI` | `NETWORK_OR_API` | Falha de rede ou API. |
| `6` | `ExitNotFound` | `NOT_FOUND` | Recurso não encontrado. |
| `7` | `ExitPermission` | `PERMISSION` | Permissão negada no filesystem. |
| `8` | `ExitNoTTY` | `NO_TTY` | TTY obrigatório. |
| `9` | `ExitMCP` | `MCP` | Falha no servidor MCP. |
| `10` | `ExitServer` | `SERVER` | Falha ao iniciar servidor web. |
| `11` | `ExitAuth` | `AUTH` | Autenticação ou autorização falhou. |
| `130` | `ExitInterrupted` | `INTERRUPTED` | Processo interrompido. |

## Principais tipos, funções e erros tipados

- **Tipos centrais**: `Command`, `ArgumentDefinition`, `OptionArgument`, `OptionDefinition`, `Options`, `Context`, `Result`, `Parsed`, `IO`, `SkillProvider`, `RunOptions`, `Manifest`, `Link`, `ExitCode`, `ExitCodeDescription`, `Error`, `ErrorJSON`, `CompletionShell`.
- **Execução e parsing**: `Run`, `RunCLI`, `RunCLIWithIO`, `DefaultIO`, `Parse`, `BuildCobraTree`, `GlobalOptions`, `FindSubcommand`, `OptionKey`, `(Options).Bool`, `(Options).String`, `(Options).Has`, `(Result).RenderText`.
- **Manifesto, help, OpenCLI e completion**: `SetManifest`, `GetManifest`, `UsageLine`, `UsageLineFor`, `RenderHelp`, `RenderHelpFor`, `GenerateOpenCLI`, `GenerateOpenCLIFor`, `CompletionShells`, `GenerateCompletion`.
- **Erros tipados (`*Error`)**: `NewError`, `ErrUsage`, `ErrConfig`, `ErrCredentials`, `ErrNetwork`, `ErrNotFound`, `ErrPermission`, `ErrNoTTY`, `ErrMCP`, `ErrServer`, `ErrAuth`, `ErrInterrupted`, `AsError`, `ClassifyFSError`.
- **Saída, TTY e skill**: `PrintJSON`, `PrintErrorJSON`, `MarshalJSONIndent`, `MarshalJSONCompact`, `Color`, `ForceColors`, `SetColorPreference`, `Table`, `Section`, `Blocks`, `OnInterrupt`, `IsTTY`, `ReadStdin`, `FirstLine`, `ReadSecret`, `Confirm`, e `skill.SkillText` / `skill.SetEmbeddedDocs` / `skill.CommandReference`.

## Regras práticas e testes offline

- `--json` emite JSON estável em stdout sem banners; logs e diagnósticos vão sempre para stderr.
- Agrupamento ambíguo de flags curtas (ex.: `-abc`) é rejeitado intencionalmente; use `--key value`, `--key=value` e `--` para encerrar opções.
- Teste parsing, `--json`, `--skill`, OpenCLI e códigos de saída offline com `go test -race ./runtime/cli/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/cli/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/cli.md
