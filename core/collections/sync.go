package collections

import (
	"iter"
	"sync"
)

// SyncQueue é um wrapper thread-safe para Queue protegido por sync.RWMutex.
type SyncQueue[T any] struct {
	mu sync.RWMutex
	q  Queue[T]
}

// NewSyncQueue cria uma nova fila thread-safe vazia.
func NewSyncQueue[T any]() *SyncQueue[T] {
	return &SyncQueue[T]{}
}

// Push adiciona um elemento ao final da fila.
func (sq *SyncQueue[T]) Push(v T) {
	sq.mu.Lock()
	sq.q.Push(v)
	sq.mu.Unlock()
}

// Pop remove e retorna o elemento da frente da fila.
func (sq *SyncQueue[T]) Pop() (T, bool) {
	sq.mu.Lock()
	v, ok := sq.q.Pop()
	sq.mu.Unlock()
	return v, ok
}

// Peek retorna o elemento da frente da fila sem removê-lo.
func (sq *SyncQueue[T]) Peek() (T, bool) {
	sq.mu.RLock()
	v, ok := sq.q.Peek()
	sq.mu.RUnlock()
	return v, ok
}

// Len retorna a quantidade de elementos na fila.
func (sq *SyncQueue[T]) Len() int {
	sq.mu.RLock()
	n := sq.q.Len()
	sq.mu.RUnlock()
	return n
}

// IsEmpty informa se a fila está vazia.
func (sq *SyncQueue[T]) IsEmpty() bool {
	sq.mu.RLock()
	empty := sq.q.IsEmpty()
	sq.mu.RUnlock()
	return empty
}

// Clear remove todos os elementos da fila.
func (sq *SyncQueue[T]) Clear() {
	sq.mu.Lock()
	sq.q.Clear()
	sq.mu.Unlock()
}

// All retorna um iterador sobre um snapshot dos elementos da fila na ordem FIFO.
func (sq *SyncQueue[T]) All() iter.Seq[T] {
	sq.mu.RLock()
	snap := make([]T, 0, sq.q.Len())
	for v := range sq.q.All() {
		snap = append(snap, v)
	}
	sq.mu.RUnlock()

	return func(yield func(T) bool) {
		for _, v := range snap {
			if !yield(v) {
				return
			}
		}
	}
}

// SyncStack é um wrapper thread-safe para Stack protegido por sync.RWMutex.
type SyncStack[T any] struct {
	mu sync.RWMutex
	s  Stack[T]
}

// NewSyncStack cria uma nova pilha thread-safe vazia.
func NewSyncStack[T any]() *SyncStack[T] {
	return &SyncStack[T]{}
}

// Push empilha um elemento no topo da pilha.
func (ss *SyncStack[T]) Push(v T) {
	ss.mu.Lock()
	ss.s.Push(v)
	ss.mu.Unlock()
}

// Pop remove e retorna o elemento do topo da pilha.
func (ss *SyncStack[T]) Pop() (T, bool) {
	ss.mu.Lock()
	v, ok := ss.s.Pop()
	ss.mu.Unlock()
	return v, ok
}

// Peek retorna o elemento do topo da pilha sem removê-lo.
func (ss *SyncStack[T]) Peek() (T, bool) {
	ss.mu.RLock()
	v, ok := ss.s.Peek()
	ss.mu.RUnlock()
	return v, ok
}

// Len retorna a quantidade de elementos na pilha.
func (ss *SyncStack[T]) Len() int {
	ss.mu.RLock()
	n := ss.s.Len()
	ss.mu.RUnlock()
	return n
}

// IsEmpty informa se a pilha está vazia.
func (ss *SyncStack[T]) IsEmpty() bool {
	ss.mu.RLock()
	empty := ss.s.IsEmpty()
	ss.mu.RUnlock()
	return empty
}

// Clear remove todos os elementos da pilha.
func (ss *SyncStack[T]) Clear() {
	ss.mu.Lock()
	ss.s.Clear()
	ss.mu.Unlock()
}

// All retorna um iterador sobre um snapshot dos elementos da pilha na ordem LIFO.
func (ss *SyncStack[T]) All() iter.Seq[T] {
	ss.mu.RLock()
	snap := make([]T, 0, ss.s.Len())
	for v := range ss.s.All() {
		snap = append(snap, v)
	}
	ss.mu.RUnlock()

	return func(yield func(T) bool) {
		for _, v := range snap {
			if !yield(v) {
				return
			}
		}
	}
}

// SyncSet é um wrapper thread-safe para Set protegido por sync.RWMutex.
type SyncSet[T comparable] struct {
	mu  sync.RWMutex
	set *Set[T]
}

// NewSyncSet cria um novo conjunto thread-safe com os elementos iniciais informados.
func NewSyncSet[T comparable](items ...T) *SyncSet[T] {
	return &SyncSet[T]{
		set: NewSet(items...),
	}
}

func (ss *SyncSet[T]) ensureInitLocked() {
	if ss.set == nil {
		ss.set = NewSet[T]()
	}
}

// Add adiciona um ou mais elementos ao conjunto.
func (ss *SyncSet[T]) Add(items ...T) {
	ss.mu.Lock()
	ss.ensureInitLocked()
	ss.set.Add(items...)
	ss.mu.Unlock()
}

// Remove remove um ou mais elementos do conjunto.
func (ss *SyncSet[T]) Remove(items ...T) {
	ss.mu.Lock()
	if ss.set != nil {
		ss.set.Remove(items...)
	}
	ss.mu.Unlock()
}

// Has informa se o elemento pertence ao conjunto.
func (ss *SyncSet[T]) Has(v T) bool {
	ss.mu.RLock()
	ok := ss.set != nil && ss.set.Has(v)
	ss.mu.RUnlock()
	return ok
}

// Len retorna a quantidade de elementos no conjunto.
func (ss *SyncSet[T]) Len() int {
	ss.mu.RLock()
	var n int
	if ss.set != nil {
		n = ss.set.Len()
	}
	ss.mu.RUnlock()
	return n
}

// IsEmpty informa se o conjunto está vazio.
func (ss *SyncSet[T]) IsEmpty() bool {
	return ss.Len() == 0
}

// Clear remove todos os elementos do conjunto.
func (ss *SyncSet[T]) Clear() {
	ss.mu.Lock()
	if ss.set != nil {
		ss.set.Clear()
	}
	ss.mu.Unlock()
}

// Values retorna um slice snapshot com todos os elementos do conjunto.
func (ss *SyncSet[T]) Values() []T {
	ss.mu.RLock()
	var out []T
	if ss.set != nil {
		out = ss.set.Values()
	}
	ss.mu.RUnlock()
	return out
}

// All retorna um iterador sobre um snapshot dos elementos do conjunto.
func (ss *SyncSet[T]) All() iter.Seq[T] {
	snap := ss.Values()
	return func(yield func(T) bool) {
		for _, v := range snap {
			if !yield(v) {
				return
			}
		}
	}
}
