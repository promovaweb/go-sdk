# Usar `workflow`

O módulo `github.com/promovaweb/go-sdk/infra/workflow` implementa um motor de workflows sequenciais e paralelos com compensação Saga em ordem reversa, timeout por etapa, estado compartilhado seguro para concorrência e persistência de relatórios usando apenas a biblioteca padrão do Go (`go 1.27`, zero dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/workflow
```

## Definição e Etapas

- `New(name)` cria uma `*Definition` com encadeamento fluente:
  - `.Step(Step{Name, Timeout, Run, Compensate})` adiciona uma etapa sequencial.
  - `.Parallel(name, steps...)` executa sub-etapas em paralelo com `sync.WaitGroup`, cancela o contexto das irmãs em caso de erro e compensa as sub-etapas já concluídas.
- `State` oferece `Get`, `Set`, `Delete` e `Snapshot` protegidos por `sync.RWMutex`.
- Erros sentinela: `ErrNotFound`, `ErrNilDefinition`, `ErrEmptyWorkflow`, `ErrInvalidStep`.

## Motor e Compensação Saga

- `NewEngine(opts ...EngineOption)` aceita `WithStore(StateStore)` e `WithIDGenerator(fn)`.
- `Execute(ctx, def, initial)` retorna `(ExecutionReport, error)`.
- Use `WithTenantID(ctx, tenantID)` para preencher `ExecutionReport.TenantID`.
- Quando uma etapa falha ou o contexto é cancelado, as funções `Compensate` das etapas concluídas executam em ordem reversa sob `context.WithoutCancel(ctx)`.
- Status possíveis: `StatusPending`, `StatusRunning`, `StatusCompleted`, `StatusFailed`, `StatusCompensated`, `StatusCompensateFailed`.

## Persistência

- `StateStore`: interface com `Save(ctx, ExecutionReport) error` e `Get(ctx, id string) (ExecutionReport, error)`.
- `NewMemoryStateStore()` fornece implementação em memória thread-safe com cópia defensiva de `Steps`.

## Verificação

```bash
cd workflow && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
