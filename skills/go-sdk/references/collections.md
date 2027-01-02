# Usar `collections`

O módulo `github.com/promovaweb/go-sdk/core/collections` fornece estruturas de dados genéricas, iteradores `iter.Seq[T]`, wrappers thread-safe e utilitários funcionais para slices (`go 1.27`, stdlib pura, zero dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/collections
```

## Estruturas Principais

- **Filas:**
  - `NewQueue[T]()`: `Push`, `Pop`, `Peek`, `Len`, `IsEmpty`, `Clear`, `All() iter.Seq[T]`.
  - `NewDeque[T]()`: `PushFront`, `PushBack`, `PopFront`, `PopBack`, `PeekFront`, `PeekBack`, `Len`, `IsEmpty`, `Clear`, `All()`.
  - `NewPriorityQueue[T](less func(a, b T) bool)`: `Push`, `Pop`, `Peek`, `Len`, `IsEmpty`, `Clear`.
  - `NewRingBuffer[T](capacity int)`: `Push` (sobrescreve mais antigo), `TryPush`, `Pop`, `Peek`, `Len`, `Cap`, `Values`, `All()`.
- **Pilhas, Listas e Conjuntos:**
  - `NewStack[T]()`: `Push`, `Pop`, `Peek`, `Len`, `IsEmpty`, `Clear`, `All()` (ordem LIFO).
  - `NewList[T]()`: `PushFront`, `PushBack`, `InsertBefore`, `InsertAfter`, `Remove`, `Find`, `Len`, `All()`.
  - `NewSet[T comparable](items ...T)`: `Add`, `Remove`, `Has`, `Len`, `Union`, `Intersect`, `Difference`, `Values`, `All()`.
- **Wrappers Concorrentes (`sync.RWMutex`):**
  - `NewSyncQueue[T]()`, `NewSyncStack[T]()`, `NewSyncSet[T comparable](items ...T)`.
- **Utilitários de Slice:**
  - `Map`, `Filter`, `Reduce`, `Chunk`, `Unique`, `GroupBy`.

## Verificação

```bash
cd collections && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
