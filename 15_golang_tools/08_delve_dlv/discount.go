package dlvdemo

// ApplyDiscount tiene un bug sutil de redondeo entero (percent / 100 siempre da 0 para percent < 100).
func ApplyDiscount(priceCents int, percent int) int {
	discount := priceCents * (percent / 100) // <-- Línea 5: breakpoint ideal para Delve
	return priceCents - discount
}
