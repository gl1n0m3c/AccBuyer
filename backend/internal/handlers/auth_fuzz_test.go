package handlers

import (
	"encoding/json"
	"testing"

	"github.com/gl1n0m3c/accbuyer/internal/validate"
)

func FuzzRegisterBodyValidation(f *testing.F) {
	f.Add(`{"email":"demo@accbuyer.local","password":"demo1234","display_name":"Demo"}`)
	f.Add(`{}`)
	f.Add(`{"email":"","password":"x"}`)
	f.Fuzz(func(t *testing.T, raw string) {
		var body registerBody
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			return
		}
		email := validate.NormalizeEmail(body.Email)
		_ = validate.ValidateEmail(email)
		_ = validate.ValidatePassword(body.Password)
	})
}

func FuzzLoginBodyValidation(f *testing.F) {
	f.Add(`{"email":"user@test.ru","password":"secret12"}`)
	f.Fuzz(func(t *testing.T, raw string) {
		var body loginBody
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			return
		}
		_ = validate.NormalizeEmail(body.Email)
	})
}

func FuzzProductBodyValidation(f *testing.F) {
	f.Add(`{"sku":"SKU-1","name":"Rice","price_cents":100,"stock_qty":5}`)
	f.Fuzz(func(t *testing.T, raw string) {
		var body productBody
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			return
		}
		_ = validateProductBody(body)
	})
}

func FuzzCartItemBodyValidation(f *testing.F) {
	f.Add(`{"product_id":"00000000-0000-0000-0000-000000000001","quantity":2}`)
	f.Fuzz(func(t *testing.T, raw string) {
		var body cartItemBody
		if err := json.Unmarshal([]byte(raw), &body); err != nil {
			return
		}
		if body.ProductID != "" {
			_ = validate.ValidateCartQuantity(body.Quantity)
		}
	})
}
