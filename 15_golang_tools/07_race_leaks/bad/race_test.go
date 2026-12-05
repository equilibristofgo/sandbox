package bad

import (
	"sync"
	"testing"
)

// ❌ Data race clásico: 20 goroutines incrementan un int compartido sin sincronización.
func TestCounterRace(t *testing.T) {
	counter := 0
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++
		}()
	}
	wg.Wait()
	if counter == 0 {
		t.Fatal("counter should not be zero")
	}
}
