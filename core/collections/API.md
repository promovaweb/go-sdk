# Referência Completa de API — `github.com/promovaweb/go-sdk/core/collections`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 11 tipo(s), 16 função(ões), 88 método(s), 0 constante(s), 0 variável(is)

## Pacote `collections`

```go
import "github.com/promovaweb/go-sdk/core/collections"
```

### Funções

```go
func Chunk[T any](items []T, size int) [][]T
```

- **Parâmetros:** `items []T`, `size int`
- **Retornos:** `[][]T`

Chunk divide items em sub-slices de tamanho máximo size.
Retorna nil se size <= 0 ou se items estiver vazio.

```go
func Filter[T any](items []T, predicate func(T) bool) []T
```

- **Parâmetros:** `items []T`, `predicate func(T) bool`
- **Retornos:** `[]T`

Filter retorna um novo slice contendo apenas os elementos para os quais predicate retorna true.

```go
func GroupBy[T any, K comparable](items []T, keyFn func(T) K) map[K][]T
```

- **Parâmetros:** `items []T`, `keyFn func(T) K`
- **Retornos:** `map[K][]T`

GroupBy agrupa os elementos de items em um mapa indexado pela chave retornada por keyFn.

```go
func Map[T, U any](items []T, fn func(T) U) []U
```

- **Parâmetros:** `items []T`, `fn func(T) U`
- **Retornos:** `[]U`

Map aplica fn a cada elemento de items e retorna um novo slice com os resultados.

```go
func Reduce[T, U any](items []T, initial U, fn func(U, T) U) U
```

- **Parâmetros:** `items []T`, `initial U`, `fn func(U, T) U`
- **Retornos:** `U`

Reduce acumula os elementos de items em um único valor a partir de initial.

```go
func Unique[T comparable](items []T) []T
```

- **Parâmetros:** `items []T`
- **Retornos:** `[]T`

Unique retorna um novo slice sem elementos duplicados, preservando a ordem da primeira ocorrência.

### Tipos

#### `type Deque` (struct)

```go
type Deque[T any] struct {
	buf   []T
	head  int
	count int
}
```

Deque é uma fila de duas pontas (double-ended queue) genérica baseada em buffer circular.

**Construtores:**

```go
func NewDeque[T any]() *Deque[T]
```

- **Retornos:** `*Deque[T]`

NewDeque cria um novo deque vazio.

**Métodos:**

