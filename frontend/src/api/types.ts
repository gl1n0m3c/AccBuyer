export type User = { id: string; email: string; display_name: string };

export type Product = {
  id: string;
  sku: string;
  name: string;
  description: string;
  price_cents: number;
  stock_qty: number;
};

export type Purchase = {
  id: string;
  organizer_id: string;
  title: string;
  description: string;
  status: string;
  deadline_at?: string;
  pickup_note: string;
  organizer?: User;
};

export type CartItem = {
  id: string;
  product_id: string;
  quantity: number;
  line_cents: number;
  product?: Product;
};

export type CartSummary = {
  items: CartItem[];
  total_cents: number;
  total_qty: number;
};

export type StockCheck = {
  product_id: string;
  requested: number;
  available: number;
  reserved_in_open_purchases: number;
  ok: boolean;
};
