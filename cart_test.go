package demo

import "testing"

func TestTotal(t *testing.T) {
	if got := Total([]int{200, 350}); got != 550 {
		t.Fatalf("got %d, want 550", got)
	}
}

func TestDiscounted(t *testing.T) {
	tests := []struct {
		name    string
		prices  []int
		percent int
		want    int
	}{
		{"empty cart", nil, 10, 0},
		{"no discount", []int{200, 350}, 0, 550},
		{"even discount", []int{200, 350}, 10, 495},
		{"rounds down", []int{99}, 50, 49},
		{"rounds down just below a whole cent", []int{199}, 1, 197},
		{"full discount", []int{200, 350}, 100, 0},
		{"below 0 is 0", []int{200, 350}, -5, 550},
		{"above 100 is 100", []int{200, 350}, 150, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Discounted(tt.prices, tt.percent); got != tt.want {
				t.Errorf("Discounted(%v, %d) = %d, want %d", tt.prices, tt.percent, got, tt.want)
			}
		})
	}
}
