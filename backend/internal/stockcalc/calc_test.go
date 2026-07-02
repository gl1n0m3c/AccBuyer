package stockcalc

import "testing"

func TestAvailability(t *testing.T) {
	available, ok := Availability(100, 30, 50)
	if available != 70 || !ok {
		t.Fatalf("got available=%d ok=%v", available, ok)
	}

	available, ok = Availability(100, 30, 80)
	if available != 70 || ok {
		t.Fatalf("got available=%d ok=%v", available, ok)
	}

	available, ok = Availability(10, 25, 1)
	if available != 0 || ok {
		t.Fatalf("reserved overflow: available=%d ok=%v", available, ok)
	}
}
