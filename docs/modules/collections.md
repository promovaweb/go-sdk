# Módulo `collections`

O módulo `github.com/promovaweb/go-sdk/core/collections` oferece estruturas de dados genéricas, iteradores `iter.Seq[T]`, wrappers thread-safe com `sync.RWMutex` e utilitários funcionais para slices, construído apenas com a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/collections
```

- **Import path:** `github.com/promovaweb/go-sdk/core/collections`
- **Go:** `1.27+`
- **Dependências:** nenhuma (stdlib pura).

---

## Estruturas Disponíveis

- **Filas (`queue.go`, `deque.go`, `priority_queue.go`, `ring.go`):**
  - `Queue[T]`: fila FIFO com compactação automática interna e iterador `All() iter.Seq[T]`.
  - `Deque[T]`: fila de duas pontas em buffer circular dinâmico (`PushFront`, `PushBack`, `PopFront`, `PopBack`, `PeekFront`, `PeekBack`, `All`).
  - `PriorityQueue[T]`: heap binário genérico configurado por função `less(a, b T) bool`.
  - `RingBuffer[T]`: buffer circular de capacidade fixa com `Push` (sobrescrita do mais antigo), `TryPush`, `Pop`, `Peek`, `Values` e `All`.
- **Pilhas, Listas e Conjuntos (`stack.go`, `list.go`, `set.go`):**
  - `Stack[T]`: pilha LIFO com iteração `All()` do topo para a base.
  - `List[T]`: lista duplamente encadeada com nós `Node[T]`, inserção relativa (`InsertBefore`, `InsertAfter`), `Remove`, `Find` e `All`.
  - `Set[T comparable]`: conjunto com `Union`, `Intersect`, `Difference`, `Values` e `All`.
- **Concorrência (`sync.go`):**
  - `SyncQueue[T]`, `SyncStack[T]` e `SyncSet[T comparable]` protegidos por `sync.RWMutex`, com `All()` operando sobre snapshot para evitar deadlocks durante a iteração.
- **Utilitários Funcionais (`slices.go`):**
  - `Map`, `Filter`, `Reduce`, `Chunk`, `Unique` e `GroupBy`.

---

## Testes Offline

```bash
cd collections && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
