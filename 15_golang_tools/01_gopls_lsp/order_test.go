package goplsdemos

import "testing"

func TestFormatOrder(t *testing.T) {
	got := FormatOrder(Order{ID: "A1", Total: 1500})
	if got != "Order[A1]: 1500 cents" {
		t.Fatalf("unexpected format: %s", got)
	}
}
