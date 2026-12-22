import { Link } from "react-router-dom";
import { addToCart } from "../api/cart";
import { listProducts } from "../api/catalog";
import { PromotionBanner } from "../components/PromotionBanner";
import { money } from "../format";
import { useAsync } from "../useAsync";

export function CatalogPage() {
  const { data: products, error } = useAsync(listProducts);
  if (error) return <p>{error}</p>;
  return (
    <main>
      <PromotionBanner />
      <ul>
        {products?.map((p) => (
          <li key={p.id}>
            <Link to={`/products/${p.id}`}>{p.name}</Link> {money(p.priceCents)}{" "}
            <button onClick={() => addToCart(p.id)}>Add</button>
          </li>
        ))}
      </ul>
    </main>
  );
}
