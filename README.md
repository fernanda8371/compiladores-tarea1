# Tarea 1 — Estructuras de Datos en Go
**Módulo 3: Compiladores · Tecnológico de Monterrey · Marzo 2026**  
**Matrícula: A00837146**

---

## Descripción

Implementación desde cero de tres estructuras de datos clásicas en **Go**, sin librerías externas:

| Estructura | Archivo | Comportamiento |
|---|---|---|
| Stack | `stack.go` | LIFO — Last In, First Out |
| Queue | `queue.go` | FIFO — First In, First Out |
| Hash Table | `hashtable.go` | Diccionario clave→valor con separate chaining |

---

## Cómo ejecutar

```bash
# Clonar el repo
git clone https://github.com/A00837146/compiladores-tarea1.git
cd compiladores-tarea1

# Ejecutar todos los test cases
go run .

# O compilar y ejecutar
go build -o tarea1
./tarea1
```

Requiere **Go 1.21+**. Descarga en https://go.dev/dl/

---

## Estructura del proyecto

```
.
├── go.mod          # Módulo Go
├── main.go         # Programa de demostración + 40 test cases
├── stack.go        # Stack (LIFO) con slice interno
├── queue.go        # Queue (FIFO) con lista enlazada
└── hashtable.go    # Hash Table con separate chaining y rehashing
```

---

## Decisiones de diseño

- **Go 1.21 + `any`**: se usa `any` (alias de `interface{}`) para que las estructuras acepten cualquier tipo, similar a generics pero compatible con versiones recientes.
- **Queue con lista enlazada**: evita el costo O(n) de `slice[1:]`; Enqueue y Dequeue son O(1) real.
- **Hash con FNV-32a**: función hash estándar de la librería `hash/fnv` de Go — parte de la stdlib, no una dependencia externa.
- **Redimensionado automático**: cuando `load_factor > 0.75`, la capacidad se duplica y se rehashea toda la tabla.

---

## Test cases

40 casos de prueba cubriendo: estado inicial, operaciones básicas, orden LIFO/FIFO, errores en colecciones vacías, contención, redimensionado, colisiones de hash y aplicaciones prácticas (verificador de paréntesis, BFS, tabla de símbolos).
