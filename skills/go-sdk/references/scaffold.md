# Usar `scaffold`

O módulo `github.com/promovaweb/go-sdk/core/scaffold` implementa um motor de geração de projetos e arquivos por templates sobre `fs.FS` e `text/template` (`go 1.27`, stdlib pura).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/scaffold
```

## Tipos Principais

- `Engine`: `NewEngine(WithDelims(left, right), WithFuncMap(funcs), WithTemplateSuffix(suffix))`.
- `ActionKind`: `ActionCreate`, `ActionUpdate`, `ActionSkip`.
- `ConflictPolicy`: `SkipExisting`, `Overwrite`, `FailOnConflict`.
- `PlanOptions`: `Conflict`, `DryRun`.
- `Plan`: `TargetDir`, `Conflict`, `DryRun`, `Actions []Action`.
- `Report`: `Created`, `Updated`, `Skipped`, `DryRun`, `Total() int`.

## Helpers Embutidos

- `DefaultFuncMap()`: `lower`, `upper`, `slug`, `camel`, `pascal`, `snake`.

## Fluxo Padrão

1. `plan, err := eng.Plan(srcFS, targetDir, vars, scaffold.PlanOptions{Conflict: scaffold.SkipExisting})`
2. `report, err := eng.Apply(plan)`

Proteção contra path traversal (`ErrPathTraversal`), políticas de conflito (`ErrConflict`) e gravação atômica (temp + rename) são aplicadas automaticamente.

## Verificação

```bash
cd core/scaffold && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
