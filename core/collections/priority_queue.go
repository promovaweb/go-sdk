package collections

// PriorityQueue é uma fila de prioridade genérica baseada em heap binário.
// O elemento com maior prioridade é aquele considerado menor segundo a função less(a, b).
type PriorityQueue[T any] struct {
	items []T
	less  func(a, b T) bool
}

// NewPriorityQueue cria uma fila de prioridade usando a função de comparação less.
// Entra em panic se less for nil.
func NewPriorityQueue[T any](less func(a, b T) bool) *PriorityQueue[T] {
	if less == nil {
		panic("collections: less function must not be nil")
	}
	return &PriorityQueue[T]{less: less}
}

// Push insere um elemento na fila de prioridade.
func (pq *PriorityQueue[T]) Push(v T) {
	pq.items = append(pq.items, v)
	pq.siftUp(len(pq.items) - 1)
}

// Pop remove e retorna o elemento de maior prioridade.
// Retorna o valor zero de T e false se a fila estiver vazia.
func (pq *PriorityQueue[T]) Pop() (T, bool) {
	if len(pq.items) == 0 {
		var zero T
		return zero, false
	}
	top := pq.items[0]
	last := len(pq.items) - 1
	pq.items[0] = pq.items[last]
	var zero T
	pq.items[last] = zero
	pq.items = pq.items[:last]
	if len(pq.items) > 0 {
		pq.siftDown(0)
	}
	return top, true
}

// Peek retorna o elemento de maior prioridade sem removê-lo.
func (pq *PriorityQueue[T]) Peek() (T, bool) {
	if len(pq.items) == 0 {
		var zero T
		return zero, false
	}
	return pq.items[0], true
}

// Len retorna a quantidade de elementos na fila de prioridade.
func (pq *PriorityQueue[T]) Len() int {
	return len(pq.items)
}

// IsEmpty informa se a fila de prioridade está vazia.
func (pq *PriorityQueue[T]) IsEmpty() bool {
	return len(pq.items) == 0
}

// Clear remove todos os elementos da fila de prioridade.
func (pq *PriorityQueue[T]) Clear() {
	clear(pq.items)
	pq.items = pq.items[:0]
}

func (pq *PriorityQueue[T]) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !pq.less(pq.items[i], pq.items[parent]) {
			break
		}
		pq.items[i], pq.items[parent] = pq.items[parent], pq.items[i]
		i = parent
	}
}

func (pq *PriorityQueue[T]) siftDown(i int) {
	n := len(pq.items)
	for {
		left := 2*i + 1
		if left >= n {
			break
		}
		best := left
		right := left + 1
		if right < n && pq.less(pq.items[right], pq.items[left]) {
			best = right
		}
		if !pq.less(pq.items[best], pq.items[i]) {
			break
		}
		pq.items[i], pq.items[best] = pq.items[best], pq.items[i]
		i = best
	}
}
