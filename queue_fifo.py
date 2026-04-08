"""
queue.py - Implementación de Queue (FIFO) desde cero
Autor: A00837146
Tarea #1 - Compiladores - Módulo 3
Tecnológico de Monterrey, Marzo 2026
"""


class Node:
    """Nodo auxiliar para la lista enlazada interna."""
    __slots__ = ("value", "next")

    def __init__(self, value):
        self.value = value
        self.next = None


class Queue:
    """
    Implementación de una cola (FIFO - First In, First Out) desde cero.
    Usa una lista doblemente enlazada implícita (head/tail) para garantizar
    enqueue y dequeue en O(1) real, sin el overhead de redimensionar arrays.
    """

    def __init__(self):
        """Inicializa una cola vacía."""
        self._head = None   # frente (próximo a salir)
        self._tail = None   # final (último en entrar)
        self._size = 0

    # ─── Operaciones principales ───────────────────────────────────────────────

    def enqueue(self, item):
        """
        Agrega un elemento al final de la cola.
        Complejidad: O(1)
        """
        node = Node(item)
        if self._tail is None:
            self._head = self._tail = node
        else:
            self._tail.next = node
            self._tail = node
        self._size += 1

    def dequeue(self):
        """
        Elimina y retorna el elemento del frente de la cola.
        Lanza IndexError si la cola está vacía.
        Complejidad: O(1)
        """
        if self.is_empty():
            raise IndexError("dequeue desde una cola vacía")
        value = self._head.value
        self._head = self._head.next
        if self._head is None:
            self._tail = None
        self._size -= 1
        return value

    def front(self):
        """
        Retorna el elemento del frente sin eliminarlo.
        Lanza IndexError si la cola está vacía.
        Complejidad: O(1)
        """
        if self.is_empty():
            raise IndexError("front en una cola vacía")
        return self._head.value

    def rear(self):
        """
        Retorna el último elemento sin eliminarlo.
        Complejidad: O(1)
        """
        if self.is_empty():
            raise IndexError("rear en una cola vacía")
        return self._tail.value

    def is_empty(self):
        """Retorna True si la cola no tiene elementos. O(1)"""
        return self._size == 0

    def size(self):
        """Retorna el número de elementos. O(1)"""
        return self._size

    def clear(self):
        """Vacía la cola."""
        self._head = self._tail = None
        self._size = 0

    def to_list(self):
        """
        Retorna los elementos como lista (frente → final).
        Complejidad: O(n)
        """
        result = []
        current = self._head
        while current:
            result.append(current.value)
            current = current.next
        return result

    # ─── Métodos dunder ────────────────────────────────────────────────────────

    def __len__(self):
        return self._size

    def __repr__(self):
        return f"Queue(front → {self.to_list()} ← rear)"

    def __contains__(self, item):
        current = self._head
        while current:
            if current.value == item:
                return True
            current = current.next
        return False
