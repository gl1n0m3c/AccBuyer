package purchasestatus

import "testing"

func TestCanTransition(t *testing.T) {
	if !CanTransition("draft", "open") {
		t.Fatal("draft -> open should be allowed")
	}
	if CanTransition("draft", "closed") {
		t.Fatal("draft -> closed should be denied")
	}
	if CanTransition("completed", "open") {
		t.Fatal("completed -> open should be denied")
	}
	if !CanTransition("open", "closed") {
		t.Fatal("open -> closed should be allowed")
	}
}

func TestDeletable(t *testing.T) {
	for _, s := range []string{"draft", "cancelled"} {
		if !Deletable(s) {
			t.Fatalf("%s should be deletable", s)
		}
	}
	for _, s := range []string{"open", "closed", "ordered", "completed"} {
		if Deletable(s) {
			t.Fatalf("%s should not be deletable", s)
		}
	}
}
