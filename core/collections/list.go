package collections

import "iter"

// Node representa um nó de uma List duplamente encadeada.
type Node[T any] struct {
	Value T
	prev  *Node[T]
	next  *Node[T]
	list  *List[T]
}

// Next retorna o próximo nó na lista ou nil se for o último.
func (n *Node[T]) Next() *Node[T] {
	if n == nil {
		return nil
	}
	return n.next
}

// Prev retorna o nó anterior na lista ou nil se for o primeiro.
func (n *Node[T]) Prev() *Node[T] {
	if n == nil {
		return nil
	}
	return n.prev
}

// List é uma lista duplamente encadeada genérica.
type List[T any] struct {
	head *Node[T]
	tail *Node[T]
	len  int
}

// NewList cria uma nova lista duplamente encadeada vazia.
func NewList[T any]() *List[T] {
	return &List[T]{}
}

// Front retorna o primeiro nó da lista ou nil se estiver vazia.
func (l *List[T]) Front() *Node[T] {
	return l.head
}

// Back retorna o último nó da lista ou nil se estiver vazia.
func (l *List[T]) Back() *Node[T] {
	return l.tail
}

// PushFront insere um valor no início da lista e retorna o nó criado.
func (l *List[T]) PushFront(v T) *Node[T] {
	n := &Node[T]{Value: v, next: l.head, list: l}
	if l.head != nil {
		l.head.prev = n
	} else {
		l.tail = n
	}
	l.head = n
	l.len++
	return n
}

// PushBack insere um valor no final da lista e retorna o nó criado.
func (l *List[T]) PushBack(v T) *Node[T] {
	n := &Node[T]{Value: v, prev: l.tail, list: l}
	if l.tail != nil {
		l.tail.next = n
	} else {
		l.head = n
	}
	l.tail = n
	l.len++
	return n
}

// InsertBefore insere um valor imediatamente antes de mark e retorna o nó criado.
// Retorna nil se mark for nil ou não pertencer a esta lista.
func (l *List[T]) InsertBefore(v T, mark *Node[T]) *Node[T] {
	if mark == nil || mark.list != l {
		return nil
	}
	if mark == l.head {
		return l.PushFront(v)
	}
	n := &Node[T]{
		Value: v,
		prev:  mark.prev,
		next:  mark,
		list:  l,
	}
	mark.prev.next = n
	mark.prev = n
	l.len++
	return n
}

// InsertAfter insere um valor imediatamente após mark e retorna o nó criado.
// Retorna nil se mark for nil ou não pertencer a esta lista.
func (l *List[T]) InsertAfter(v T, mark *Node[T]) *Node[T] {
	if mark == nil || mark.list != l {
		return nil
	}
	if mark == l.tail {
		return l.PushBack(v)
	}
	n := &Node[T]{
		Value: v,
		prev:  mark,
		next:  mark.next,
		list:  l,
	}
	mark.next.prev = n
	mark.next = n
	l.len++
	return n
}

// Remove remove o nó da lista e retorna seu valor.
// Se n for nil ou não pertencer a esta lista, retorna o valor zero de T.
func (l *List[T]) Remove(n *Node[T]) T {
	if n == nil || n.list != l {
		var zero T
		return zero
	}
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		l.head = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else {
		l.tail = n.prev
	}
	val := n.Value
	n.prev = nil
	n.next = nil
	n.list = nil
	l.len--
	return val
}

// Find percorre a lista do início ao fim e retorna o primeiro nó que satisfaz predicate.
func (l *List[T]) Find(predicate func(T) bool) *Node[T] {
	if predicate == nil {
		return nil
	}
	for cur := l.head; cur != nil; cur = cur.next {
		if predicate(cur.Value) {
			return cur
		}
	}
	return nil
}

// Len retorna a quantidade de elementos na lista.
func (l *List[T]) Len() int {
	return l.len
}

// IsEmpty informa se a lista está vazia.
func (l *List[T]) IsEmpty() bool {
	return l.len == 0
}

// Clear remove todos os nós da lista.
func (l *List[T]) Clear() {
	for cur := l.head; cur != nil; {
		next := cur.next
		cur.prev = nil
		cur.next = nil
		cur.list = nil
		cur = next
	}
	l.head = nil
	l.tail = nil
	l.len = 0
}

// All retorna um iterador sobre os valores da lista do início ao fim.
func (l *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for cur := l.head; cur != nil; cur = cur.next {
			if !yield(cur.Value) {
				return
			}
		}
	}
}
