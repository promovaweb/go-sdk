# Módulo `workflow`

O módulo `github.com/promovaweb/go-sdk/infra/workflow` implementa um motor de workflows sequenciais e paralelos com compensação automática no padrão Saga, timeout por etapa, estado compartilhado seguro para concorrência e persistência de estado via interface `StateStore`, usando apenas a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/infra/workflow
```

- **Import path:** `github.com/promovaweb/go-sdk/infra/workflow`
- **Go:** `1.27+`
- **Dependências externas:** nenhuma (apenas standard library).

---

## Arquitetura e Garantias

1. **Definição reutilizável (`Definition`):** criada com `workflow.New(name)` e encadeamento de `.Step(...)` e `.Parallel(name, steps...)`. Após montada, a mesma `Definition` pode ser executada concorrentemente por múltiplas goroutines no `Engine`.
2. **Estado concorrente (`State`):** protegido por `sync.RWMutex`, oferece `Get`, `Set`, `Delete` e `Snapshot` (que retorna um clone via `maps.Clone` para evitar mutação externa do mapa interno).
3. **Timeout por etapa:** quando `Step.Timeout > 0`, o motor deriva um `context.WithTimeout` específico para aquela etapa (tanto em `Run` quanto em `Compensate`).
4. **Execução paralela coordenada:** `Parallel` executa as sub-etapas com `sync.WaitGroup` sob um `context.WithCancel` derivado. Se qualquer sub-etapa falhar, o contexto do estágio é cancelado para interromper as irmãs; o motor aguarda todas as goroutines encerrarem antes de iniciar a compensação, evitando corridas no `State`.
5. **Compensação Saga em ordem reversa:** em caso de falha ou cancelamento do contexto pai, o motor executa `Compensate` de todas as etapas já concluídas em ordem reversa usando `context.WithoutCancel(ctx)`, garantindo que o rollback rode mesmo quando o contexto original foi cancelado.
6. **Persistência desacoplada (`StateStore`):** o motor grava o `ExecutionReport` no início, a cada estágio concluído e no encerramento (incluindo falhas e compensações). `MemoryStateStore` entrega uma implementação em memória segura para concorrência com cópia defensiva de `Steps`.

---

## Comportamento de Falha e Compensação

1. **Falha sem compensadores:** quando a primeira etapa falha ou nenhuma etapa concluída possui `Compensate`, o relatório finaliza com `StatusFailed`.
2. **Falha com rollback completo:** quando todas as funções `Compensate` executam sem erro, as etapas compensadas recebem `StatusCompensated` e o relatório finaliza com `StatusCompensated`.
3. **Falha parcial na compensação:** se uma função `Compensate` retornar erro, a etapa recebe `StatusCompensateFailed` com `CompensationError` preenchido, o motor continua compensando as etapas anteriores restantes (best-effort) e o relatório finaliza com `StatusCompensateFailed`, retornando os erros combinados via `errors.Join`.
4. **Multi-tenancy:** use `workflow.WithTenantID(ctx, tenantID)` antes de chamar `engine.Execute` para registrar automaticamente `ExecutionReport.TenantID`.

---

## Testes Offline

A suíte cobre execução sequencial, rollback Saga em ordem reversa, falha de compensação, estágio paralelo (sucesso e falha parcial), timeout de etapa, cancelamento de contexto, `MemoryStateStore`, validações e execuções concorrentes com detector de race:

```bash
cd workflow && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
