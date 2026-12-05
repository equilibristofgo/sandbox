package good

type FlyBehavior func() string

type Duck struct {
	FlyBehavior FlyBehavior
}

// ✅ Patrón Strategy idiomático en Go: 0 switches, 0 violaciones de ruleguard.
func (d *Duck) Fly() string {
	return d.FlyBehavior()
}
