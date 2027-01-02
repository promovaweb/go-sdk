package collections

import "iter"

// Set é um conjunto genérico de elementos únicos comparáveis.
type Set[T comparable] struct {
	items map[T]struct{}
}

// NewSet cria um novo conjunto contendo os elementos iniciais informados.
func NewSet[T comparable](items ...T) *Set[T] {
	s := &Set[T]{
		items: make(map[T]struct{}, len(items)),
	}
	for _, item := range items {
		s.items[item] = struct{}{}
	}
	return s
}

func (s *Set[T]) ensureInit() {
	if s.items == nil {
		s.items = make(map[T]struct{})
	}
}

// Add adiciona um ou mais elementos ao conjunto.
func (s *Set[T]) Add(items ...T) {
	s.ensureInit()
	for _, item := range items {
		s.items[item] = struct{}{}
	}
}

// Remove remove um ou mais elementos do conjunto.
func (s *Set[T]) Remove(items ...T) {
	if s.items == nil {
		return
	}
	for _, item := range items {
		delete(s.items, item)
	}
}

// Has informa se o elemento pertence ao conjunto.
func (s *Set[T]) Has(v T) bool {
	if s.items == nil {
		return false
	}
	_, ok := s.items[v]
	return ok
}

// Len retorna a quantidade de elementos no conjunto.
func (s *Set[T]) Len() int {
	return len(s.items)
}

// IsEmpty informa se o conjunto está vazio.
func (s *Set[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// Clear remove todos os elementos do conjunto.
func (s *Set[T]) Clear() {
	clear(s.items)
}

// Union retorna um novo conjunto contendo todos os elementos de s e other.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	out := NewSet[T]()
	for v := range s.items {
		out.items[v] = struct{}{}
	}
	if other != nil {
		for v := range other.items {
			out.items[v] = struct{}{}
		}
	}
	return out
}

// Intersect retorna um novo conjunto contendo apenas os elementos presentes em s e other.
func (s *Set[T]) Intersect(other *Set[T]) *Set[T] {
	out := NewSet[T]()
	if other == nil || len(s.items) == 0 || len(other.items) == 0 {
		return out
	}
	small, large := s.items, other.items
	if len(small) > len(large) {
		small, large = large, small
	}
	for v := range small {
		if _, ok := large[v]; ok {
			out.items[v] = struct{}{}
		}
	}
	return out
}

// Difference retorna um novo conjunto contendo os elementos presentes em s que não estão em other.
func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	out := NewSet[T]()
	for v := range s.items {
		if other == nil || !other.Has(v) {
			out.items[v] = struct{}{}
		}
	}
	return out
}

// Values retorna um slice contendo todos os elementos do conjunto.
func (s *Set[T]) Values() []T {
	out := make([]T, 0, len(s.items))
	for v := range s.items {
		out = append(out, v)
	}
	return out
}

// All retorna um iterador sobre todos os elementos do conjunto.
func (s *Set[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s.items {
			if !yield(v) {
				return
			}
		}
	}
}
