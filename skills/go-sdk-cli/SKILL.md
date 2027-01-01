---
name: go-sdk-cli
description: Guia de uso de github.com/promovaweb/go-sdk/cli para construir CLIs em Go sobre Cobra com especificação OpenCLI, saída estruturada --json, documentação embarcada --skill e códigos de saída padronizados.
---

# Usar `cli`

O módulo `github.com/promovaweb/go-sdk/cli` entrega o motor reutilizável de CLI
do Promovaweb Go SDK: registro declarativo de comandos, montagem da árvore
Cobra (`BuildCobraTree`), parser consistente, exportação OpenCLI, saída `--json`,
flag `--skill` e códigos de saída padronizados.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/cli
```

## Registro declarativo e árvore Cobra

Defina a árvore de comandos usando `*cli.Command` e construa o `*cobra.Command`
com `cli.BuildCobraTree(root)`. O motor preserva opções globais em qualquer
posição, desativa agrupamento ambíguo de flags curtas e mantém a documentação
sincronizada com o comportamento real do parser.

```go
package main

import (
	"os"

	"github.com/promovaweb/go-sdk/cli"
)

func main() {
	root := &cli.Command{
		Name:        "myapp",
		Description: "CLI de exemplo",
		Subcommands: []*cli.Command{
			{
				Name:        "status",
				Description: "Exibe o estado atual do serviço",
			},
		},
	}

	cobraCmd := cli.BuildCobraTree(root)
	if err := cobraCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
```

## Contrato de saída e automação

Todo CLI construído com `go-sdk/cli` segue um contrato previsível para humanos
e agentes:

- **`--json`**: saída estruturada estável em stdout, sem banners nem ruído decorativo. Logs e diagnósticos vão sempre para stderr.
- **`--skill`**: expõe a documentação de uso para agentes diretamente do binário (pacote `cli/skill`), aceitando valor opcional separado por espaço.
- **OpenCLI**: gera o manifesto OpenCLI a partir do registro declarativo de comandos (`opencli.go` e `manifest.go`), evitando divergência entre código e documentação.
- **Códigos de saída (`exitcodes.go`)**: mapeia erros de uso, validação, autenticação, permissão e falha interna para códigos de saída consistentes.
- **Autocompletar (`completion.go`)**: gera scripts de completion a partir da árvore registrada.

## Separação de responsabilidades

- Mantenha a lógica de negócio fora da camada `cli/`; comandos apenas validam argumentos, montam o contexto (`identity`, `tenant`) e chamam serviços ou ferramentas MCP.
- Não acople o motor `cli/` ao pacote `tui/`. Quando o binário tiver modo interativo, carregue a TUI apenas no subcomando ou flag correspondente.
- Teste parsing, `--json`, `--skill`, manifesto OpenCLI e códigos de saída 100% offline com `go test -race ./...`.
