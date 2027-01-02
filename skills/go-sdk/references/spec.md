# Usar `spec`

O módulo `github.com/promovaweb/go-sdk/core/spec` fornece parser de especificações Markdown + frontmatter YAML, extração de checklists com cálculo de progresso, validação e geração de tabela de índice (`go 1.27`, stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/spec
```

## Tipos Principais

- `Document`: `ID`, `Slug`, `Title`, `Status`, `TargetRelease`, `Modules`, `Meta`, `Body`, `Tasks`, `Progress`.
- `Task`: `Text`, `Done`, `Line` (extraído de `- [ ]`, `- [x]`, `- [X]`, ignorando code fences).
- `Progress`: `Total`, `Done`, `Pending`, `Percent`.
- `ValidationError`: `Field`, `Message`, `Error() string`.
- Constantes de status: `StatusDraft`, `StatusReady`, `StatusInProgress`, `StatusDone`, `StatusBlocked`.

## Funções

- `Parse(r io.Reader) (*Document, error)` e `ParseFile(path string) (*Document, error)`.
- `LoadDir(fsys fs.FS, dir string) ([]*Document, error)`: carrega arquivos `.md` do diretório ordenados por `ID`.
- `Validate(doc *Document) []ValidationError`: exige `ID`, `Slug`, `Title` e `Status` válido.
- `RenderIndex(docs []*Document) string`: gera tabela Markdown de índice de specs.

## Verificação

```bash
cd core/spec && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
