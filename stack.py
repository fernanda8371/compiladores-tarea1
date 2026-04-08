"""
stack.py - Implementación de Stack (LIFO) desde cero
Autor: A00837146
Tarea #1 - Compiladores - Módulo 3
Tecnológico de Monterrey, Marzo 2026
"""


class Stack:
    """
    Implementación de una pila (LIFO - Last In, First Out) desde cero.
    Utiliza una lista interna como estructura de almacenamiento.
    """

    def __init__(self):
        """Inicializa una pila vacía."""
        self._data = []

    # ─── Operaciones principales ───────────────────────────────────────────────

    def push(self, item):
        """
        Inserta un elemento en el tope de la pila.
        Complejidad: O(1) amortizado
        """
        self._data.append(item)

    def pop(self):
        """
        Elimina y retorna el elemento del tope de la pila.
        Lanza IndexError si la pila está vacía.
        Complejidad: O(1)
        """
        if self.is_empty():
            raise IndexError("pop desde una pila vacía")
        return self._data.pop()

    def peek(self):
        """
        Retorna el elemento del tope sin eliminarlo.
        Lanza IndexError si la pila está vacía.
        Complejidad: O(1)
        """
        if self.is_empty():
            raise IndexError("peek en una pila vacía")
        return self._data[-1]

    def is_empty(self):
        """
        Retorna True si la pila no contiene elementos.
        Complejidad: O(1)
        """
        return len(self._data) == 0

    def size(self):
        """
        Retorna el número de elementos en la pila.
        Complejidad: O(1)
        """
        return len(self._data)

    def clear(self):
        """Vacía la pila."""
        self._data = []

    def to_list(self):
        """
        Retorna una copia de los elementos como lista (base → tope).
        Complejidad: O(n)
        """
        return list(self._data)

    # ─── Métodos dunder ────────────────────────────────────────────────────────

    def __len__(self):
        return self.size()

    def __repr__(self):
        return f"Stack({self._data}  ← top)"

    def __contains__(self, item):
        return item in self._data
