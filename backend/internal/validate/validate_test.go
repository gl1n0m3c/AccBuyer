package validate

import "testing"

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Foo@Bar.COM "); got != "foo@bar.com" {
		t.Fatalf("got %q", got)
	}
}

func TestValidateEmail(t *testing.T) {
	if err := ValidateEmail(""); err != ErrEmailRequired {
		t.Fatalf("expected ErrEmailRequired, got %v", err)
	}
	if err := ValidateEmail("user@test.ru"); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("short"); err != ErrPasswordShort {
		t.Fatalf("expected ErrPasswordShort, got %v", err)
	}
	if err := ValidatePassword("longenough"); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestValidateProductInput(t *testing.T) {
	cases := []struct {
		sku, name    string
		price, stock int
		wantErr      error
	}{
		{"", "name", 0, 0, ErrSKURequired},
		{"SKU", "", 0, 0, ErrNameRequired},
		{"SKU", "name", -1, 0, ErrPriceNegative},
		{"SKU", "name", 0, -1, ErrStockNegative},
		{"SKU", "name", 100, 5, nil},
	}
	for _, tc := range cases {
		err := ValidateProductInput(tc.sku, tc.name, tc.price, tc.stock)
		if err != tc.wantErr {
			t.Fatalf("sku=%q name=%q: got %v want %v", tc.sku, tc.name, err, tc.wantErr)
		}
	}
}

func TestValidateCartQuantity(t *testing.T) {
	if err := ValidateCartQuantity(0); err != ErrQuantityInvalid {
		t.Fatalf("expected ErrQuantityInvalid")
	}
	if err := ValidateCartQuantity(3); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}
