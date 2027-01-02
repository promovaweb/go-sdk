# `core/scaffold` — Motor de Geração de Arquivos e Projetos

## Visão Geral e Casos de Uso

O pacote `core/scaffold` renderiza árvores de templates a partir de qualquer `fs.FS` (incluindo `embed.FS` e `fstest.MapFS`) usando `text/template`, calcula um `Plan` determinístico com suporte a `DryRun` e políticas de conflito (`SkipExisting`, `Overwrite`, `FailOnConflict`), e grava arquivos de forma atômica. É **stdlib pura**.

- **Termfy Go**: implementa comandos `init` e `new` para gerar projetos e módulos Go a partir de templates embutidos.
- **Full-Stack Go**: cria handlers, migrations e telas com helpers de casing (`slug`, `snake`, `camel`, `pascal`, `lower`, `upper`).
- **Laravel Go**: gera estruturas repetitivas com revisão prévia (`Plan`) antes de tocar no disco.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/scaffold
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Proteção contra path traversal**: `validateTargetPath` bloqueia caminhos vazios, bytes nulos, caminhos absolutos, segmentos `..` e qualquer destino que escape de `targetDir`, retornando `ErrPathTraversal`.
- **Gravação atômica**: `writeFileAtomic` escreve em arquivo temporário `.scaffold-*.tmp` no mesmo diretório, aplica `Chmod`, executa `Sync` e faz `os.Rename`.
- **Chaves ausentes falham cedo**: os templates são executados com `Option("missingkey=error")`, evitando arquivos gerados com `<no value>`.
- **Plano antes da escrita**: `Engine.Plan` nunca altera o disco; `Apply` revalida todos os caminhos e conflitos antes de gravar qualquer arquivo.

## Exemplos Completos de Código em Go

### Exemplo 1: Gerar estrutura em memória com `Plan` e `Apply`

```go
package main

import (
	"fmt"
	"os"
	"testing/fstest"

	"github.com/promovaweb/go-sdk/core/scaffold"
)

func main() {
	src := fstest.MapFS{
		"{{slug .Name}}/main.go.tmpl": &fstest.MapFile{
			Data: []byte("package main\n// {{pascal .Name}}\n"),
		},
	}

	target, _ := os.MkdirTemp("", "scaffold-demo-*")
	defer os.RemoveAll(target)

	engine := scaffold.NewEngine()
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
	fmt.Printf("criados=%d atualizados=%d ignorados=%d\n",
		len(report.Created), len(report.Updated), len(report.Skipped))
}
```

### Exemplo 2: Delimitadores customizados e `DryRun`

```go
package main

import (
	"fmt"
	"testing/fstest"
	"text/template"

	"github.com/promovaweb/go-sdk/core/scaffold"
)

func main() {
	src := fstest.MapFS{
		"hello.txt.tmpl": &fstest.MapFile{
			Data: []byte("Olá, [[shout .Name]]!\n"),
		},
	}

	engine := scaffold.NewEngine(
		scaffold.WithDelims("[[", "]]"),
		scaffold.WithFuncMap(template.FuncMap{
			"shout": func(s string) string { return s + "!" },
		}),
	)

	plan, err := engine.Plan(src, "/tmp/demo", map[string]any{"Name": "Go"}, scaffold.PlanOptions{
		DryRun: true,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("ações planejadas: %d (%s)\n", len(plan.Actions), plan.Actions[0].Kind)
}
```

## Referência Completa da API

### Constantes e erros sentinela

- `DefaultLeftDelim = "{{"`, `DefaultRightDelim = "}}"`, `DefaultTemplateSuffix = ".tmpl"`.
- `ErrPathTraversal` — tentativa de escrita fora de `targetDir` ou uso de `..`.
- `ErrConflict` — arquivo existente sob política `FailOnConflict`.
- `ErrInvalidPlan` — plano nulo ou inválido.
- `ErrTemplateRender` — erro ao analisar ou executar template.

### Tipos e opções

- `ActionKind`: `ActionCreate`, `ActionUpdate`, `ActionSkip`.
- `ConflictPolicy`: `SkipExisting`, `Overwrite`, `FailOnConflict`.
- `Option`: `WithDelims(left, right)`, `WithFuncMap(funcs)`, `WithTemplateSuffix(suffix)`.
- `Engine`: `NewEngine(opts...)`, `Plan(src fs.FS, targetDir string, vars map[string]any, opts PlanOptions) (*Plan, error)`, `Apply(plan *Plan) (*Report, error)`.
- `Apply(plan *Plan) (*Report, error)` (função de pacote).
- `PlanOptions`: `{Conflict, DryRun}`.
- `Action`: `{Kind, Source, Path, TargetPath, Content, Mode, Reason}`.
- `Plan`: `{TargetDir, Conflict, DryRun, Actions}`.
- `Report`: `{Created, Updated, Skipped, DryRun}` com `Total() int`.

### Helpers de casing (`DefaultFuncMap()`)

- `Lower(s)`, `Upper(s)`, `Slug(s)`, `Snake(s)`, `Pascal(s)`, `Camel(s)`.

## Testes Offline

```bash
cd core/scaffold && go test -race ./...
```

- Use `testing/fstest.MapFS` como fonte e `t.TempDir()` como destino.
- Sempre teste um caminho com `../escape` para confirmar `errors.Is(err, scaffold.ErrPathTraversal)`.
