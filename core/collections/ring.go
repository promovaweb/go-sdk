package collections

import "iter"

// RingBuffer é um buffer circular genérico de capacidade fixa.
type RingBuffer[T any] struct {
	buf   []T
	head  int
	count int
}

// NewRingBuffer cria um buffer circular com a capacidade informada.
// Entra em panic se capacity <= 0.
func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	if capacity <= 0 {
		panic("collections: ring buffer capacity must be positive")
	}
	return &RingBuffer[T]{
		buf: make([]T, capacity),
	}
}

// Push insere um elemento no buffer. Se estiver cheio, sobrescreve o elemento mais antigo.
func (r *RingBuffer[T]) Push(v T) {
	if r.count == len(r.buf) {
		r.buf[r.head] = v
		r.head = (r.head + 1) % len(r.buf)
		return
	}
	tail := (r.head + r.count) % len(r.buf)
	r.buf[tail] = v
	r.count++
}

// TryPush tenta inserir um elemento no buffer sem sobrescrever.
// Retorna false se o buffer já estiver cheio.
func (r *RingBuffer[T]) TryPush(v T) bool {
	if r.count == len(r.buf) {
		return false
	}
	tail := (r.head + r.count) % len(r.buf)
	r.buf[tail] = v
	r.count++
	return true
}

// Pop remove e retorna o elemento mais antigo do buffer.
func (r *RingBuffer[T]) Pop() (T, bool) {
	if r.count == 0 {
		var zero T
		return zero, false
	}
	v := r.buf[r.head]
	var zero T
	r.buf[r.head] = zero
	r.head = (r.head + 1) % len(r.buf)
	r.count--
	return v, true
}

// Peek retorna o elemento mais antigo do buffer sem removê-lo.
func (r *RingBuffer[T]) Peek() (T, bool) {
	if r.count == 0 {
		var zero T
		return zero, false
	}
	return r.buf[r.head], true
}

// Len retorna a quantidade atual de elementos no buffer.
func (r *RingBuffer[T]) Len() int {
	return r.count
}

// Cap retorna a capacidade fixa do buffer.
func (r *RingBuffer[T]) Cap() int {
	return len(r.buf)
}

// IsEmpty informa se o buffer está vazio.
func (r *RingBuffer[T]) IsEmpty() bool {
	return r.count == 0
}

// IsFull informa se o buffer atingiu a capacidade máxima.
func (r *RingBuffer[T]) IsFull() bool {
	return r.count == len(r.buf)
}

// Clear remove todos os elementos do buffer.
func (r *RingBuffer[T]) Clear() {
	clear(r.buf)
	r.head = 0
	r.count = 0
}

// Values retorna uma cópia dos elementos do mais antigo para o mais recente.
func (r *RingBuffer[T]) Values() []T {
	out := make([]T, r.count)
	for i := 0; i < r.count; i++ {
		out[i] = r.buf[(r.head+i)%len(r.buf)]
	}
	return out
}

// All retorna um iterador sobre os elementos do mais antigo para o mais recente.
func (r *RingBuffer[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := 0; i < r.count; i++ {
			if !yield(r.buf[(r.head+i)%len(r.buf)]) {
				return
			}
		}
	}
}
