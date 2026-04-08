// queue.go — Implementación de Queue (FIFO) desde cero en Go
// Autor  : A00837146
// Tarea  : #1 — Módulo 3 Compiladores — Tec de Monterrey, Marzo 2026
//
// Usa una lista enlazada simple (head/tail) para garantizar
// Enqueue y Dequeue en O(1) real sin redimensionar arrays.

package main

import (
	"errors"
	"fmt"
	"strings"
)

// ─── Nodo interno ────────────────────────────────────────────────────────────

type queueNode struct {
	value any
	next  *queueNode
}

// ─── Tipo ────────────────────────────────────────────────────────────────────

// Queue es una cola genérica FIFO.
type Queue struct {
	head *queueNode
	tail *queueNode
	size int
}

// ─── Constructor ─────────────────────────────────────────────────────────────

// NewQueue crea y retorna una cola vacía.
func NewQueue() *Queue {
	return &Queue{}
}

// ─── Operaciones principales ─────────────────────────────────────────────────

// Enqueue agrega un elemento al final de la cola. O(1)
func (q *Queue) Enqueue(item any) {
	node := &queueNode{value: item}
	if q.tail == nil {
		q.head = node
		q.tail = node
	} else {
		q.tail.next = node
		q.tail = node
	}
	q.size++
}

// Dequeue elimina y retorna el elemento del frente. O(1)
// Retorna error si la cola está vacía.
func (q *Queue) Dequeue() (any, error) {
	if q.IsEmpty() {
		return nil, errors.New("dequeue en cola vacía")
	}
	val := q.head.value
	q.head = q.head.next
	if q.head == nil {
		q.tail = nil
	}
	q.size--
	return val, nil
}

// Front retorna el elemento del frente sin eliminarlo. O(1)
func (q *Queue) Front() (any, error) {
	if q.IsEmpty() {
		return nil, errors.New("front en cola vacía")
	}
	return q.head.value, nil
}

// Rear retorna el último elemento sin eliminarlo. O(1)
func (q *Queue) Rear() (any, error) {
	if q.IsEmpty() {
		return nil, errors.New("rear en cola vacía")
	}
	return q.tail.value, nil
}

// IsEmpty informa si la cola no tiene elementos.
func (q *Queue) IsEmpty() bool {
	return q.size == 0
}

// Size retorna el número de elementos.
func (q *Queue) Size() int {
	return q.size
}

// Clear vacía la cola.
func (q *Queue) Clear() {
	q.head = nil
	q.tail = nil
	q.size = 0
}

// Contains informa si el valor está en la cola (búsqueda lineal). O(n)
func (q *Queue) Contains(item any) bool {
	cur := q.head
	for cur != nil {
		if cur.value == item {
			return true
		}
		cur = cur.next
	}
	return false
}

// ToSlice retorna los elementos como slice (frente → final). O(n)
func (q *Queue) ToSlice() []any {
	result := make([]any, 0, q.size)
	cur := q.head
	for cur != nil {
		result = append(result, cur.value)
		cur = cur.next
	}
	return result
}

// String implementa fmt.Stringer.
func (q *Queue) String() string {
	parts := make([]string, 0, q.size)
	cur := q.head
	for cur != nil {
		parts = append(parts, fmt.Sprintf("%v", cur.value))
		cur = cur.next
	}
	return "Queue[front → " + strings.Join(parts, " ") + " ← rear]"
}
