import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";
import type { Purchase } from "../api/types";
import { useAuth } from "../auth/AuthContext";

export default function PurchasesPage() {
  const { user } = useAuth();
  const [list, setList] = useState<Purchase[]>([]);
  const [filter, setFilter] = useState("open");
  const [error, setError] = useState("");

  const load = () => {
    const q = filter ? `?status=${filter}` : "";
    api<Purchase[]>(`/api/purchases${q}`)
      .then(setList)
      .catch((e) => setError(e.message));
  };

  useEffect(load, [filter]);

  const remove = async (id: string) => {
    setError("");
    try {
      await api(`/api/purchases/${id}`, { method: "DELETE" });
      load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Ошибка");
    }
  };

  return (
    <div className="card">
      <h2>Закупки</h2>
      {error && <p className="error">{error}</p>}
      <label>Статус</label>
      <select value={filter} onChange={(e) => setFilter(e.target.value)}>
        <option value="">все</option>
        <option value="open">open</option>
        <option value="draft">draft</option>
        <option value="closed">closed</option>
      </select>
      <table>
        <thead>
          <tr>
            <th>Название</th>
            <th>Статус</th>
            <th>Организатор</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          {list.map((p) => (
            <tr key={p.id}>
              <td>{p.title}</td>
              <td>
                <span className="badge">{p.status}</span>
              </td>
              <td>{p.organizer?.display_name}</td>
              <td>
                <Link to={`/purchases/${p.id}`}>Открыть</Link>
                {user?.id === p.organizer_id && (p.status === "draft" || p.status === "cancelled") && (
                  <>
                    {" "}
                    <button type="button" className="secondary" onClick={() => void remove(p.id)}>
                      Удалить
                    </button>
                  </>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
