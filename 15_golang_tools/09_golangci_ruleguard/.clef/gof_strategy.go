package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

// noSwitchOnDuckKind prohíbe despachar comportamiento por tipo con switch d.Kind.
func noSwitchOnDuckKind(m dsl.Matcher) {
	m.Match(`switch $d.Kind { $*_ }`).
		Where(!m.File().Name.Matches(`_test\.go$`)).
		Report("ARCHITECTURE [Strategy]: do not switch on d.Kind; inject FlyBehavior/QuackBehavior strategy functions instead")
}
