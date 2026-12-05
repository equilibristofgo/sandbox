package bad

import (
	"context"
	"fmt"
	"sync"
)

type SafeCounter struct {
	mu    sync.Mutex
	Value int
}

// ❌ Bug 1 (copylocks): pasar un struct con sync.Mutex por valor rompe la exclusión mutua.
func PrintCounter(c SafeCounter) {
	fmt.Printf("value=%d\n", c.Value)
}

// ❌ Bug 2 (lostcancel): context.WithCancel sin llamar a cancel() filtra recursos.
func CreateWorkContext(parent context.Context) context.Context {
	ctx, _ := context.WithCancel(parent)
	return ctx
}
