package goplsdemos

import "fmt"

type Order struct {
	ID    string
	Total int
}

func FormatOrder(o Order) string {
	return fmt.Sprintf("Order[%s]: %d cents", o.ID, o.Total)
}

func Summary(orders []Order) string {
	return fmt.Sprintf("%d orders (first: %s)", len(orders), FormatOrder(orders[0]))
}
