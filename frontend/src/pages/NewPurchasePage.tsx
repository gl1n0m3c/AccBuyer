import { FormEvent, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import type { Purchase } from "../api/types";

export default function NewPurchasePage() {
  const nav = useNavigate();
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [pickup, setPickup] = useState("");
  const [error, setError] = useState("");

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      const p = await api<Purchase>("/api/purchases", {
        method: "POST",
        body: JSON.stringify({ title, description, pickup_note: pickup }),
      });
      await api(`/api/purchases/${p.id}/status`, {
        method: "PATCH",
        body: JSON.stringify({ status: "open" }),
      });
      nav(`/purchases/${p.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка");
    }
  };

  return (
    <div className="card">
      <h2>Новая закупка</h2>
      <form onSubmit={submit}>
        <label>Название</label>
        <input value={title} onChange={(e) => setTitle(e.target.value)} required />
        <label>Описание</label>
        <textarea value={description} onChange={(e) => setDescription(e.target.value)} rows={3} />
        <label>Выдача / адрес</label>
        <input value={pickup} onChange={(e) => setPickup(e.target.value)} />
        {error && <p className="error">{error}</p>}
        <button type="submit">Создать и открыть сбор</button>
      </form>
    </div>
  );
}
