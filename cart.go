package demo

// Total adds the prices of a cart, in cents.
func Total(prices []int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}

// Discounted returns the cart total reduced by percent, rounded down to a
// whole cent. Percent is clamped to the range 0 to 100.
func Discounted(prices []int, percent int) int {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	return Total(prices) * (100 - percent) / 100
}
