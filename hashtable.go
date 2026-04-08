// hashtable.go — Implementación de Hash Table desde cero en Go
// Autor  : A00837146
// Tarea  : #1 — Módulo 3 Compiladores — Tec de Monterrey, Marzo 2026
//
// Estrategia de colisión : Separate Chaining (cada bucket = slice de entries)
// Redimensionado         : cuando load_factor > 0.75, capacidad se duplica
// Complejidades          : Put/Get/Delete O(1) amortizado promedio

package main

import (
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
)

// ─── Tipos internos ───────────────────────────────────────────────────────────

type htEntry struct {
	key   string
	value any
}

// ─── Tipo principal ───────────────────────────────────────────────────────────

const (
	initialCapacity    = 16
	loadFactorMax      = 0.75
)

// HashTable es un diccionario de string → any con separate chaining.
type HashTable struct {
	buckets  [][]htEntry
	capacity int
	size     int
}

// ─── Constructor ─────────────────────────────────────────────────────────────

// NewHashTable crea y retorna una tabla vacía.
func NewHashTable() *HashTable {
	return &HashTable{
		buckets:  make([][]htEntry, initialCapacity),
		capacity: initialCapacity,
	}
}

// ─── Hash interno ─────────────────────────────────────────────────────────────

func (ht *HashTable) hash(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32()) % ht.capacity
}

// ─── Operaciones principales ──────────────────────────────────────────────────

// Put inserta o actualiza el par (key, value). O(1) amortizado.
func (ht *HashTable) Put(key string, value any) {
	ht.maybeResize()
	idx := ht.hash(key)
	for i := range ht.buckets[idx] {
		if ht.buckets[idx][i].key == key {
			ht.buckets[idx][i].value = value // actualizar
			return
		}
	}
	ht.buckets[idx] = append(ht.buckets[idx], htEntry{key, value})
	ht.size++
}

// Get retorna el valor y true si la clave existe, nil y false si no. O(1) prom.
func (ht *HashTable) Get(key string) (any, bool) {
	idx := ht.hash(key)
	for _, e := range ht.buckets[idx] {
		if e.key == key {
			return e.value, true
		}
	}
	return nil, false
}

// GetOrDefault retorna el valor si existe, o def si no.
func (ht *HashTable) GetOrDefault(key string, def any) any {
	if v, ok := ht.Get(key); ok {
		return v
	}
	return def
}

// Delete elimina la entrada con la clave dada. O(1) prom.
// Retorna error si la clave no existe.
func (ht *HashTable) Delete(key string) error {
	idx := ht.hash(key)
	bucket := ht.buckets[idx]
	for i, e := range bucket {
		if e.key == key {
			ht.buckets[idx] = append(bucket[:i], bucket[i+1:]...)
			ht.size--
			return nil
		}
	}
	return errors.New("clave no encontrada: " + key)
}

// Contains informa si la clave existe. O(1) prom.
func (ht *HashTable) Contains(key string) bool {
	_, ok := ht.Get(key)
	return ok
}

// Keys retorna todas las claves. O(n)
func (ht *HashTable) Keys() []string {
	keys := make([]string, 0, ht.size)
	for _, bucket := range ht.buckets {
		for _, e := range bucket {
			keys = append(keys, e.key)
		}
	}
	return keys
}

// Values retorna todos los valores. O(n)
func (ht *HashTable) Values() []any {
	vals := make([]any, 0, ht.size)
	for _, bucket := range ht.buckets {
		for _, e := range bucket {
			vals = append(vals, e.value)
		}
	}
	return vals
}

// Items retorna todos los pares como slice de [2]any{key, value}. O(n)
func (ht *HashTable) Items() [][2]any {
	items := make([][2]any, 0, ht.size)
	for _, bucket := range ht.buckets {
		for _, e := range bucket {
			items = append(items, [2]any{e.key, e.value})
		}
	}
	return items
}

// IsEmpty informa si la tabla no tiene entradas.
func (ht *HashTable) IsEmpty() bool { return ht.size == 0 }

// Size retorna el número de entradas.
func (ht *HashTable) Size() int { return ht.size }

// Clear vacía la tabla.
func (ht *HashTable) Clear() {
	ht.buckets = make([][]htEntry, initialCapacity)
	ht.capacity = initialCapacity
	ht.size = 0
}

// LoadFactor retorna la fracción de ocupación actual.
func (ht *HashTable) LoadFactor() float64 {
	return float64(ht.size) / float64(ht.capacity)
}

// ─── Redimensionado ───────────────────────────────────────────────────────────

func (ht *HashTable) maybeResize() {
	if float64(ht.size+1)/float64(ht.capacity) > loadFactorMax {
		ht.resize(ht.capacity * 2)
	}
}

func (ht *HashTable) resize(newCap int) {
	old := ht.buckets
	ht.capacity = newCap
	ht.buckets = make([][]htEntry, newCap)
	ht.size = 0
	for _, bucket := range old {
		for _, e := range bucket {
			ht.Put(e.key, e.value)
		}
	}
}

// ─── Stringer ─────────────────────────────────────────────────────────────────

func (ht *HashTable) String() string {
	pairs := make([]string, 0, ht.size)
	for _, bucket := range ht.buckets {
		for _, e := range bucket {
			pairs = append(pairs, fmt.Sprintf("%q:%v", e.key, e.value))
		}
	}
	return "HashTable{" + strings.Join(pairs, ", ") + "}"
}
