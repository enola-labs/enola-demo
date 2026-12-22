import { useNavigate } from "react-router-dom";
import { getCart, removeFromCart } from "../api/cart";
import { placeOrder } from "../api/orders";
import { useAsync } from "../useAsync";

export function CartPage() {
  const navigate = useNavigate();
  const { data: cart, setData } = useAsync(getCart);
  if (!cart) return <p>Loading</p>;
  return (
    <main>
      <ul>
        {cart.items.map((it) => (
          <li key={it.id}>
            {it.productId} x {it.quantity}{" "}
            <button onClick={async () => setData(await removeFromCart(it.id))}>Remove</button>
          </li>
        ))}
      </ul>
      <button
        disabled={cart.items.length === 0}
        onClick={async () => navigate(`/orders/${(await placeOrder()).id}`)}
      >
        Place order
      </button>
    </main>
  );
}
