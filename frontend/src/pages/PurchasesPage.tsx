import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api/client";
import type { Purchase } from "../api/types";

export default function PurchasesPage() {
  const [list, setList] = useState<Purchase[]>([]);
  const [filter, setFilter] = useState("open");

  const load = () => {
    const q = filter ? `?status=${filter}` : "";
    api<Purchase[]>(`/api/purchases${q}`).then(setList).catch(console.error);
  };

  useEffect(load, [filter]);

  return (
    <div className="card">
      <h2>Закупки</h2>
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
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
