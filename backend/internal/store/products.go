package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrProductNotFound = errors.New("product not found")
var ErrProductInUse = errors.New("product is referenced in carts")
var ErrSKUTaken = errors.New("sku already exists")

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

func (s *Store) CreateProduct(ctx context.Context, sku, name, description string, priceCents, stockQty int) (Product, error) {
	var p Product
	err := s.pool.QueryRow(ctx, `
		INSERT INTO products (sku, name, description, price_cents, stock_qty)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id::text, sku, name, description, price_cents, stock_qty, created_at`,
		sku, name, description, priceCents, stockQty,
	).Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.PriceCents, &p.StockQty, &p.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, ErrSKUTaken
		}
		return Product{}, err
	}
	return p, nil
}

func (s *Store) UpdateProduct(ctx context.Context, id, sku, name, description string, priceCents, stockQty int) (Product, error) {
	var p Product
	err := s.pool.QueryRow(ctx, `
		UPDATE products
		SET sku = $2, name = $3, description = $4, price_cents = $5, stock_qty = $6, updated_at = now()
		WHERE id = $1::uuid
		RETURNING id::text, sku, name, description, price_cents, stock_qty, created_at`,
		id, sku, name, description, priceCents, stockQty,
	).Scan(&p.ID, &p.SKU, &p.Name, &p.Description, &p.PriceCents, &p.StockQty, &p.CreatedAt)
	if err == pgx.ErrNoRows {
		return Product{}, ErrProductNotFound
	}
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, ErrSKUTaken
		}
		return Product{}, err
	}
	return p, nil
}

func (s *Store) DeleteProduct(ctx context.Context, id string) error {
	var inCart bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM cart_items WHERE product_id = $1::uuid)`, id,
	).Scan(&inCart); err != nil {
		return err
	}
	if inCart {
		return ErrProductInUse
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM products WHERE id = $1::uuid`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}
	return nil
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
