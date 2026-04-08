"""
demo.py - Programa de demostración y casos de prueba
Autor: A00837146
Tarea #1 - Compiladores - Módulo 3
Tecnológico de Monterrey, Marzo 2026

Ejecutar:  python demo.py
"""

from stack import Stack
from queue_fifo import Queue
from hash_table import HashTable

# ──────────────────────────────────────────────────────────────────────────────
# Utilidades de presentación
# ──────────────────────────────────────────────────────────────────────────────

def section(title):
    print(f"\n{'═'*60}")
    print(f"  {title}")
    print(f"{'═'*60}")

def test(description, expression, expected=None):
    """Ejecuta y muestra un caso de prueba."""
    result = expression() if callable(expression) else expression
    status = ""
    if expected is not None:
        status = "✔" if result == expected else f"✘ (esperado {expected!r})"
    print(f"  [{status}] {description}: {result!r}")

# ──────────────────────────────────────────────────────────────────────────────
# STACK
# ──────────────────────────────────────────────────────────────────────────────

section("STACK (LIFO)")

s = Stack()

# TC-S1: Pila recién creada debe estar vacía
test("TC-S1  is_empty() inicial",     lambda: s.is_empty(),  True)
test("TC-S1  size() inicial",         lambda: s.size(),      0)

# TC-S2: push / peek / pop básico
s.push(10); s.push(20); s.push(30)
test("TC-S2  peek() después de push", lambda: s.peek(),      30)
test("TC-S2  pop() retorna tope",     lambda: s.pop(),       30)
test("TC-S2  size() tras pop",        lambda: s.size(),      2)

# TC-S3: LIFO – el orden de salida es el inverso del de entrada
s2 = Stack()
for v in [1, 2, 3, 4, 5]:
    s2.push(v)
lifo_order = [s2.pop() for _ in range(5)]
test("TC-S3  orden LIFO",             lifo_order,           [5, 4, 3, 2, 1])

# TC-S4: pop / peek en pila vacía deben lanzar IndexError
empty = Stack()
try:
    empty.pop()
    test("TC-S4  pop en vacía lanza IndexError", False, True)
except IndexError:
    test("TC-S4  pop en vacía lanza IndexError", True,  True)

try:
    empty.peek()
    test("TC-S4  peek en vacía lanza IndexError", False, True)
except IndexError:
    test("TC-S4  peek en vacía lanza IndexError", True,  True)

# TC-S5: __contains__
s3 = Stack()
s3.push("a"); s3.push("b")
test("TC-S5  'b' in stack",  lambda: "b" in s3,  True)
test("TC-S5  'z' not in stack", lambda: "z" in s3, False)

# TC-S6: clear()
s3.clear()
test("TC-S6  clear() → is_empty()", lambda: s3.is_empty(), True)

# TC-S7: Aplicación práctica – verificar paréntesis balanceados
def balanced_parens(expr):
    stk = Stack()
    pairs = {')': '(', ']': '[', '}': '{'}
    for ch in expr:
        if ch in '([{':
            stk.push(ch)
        elif ch in ')]}':
            if stk.is_empty() or stk.pop() != pairs[ch]:
                return False
    return stk.is_empty()

test("TC-S7  '({[]})' balanceado",  lambda: balanced_parens("({[]})"),  True)
test("TC-S7  '([)]'  no balanceado", lambda: balanced_parens("([)]"),    False)
test("TC-S7  '((('   no balanceado", lambda: balanced_parens("((("),     False)

# ──────────────────────────────────────────────────────────────────────────────
# QUEUE
# ──────────────────────────────────────────────────────────────────────────────

section("QUEUE (FIFO)")

q = Queue()

# TC-Q1: Cola vacía
test("TC-Q1  is_empty() inicial", lambda: q.is_empty(), True)
test("TC-Q1  size() inicial",     lambda: q.size(),     0)

# TC-Q2: enqueue / front / rear
q.enqueue("alfa"); q.enqueue("beta"); q.enqueue("gamma")
test("TC-Q2  front()",   lambda: q.front(), "alfa")
test("TC-Q2  rear()",    lambda: q.rear(),  "gamma")
test("TC-Q2  size()",    lambda: q.size(),  3)

# TC-Q3: FIFO – el orden de salida igual al de entrada
q2 = Queue()
for v in [1, 2, 3, 4, 5]:
    q2.enqueue(v)
fifo_order = [q2.dequeue() for _ in range(5)]
test("TC-Q3  orden FIFO", fifo_order, [1, 2, 3, 4, 5])

# TC-Q4: dequeue / front en cola vacía deben lanzar IndexError
empty_q = Queue()
try:
    empty_q.dequeue()
    test("TC-Q4  dequeue en vacía lanza IndexError", False, True)
except IndexError:
    test("TC-Q4  dequeue en vacía lanza IndexError", True,  True)

try:
    empty_q.front()
    test("TC-Q4  front en vacía lanza IndexError", False, True)
except IndexError:
    test("TC-Q4  front en vacía lanza IndexError", True,  True)

# TC-Q5: __contains__
q3 = Queue()
q3.enqueue(42); q3.enqueue(99)
test("TC-Q5  42 in queue",  lambda: 42 in q3,  True)
test("TC-Q5  0 not in queue", lambda: 0 in q3, False)

