// main.go — Programa de demostración y suite de test cases
// Autor  : A00837146
// Tarea  : #1 — Módulo 3 Compiladores — Tec de Monterrey, Marzo 2026
//
// Ejecutar:
//   go run .
//
// O compilar y ejecutar:
//   go build -o tarea1 && ./tarea1

package main

import (
	"fmt"
	"sort"
)

// ─── Utilidades de presentación ───────────────────────────────────────────────

var passed, failed int

func section(title string) {
	fmt.Printf("\n%s\n  %s\n%s\n", repeat('═', 60), title, repeat('═', 60))
}

func check(description string, got, want any) {
	eq := fmt.Sprintf("%v", got) == fmt.Sprintf("%v", want)
	if eq {
		passed++
		fmt.Printf("  [✔] %s: %v\n", description, got)
	} else {
		failed++
		fmt.Printf("  [✘] %s: got %v  want %v\n", description, got, want)
	}
}

func checkBool(description string, got bool, want bool) {
	check(description, got, want)
}

func repeat(ch rune, n int) string {
	r := make([]rune, n)
	for i := range r {
		r[i] = ch
	}
	return string(r)
}

// ─── Aplicación 1: verificar paréntesis balanceados (Stack) ──────────────────

func balancedParens(expr string) bool {
	s := NewStack()
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	for _, ch := range expr {
		switch ch {
		case '(', '[', '{':
			s.Push(ch)
		case ')', ']', '}':
			top, err := s.Pop()
			if err != nil || top != pairs[ch] {
				return false
			}
		}
	}
	return s.IsEmpty()
}

// ─── Aplicación 2: BFS con Queue ─────────────────────────────────────────────

func bfsOrder(graph map[int][]int, start int) []int {
	visited := []int{}
	seen := map[int]bool{}
	q := NewQueue()
	q.Enqueue(start)
	seen[start] = true
	for !q.IsEmpty() {
		raw, _ := q.Dequeue()
		node := raw.(int)
		visited = append(visited, node)
		neighbors := graph[node]
		sort.Ints(neighbors)
		for _, nb := range neighbors {
			if !seen[nb] {
				q.Enqueue(nb)
				seen[nb] = true
			}
		}
	}
	return visited
}

// ─── MAIN ─────────────────────────────────────────────────────────────────────

