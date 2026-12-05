package dlvdemo

import "testing"

func TestApplyDiscount(t *testing.T) {
	got := ApplyDiscount(2000, 15)
	if got != 1700 {
		t.Fatalf("expected 1700 cents (15%% off 2000), got %d", got)
	}
}
