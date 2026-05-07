package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func (s *Store) ListProducts(ctx context.Context) ([]Product, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, sku, name, description, price_cents, stock_qty, created_at
		FROM products ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.PriceCents, &p.StockQty, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProduct(ctx context.Context, id string) (Product, error) {
	var p Product
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, sku, name, description, price_cents, stock_qty, created_at
		FROM products WHERE id = $1`, id,
	).Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.PriceCents, &p.StockQty, &p.CreatedAt)
	if err == pgx.ErrNoRows {
		return Product{}, pgx.ErrNoRows
	}
	return p, err
}

func (s *Store) UpsertProductStock(ctx context.Context, sku, name, description string, priceCents, stockQty int) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO products (sku, name, description, price_cents, stock_qty)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (sku) DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			price_cents = EXCLUDED.price_cents,
			stock_qty = EXCLUDED.stock_qty,
			updated_at = now()`, sku, name, description, priceCents, stockQty)
	return err
}
