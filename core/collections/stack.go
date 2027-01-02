package collections

import "iter"

// Stack é uma pilha LIFO (Last-In, First-Out) genérica.
type Stack[T any] struct {
	items []T
}

// NewStack cria uma nova pilha vazia.
func NewStack[T any]() *Stack[T] {
	return &Stack[T]{}
}

// Push empilha um elemento no topo da pilha.
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop remove e retorna o elemento do topo da pilha.
// Retorna o valor zero de T e false se a pilha estiver vazia.
func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	var zero T
	s.items[last] = zero
	s.items = s.items[:last]
	return v, true
}

// Peek retorna o elemento do topo da pilha sem removê-lo.
func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// Len retorna a quantidade de elementos na pilha.
func (s *Stack[T]) Len() int {
	return len(s.items)
}

// IsEmpty informa se a pilha está vazia.
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// Clear remove todos os elementos da pilha.
func (s *Stack[T]) Clear() {
	clear(s.items)
	s.items = s.items[:0]
}

// All retorna um iterador sobre os elementos do topo para a base (ordem LIFO).
func (s *Stack[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := len(s.items) - 1; i >= 0; i-- {
			if !yield(s.items[i]) {
				return
			}
		}
	}
}