# TC-Q6: to_list() no modifica la cola
q4 = Queue()
q4.enqueue("x"); q4.enqueue("y")
lst = q4.to_list()
test("TC-Q6  to_list()",         lst,             ["x", "y"])
test("TC-Q6  size() sin cambio", lambda: q4.size(), 2)

# TC-Q7: Aplicación – simulación de atención en ventanilla (BFS simple)
def bfs_order(graph, start):
    visited = []
    queue = Queue()
    seen = set()
    queue.enqueue(start)
    seen.add(start)
    while not queue.is_empty():
        node = queue.dequeue()
        visited.append(node)
        for neighbor in sorted(graph.get(node, [])):
            if neighbor not in seen:
                queue.enqueue(neighbor)
                seen.add(neighbor)
    return visited

graph = {1: [2, 3], 2: [4], 3: [4, 5], 4: [], 5: []}
test("TC-Q7  BFS desde nodo 1", lambda: bfs_order(graph, 1), [1, 2, 3, 4, 5])

# ──────────────────────────────────────────────────────────────────────────────
# HASH TABLE / DICTIONARY
# ──────────────────────────────────────────────────────────────────────────────

section("HASH TABLE / DICTIONARY")

ht = HashTable()

# TC-H1: Tabla vacía
test("TC-H1  is_empty() inicial", lambda: ht.is_empty(), True)
test("TC-H1  size() inicial",     lambda: ht.size(),     0)

# TC-H2: put / get básico
ht.put("nombre", "Claude")
ht.put("version", 3)
ht.put("activo", True)
test("TC-H2  get('nombre')",  lambda: ht.get("nombre"),  "Claude")
test("TC-H2  get('version')", lambda: ht.get("version"), 3)
test("TC-H2  size() = 3",     lambda: ht.size(),          3)

# TC-H3: actualizar clave existente no duplica
ht.put("version", 4)
test("TC-H3  put actualiza valor",  lambda: ht.get("version"), 4)
test("TC-H3  size() sigue siendo 3", lambda: ht.size(),          3)

# TC-H4: get con clave inexistente retorna default
test("TC-H4  get no existente → None",       lambda: ht.get("xyz"),          None)
test("TC-H4  get no existente → default 0", lambda: ht.get("xyz", 0),       0)

# TC-H5: __getitem__ lanza KeyError
try:
    _ = ht["no_existe"]
    test("TC-H5  KeyError en []", False, True)
except KeyError:
    test("TC-H5  KeyError en []", True,  True)

# TC-H6: delete
ht.delete("activo")
test("TC-H6  delete elimina clave",   lambda: ht.contains("activo"), False)
test("TC-H6  size() = 2 tras delete", lambda: ht.size(),              2)

# TC-H6b: delete en clave inexistente lanza KeyError
try:
    ht.delete("no_existe")
    test("TC-H6b delete inexistente lanza KeyError", False, True)
except KeyError:
    test("TC-H6b delete inexistente lanza KeyError", True,  True)

# TC-H7: contains / __contains__
test("TC-H7  'nombre' in ht",         lambda: "nombre" in ht,   True)
test("TC-H7  'activo' not in ht",     lambda: "activo" in ht,   False)

# TC-H8: keys / values / items
ht2 = HashTable()
ht2["a"] = 1; ht2["b"] = 2; ht2["c"] = 3
test("TC-H8  keys (sorted)",   lambda: sorted(ht2.keys()),   ["a", "b", "c"])
test("TC-H8  values (sorted)", lambda: sorted(ht2.values()), [1, 2, 3])
test("TC-H8  items (sorted)",  lambda: sorted(ht2.items()),  [("a",1),("b",2),("c",3)])

# TC-H9: Redimensionado automático – insertar 20 elementos
ht3 = HashTable()
for i in range(20):
    ht3[f"key{i}"] = i * 10
test("TC-H9  size() = 20 tras 20 inserciones", lambda: ht3.size(), 20)
test("TC-H9  get('key15') = 150",              lambda: ht3["key15"], 150)
test("TC-H9  load_factor < 0.75",             lambda: ht3.load_factor() < 0.75, True)

# TC-H10: Colisión de hash (claves diferentes, misma posición inicial)
# 'a' y 'b' pueden colisionar en tablas pequeñas; la tabla debe manejarlas
ht4 = HashTable()
ht4["aa"] = 100; ht4["bb"] = 200
test("TC-H10  colisión resuelta 'aa'", lambda: ht4["aa"], 100)
test("TC-H10  colisión resuelta 'bb'", lambda: ht4["bb"], 200)

# TC-H11: clear()
ht4.clear()
test("TC-H11  clear() → is_empty()", lambda: ht4.is_empty(), True)

# TC-H12: Aplicación – tabla de símbolos (uso típico en compiladores)
symbol_table = HashTable()
symbol_table["x"]   = {"type": "int",   "scope": "global"}
symbol_table["sum"] = {"type": "float", "scope": "local"}
symbol_table["n"]   = {"type": "int",   "scope": "local"}
test("TC-H12  type de 'x'",   lambda: symbol_table["x"]["type"],   "int")
test("TC-H12  scope de 'sum'", lambda: symbol_table["sum"]["scope"], "local")

section("RESUMEN FINAL")
print("  Todos los casos de prueba ejecutados.")
print("  Símbolos: ✔ = pasó   ✘ = falló")
