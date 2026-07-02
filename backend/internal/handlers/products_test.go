package handlers

import "testing"

func TestValidateProductBody(t *testing.T) {
	if err := validateProductBody(productBody{SKU: "A", Name: "B", PriceCents: 1, StockQty: 1}); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if err := validateProductBody(productBody{}); err == nil {
		t.Fatal("expected validation error for empty body")
	}
}
