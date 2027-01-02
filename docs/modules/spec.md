# `core/spec` — Parser, Validador e Índice de Especificações Markdown

## Visão Geral e Casos de Uso

O pacote `core/spec` lê especificações técnicas em Markdown com frontmatter YAML opcional, extrai checklists (`- [ ]`, `- [x]`, `- [X]`), calcula progresso percentual, valida campos obrigatórios e gera uma tabela-índice Markdown pronta para publicação. É **stdlib pura** (zero dependências externas).

- **Termfy Go**: alimenta comandos `spec list`, `spec check` e `spec index` em CLIs de engenharia.
- **Full-Stack Go**: carrega especificações embutidas via `embed.FS` com `LoadDir` para exibir painéis de progresso.
- **Laravel Go**: padroniza validação de status (`draft`, `ready`, `in_progress`, `done`, `blocked`) em pipelines de CI.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/spec
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Frontmatter tolerante e seguro**: remove BOM UTF-8, normaliza quebras de linha (`\r\n`/`\r` → `\n`) e exige delimitador de fechamento (`---` ou `...`), retornando `ErrUnclosedFrontmatter` em documentos malformados.
- **Listas YAML inline e em bloco**: suporta `modules: [a, b]` e listas indentadas com `- item`.
- **Checklists fora de blocos de código**: ignora linhas dentro de fences ```` ``` ```` ou `~~~` para evitar falsos positivos em exemplos.
- **Leitura segura sobre `fs.FS`**: `LoadDir` ignora subdiretórios, filtra `.md` (case-insensitive) e ordena deterministicamente por `ID`, `Slug` e `Title`.
- **Escape de células Markdown**: `RenderIndex` substitui `\n` por espaço e escapa `|` como `\|` para não quebrar tabelas.

## Exemplos Completos de Código em Go

### Exemplo 1: Parse, validação e cálculo de progresso

```go
package main

import (
	"fmt"
	"strings"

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
	fmt.Printf("%s: %d/%d (%.0f%%)\n", doc.Slug, doc.Progress.Done, doc.Progress.Total, doc.Progress.Percent)
}
```

### Exemplo 2: Carregar diretório via `fs.FS` e renderizar índice

```go
package main

import (
	"fmt"
	"testing/fstest"

	"github.com/promovaweb/go-sdk/core/spec"
)

func main() {
	fsys := fstest.MapFS{
		"specs/001.md": &fstest.MapFile{
			Data: []byte("---\nid: 001\nslug: setup\ntitle: Setup inicial\nstatus: done\n---\n- [x] Criar go.mod\n"),
		},
	}

	docs, err := spec.LoadDir(fsys, "specs")
	if err != nil {
		panic(err)
	}
	fmt.Print(spec.RenderIndex(docs))
}
```

## Referência Completa da API

### Constantes de status

- `StatusDraft = "draft"`
- `StatusReady = "ready"`
- `StatusInProgress = "in_progress"`
- `StatusDone = "done"`
- `StatusBlocked = "blocked"`

### Erros sentinela

- `ErrNilReader` — reader passado para `Parse` é `nil`.
- `ErrNilFS` — `fs.FS` passado para `LoadDir` é `nil`.
- `ErrUnclosedFrontmatter` — frontmatter YAML sem fechamento `---` ou `...`.
- `ErrInvalidFrontmatter` — linha de frontmatter inválida.

### Tipos e funções

- `Document`: `{ID, Slug, Title, Status, TargetRelease, Modules, Meta, Body, Tasks, Progress}`.
- `Task`: `{Text, Done, Line}`.
- `Progress`: `{Total, Done, Pending, Percent}`.
- `ValidationError`: `{Field, Message}` com `Error() string`.
- `Parse(r io.Reader) (*Document, error)`.
- `ParseFile(filePath string) (*Document, error)`.
- `LoadDir(fsys fs.FS, dir string) ([]*Document, error)`.
- `Validate(doc *Document) []ValidationError`.
- `RenderIndex(docs []*Document) string`.

## Testes Offline

```bash
cd core/spec && go test -race ./...
```

- Use `strings.NewReader` para testar `Parse` e `testing/fstest.MapFS` para testar `LoadDir` sem depender de disco.
- Inclua casos de frontmatter não fechado, fences com `- [ ]` e validação de status inválido.
