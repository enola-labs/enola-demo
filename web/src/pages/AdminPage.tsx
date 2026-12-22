import { useState } from "react";
import { createProduct, listAllOrders } from "../api/admin";
import { money } from "../format";
import { useAsync } from "../useAsync";

export function AdminPage() {
  const { data: orders } = useAsync(listAllOrders);
  const [name, setName] = useState("");
  return (
    <main>
      <h1>All orders</h1>
      <ul>
        {orders?.map((o) => (
          <li key={o.id}>
            {o.id} {o.userId} {money(o.totalCents)}
          </li>
        ))}
      </ul>
      <h2>New product</h2>
      <input value={name} onChange={(e) => setName(e.target.value)} />
      <button
        onClick={() =>
          createProduct({ id: `p_${Date.now()}`, name, description: "", priceCents: 1000, stock: 1 })
        }
      >
        Create
      </button>
    </main>
  );
}
