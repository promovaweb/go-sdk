package collections

import "iter"

// Deque é uma fila de duas pontas (double-ended queue) genérica baseada em buffer circular.
type Deque[T any] struct {
	buf   []T
	head  int
	count int
}

// NewDeque cria um novo deque vazio.
func NewDeque[T any]() *Deque[T] {
	return &Deque[T]{}
}

func (d *Deque[T]) growIfFull() {
	if d.count < len(d.buf) {
		return
	}
	newCap := len(d.buf) * 2
	if newCap == 0 {
		newCap = 8
	}
	newBuf := make([]T, newCap)
	for i := 0; i < d.count; i++ {
		newBuf[i] = d.buf[(d.head+i)%len(d.buf)]
	}
	d.buf = newBuf
	d.head = 0
}

// PushFront insere um elemento no início do deque.
func (d *Deque[T]) PushFront(v T) {
	d.growIfFull()
	d.head = (d.head - 1 + len(d.buf)) % len(d.buf)
	d.buf[d.head] = v
	d.count++
}

// PushBack insere um elemento no final do deque.
func (d *Deque[T]) PushBack(v T) {
	d.growIfFull()
	tail := (d.head + d.count) % len(d.buf)
	d.buf[tail] = v
	d.count++
}

// PopFront remove e retorna o elemento do início do deque.
func (d *Deque[T]) PopFront() (T, bool) {
	if d.count == 0 {
		var zero T
		return zero, false
	}
	v := d.buf[d.head]
	var zero T
	d.buf[d.head] = zero
	d.head = (d.head + 1) % len(d.buf)
	d.count--
	return v, true
}

// PopBack remove e retorna o elemento do final do deque.
func (d *Deque[T]) PopBack() (T, bool) {
	if d.count == 0 {
		var zero T
		return zero, false
	}
	tail := (d.head + d.count - 1) % len(d.buf)
	v := d.buf[tail]
	var zero T
	d.buf[tail] = zero
	d.count--
	return v, true
}

// PeekFront retorna o elemento do início do deque sem removê-lo.
func (d *Deque[T]) PeekFront() (T, bool) {
	if d.count == 0 {
		var zero T
		return zero, false
	}
	return d.buf[d.head], true
}

// PeekBack retorna o elemento do final do deque sem removê-lo.
func (d *Deque[T]) PeekBack() (T, bool) {
	if d.count == 0 {
		var zero T
		return zero, false
	}
	tail := (d.head + d.count - 1) % len(d.buf)
	return d.buf[tail], true
}

// Len retorna a quantidade de elementos no deque.
func (d *Deque[T]) Len() int {
	return d.count
}

// IsEmpty informa se o deque está vazio.
func (d *Deque[T]) IsEmpty() bool {
	return d.count == 0
}

// Clear remove todos os elementos do deque.
func (d *Deque[T]) Clear() {
	clear(d.buf)
	d.head = 0
	d.count = 0
}

// All retorna um iterador sobre os elementos do deque da frente para o final.
func (d *Deque[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := 0; i < d.count; i++ {
			if !yield(d.buf[(d.head+i)%len(d.buf)]) {
				return
			}
		}
	}
}
