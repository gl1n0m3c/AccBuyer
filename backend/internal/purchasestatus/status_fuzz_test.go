package purchasestatus

import "testing"

func FuzzCanTransition(f *testing.F) {
	f.Add("draft", "open")
	f.Add("open", "cancelled")
	f.Fuzz(func(t *testing.T, from, to string) {
		_ = CanTransition(from, to)
	})
}

func FuzzDeletable(f *testing.F) {
	f.Add("draft")
	f.Add("open")
	f.Fuzz(func(t *testing.T, status string) {
		_ = Deletable(status)
	})
}
