package stockcalc

import "testing"

func FuzzAvailability(f *testing.F) {
	f.Add(100, 10, 5)
	f.Add(0, 0, 0)
	f.Fuzz(func(t *testing.T, stock, reserved, requested int) {
		available, ok := Availability(stock, reserved, requested)
		if available < 0 {
			t.Fatalf("available must be non-negative, got %d", available)
		}
		if requested < 0 {
			return
		}
		if ok && requested > available {
			t.Fatalf("ok=true but requested %d > available %d", requested, available)
		}
		if !ok && requested <= available {
			t.Fatalf("ok=false but requested %d <= available %d", requested, available)
		}
	})
}
