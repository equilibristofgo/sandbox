package gremlinsdemo

import "testing"

// ❌ Test débil (típico de LLM): solo comprueba que Dispense() devolvió true,
// así que si gremlins muta `m.Count--` a `m.Count++` o `<= 0` a `< 0`, ¡el test SIGUE EN VERDE!
func TestDispenseWeak(t *testing.T) {
	m := &GumballMachine{Count: 2}
	if !m.Dispense() {
		t.Fatal("expected dispense to succeed")
	}
}

// Para ver el 100% Killed en gremlins, descomenta este test (o añádelo en directo):
// func TestDispenseStrong(t *testing.T) {
// 	m := &GumballMachine{Count: 1}
// 	if !m.Dispense() || m.Count != 0 {
// 		t.Fatalf("expected count=0 after dispense, got %d", m.Count)
// 	}
// 	if m.Dispense() || m.Count != 0 {
// 		t.Fatalf("expected dispense to fail when empty, got count=%d", m.Count)
// 	}
// }
