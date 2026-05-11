import { FormEvent, useCallback, useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { api } from "../api/client";
import type { CartSummary, Product, Purchase, StockCheck } from "../api/types";
import { useAuth } from "../auth/AuthContext";

function formatRub(cents: number) {
  return (cents / 100).toLocaleString("ru-RU", { style: "currency", currency: "RUB" });
}

export default function PurchaseDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { user } = useAuth();
  const [purchase, setPurchase] = useState<Purchase | null>(null);
  const [products, setProducts] = useState<Product[]>([]);
  const [cart, setCart] = useState<CartSummary | null>(null);
  const [productId, setProductId] = useState("");
  const [qty, setQty] = useState(1);
  const [preview, setPreview] = useState<StockCheck | null>(null);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    if (!id) return;
    const [p, c, prods] = await Promise.all([
      api<Purchase>(`/api/purchases/${id}`),
      api<CartSummary>(`/api/purchases/${id}/cart`),
      api<Product[]>("/api/products"),
    ]);
    setPurchase(p);
    setCart(c);
    setProducts(prods);
    if (prods.length && !productId) setProductId(prods[0].id);
  }, [id, productId]);

  useEffect(() => {
    load().catch((e) => setError(e.message));
  }, [load]);

  useEffect(() => {
    if (!productId || !id) return;
    const t = setTimeout(() => {
      api<StockCheck>(
        `/api/products/stock-check?product_id=${productId}&purchase_id=${id}&quantity=${qty}`
      )
        .then(setPreview)
        .catch(() => setPreview(null));
    }, 300);
    return () => clearTimeout(t);
  }, [productId, qty, id]);

  const addToCart = async (e: FormEvent) => {
    e.preventDefault();
    if (!id) return;
    setError("");
    try {
      await api(`/api/purchases/${id}/cart/items`, {
        method: "PUT",
        body: JSON.stringify({ product_id: productId, quantity: qty }),
      });
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка");
    }
  };

  const removeLine = async (pid: string) => {
    if (!id) return;
    await api(`/api/purchases/${id}/cart/items/${pid}`, { method: "DELETE" });
    await load();
  };

  const setStatus = async (status: string) => {
    if (!id) return;
    try {
      const p = await api<Purchase>(`/api/purchases/${id}/status`, {
        method: "PATCH",
        body: JSON.stringify({ status }),
      });
      setPurchase(p);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка");
    }
  };

  if (!purchase) return <p>Загрузка…</p>;
  const isOrganizer = user?.id === purchase.organizer_id;
  const open = purchase.status === "open";

  return (
    <div className="grid-2">
      <div className="card">
        <h2>{purchase.title}</h2>
        <p>
          <span className="badge">{purchase.status}</span>
        </p>
        <p>{purchase.description}</p>
        <p style={{ fontSize: "0.9rem" }}>Выдача: {purchase.pickup_note || "—"}</p>
        {isOrganizer && (
          <div style={{ display: "flex", gap: "0.5rem", flexWrap: "wrap", marginTop: "1rem" }}>
            {purchase.status === "draft" && (
              <button type="button" onClick={() => void setStatus("open")}>
                Открыть сбор
              </button>
            )}
            {purchase.status === "open" && (
              <button type="button" onClick={() => void setStatus("closed")}>
                Закрыть и списать со склада
              </button>
            )}
            {purchase.status === "closed" && (
              <button type="button" onClick={() => void setStatus("ordered")}>
                Заказано
              </button>
            )}
          </div>
        )}
      </div>

      <div className="card">
        <h3>Моя корзина в этой закупке</h3>
        {!open && <p>Редактирование недоступно — закупка не open.</p>}
        <table>
          <thead>
            <tr>
              <th>Товар</th>
              <th>Кол-во</th>
              <th>Сумма</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {(cart?.items ?? []).map((line) => (
              <tr key={line.id}>
                <td>{line.product?.name}</td>
                <td>{line.quantity}</td>
                <td>{formatRub(line.line_cents)}</td>
                <td>
                  {open && (
                    <button type="button" className="secondary" onClick={() => void removeLine(line.product_id)}>
                      Удалить
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <p>
          <strong>Итого:</strong> {formatRub(cart?.total_cents ?? 0)} ({cart?.total_qty ?? 0} шт.)
        </p>

        {open && (
          <form onSubmit={addToCart} style={{ marginTop: "1rem" }}>
            <h4>Добавить позицию</h4>
            <label>Товар</label>
            <select value={productId} onChange={(e) => setProductId(e.target.value)}>
              {products.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name} (склад: {p.stock_qty})
                </option>
              ))}
            </select>
            <label>Количество</label>
            <input
              type="number"
              min={1}
              value={qty}
              onChange={(e) => setQty(Number(e.target.value))}
            />
            {preview && (
              <p className={preview.ok ? "stock-ok" : "stock-bad"}>
                Доступно с учётом других корзин: {preview.available} (запрошено {preview.requested})
              </p>
            )}
            {error && <p className="error">{error}</p>}
            <button type="submit">В корзину</button>
          </form>
        )}
      </div>
    </div>
  );
}
