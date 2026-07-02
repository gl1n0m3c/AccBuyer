package store

import (
	"context"
	"fmt"

	"github.com/gl1n0m3c/accbuyer/internal/stockcalc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type rowQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

const reservedInOpenSQL = `
	SELECT COALESCE(SUM(ci.quantity), 0)::int
	FROM cart_items ci
	JOIN purchases p ON p.id = ci.purchase_id
	WHERE ci.product_id = $1::uuid
	  AND p.status = 'open'
	  AND (
	    $2::text = '' OR $3::text = ''
	    OR NOT (ci.purchase_id = $2::uuid AND ci.user_id = $3::uuid)
	  )`

// ReservedInOpenPurchases — резерв в других открытых закупках (без строк текущего пользователя в этой закупке).
func (s *Store) ReservedInOpenPurchases(ctx context.Context, productID, excludePurchaseID, excludeUserID string) (int, error) {
	var reserved int
	err := s.pool.QueryRow(ctx, reservedInOpenSQL, productID, excludePurchaseID, excludeUserID).Scan(&reserved)
	return reserved, err
}

func (s *Store) StockAvailability(ctx context.Context, productID, forPurchaseID, forUserID string, requested int) (StockCheck, error) {
	return s.stockAvailability(ctx, s.pool, productID, forPurchaseID, forUserID, requested, false)
}

func (s *Store) stockAvailabilityTx(ctx context.Context, tx pgx.Tx, productID, forPurchaseID, forUserID string, requested int) (StockCheck, error) {
	return s.stockAvailability(ctx, tx, productID, forPurchaseID, forUserID, requested, true)
}

func (s *Store) stockAvailability(ctx context.Context, q rowQuerier, productID, forPurchaseID, forUserID string, requested int, forUpdate bool) (StockCheck, error) {
	stockSQL := `SELECT stock_qty FROM products WHERE id = $1::uuid`
	if forUpdate {
		stockSQL += ` FOR UPDATE`
	}
	var stock int
	err := q.QueryRow(ctx, stockSQL, productID).Scan(&stock)
	if err == pgx.ErrNoRows {
		return StockCheck{}, fmt.Errorf("product not found")
	}
	if err != nil {
		return StockCheck{}, err
	}
	var reserved int
	err = q.QueryRow(ctx, reservedInOpenSQL, productID, forPurchaseID, forUserID).Scan(&reserved)
	if err != nil {
		return StockCheck{}, err
	}
	available, ok := stockcalc.Availability(stock, reserved, requested)
	return StockCheck{
		ProductID:      productID,
		Requested:      requested,
		Available:      available,
		ReservedOthers: reserved,
		OK:             ok,
	}, nil
}

// Store wraps pool
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}