func main() {

	// ══════════════════════════════════════════════════════════════════════════
	// STACK
	// ══════════════════════════════════════════════════════════════════════════
	section("STACK (LIFO)")

	s := NewStack()

	// TC-S1: Estado inicial
	checkBool("TC-S1  IsEmpty() inicial", s.IsEmpty(), true)
	check("TC-S1  Size() inicial", s.Size(), 0)

	// TC-S2: Push / Peek / Pop básico
	s.Push(10); s.Push(20); s.Push(30)
	peek, _ := s.Peek()
	check("TC-S2  Peek() después de push", peek, 30)
	popped, _ := s.Pop()
	check("TC-S2  Pop() retorna tope", popped, 30)
	check("TC-S2  Size() tras pop", s.Size(), 2)

	// TC-S3: Orden LIFO
	s2 := NewStack()
	for _, v := range []int{1, 2, 3, 4, 5} {
		s2.Push(v)
	}
	lifo := make([]int, 5)
	for i := range lifo {
		v, _ := s2.Pop()
		lifo[i] = v.(int)
	}
	check("TC-S3  Orden LIFO", fmt.Sprint(lifo), fmt.Sprint([]int{5, 4, 3, 2, 1}))

	// TC-S4: Pop/Peek en vacía → error
	empty := NewStack()
	_, err := empty.Pop()
	checkBool("TC-S4  Pop en vacía retorna error", err != nil, true)
	_, err = empty.Peek()
	checkBool("TC-S4  Peek en vacía retorna error", err != nil, true)

	// TC-S5: Contains
	s3 := NewStack()
	s3.Push("a"); s3.Push("b")
	checkBool("TC-S5  Contains('b')", s3.Contains("b"), true)
	checkBool("TC-S5  Contains('z') false", s3.Contains("z"), false)

	// TC-S6: Clear
	s3.Clear()
	checkBool("TC-S6  Clear() → IsEmpty()", s3.IsEmpty(), true)

	// TC-S7: Aplicación — paréntesis balanceados
	checkBool("TC-S7  '({[]})' balanceado",   balancedParens("({[]})"), true)
	checkBool("TC-S7  '([)]' no balanceado",  balancedParens("([)]"),   false)
	checkBool("TC-S7  '(((' no balanceado",   balancedParens("((("),    false)

	// ══════════════════════════════════════════════════════════════════════════
	// QUEUE
	// ══════════════════════════════════════════════════════════════════════════
	section("QUEUE (FIFO)")

	q := NewQueue()

	// TC-Q1: Estado inicial
	checkBool("TC-Q1  IsEmpty() inicial", q.IsEmpty(), true)
	check("TC-Q1  Size() inicial", q.Size(), 0)

	// TC-Q2: Enqueue / Front / Rear
	q.Enqueue("alfa"); q.Enqueue("beta"); q.Enqueue("gamma")
	front, _ := q.Front()
	rear, _ := q.Rear()
	check("TC-Q2  Front()", front, "alfa")
	check("TC-Q2  Rear()",  rear,  "gamma")
	check("TC-Q2  Size()",  q.Size(), 3)

	// TC-Q3: Orden FIFO
	q2 := NewQueue()
	for _, v := range []int{1, 2, 3, 4, 5} {
		q2.Enqueue(v)
	}
	fifo := make([]int, 5)
	for i := range fifo {
		v, _ := q2.Dequeue()
		fifo[i] = v.(int)
	}
	check("TC-Q3  Orden FIFO", fmt.Sprint(fifo), fmt.Sprint([]int{1, 2, 3, 4, 5}))

	// TC-Q4: Dequeue/Front en vacía → error
	emptyQ := NewQueue()
	_, err = emptyQ.Dequeue()
	checkBool("TC-Q4  Dequeue en vacía retorna error", err != nil, true)
	_, err = emptyQ.Front()
	checkBool("TC-Q4  Front en vacía retorna error", err != nil, true)

	// TC-Q5: Contains
	q3 := NewQueue()
	q3.Enqueue(42); q3.Enqueue(99)
	checkBool("TC-Q5  Contains(42)", q3.Contains(42), true)
	checkBool("TC-Q5  Contains(0) false", q3.Contains(0), false)

	// TC-Q6: ToSlice no modifica la cola
	q4 := NewQueue()
	q4.Enqueue("x"); q4.Enqueue("y")
	sl := q4.ToSlice()
	check("TC-Q6  ToSlice()", fmt.Sprint(sl), fmt.Sprint([]any{"x", "y"}))
	check("TC-Q6  Size() sin cambio", q4.Size(), 2)

	// TC-Q7: Aplicación — BFS
	graph := map[int][]int{1: {2, 3}, 2: {4}, 3: {4, 5}, 4: {}, 5: {}}
	bfs := bfsOrder(graph, 1)
	check("TC-Q7  BFS desde nodo 1", fmt.Sprint(bfs), fmt.Sprint([]int{1, 2, 3, 4, 5}))

	// ══════════════════════════════════════════════════════════════════════════
	// HASH TABLE
	// ══════════════════════════════════════════════════════════════════════════
	section("HASH TABLE / DICTIONARY")

	ht := NewHashTable()

	// TC-H1: Estado inicial
	checkBool("TC-H1  IsEmpty() inicial", ht.IsEmpty(), true)
	check("TC-H1  Size() inicial", ht.Size(), 0)

	// TC-H2: Put / Get básico
	ht.Put("nombre", "Golang")
	ht.Put("version", 1.22)
	ht.Put("activo", true)
	v, _ := ht.Get("nombre")
	check("TC-H2  Get('nombre')", v, "Golang")
	v, _ = ht.Get("version")
	check("TC-H2  Get('version')", v, 1.22)
	check("TC-H2  Size() = 3", ht.Size(), 3)

	// TC-H3: Actualización de clave existente
	ht.Put("version", 2.0)
	v, _ = ht.Get("version")
	check("TC-H3  Put actualiza valor", v, 2.0)
	check("TC-H3  Size() sigue = 3", ht.Size(), 3)

	// TC-H4: Get clave inexistente
	_, ok := ht.Get("xyz")
	checkBool("TC-H4  Get no existente → false", ok, false)
	def := ht.GetOrDefault("xyz", 0)
	check("TC-H4  GetOrDefault → 0", def, 0)

	// TC-H5: Delete
	ht.Delete("activo")
	checkBool("TC-H5  Delete elimina clave", ht.Contains("activo"), false)
	check("TC-H5  Size() = 2 tras delete", ht.Size(), 2)

	// TC-H5b: Delete clave inexistente → error
	err = ht.Delete("no_existe")
	checkBool("TC-H5b Delete inexistente retorna error", err != nil, true)

	// TC-H6: Contains
	checkBool("TC-H6  Contains('nombre')", ht.Contains("nombre"), true)
	checkBool("TC-H6  Contains('activo') false", ht.Contains("activo"), false)

	// TC-H7: Keys / Values / Items
	ht2 := NewHashTable()
	ht2.Put("a", 1); ht2.Put("b", 2); ht2.Put("c", 3)
	keys := ht2.Keys(); sort.Strings(keys)
	check("TC-H7  Keys sorted", fmt.Sprint(keys), "[a b c]")

	// TC-H8: Redimensionado automático
	ht3 := NewHashTable()
	for i := 0; i < 20; i++ {
		ht3.Put(fmt.Sprintf("key%d", i), i*10)
	}
	check("TC-H8  Size() = 20", ht3.Size(), 20)
	v3, _ := ht3.Get("key15")
	check("TC-H8  Get('key15') = 150", v3, 150)
	checkBool("TC-H8  LoadFactor < 0.75", ht3.LoadFactor() < 0.75, true)

	// TC-H9: Colisiones resueltas
	ht4 := NewHashTable()
	ht4.Put("aa", 100); ht4.Put("bb", 200)
	va, _ := ht4.Get("aa"); vb, _ := ht4.Get("bb")
	check("TC-H9  colisión 'aa'", va, 100)
	check("TC-H9  colisión 'bb'", vb, 200)

	// TC-H10: Clear
	ht4.Clear()
	checkBool("TC-H10 Clear() → IsEmpty()", ht4.IsEmpty(), true)

	// TC-H11: Aplicación — tabla de símbolos (uso en compiladores)
	symTable := NewHashTable()
	symTable.Put("x",   map[string]string{"type": "int",   "scope": "global"})
	symTable.Put("sum", map[string]string{"type": "float", "scope": "local"})
	xEntry, _ := symTable.Get("x")
	check("TC-H11 type de 'x'", xEntry.(map[string]string)["type"], "int")
	sumEntry, _ := symTable.Get("sum")
	check("TC-H11 scope de 'sum'", sumEntry.(map[string]string)["scope"], "local")

	// ══════════════════════════════════════════════════════════════════════════
	// RESUMEN
	// ══════════════════════════════════════════════════════════════════════════
	section("RESUMEN FINAL")
	total := passed + failed
	fmt.Printf("  Ejecutados : %d\n", total)
	fmt.Printf("  Pasaron ✔  : %d\n", passed)
	fmt.Printf("  Fallaron ✘ : %d\n", failed)
	if failed == 0 {
		fmt.Println("\n  ¡Todos los test cases pasaron correctamente!")
	}
}
