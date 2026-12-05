package fuzzescape

import "strings"

// ParseHeader tiene un bug clásico que solo explota con inputs raros: si llega "" o ":",
// strings.Split puede devolver un slice sin el índice esperado si no se valida.
func ParseKeyValue(line string) (string, string) {
	k, v, ok := strings.Cut(line, ":")
	if !ok {
		return strings.TrimSpace(line), ""
	}
	return strings.TrimSpace(k), strings.TrimSpace(v)
}

// AllocateOnHeap fuerza un escape al heap (devolver puntero a variable local)
// visible con `go build -gcflags="-m"`.
func AllocateOnHeap(n int) *int {
	v := n * 2
	return &v
}

// KeepOnStack devuelve por valor: 0 escapes al heap.
func KeepOnStack(n int) int {
	v := n * 2
	return v
}
