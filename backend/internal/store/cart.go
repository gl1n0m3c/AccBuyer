package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var ErrInsufficientStock = errors.New("insufficient stock")

func (s *Store) GetCart(ctx context.Context, purchaseID, userID string) (CartSummary, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ci.id::text, ci.purchase_id::text, ci.product_id::text, ci.quantity,
		       p.id::text, p.sku, p.name, p.description, p.price_cents, p.stock_qty, p.created_at
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.purchase_id = $1::uuid AND ci.user_id = $2::uuid
		ORDER BY p.name`, purchaseID, userID)
	if err != nil {
		return CartSummary{}, err
	}
	defer rows.Close()

	var sum CartSummary
	for rows.Next() {
		var ci CartItem
		var prod Product
		if err := rows.Scan(&ci.ID, &ci.PurchaseID, &ci.ProductID, &ci.Quantity,
			&prod.ID, &prod.SKU, &prod.Name, &prod.Description, &prod.PriceCents, &prod.StockQty, &prod.CreatedAt); err != nil {
			return CartSummary{}, err
		}
		ci.Product = &prod
		ci.LineCents = prod.PriceCents * ci.Quantity
		sum.Items = append(sum.Items, ci)
		sum.TotalCents += ci.LineCents
		sum.TotalQty += ci.Quantity
	}
	return sum, rows.Err()
}

func (s *Store) SetCartItem(ctx context.Context, purchaseID, userID, productID string, quantity int) (CartItem, StockCheck, error) {
	if _, err := s.EnsurePurchaseOpen(ctx, purchaseID); err != nil {
		return CartItem{}, StockCheck{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CartItem{}, StockCheck{}, err
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1::uuid)`, productID).Scan(&exists); err != nil {
		return CartItem{}, StockCheck{}, err
	}
	if !exists {
		return CartItem{}, StockCheck{}, pgx.ErrNoRows
	}

	check, err := s.stockAvailabilityTx(ctx, tx, productID, purchaseID, userID, quantity)
	if err != nil {
		return CartItem{}, StockCheck{}, err
	}
	if !check.OK {
		return CartItem{}, check, ErrInsufficientStock
	}

	var ci CartItem
	err = tx.QueryRow(ctx, `
		INSERT INTO cart_items (purchase_id, user_id, product_id, quantity)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4)
		ON CONFLICT (purchase_id, user_id, product_id) DO UPDATE SET
			quantity = EXCLUDED.quantity,
			updated_at = now()
		RETURNING id::text, purchase_id::text, product_id::text, quantity`,
		purchaseID, userID, productID, quantity,
	).Scan(&ci.ID, &ci.PurchaseID, &ci.ProductID, &ci.Quantity)
	if err != nil {
		return CartItem{}, check, err
	}
	if err := tx.Commit(ctx); err != nil {
		return CartItem{}, check, err
	}

	prod, _ := s.GetProduct(ctx, productID)
	ci.Product = &prod
	ci.LineCents = prod.PriceCents * ci.Quantity
	return ci, check, nil
}

func (s *Store) RemoveCartItem(ctx context.Context, purchaseID, userID, productID string) error {
	if _, err := s.EnsurePurchaseOpen(ctx, purchaseID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `
		DELETE FROM cart_items
		WHERE purchase_id = $1::uuid AND user_id = $2::uuid AND product_id = $3::uuid`,
		purchaseID, userID, productID)
	return err
}
