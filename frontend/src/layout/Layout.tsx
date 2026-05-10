import { Link, Outlet } from "react-router-dom";
import { useAuth } from "../auth/AuthContext";

export default function Layout() {
  const { user, logout } = useAuth();
  return (
    <div className="layout">
      <header className="app-header">
        <h1>AccBuyer</h1>
        <nav className="app-nav">
          <Link to="/purchases">Закупки</Link>
          <Link to="/catalog">Каталог</Link>
          <Link to="/purchases/new">Новая закупка</Link>
          <span>{user?.display_name}</span>
          <button type="button" className="secondary" onClick={() => void logout()}>
            Выйти
          </button>
        </nav>
      </header>
      <Outlet />
    </div>
  );
}
