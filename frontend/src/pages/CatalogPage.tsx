import { FormEvent, useCallback, useEffect, useState } from "react";
import { api } from "../api/client";
import type { Product } from "../api/types";

function formatRub(cents: number) {
  return (cents / 100).toLocaleString("ru-RU", { style: "currency", currency: "RUB" });
}

const emptyForm = { sku: "", name: "", description: "", price_cents: 0, stock_qty: 0 };

export default function CatalogPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [error, setError] = useState("");
  const [form, setForm] = useState(emptyForm);
  const [editId, setEditId] = useState<string | null>(null);

  const load = useCallback(() => {
    api<Product[]>("/api/products")
      .then(setProducts)
      .catch((e) => setError(e.message));
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const resetForm = () => {
    setForm(emptyForm);
    setEditId(null);
  };

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      if (editId) {
        await api(`/api/products/${editId}`, {
          method: "PUT",
          body: JSON.stringify(form),
        });
      } else {
        await api("/api/products", {
          method: "POST",
          body: JSON.stringify(form),
        });
      }
      resetForm();
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка");
    }
  };

  const startEdit = (p: Product) => {
    setEditId(p.id);
    setForm({
      sku: p.sku,
      name: p.name,
      description: p.description,
      price_cents: p.price_cents,
      stock_qty: p.stock_qty,
    });
  };

  const remove = async (id: string) => {
    setError("");
    try {
      await api(`/api/products/${id}`, { method: "DELETE" });
      if (editId === id) resetForm();
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка");
    }
  };

  return (
    <div className="grid-2">
      <div className="card">
        <h2>Каталог (остатки на складе)</h2>
        {error && <p className="error">{error}</p>}
        <table>
          <thead>
            <tr>
              <th>SKU</th>
              <th>Название</th>
              <th>Цена</th>
              <th>На складе</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {products.map((p) => (
              <tr key={p.id}>
                <td>{p.sku}</td>
                <td>{p.name}</td>
                <td>{formatRub(p.price_cents)}</td>
                <td className={p.stock_qty > 0 ? "stock-ok" : "stock-bad"}>{p.stock_qty}</td>
                <td>
                  <button type="button" className="secondary" onClick={() => startEdit(p)}>
                    Изменить
                  </button>{" "}
                  <button type="button" className="secondary" onClick={() => void remove(p.id)}>
                    Удалить
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="card">
        <h3>{editId ? "Редактировать товар" : "Новый товар"}</h3>
        <form onSubmit={submit}>
          <label>SKU</label>
          <input value={form.sku} onChange={(e) => setForm({ ...form, sku: e.target.value })} required />
          <label>Название</label>
          <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
          <label>Описание</label>
          <textarea
            value={form.description}
            onChange={(e) => setForm({ ...form, description: e.target.value })}
            rows={2}
          />
          <label>Цена (коп.)</label>
          <input
            type="number"
            min={0}
            value={form.price_cents}
            onChange={(e) => setForm({ ...form, price_cents: Number(e.target.value) })}
            required
          />
          <label>Остаток</label>
          <input
            type="number"
            min={0}
            value={form.stock_qty}
            onChange={(e) => setForm({ ...form, stock_qty: Number(e.target.value) })}
            required
          />
          <div style={{ display: "flex", gap: "0.5rem", marginTop: "1rem" }}>
            <button type="submit">{editId ? "Сохранить" : "Создать"}</button>
            {editId && (
              <button type="button" className="secondary" onClick={resetForm}>
                Отмена
              </button>
            )}
          </div>
        </form>
      </div>
    </div>
  );
}
