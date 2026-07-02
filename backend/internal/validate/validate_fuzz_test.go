package validate

import "testing"

func FuzzNormalizeEmail(f *testing.F) {
	f.Add("  Test@Example.COM ")
	f.Add("")
	f.Fuzz(func(t *testing.T, email string) {
		_ = NormalizeEmail(email)
		_ = ValidateEmail(NormalizeEmail(email))
	})
}

func FuzzValidatePassword(f *testing.F) {
	f.Add("password")
	f.Add("")
	f.Fuzz(func(t *testing.T, password string) {
		_ = ValidatePassword(password)
	})
}

func FuzzValidateProductInput(f *testing.F) {
	f.Add("SKU-1", "Rice", 100, 10)
	f.Add("", "", -1, -1)
	f.Fuzz(func(t *testing.T, sku, name string, price, stock int) {
		_ = ValidateProductInput(sku, name, price, stock)
	})
}
