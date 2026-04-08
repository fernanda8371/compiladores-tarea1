"""
hash_table.py - Implementación de Hash Table / Dictionary desde cero
Autor: A00837146
Tarea #1 - Compiladores - Módulo 3
Tecnológico de Monterrey, Marzo 2026

Estrategia de colisión: Separate Chaining (encadenamiento separado)
Política de redimensionado: cuando load_factor > 0.75, se duplica la capacidad.
"""

_DELETED = object()   # centinela para celdas lógicamente borradas (no usado en chaining)


class _Entry:
    """Par clave-valor almacenado en un bucket."""
    __slots__ = ("key", "value")

    def __init__(self, key, value):
        self.key = key
        self.value = value

    def __repr__(self):
        return f"{self.key!r}: {self.value!r}"


class HashTable:
    """
    Tabla hash con separate chaining.

    Operaciones principales:
        put(key, value)  – O(1) amortizado
        get(key)         – O(1) promedio
        delete(key)      – O(1) promedio
        contains(key)    – O(1) promedio
        keys()           – O(n)
        values()         – O(n)
        items()          – O(n)
    """

    _INITIAL_CAPACITY = 16
    _LOAD_FACTOR_THRESHOLD = 0.75

    def __init__(self):
        self._capacity = self._INITIAL_CAPACITY
        self._size = 0
        self._buckets = [[] for _ in range(self._capacity)]

    # ─── Hash interno ──────────────────────────────────────────────────────────

    def _hash(self, key):
        """Mapea una clave al índice de su bucket."""
        return hash(key) % self._capacity

    # ─── Operaciones principales ───────────────────────────────────────────────

    def put(self, key, value):
        """
        Inserta o actualiza el par (key, value).
        Complejidad: O(1) amortizado.
        """
        self._maybe_resize()
        idx = self._hash(key)
        bucket = self._buckets[idx]
        for entry in bucket:
            if entry.key == key:
                entry.value = value   # actualizar
                return
        bucket.append(_Entry(key, value))
        self._size += 1

    def get(self, key, default=None):
        """
        Retorna el valor asociado a key, o default si no existe.
        Complejidad: O(1) promedio.
        """
        idx = self._hash(key)
        for entry in self._buckets[idx]:
            if entry.key == key:
                return entry.value
        return default

    def delete(self, key):
        """
        Elimina la entrada con la clave dada.
        Lanza KeyError si la clave no existe.
        Complejidad: O(1) promedio.
        """
        idx = self._hash(key)
        bucket = self._buckets[idx]
        for i, entry in enumerate(bucket):
            if entry.key == key:
                bucket.pop(i)
                self._size -= 1
                return
        raise KeyError(key)

    def contains(self, key):
        """
        Retorna True si la clave existe en la tabla.
        Complejidad: O(1) promedio.
        """
        idx = self._hash(key)
        return any(e.key == key for e in self._buckets[idx])

    def keys(self):
        """Retorna lista de todas las claves. O(n)"""
        result = []
        for bucket in self._buckets:
            for entry in bucket:
                result.append(entry.key)
        return result

    def values(self):
        """Retorna lista de todos los valores. O(n)"""
        result = []
        for bucket in self._buckets:
            for entry in bucket:
                result.append(entry.value)
        return result

    def items(self):
        """Retorna lista de tuplas (key, value). O(n)"""
        result = []
        for bucket in self._buckets:
            for entry in bucket:
                result.append((entry.key, entry.value))
        return result

    def is_empty(self):
        return self._size == 0

    def size(self):
        return self._size

    def clear(self):
        self._capacity = self._INITIAL_CAPACITY
        self._size = 0
        self._buckets = [[] for _ in range(self._capacity)]

    def load_factor(self):
        """Retorna la fracción de ocupación actual."""
        return self._size / self._capacity

    # ─── Redimensionado ────────────────────────────────────────────────────────

    def _maybe_resize(self):
        if (self._size + 1) / self._capacity > self._LOAD_FACTOR_THRESHOLD:
            self._resize(self._capacity * 2)

    def _resize(self, new_capacity):
        old_buckets = self._buckets
        self._capacity = new_capacity
        self._buckets = [[] for _ in range(new_capacity)]
        self._size = 0
        for bucket in old_buckets:
            for entry in bucket:
                self.put(entry.key, entry.value)

    # ─── Métodos dunder ────────────────────────────────────────────────────────

    def __setitem__(self, key, value):
        self.put(key, value)

    def __getitem__(self, key):
        idx = self._hash(key)
        for entry in self._buckets[idx]:
            if entry.key == key:
                return entry.value
        raise KeyError(key)

    def __delitem__(self, key):
        self.delete(key)

    def __contains__(self, key):
        return self.contains(key)

    def __len__(self):
        return self._size

    def __repr__(self):
        pairs = ", ".join(f"{e!r}" for b in self._buckets for e in b)
        return f"HashTable({{{pairs}}})"
