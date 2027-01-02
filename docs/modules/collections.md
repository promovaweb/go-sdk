# `core/collections` — Estruturas de Dados Genéricas (Stdlib Pura)

## Visão Geral e Casos de Uso

O pacote `core/collections` oferece estruturas de dados genéricas e zero dependências externas: `Queue[T]`, `Stack[T]`, `List[T]`, `Deque[T]`, `PriorityQueue[T]`, `RingBuffer[T]`, `Set[T]` e variantes thread-safe (`SyncQueue[T]`, `SyncStack[T]`, `SyncSet[T]`), além de utilitários para slices (`slices.go`) com suporte a iteradores Go (`iter.Seq[T]`).

- **Termfy Go**: buffers circulares (`RingBuffer`) para logs/histórico de comandos e filas thread-safe para tarefas de TUI.
- **Full-Stack Go**: conjuntos (`Set`, `SyncSet`) para deduplicação, filas de prioridade para agendamento em memória e helpers de slice.
- **Laravel Go**: estruturas reutilizáveis sem alocações desnecessárias nem dependências de terceiros.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/collections
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Variantes thread-safe com snapshot**: `SyncQueue`, `SyncStack` e `SyncSet` protegem estado com `sync.RWMutex`. O método `All()` captura um snapshot antes de liberar o lock e retorna `iter.Seq[T]`, evitando deadlocks durante iteração.
- **Inicialização segura**: `SyncQueue` e `SyncStack` são prontas para uso no valor zero; `SyncSet` inicializa o `Set` interno sob demanda (`ensureInitLocked`).
- **Segurança de tipos**: uso integral de generics Go (`[T any]` e `[T comparable]`), eliminando type assertions em runtime.

## Exemplos Completos de Código em Go

### Exemplo 1: `SyncQueue[T]` e iteração segura por snapshot

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/collections"
)

func main() {
	q := collections.NewSyncQueue[string]()
	q.Push("job-1")
	q.Push("job-2")
	q.Push("job-3")

	for item := range q.All() {
		fmt.Println("snapshot:", item)
	}

	if head, ok := q.Pop(); ok {
		fmt.Println("pop:", head, "restantes:", q.Len())
	}
}
```

### Exemplo 2: `SyncSet[T]` para deduplicação concorrente

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/collections"
)

func main() {
	seen := collections.NewSyncSet("a", "b")
	seen.Add("b", "c")
	seen.Remove("a")

	fmt.Println("tem c:", seen.Has("c"), "len:", seen.Len(), "valores:", seen.Values())
}
```

## Referência Completa da API

### Estruturas base

- `Queue[T]` — fila FIFO genérica.
- `Stack[T]` — pilha LIFO genérica.
- `List[T]` — lista genérica.
- `Deque[T]` — fila de duas pontas.
- `PriorityQueue[T]` — fila de prioridade genérica.
- `RingBuffer[T]` — buffer circular de capacidade fixa.
- `Set[T comparable]` — conjunto genérico.

### Wrappers thread-safe (`sync.go`)

- `SyncQueue[T]` / `NewSyncQueue[T]()`:
  - `Push(v T)`, `Pop() (T, bool)`, `Peek() (T, bool)`, `Len() int`, `IsEmpty() bool`, `Clear()`, `All() iter.Seq[T]`.
- `SyncStack[T]` / `NewSyncStack[T]()`:
  - `Push(v T)`, `Pop() (T, bool)`, `Peek() (T, bool)`, `Len() int`, `IsEmpty() bool`, `Clear()`, `All() iter.Seq[T]`.
- `SyncSet[T comparable]` / `NewSyncSet[T](items ...T)`:
  - `Add(items ...T)`, `Remove(items ...T)`, `Has(v T) bool`, `Len() int`, `IsEmpty() bool`, `Clear()`, `Values() []T`, `All() iter.Seq[T]`.

## Testes Offline

```bash
cd core/collections && go test -race ./...
```

- Dispare múltiplas goroutines chamando `Push`/`Pop`, `Add`/`Remove` e `All()` simultaneamente sob `-race` para validar segurança de concorrência.
