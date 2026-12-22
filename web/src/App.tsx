import { BrowserRouter, Link, Route, Routes } from "react-router-dom";
import { AccountPage } from "./pages/AccountPage";
import { AdminPage } from "./pages/AdminPage";
import { CartPage } from "./pages/CartPage";
import { CatalogPage } from "./pages/CatalogPage";
import { LoginPage } from "./pages/LoginPage";
import { OrderPage, OrdersPage } from "./pages/OrdersPage";
import { ProductPage } from "./pages/ProductPage";

export function App() {
  return (
    <BrowserRouter>
      <nav>
        <Link to="/">Shop</Link> <Link to="/cart">Cart</Link> <Link to="/orders">Orders</Link>{" "}
        <Link to="/account">Account</Link> <Link to="/admin">Admin</Link>
      </nav>
      <Routes>
        <Route path="/" element={<CatalogPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/products/:id" element={<ProductPage />} />
        <Route path="/cart" element={<CartPage />} />
        <Route path="/orders" element={<OrdersPage />} />
        <Route path="/orders/:id" element={<OrderPage />} />
        <Route path="/account" element={<AccountPage />} />
        <Route path="/admin" element={<AdminPage />} />
      </Routes>
    </BrowserRouter>
  );
}
