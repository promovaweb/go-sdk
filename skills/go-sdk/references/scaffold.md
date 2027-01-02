# `core/scaffold` — Geração de Arquivos e Projetos

Motor de geração de projetos e arquivos a partir de qualquer `fs.FS` (`embed.FS`, `fstest.MapFS`, disco) usando `text/template` em **Go puro (stdlib)**. Separa planejamento (`Plan`) de execução (`Apply`), com `DryRun`, políticas de conflito, proteção contra path traversal e gravação atômica.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/scaffold
```

Import path: `github.com/promovaweb/go-sdk/core/scaffold` (zero dependências externas).

## Quando Usar e Integrações

- **Comandos `init` e `new`**: gerar módulos, handlers, migrations e estruturas repetitivas a partir de templates embutidos.
- **Revisão segura antes da escrita**: gere o `Plan`, exiba as ações ao usuário e aplique apenas após confirmação.
- **Integrações recomendadas**:
  - `runtime/cli`: expor flags `--dry-run` e `--overwrite`.
  - `core/spec`: criar especificações a partir de template padronizado.
  - `core/doctor`: validar permissões do diretório alvo antes de executar.

## Exemplo Completo de Uso

```go
package main

import (
	"fmt"
	"os"
	"testing/fstest"
	"text/template"

	"github.com/promovaweb/go-sdk/core/scaffold"
)

func main() {
	src := fstest.MapFS{
		"{{slug .Name}}/main.go.tmpl": &fstest.MapFile{
			Data: []byte("package main\n// {{pascal .Name}} — [[shout .Name]]\n"),
		},
	}

	target, err := os.MkdirTemp("", "scaffold-demo-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(target)

	engine := scaffold.NewEngine(
		scaffold.WithDelims("{{", "}}"),
		scaffold.WithTemplateSuffix(".tmpl"),
		scaffold.WithFuncMap(template.FuncMap{
			"shout": func(s string) string { return s + "!" },
		}),
	)

	plan, err := engine.Plan(src, target, map[string]any{"Name": "meu servico"}, scaffold.PlanOptions{
		Conflict: scaffold.SkipExisting,
		DryRun:   false,
	})
	if err != nil {
		panic(err)
	}

	report, err := engine.Apply(plan)
	if err != nil {
		panic(err)
	}
	fmt.Printf("criados=%d atualizados=%d ignorados=%d total=%d\n",
		len(report.Created), len(report.Updated), len(report.Skipped), report.Total())
}
```

## Principais Tipos, Opções e Erros

### Constantes

- `DefaultLeftDelim = "{{"`
- `DefaultRightDelim = "}}"`
- `DefaultTemplateSuffix = ".tmpl"`

### Tipos e Políticas

- `ActionKind`: `ActionCreate`, `ActionUpdate`, `ActionSkip`.
- `ConflictPolicy`: `SkipExisting`, `Overwrite`, `FailOnConflict`.
- `PlanOptions`: `Conflict`, `DryRun`.
- `Action`: `Kind`, `Source`, `Path`, `TargetPath`, `Content`, `Mode`, `Reason`.
- `Plan`: `TargetDir`, `Conflict`, `DryRun`, `Actions`.
- `Report`: `Created`, `Updated`, `Skipped`, `DryRun`, `Total() int`.

### Engine e Opções

- `NewEngine(opts ...Option) *Engine`:
  - `WithDelims(left, right string)`
  - `WithFuncMap(funcs template.FuncMap)`
  - `WithTemplateSuffix(suffix string)`
- `(*Engine).Plan(src fs.FS, targetDir string, vars map[string]any, opts PlanOptions) (*Plan, error)`
- `(*Engine).Apply(plan *Plan) (*Report, error)` (também disponível como `scaffold.Apply(plan)`).
- `DefaultFuncMap()`: helpers `Lower`, `Upper`, `Slug`, `Snake`, `Pascal`, `Camel`.

### Erros Sentinela

- `ErrPathTraversal` — tentativa de escrita fora de `targetDir` ou uso de `..`.
- `ErrConflict` — arquivo existente sob `FailOnConflict`.
- `ErrInvalidPlan` — plano nulo ou inválido.
- `ErrTemplateRender` — falha ao analisar ou executar template (templates usam `missingkey=error`).

## Garantias de Segurança e Verificação

- Gravação atômica via arquivo temporário `.scaffold-*.tmp`, `Chmod`, `Sync` e `os.Rename`.
- `Plan` nunca toca no disco; `Apply` revalida caminhos e conflitos antes de gravar.

```bash
cd core/scaffold && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/core/scaffold/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/scaffold.md