```go
func (d *Deque[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre os elementos do deque da frente para o final.

```go
func (d *Deque[T]) Clear()
```

Clear remove todos os elementos do deque.

```go
func (d *Deque[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se o deque está vazio.

```go
func (d *Deque[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos no deque.

```go
func (d *Deque[T]) PeekBack() (T, bool)
```

- **Retornos:** `T`, `bool`

PeekBack retorna o elemento do final do deque sem removê-lo.

```go
func (d *Deque[T]) PeekFront() (T, bool)
```

- **Retornos:** `T`, `bool`

PeekFront retorna o elemento do início do deque sem removê-lo.

```go
func (d *Deque[T]) PopBack() (T, bool)
```

- **Retornos:** `T`, `bool`

PopBack remove e retorna o elemento do final do deque.

```go
func (d *Deque[T]) PopFront() (T, bool)
```

- **Retornos:** `T`, `bool`

PopFront remove e retorna o elemento do início do deque.

```go
func (d *Deque[T]) PushBack(v T)
```

- **Parâmetros:** `v T`

PushBack insere um elemento no final do deque.

```go
func (d *Deque[T]) PushFront(v T)
```

- **Parâmetros:** `v T`

PushFront insere um elemento no início do deque.

#### `type List` (struct)

```go
type List[T any] struct {
	head *Node[T]
	tail *Node[T]
	len  int
}
```

List é uma lista duplamente encadeada genérica.

**Construtores:**

```go
func NewList[T any]() *List[T]
```

- **Retornos:** `*List[T]`

NewList cria uma nova lista duplamente encadeada vazia.

**Métodos:**

```go
func (l *List[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre os valores da lista do início ao fim.

```go
func (l *List[T]) Back() *Node[T]
```

- **Retornos:** `*Node[T]`

Back retorna o último nó da lista ou nil se estiver vazia.

```go
func (l *List[T]) Clear()
```

Clear remove todos os nós da lista.

```go
func (l *List[T]) Find(predicate func(T) bool) *Node[T]
```

- **Parâmetros:** `predicate func(T) bool`
- **Retornos:** `*Node[T]`

Find percorre a lista do início ao fim e retorna o primeiro nó que satisfaz predicate.

```go
func (l *List[T]) Front() *Node[T]
```

- **Retornos:** `*Node[T]`

Front retorna o primeiro nó da lista ou nil se estiver vazia.

```go
func (l *List[T]) InsertAfter(v T, mark *Node[T]) *Node[T]
```

- **Parâmetros:** `v T`, `mark *Node[T]`
- **Retornos:** `*Node[T]`

InsertAfter insere um valor imediatamente após mark e retorna o nó criado.
Retorna nil se mark for nil ou não pertencer a esta lista.

```go
func (l *List[T]) InsertBefore(v T, mark *Node[T]) *Node[T]
```

- **Parâmetros:** `v T`, `mark *Node[T]`
- **Retornos:** `*Node[T]`

InsertBefore insere um valor imediatamente antes de mark e retorna o nó criado.
Retorna nil se mark for nil ou não pertencer a esta lista.

```go
func (l *List[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se a lista está vazia.

```go
func (l *List[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos na lista.

```go
func (l *List[T]) PushBack(v T) *Node[T]
```

- **Parâmetros:** `v T`
- **Retornos:** `*Node[T]`

PushBack insere um valor no final da lista e retorna o nó criado.

```go
func (l *List[T]) PushFront(v T) *Node[T]
```

- **Parâmetros:** `v T`
- **Retornos:** `*Node[T]`

PushFront insere um valor no início da lista e retorna o nó criado.

```go
func (l *List[T]) Remove(n *Node[T]) T
```

- **Parâmetros:** `n *Node[T]`
- **Retornos:** `T`

Remove remove o nó da lista e retorna seu valor.
Se n for nil ou não pertencer a esta lista, retorna o valor zero de T.

#### `type Node` (struct)

```go
type Node[T any] struct {
	Value T
	prev  *Node[T]
	next  *Node[T]
	list  *List[T]
}
```

Node representa um nó de uma List duplamente encadeada.

**Campos:**

- `Value` (`T`)

**Métodos:**

```go
func (n *Node[T]) Next() *Node[T]
```

- **Retornos:** `*Node[T]`

Next retorna o próximo nó na lista ou nil se for o último.

```go
func (n *Node[T]) Prev() *Node[T]
```

- **Retornos:** `*Node[T]`

Prev retorna o nó anterior na lista ou nil se for o primeiro.

#### `type PriorityQueue` (struct)

```go
type PriorityQueue[T any] struct {
	items []T
	less  func(a, b T) bool
}
```

PriorityQueue é uma fila de prioridade genérica baseada em heap binário.
O elemento com maior prioridade é aquele considerado menor segundo a função less(a, b).

**Construtores:**

```go
func NewPriorityQueue[T any](less func(a, b T) bool) *PriorityQueue[T]
```

- **Parâmetros:** `less func(a, b T) bool`
- **Retornos:** `*PriorityQueue[T]`

NewPriorityQueue cria uma fila de prioridade usando a função de comparação less.
Entra em panic se less for nil.

**Métodos:**

```go
func (pq *PriorityQueue[T]) Clear()
```

Clear remove todos os elementos da fila de prioridade.

```go
func (pq *PriorityQueue[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se a fila de prioridade está vazia.

```go
func (pq *PriorityQueue[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos na fila de prioridade.

```go
func (pq *PriorityQueue[T]) Peek() (T, bool)
```

- **Retornos:** `T`, `bool`

Peek retorna o elemento de maior prioridade sem removê-lo.

```go
func (pq *PriorityQueue[T]) Pop() (T, bool)
```

- **Retornos:** `T`, `bool`

Pop remove e retorna o elemento de maior prioridade.
Retorna o valor zero de T e false se a fila estiver vazia.

```go
func (pq *PriorityQueue[T]) Push(v T)
```

- **Parâmetros:** `v T`

Push insere um elemento na fila de prioridade.

#### `type Queue` (struct)

```go
type Queue[T any] struct {
	items []T
	head  int
}
```

Queue é uma fila FIFO (First-In, First-Out) genérica.

**Construtores:**

```go
func NewQueue[T any]() *Queue[T]
```

- **Retornos:** `*Queue[T]`

NewQueue cria uma nova fila vazia.

**Métodos:**

```go
func (q *Queue[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre os elementos da fila na ordem FIFO.

```go
func (q *Queue[T]) Clear()
```

Clear remove todos os elementos da fila.

```go
func (q *Queue[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se a fila está vazia.

```go
func (q *Queue[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos na fila.

```go
func (q *Queue[T]) Peek() (T, bool)
```

- **Retornos:** `T`, `bool`

Peek retorna o elemento da frente da fila sem removê-lo.
Retorna o valor zero de T e false se a fila estiver vazia.

```go
func (q *Queue[T]) Pop() (T, bool)
```

- **Retornos:** `T`, `bool`

Pop remove e retorna o elemento da frente da fila.
Retorna o valor zero de T e false se a fila estiver vazia.

```go
func (q *Queue[T]) Push(v T)
```

- **Parâmetros:** `v T`

Push adiciona um elemento ao final da fila.

#### `type RingBuffer` (struct)

```go
type RingBuffer[T any] struct {
	buf   []T
	head  int
	count int
}
```

RingBuffer é um buffer circular genérico de capacidade fixa.

**Construtores:**

```go
func NewRingBuffer[T any](capacity int) *RingBuffer[T]
```

- **Parâmetros:** `capacity int`
- **Retornos:** `*RingBuffer[T]`

NewRingBuffer cria um buffer circular com a capacidade informada.
Entra em panic se capacity <= 0.

**Métodos:**

```go
func (r *RingBuffer[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre os elementos do mais antigo para o mais recente.

```go
func (r *RingBuffer[T]) Cap() int
```

- **Retornos:** `int`

Cap retorna a capacidade fixa do buffer.

```go
func (r *RingBuffer[T]) Clear()
```

Clear remove todos os elementos do buffer.

```go
func (r *RingBuffer[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se o buffer está vazio.

```go
func (r *RingBuffer[T]) IsFull() bool
```

- **Retornos:** `bool`

IsFull informa se o buffer atingiu a capacidade máxima.

```go
func (r *RingBuffer[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade atual de elementos no buffer.

```go
func (r *RingBuffer[T]) Peek() (T, bool)
```

- **Retornos:** `T`, `bool`

Peek retorna o elemento mais antigo do buffer sem removê-lo.

```go
func (r *RingBuffer[T]) Pop() (T, bool)
```

- **Retornos:** `T`, `bool`

Pop remove e retorna o elemento mais antigo do buffer.

```go
func (r *RingBuffer[T]) Push(v T)
```

- **Parâmetros:** `v T`

Push insere um elemento no buffer. Se estiver cheio, sobrescreve o elemento mais antigo.

```go
func (r *RingBuffer[T]) TryPush(v T) bool
```

- **Parâmetros:** `v T`
- **Retornos:** `bool`

TryPush tenta inserir um elemento no buffer sem sobrescrever.
Retorna false se o buffer já estiver cheio.

```go
func (r *RingBuffer[T]) Values() []T
```

- **Retornos:** `[]T`

Values retorna uma cópia dos elementos do mais antigo para o mais recente.

#### `type Set` (struct)

```go
type Set[T comparable] struct {
	items map[T]struct{}
}
```

Set é um conjunto genérico de elementos únicos comparáveis.

**Construtores:**

```go
func NewSet[T comparable](items ...T) *Set[T]
```

- **Parâmetros:** `items ...T`
- **Retornos:** `*Set[T]`

NewSet cria um novo conjunto contendo os elementos iniciais informados.

**Métodos:**

```go
func (s *Set[T]) Add(items ...T)
```

- **Parâmetros:** `items ...T`

Add adiciona um ou mais elementos ao conjunto.

```go
func (s *Set[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre todos os elementos do conjunto.

```go
func (s *Set[T]) Clear()
```

Clear remove todos os elementos do conjunto.

```go
func (s *Set[T]) Difference(other *Set[T]) *Set[T]
```

- **Parâmetros:** `other *Set[T]`
- **Retornos:** `*Set[T]`

Difference retorna um novo conjunto contendo os elementos presentes em s que não estão em other.

```go
func (s *Set[T]) Has(v T) bool
```

- **Parâmetros:** `v T`
- **Retornos:** `bool`

Has informa se o elemento pertence ao conjunto.

```go
func (s *Set[T]) Intersect(other *Set[T]) *Set[T]
```

- **Parâmetros:** `other *Set[T]`
- **Retornos:** `*Set[T]`

Intersect retorna um novo conjunto contendo apenas os elementos presentes em s e other.

```go
func (s *Set[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se o conjunto está vazio.

```go
func (s *Set[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos no conjunto.

```go
func (s *Set[T]) Remove(items ...T)
```

- **Parâmetros:** `items ...T`

Remove remove um ou mais elementos do conjunto.

```go
func (s *Set[T]) Union(other *Set[T]) *Set[T]
```

- **Parâmetros:** `other *Set[T]`
- **Retornos:** `*Set[T]`

Union retorna um novo conjunto contendo todos os elementos de s e other.

```go
func (s *Set[T]) Values() []T
```

- **Retornos:** `[]T`

Values retorna um slice contendo todos os elementos do conjunto.

#### `type Stack` (struct)

```go
type Stack[T any] struct {
	items []T
}
```

Stack é uma pilha LIFO (Last-In, First-Out) genérica.

**Construtores:**

```go
func NewStack[T any]() *Stack[T]
```

- **Retornos:** `*Stack[T]`

NewStack cria uma nova pilha vazia.

**Métodos:**

```go
func (s *Stack[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre os elementos do topo para a base (ordem LIFO).

```go
func (s *Stack[T]) Clear()
```

Clear remove todos os elementos da pilha.

```go
func (s *Stack[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se a pilha está vazia.

```go
func (s *Stack[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos na pilha.

```go
func (s *Stack[T]) Peek() (T, bool)
```

- **Retornos:** `T`, `bool`

Peek retorna o elemento do topo da pilha sem removê-lo.

```go
func (s *Stack[T]) Pop() (T, bool)
```

- **Retornos:** `T`, `bool`

Pop remove e retorna o elemento do topo da pilha.
Retorna o valor zero de T e false se a pilha estiver vazia.

```go
func (s *Stack[T]) Push(v T)
```

- **Parâmetros:** `v T`

Push empilha um elemento no topo da pilha.

#### `type SyncQueue` (struct)

```go
type SyncQueue[T any] struct {
	mu sync.RWMutex
	q  Queue[T]
}
```

SyncQueue é um wrapper thread-safe para Queue protegido por sync.RWMutex.

**Construtores:**

```go
func NewSyncQueue[T any]() *SyncQueue[T]
```

- **Retornos:** `*SyncQueue[T]`

NewSyncQueue cria uma nova fila thread-safe vazia.

**Métodos:**

```go
func (sq *SyncQueue[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre um snapshot dos elementos da fila na ordem FIFO.

```go
func (sq *SyncQueue[T]) Clear()
```

Clear remove todos os elementos da fila.

```go
func (sq *SyncQueue[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se a fila está vazia.

```go
func (sq *SyncQueue[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos na fila.

```go
func (sq *SyncQueue[T]) Peek() (T, bool)
```

- **Retornos:** `T`, `bool`

Peek retorna o elemento da frente da fila sem removê-lo.

```go
func (sq *SyncQueue[T]) Pop() (T, bool)
```

- **Retornos:** `T`, `bool`

Pop remove e retorna o elemento da frente da fila.

```go
func (sq *SyncQueue[T]) Push(v T)
```

- **Parâmetros:** `v T`

Push adiciona um elemento ao final da fila.

#### `type SyncSet` (struct)

```go
type SyncSet[T comparable] struct {
	mu  sync.RWMutex
	set *Set[T]
}
```

SyncSet é um wrapper thread-safe para Set protegido por sync.RWMutex.

**Construtores:**

```go
func NewSyncSet[T comparable](items ...T) *SyncSet[T]
```

- **Parâmetros:** `items ...T`
- **Retornos:** `*SyncSet[T]`

NewSyncSet cria um novo conjunto thread-safe com os elementos iniciais informados.

**Métodos:**

```go
func (ss *SyncSet[T]) Add(items ...T)
```

- **Parâmetros:** `items ...T`

Add adiciona um ou mais elementos ao conjunto.

```go
func (ss *SyncSet[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre um snapshot dos elementos do conjunto.

```go
func (ss *SyncSet[T]) Clear()
```

Clear remove todos os elementos do conjunto.

```go
func (ss *SyncSet[T]) Has(v T) bool
```

- **Parâmetros:** `v T`
- **Retornos:** `bool`

Has informa se o elemento pertence ao conjunto.

```go
func (ss *SyncSet[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se o conjunto está vazio.

```go
func (ss *SyncSet[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos no conjunto.

```go
func (ss *SyncSet[T]) Remove(items ...T)
```

- **Parâmetros:** `items ...T`

Remove remove um ou mais elementos do conjunto.

```go
func (ss *SyncSet[T]) Values() []T
```

- **Retornos:** `[]T`

Values retorna um slice snapshot com todos os elementos do conjunto.

#### `type SyncStack` (struct)

```go
type SyncStack[T any] struct {
	mu sync.RWMutex
	s  Stack[T]
}
```

SyncStack é um wrapper thread-safe para Stack protegido por sync.RWMutex.

**Construtores:**

```go
func NewSyncStack[T any]() *SyncStack[T]
```

- **Retornos:** `*SyncStack[T]`

NewSyncStack cria uma nova pilha thread-safe vazia.

**Métodos:**

```go
func (ss *SyncStack[T]) All() iter.Seq[T]
```

- **Retornos:** `iter.Seq[T]`

All retorna um iterador sobre um snapshot dos elementos da pilha na ordem LIFO.

```go
func (ss *SyncStack[T]) Clear()
```

Clear remove todos os elementos da pilha.

```go
func (ss *SyncStack[T]) IsEmpty() bool
```

- **Retornos:** `bool`

IsEmpty informa se a pilha está vazia.

```go
func (ss *SyncStack[T]) Len() int
```

- **Retornos:** `int`

Len retorna a quantidade de elementos na pilha.

```go
func (ss *SyncStack[T]) Peek() (T, bool)
```

- **Retornos:** `T`, `bool`

Peek retorna o elemento do topo da pilha sem removê-lo.

```go
func (ss *SyncStack[T]) Pop() (T, bool)
```

- **Retornos:** `T`, `bool`

Pop remove e retorna o elemento do topo da pilha.

```go
func (ss *SyncStack[T]) Push(v T)
```

- **Parâmetros:** `v T`

Push empilha um elemento no topo da pilha.

