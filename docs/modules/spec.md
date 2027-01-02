# Módulo `spec`

O módulo `github.com/promovaweb/go-sdk/core/spec` implementa parser, validador, calculador de progresso e gerador de índice para especificações técnicas em Markdown com frontmatter YAML, usando apenas a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/spec
```

- **Import path:** `github.com/promovaweb/go-sdk/core/spec`
- **Go:** `1.27+`
- **Dependências:** apenas biblioteca padrão do Go.

---

## Formato de Especificação

Cada arquivo `.md` pode iniciar com frontmatter YAML delimitado por `---`:

```markdown
---
id: "0048"
slug: core-spec
title: Módulo core/spec
status: in_progress
target_release: v0.15.0
modules:
  - core/spec
---

# Spec 0048

- [x] Implementar parser
- [ ] Escrever documentação
```

O parser suporta:

- Campos canônicos: `id`, `slug`, `title`, `status`, `target_release` (ou `target-release` / `release`) e `modules`.
- Listas YAML em bloco (`- item`) e inline (`[a, b]`).
- Metadados extras preservados no mapa `Document.Meta`.
- Valores com aspas simples ou duplas e comentários `#`.

---

## Checklists e Progresso

O parser extrai todos os itens de checklist Markdown (`- [ ]`, `- [x]`, `- [X]`) do corpo do documento, ignorando blocos de código cercados (` ``` ` ou `~~~`).

Cada item vira um `Task` com `Text`, `Done` e `Line` (linha 1-indexed no documento). O campo `Document.Progress` é calculado automaticamente com `Total`, `Done`, `Pending` e `Percent`.

---

## Carregamento, Validação e Índice

- `Parse(r io.Reader) (*Document, error)`: faz parsing a partir de qualquer `io.Reader`.
- `ParseFile(path string) (*Document, error)`: faz parsing de um arquivo em disco.
- `LoadDir(fsys fs.FS, dir string) ([]*Document, error)`: carrega os arquivos `.md` de `dir` ordenados por `ID`.
- `Validate(doc *Document) []ValidationError`: exige `ID`, `Slug`, `Title` e `Status` entre `draft`, `ready`, `in_progress`, `done` ou `blocked`.
- `RenderIndex(docs []*Document) string`: gera uma tabela Markdown limpa com ID, Slug, Title, Status, Release e Progress.
