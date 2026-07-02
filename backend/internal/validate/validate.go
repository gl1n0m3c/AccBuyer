package validate

import (
	"errors"
	"strings"
)

var (
	ErrEmailRequired   = errors.New("email обязателен")
	ErrPasswordShort   = errors.New("пароль должен быть не короче 8 символов")
	ErrSKURequired     = errors.New("sku обязателен")
	ErrNameRequired    = errors.New("название обязательно")
	ErrPriceNegative   = errors.New("price_cents не может быть отрицательным")
	ErrStockNegative   = errors.New("stock_qty не может быть отрицательным")
	ErrQuantityInvalid = errors.New("quantity должно быть >= 1")
	ErrTitleRequired   = errors.New("название обязательно")
	ErrStatusRequired  = errors.New("status обязателен")
)

func NormalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

func ValidateEmail(email string) error {
	if NormalizeEmail(email) == "" {
		return ErrEmailRequired
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return ErrPasswordShort
	}
	return nil
}

func ValidateProductInput(sku, name string, priceCents, stockQty int) error {
	if strings.TrimSpace(sku) == "" {
		return ErrSKURequired
	}
	if strings.TrimSpace(name) == "" {
		return ErrNameRequired
	}
	if priceCents < 0 {
		return ErrPriceNegative
	}
	if stockQty < 0 {
		return ErrStockNegative
	}
	return nil
}

func ValidateCartQuantity(quantity int) error {
	if quantity < 1 {
		return ErrQuantityInvalid
	}
	return nil
}

func ValidatePurchaseTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return ErrTitleRequired
	}
	return nil
}

func ValidateStatus(status string) error {
	if strings.TrimSpace(status) == "" {
		return ErrStatusRequired
	}
	return nil
}
