package gremlinsdemo

type GumballMachine struct {
	Count int
}

// Dispense vende un chicle y decrementa el contador.
func (m *GumballMachine) Dispense() bool {
	if m.Count <= 0 {
		return false
	}
	m.Count--
	return true
}
