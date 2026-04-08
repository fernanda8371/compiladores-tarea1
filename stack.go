// stack.go — Implementación de Stack (LIFO) desde cero en Go
// Autor  : A00837146
// Tarea  : #1 — Módulo 3 Compiladores — Tec de Monterrey, Marzo 2026
//
// Usa un slice interno como almacenamiento.
// Complejidades: Push O(1) amortizado · Pop/Peek O(1) · Size/IsEmpty O(1)

package main

import (
	"errors"
	"fmt"
	"strings"
)

// ─── Tipo ────────────────────────────────────────────────────────────────────

// Stack es una pila genérica LIFO.
// En Go 1.18+ podemos usar generics; usamos `any` para soportar cualquier tipo.
type Stack struct {
	data []any
}

// ─── Constructor ─────────────────────────────────────────────────────────────

// NewStack crea y retorna una pila vacía.
func NewStack() *Stack {
	return &Stack{}
}

// ─── Operaciones principales ─────────────────────────────────────────────────

// Push inserta un elemento en el tope de la pila.
func (s *Stack) Push(item any) {
	s.data = append(s.data, item)
}

// Pop elimina y retorna el elemento del tope.
// Retorna error si la pila está vacía.
func (s *Stack) Pop() (any, error) {
	if s.IsEmpty() {
		return nil, errors.New("pop en pila vacía")
	}
	top := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return top, nil
}

// Peek retorna el elemento del tope sin eliminarlo.
// Retorna error si la pila está vacía.
func (s *Stack) Peek() (any, error) {
	if s.IsEmpty() {
		return nil, errors.New("peek en pila vacía")
	}
	return s.data[len(s.data)-1], nil
}

// IsEmpty informa si la pila no tiene elementos.
func (s *Stack) IsEmpty() bool {
	return len(s.data) == 0
}

// Size retorna el número de elementos.
func (s *Stack) Size() int {
	return len(s.data)
}

// Clear vacía la pila.
func (s *Stack) Clear() {
	s.data = nil
}

// Contains informa si el valor está en la pila (búsqueda lineal).
func (s *Stack) Contains(item any) bool {
	for _, v := range s.data {
		if v == item {
			return true
		}
	}
	return false
}

// ToSlice retorna una copia del contenido (base → tope).
func (s *Stack) ToSlice() []any {
	cp := make([]any, len(s.data))
	copy(cp, s.data)
	return cp
}

// String implementa fmt.Stringer.
func (s *Stack) String() string {
	parts := make([]string, len(s.data))
	for i, v := range s.data {
		parts[i] = fmt.Sprintf("%v", v)
	}
	return "Stack[" + strings.Join(parts, " ") + " ← top]"
}
