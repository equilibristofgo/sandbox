package good

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ✅ Corregido: sync/atomic elimina la data race y verificamos 0 goroutines fugadas.
func TestCounterRaceFreeAndNoLeaks(t *testing.T) {
	before := runtime.NumGoroutine()

	var counter atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Add(1)
		}()
	}
	wg.Wait()

	if counter.Load() != 20 {
		t.Fatalf("expected 20, got %d", counter.Load())
	}

	time.Sleep(10 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before {
		t.Fatalf("goroutine leak detected: before=%d after=%d", before, after)
	}
}
