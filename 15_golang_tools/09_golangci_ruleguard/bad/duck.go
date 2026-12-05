package bad

type Duck struct {
	Kind string
}

// ❌ Anti-patrón: switch monolítico sobre d.Kind en lugar de inyectar Strategy.
func (d *Duck) Fly() string {
	switch d.Kind {
	case "mallard":
		return "flying with wings"
	case "rubber":
		return "cannot fly"
	default:
		return "cannot fly"
	}
}
