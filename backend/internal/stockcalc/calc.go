package stockcalc

// Availability returns how many units can still be reserved and whether
// the requested quantity fits within that limit.
func Availability(stock, reserved, requested int) (available int, ok bool) {
	available = stock - reserved
	if available < 0 {
		available = 0
	}
	ok = requested <= available
	return available, ok
}
