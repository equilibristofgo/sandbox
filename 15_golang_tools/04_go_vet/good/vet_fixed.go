package good

import (
	"context"
	"fmt"
	"sync"
)

type SafeCounter struct {
	mu    sync.Mutex
	Value int
}

// ✅ Corregido: puntero *SafeCounter (no copia el sync.Mutex).
func PrintCounter(c *SafeCounter) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fmt.Printf("value=%d\n", c.Value)
}

// ✅ Corregido: devuelve cancel para que el llamador libere el contexto.
func CreateWorkContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithCancel(parent)
}
