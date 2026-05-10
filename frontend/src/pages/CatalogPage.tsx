import { useEffect, useState } from "react";
import { api } from "../api/client";
import type { Product } from "../api/types";

function formatRub(cents: number) {
  return (cents / 100).toLocaleString("ru-RU", { style: "currency", currency: "RUB" });
}

export default function CatalogPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    api<Product[]>("/api/products")
      .then(setProducts)
      .catch((e) => setError(e.message));
  }, []);

  return (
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
          </tr>
        </thead>
        <tbody>
          {products.map((p) => (
            <tr key={p.id}>
              <td>{p.sku}</td>
              <td>{p.name}</td>
              <td>{formatRub(p.price_cents)}</td>
              <td className={p.stock_qty > 0 ? "stock-ok" : "stock-bad"}>{p.stock_qty}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
