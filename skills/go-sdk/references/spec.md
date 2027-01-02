# `core/spec` — Especificações Markdown e Checklists

Parser, validador e gerador de índice para especificações técnicas em Markdown com frontmatter YAML em **Go puro (stdlib)**. Extrai checklists (`- [ ]`, `- [x]`, `- [X]`) ignorando blocos de código, calcula progresso e gera tabela Markdown pronta para publicação.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/spec
```

Import path: `github.com/promovaweb/go-sdk/core/spec` (zero dependências externas).

## Quando Usar e Integrações

- **Documentação viva de engenharia**: validar status, campos obrigatórios e progresso de specs em pipelines de CI.
- **CLIs e dashboards**: carregar specs de disco ou `embed.FS` e exibir progresso consolidado.
- **Integrações recomendadas**:
  - `runtime/cli`: implementar subcomandos `spec list`, `spec check` e `spec index`.
  - `core/scaffold`: gerar novas specs a partir de templates com frontmatter padronizado.

## Exemplo Completo de Uso

```go
package main

import (
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/promovaweb/go-sdk/core/spec"
)

func main() {
	raw := `---
id: "001"
slug: auth-flow
title: Fluxo de Autenticação
status: in_progress
target_release: v1.0
modules: [core/identity, core/authz]
---

# Tarefas
- [x] Definir ator imutável
- [ ] Adicionar middleware HTTP
`
	doc, err := spec.Parse(strings.NewReader(raw))
	if err != nil {
		panic(err)
	}
	if errs := spec.Validate(doc); len(errs) > 0 {
		panic(errs[0])
	}
	fmt.Printf("%s: %d/%d (%.0f%%)\n",
		doc.Slug, doc.Progress.Done, doc.Progress.Total, doc.Progress.Percent)

	fsys := fstest.MapFS{
		"specs/001.md": &fstest.MapFile{Data: []byte(raw)},
	}
	docs, err := spec.LoadDir(fsys, "specs")
	if err != nil {
		panic(err)
	}
	fmt.Print(spec.RenderIndex(docs))
}
```

## Principais Tipos, Funções e Erros

### Constantes de Status

- `StatusDraft = "draft"`
- `StatusReady = "ready"`
- `StatusInProgress = "in_progress"`
- `StatusDone = "done"`
- `StatusBlocked = "blocked"`

### Tipos

- `Document`: `ID`, `Slug`, `Title`, `Status`, `TargetRelease`, `Modules`, `Meta`, `Body`, `Tasks`, `Progress`.
- `Task`: `Text`, `Done`, `Line`.
- `Progress`: `Total`, `Done`, `Pending`, `Percent`.
- `ValidationError`: `Field`, `Message`, `Error() string`.

### Funções

- `Parse(r io.Reader) (*Document, error)` — faz parse de frontmatter YAML + Markdown.
- `ParseFile(filePath string) (*Document, error)` — atalho para leitura em disco.
- `LoadDir(fsys fs.FS, dir string) ([]*Document, error)` — lê arquivos `.md` ordenados por `ID`, `Slug` e `Title`.
- `Validate(doc *Document) []ValidationError` — exige `ID`, `Slug`, `Title` e `Status` válido.
- `RenderIndex(docs []*Document) string` — gera tabela Markdown com escape de `|` e quebras de linha.

### Erros Sentinela

- `ErrNilReader` — reader passado para `Parse` é `nil`.
- `ErrNilFS` — `fs.FS` passado para `LoadDir` é `nil`.
- `ErrUnclosedFrontmatter` — frontmatter YAML sem fechamento `---` ou `...`.
- `ErrInvalidFrontmatter` — linha de frontmatter inválida.

## Regras de Parse e Verificação

- Remove BOM UTF-8 e normaliza `\r\n`/`\r` para `\n`.
- Suporta listas YAML inline (`modules: [a, b]`) e em bloco (`- item`).
- Ignora linhas `- [ ]` dentro de fences ```` ``` ```` ou `~~~`.
- `LoadDir` ignora subdiretórios e filtra `.md` de forma case-insensitive.

```bash
cd core/spec && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Referências

- README: https://github.com/promovaweb/go-sdk/blob/main/core/spec/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/spec.md
