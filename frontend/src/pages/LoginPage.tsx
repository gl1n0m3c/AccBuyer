import { FormEvent, useState } from "react";
import { Navigate } from "react-router-dom";
import { useAuth } from "../auth/AuthContext";

export default function LoginPage() {
  const { user, login, register } = useAuth();
  const [mode, setMode] = useState<"login" | "register">("login");
  const [email, setEmail] = useState("demo@accbuyer.local");
  const [password, setPassword] = useState("demo1234");
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  if (user) return <Navigate to="/purchases" replace />;

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      if (mode === "login") await login(email, password);
      else await register(email, password, name);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="layout">
      <div className="card" style={{ maxWidth: 420, margin: "3rem auto" }}>
        <h2>{mode === "login" ? "Вход" : "Регистрация"}</h2>
        <form onSubmit={submit}>
          {mode === "register" && (
            <>
              <label>Имя</label>
              <input value={name} onChange={(e) => setName(e.target.value)} />
            </>
          )}
          <label>Email</label>
          <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          <label>Пароль</label>
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} minLength={8} required />
          {error && <p className="error">{error}</p>}
          <button type="submit" disabled={busy}>
            {mode === "login" ? "Войти" : "Зарегистрироваться"}
          </button>
        </form>
        <p style={{ marginTop: "1rem" }}>
          <button type="button" className="secondary" onClick={() => setMode(mode === "login" ? "register" : "login")}>
            {mode === "login" ? "Создать аккаунт" : "Уже есть аккаунт"}
          </button>
        </p>
        <p style={{ fontSize: "0.85rem", color: "#6b7280" }}>
          Демо: demo@accbuyer.local / demo1234
        </p>
      </div>
    </div>
  );
}
