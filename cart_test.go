package demo

import "testing"

func TestTotal(t *testing.T) {
	if got := Total([]int{200, 350}); got != 550 {
		t.Fatalf("got %d, want 550", got)
	}
}
