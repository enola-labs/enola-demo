import { Link, useParams } from "react-router-dom";
import { getOrder, listOrders } from "../api/orders";
import { money } from "../format";
import { useAsync } from "../useAsync";

export function OrdersPage() {
  const { data: orders } = useAsync(listOrders);
  return (
    <ul>
      {orders?.map((o) => (
        <li key={o.id}>
          <Link to={`/orders/${o.id}`}>{o.id}</Link> {money(o.totalCents)} {o.status}
        </li>
      ))}
    </ul>
  );
}

export function OrderPage() {
  const { id = "" } = useParams();
  const { data: order } = useAsync(() => getOrder(id), [id]);
  if (!order) return <p>Loading</p>;
  return (
    <main>
      <h1>Order {order.id}</h1>
      <p>
        {order.status}, {money(order.totalCents)}
      </p>
    </main>
  );
}
