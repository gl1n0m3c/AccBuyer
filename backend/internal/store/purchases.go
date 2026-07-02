package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gl1n0m3c/accbuyer/internal/purchasestatus"
	"github.com/jackc/pgx/v5"
)

var ErrPurchaseNotFound = errors.New("purchase not found")
var ErrPurchaseClosed = errors.New("purchase is not open")
var ErrForbidden = errors.New("forbidden")
var ErrPurchaseNotDeletable = errors.New("purchase cannot be deleted in this status")

func (s *Store) CreatePurchase(ctx context.Context, organizerID, title, description, pickupNote string, deadline *time.Time) (Purchase, error) {
	var p Purchase
	err := s.pool.QueryRow(ctx, `
		INSERT INTO purchases (organizer_id, title, description, pickup_note, deadline_at, status)
		VALUES ($1::uuid, $2, $3, $4, $5, 'draft')
		RETURNING id::text, organizer_id::text, title, description, status::text, deadline_at, pickup_note, created_at`,
		organizerID, title, description, pickupNote, deadline,
	).Scan(&p.ID, &p.OrganizerID, &p.Title, &p.Description, &p.Status, &p.DeadlineAt, &p.PickupNote, &p.CreatedAt)
	return p, err
}

func (s *Store) ListPurchases(ctx context.Context, statusFilter string) ([]Purchase, error) {
	q := `
		SELECT p.id::text, p.organizer_id::text, p.title, p.description, p.status::text,
		       p.deadline_at, p.pickup_note, p.created_at,
		       u.id::text, u.email, u.display_name
		FROM purchases p
		JOIN users u ON u.id = p.organizer_id`
	args := []any{}
	if statusFilter != "" {
		q += ` WHERE p.status = $1`
		args = append(args, statusFilter)
	}
	q += ` ORDER BY p.created_at DESC`

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Purchase
	for rows.Next() {
		var p Purchase
		var org User
		if err := rows.Scan(&p.ID, &p.OrganizerID, &p.Title, &p.Description, &p.Status,
			&p.DeadlineAt, &p.PickupNote, &p.CreatedAt,
			&org.ID, &org.Email, &org.DisplayName); err != nil {
			return nil, err
		}
		p.Organizer = &org
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetPurchase(ctx context.Context, id string) (Purchase, error) {
	var p Purchase
	var org User
	err := s.pool.QueryRow(ctx, `
		SELECT p.id::text, p.organizer_id::text, p.title, p.description, p.status::text,
		       p.deadline_at, p.pickup_note, p.created_at,
		       u.id::text, u.email, u.display_name
		FROM purchases p
		JOIN users u ON u.id = p.organizer_id
		WHERE p.id = $1`, id,
	).Scan(&p.ID, &p.OrganizerID, &p.Title, &p.Description, &p.Status,
		&p.DeadlineAt, &p.PickupNote, &p.CreatedAt,
		&org.ID, &org.Email, &org.DisplayName)
	if err == pgx.ErrNoRows {
		return Purchase{}, ErrPurchaseNotFound
	}
	if err != nil {
		return Purchase{}, err
	}
	p.Organizer = &org
	return p, nil
}

func (s *Store) SetPurchaseStatus(ctx context.Context, purchaseID, organizerID, newStatus string) error {
	p, err := s.GetPurchase(ctx, purchaseID)
	if err != nil {
		return err
	}
	if p.OrganizerID != organizerID {
		return ErrForbidden
	}
	if !purchasestatus.CanTransition(p.Status, newStatus) {
		return fmt.Errorf("invalid status transition %s -> %s", p.Status, newStatus)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if newStatus == "closed" && p.Status == "open" {
		if err := s.deductStockInTx(ctx, tx, purchaseID); err != nil {
			return err
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE purchases SET status = $1::purchase_status, updated_at = now()
		WHERE id = $2::uuid`, newStatus, purchaseID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) deductStockInTx(ctx context.Context, tx pgx.Tx, purchaseID string) error {
	rows, err := tx.Query(ctx, `
		SELECT product_id::text, SUM(quantity)::int AS qty
		FROM cart_items WHERE purchase_id = $1::uuid GROUP BY product_id`, purchaseID)
	if err != nil {
		return err
	}
	type line struct {
		productID string
		qty       int
	}
	var lines []line
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.productID, &l.qty); err != nil {
			rows.Close()
			return err
		}
		lines = append(lines, l)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, l := range lines {
		var stock int
		if err := tx.QueryRow(ctx, `SELECT stock_qty FROM products WHERE id = $1::uuid FOR UPDATE`, l.productID).Scan(&stock); err != nil {
			return err
		}
		if stock < l.qty {
			return fmt.Errorf("insufficient stock for product %s: need %d, have %d", l.productID, l.qty, stock)
		}
		if _, err := tx.Exec(ctx, `UPDATE products SET stock_qty = stock_qty - $1, updated_at = now() WHERE id = $2::uuid`, l.qty, l.productID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DeletePurchase(ctx context.Context, purchaseID, organizerID string) error {
	p, err := s.GetPurchase(ctx, purchaseID)
	if err != nil {
		return err
	}
	if p.OrganizerID != organizerID {
		return ErrForbidden
	}
	if !purchasestatus.Deletable(p.Status) {
		return ErrPurchaseNotDeletable
	}
	_, err = s.pool.Exec(ctx, `DELETE FROM purchases WHERE id = $1::uuid`, purchaseID)
	return err
}

func (s *Store) EnsurePurchaseOpen(ctx context.Context, purchaseID string) (Purchase, error) {
	p, err := s.GetPurchase(ctx, purchaseID)
	if err != nil {
		return Purchase{}, err
	}
	if p.Status != "open" {
		return Purchase{}, ErrPurchaseClosed
	}
	return p, nil
}
