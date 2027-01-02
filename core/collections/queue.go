package collections

import "iter"

// Queue é uma fila FIFO (First-In, First-Out) genérica.
type Queue[T any] struct {
	items []T
	head  int
}

// NewQueue cria uma nova fila vazia.
func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{}
}

// Push adiciona um elemento ao final da fila.
func (q *Queue[T]) Push(v T) {
	q.items = append(q.items, v)
}

// Pop remove e retorna o elemento da frente da fila.
// Retorna o valor zero de T e false se a fila estiver vazia.
func (q *Queue[T]) Pop() (T, bool) {
	if q.IsEmpty() {
		var zero T
		return zero, false
	}
	v := q.items[q.head]
	var zero T
	q.items[q.head] = zero
	q.head++

	if q.head == len(q.items) {
		q.items = q.items[:0]
		q.head = 0
	} else if q.head > 64 && q.head*2 >= len(q.items) {
		remaining := len(q.items) - q.head
		copy(q.items, q.items[q.head:])
		clear(q.items[remaining:])
		q.items = q.items[:remaining]
		q.head = 0
	}
	return v, true
}

// Peek retorna o elemento da frente da fila sem removê-lo.
// Retorna o valor zero de T e false se a fila estiver vazia.
func (q *Queue[T]) Peek() (T, bool) {
	if q.IsEmpty() {
		var zero T
		return zero, false
	}
	return q.items[q.head], true
}

// Len retorna a quantidade de elementos na fila.
func (q *Queue[T]) Len() int {
	return len(q.items) - q.head
}

// IsEmpty informa se a fila está vazia.
func (q *Queue[T]) IsEmpty() bool {
	return q.Len() == 0
}

// Clear remove todos os elementos da fila.
func (q *Queue[T]) Clear() {
	clear(q.items)
	q.items = q.items[:0]
	q.head = 0
}

// All retorna um iterador sobre os elementos da fila na ordem FIFO.
func (q *Queue[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := q.head; i < len(q.items); i++ {
			if !yield(q.items[i]) {
				return
			}
		}
	}
}
