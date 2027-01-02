# `core/collections` — Estruturas de Dados Genéricas

Módulo independente (`stdlib` pura, zero dependências externas) com estruturas de dados genéricas, iteradores `iter.Seq[T]`, wrappers thread-safe (`sync.RWMutex` com snapshot em `All()`) e utilitários funcionais para slices.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/collections
```

## Quando usar e integrações

- **Quando usar**: filas FIFO, pilhas LIFO, deques, filas de prioridade, buffers circulares de tamanho fixo, conjuntos (`Set`) e transformações de slice (`Map`, `Filter`, `Reduce`, `Chunk`, `Unique`, `GroupBy`) sem dependências de terceiros.
- **Integrações recomendadas**:
  - `runtime/agentrun` ou CLIs usando `RingBuffer[T]` para reter apenas as últimas `N` linhas de log.
  - Pipelines concorrentes usando `SyncQueue[T]`, `SyncStack[T]` e `SyncSet[T]`.

## Exemplo completo de uso

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/collections"
)

func main() {
	// Fila thread-safe com iteração segura por snapshot
	q := collections.NewSyncQueue[string]()
	q.Push("job-1")
	q.Push("job-2")
	q.Push("job-3")

	for item := range q.All() {
		fmt.Println("snapshot:", item)
	}
	if head, ok := q.Pop(); ok {
		fmt.Printf("pop=%s restantes=%d\n", head, q.Len())
	}

	// Conjunto thread-safe para deduplicação
	seen := collections.NewSyncSet("a", "b")
	seen.Add("b", "c")
	seen.Remove("a")
	fmt.Printf("tem c=%v len=%d valores=%v\n", seen.Has("c"), seen.Len(), seen.Values())

	// RingBuffer de capacidade fixa
	rb := collections.NewRingBuffer[string](2)
	rb.Push("l1")
	rb.Push("l2")
	rb.Push("l3") // sobrescreve l1
	fmt.Println("ring:", rb.Values())

	// Utilitários de slice
	nums := []int{1, 2, 2, 3, 4, 5}
	uniq := collections.Unique(nums)
	chunks := collections.Chunk(uniq, 2)
	fmt.Printf("unique=%v chunks=%v\n", uniq, chunks)
}
```

## Referência da API

### Filas e buffers

- `NewQueue[T]()`: `Push`, `Pop`, `Peek`, `Len`, `IsEmpty`, `Clear`, `All() iter.Seq[T]`.
- `NewDeque[T]()`: `PushFront`, `PushBack`, `PopFront`, `PopBack`, `PeekFront`, `PeekBack`, `Len`, `IsEmpty`, `Clear`, `All() iter.Seq[T]`.
- `NewPriorityQueue[T](less func(a, b T) bool)`: `Push`, `Pop`, `Peek`, `Len`, `IsEmpty`, `Clear`.
- `NewRingBuffer[T](capacity int)`: `Push` (sobrescreve o mais antigo), `TryPush`, `Pop`, `Peek`, `Len`, `Cap`, `Values`, `All() iter.Seq[T]`.

### Pilhas, listas e conjuntos

- `NewStack[T]()`: `Push`, `Pop`, `Peek`, `Len`, `IsEmpty`, `Clear`, `All() iter.Seq[T]` (ordem LIFO).
- `NewList[T]()`: `PushFront`, `PushBack`, `InsertBefore`, `InsertAfter`, `Remove`, `Find`, `Len`, `All() iter.Seq[T]`.
- `NewSet[T comparable](items ...T)`: `Add`, `Remove`, `Has`, `Len`, `IsEmpty`, `Clear`, `Union`, `Intersect`, `Difference`, `Values`, `All() iter.Seq[T]`.

### Wrappers thread-safe (`sync.RWMutex`)

- `NewSyncQueue[T]()`: `Push(v T)`, `Pop() (T, bool)`, `Peek() (T, bool)`, `Len() int`, `IsEmpty() bool`, `Clear()`, `All() iter.Seq[T]`.
- `NewSyncStack[T]()`: `Push(v T)`, `Pop() (T, bool)`, `Peek() (T, bool)`, `Len() int`, `IsEmpty() bool`, `Clear()`, `All() iter.Seq[T]`.
- `NewSyncSet[T comparable](items ...T)`: `Add(items ...T)`, `Remove(items ...T)`, `Has(v T) bool`, `Len() int`, `IsEmpty() bool`, `Clear()`, `Values() []T`, `All() iter.Seq[T]`.
- `All()` nos wrappers `Sync*` captura um snapshot antes de liberar o lock, evitando deadlocks durante iteração.

### Utilitários de slice

- `Map`, `Filter`, `Reduce`, `Chunk`, `Unique`, `GroupBy`.

## Verificação

```bash
cd core/collections && GOWORK=off go vet ./... && GOWORK=off go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/core/collections/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/collections.md
