package store

import "time"

type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
}

type Product struct {
	ID          string    `json:"id"`
	SKU         string    `json:"sku"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	PriceCents  int       `json:"price_cents"`
	StockQty    int       `json:"stock_qty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Purchase struct {
	ID          string     `json:"id"`
	OrganizerID string     `json:"organizer_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	DeadlineAt  *time.Time `json:"deadline_at,omitempty"`
	PickupNote  string     `json:"pickup_note"`
	CreatedAt   time.Time  `json:"created_at"`
	Organizer   *User      `json:"organizer,omitempty"`
}

type CartItem struct {
	ID         string   `json:"id"`
	PurchaseID string   `json:"purchase_id"`
	ProductID  string   `json:"product_id"`
	Quantity   int      `json:"quantity"`
	Product    *Product `json:"product,omitempty"`
	LineCents  int      `json:"line_cents"`
}

type CartSummary struct {
	Items      []CartItem `json:"items"`
	TotalCents int        `json:"total_cents"`
	TotalQty   int        `json:"total_qty"`
}

type StockCheck struct {
	ProductID      string `json:"product_id"`
	Requested      int    `json:"requested"`
	Available      int    `json:"available"`
	ReservedOthers int `json:"reserved_in_open_purchases"`
	OK             bool   `json:"ok"`
}
