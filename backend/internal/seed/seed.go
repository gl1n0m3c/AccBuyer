package seed

import (
	"context"

	"github.com/gl1n0m3c/accbuyer/internal/store"
)

func Run(ctx context.Context, st *store.Store) error {
	demo := []struct {
		sku, name, desc string
		price, stock    int
	}{
		{"SKU-001", "Рис 5 кг", "Крупа", 45000, 120},
		{"SKU-002", "Масло подсолнечное 1 л", "Рафинированное", 12000, 80},
		{"SKU-003", "Сахар 1 кг", "", 6500, 200},
		{"SKU-004", "Чай 100 пак.", "Чёрный", 32000, 45},
		{"SKU-005", "Кофе 250 г", "Молотый", 55000, 30},
	}
	for _, p := range demo {
		if err := st.UpsertProductStock(ctx, p.sku, p.name, p.desc, p.price, p.stock); err != nil {
			return err
		}
	}

	_, err := st.Authenticate(ctx, "demo@accbuyer.local", "demo1234")
	if err == store.ErrInvalidCredentials {
		u, err := st.CreateUser(ctx, "demo@accbuyer.local", "demo1234", "Демо организатор")
		if err != nil && err != store.ErrEmailTaken {
			return err
		}
		_ = u
	}
	return nil
}
