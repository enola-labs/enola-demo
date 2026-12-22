import { useParams } from "react-router-dom";
import { addToCart } from "../api/cart";
import { getProduct, listRecommendations } from "../api/catalog";
import { money } from "../format";
import { useAsync } from "../useAsync";

export function ProductPage() {
  const { id = "" } = useParams();
  const { data: product } = useAsync(() => getProduct(id), [id]);
  const { data: related } = useAsync(() => listRecommendations(id), [id]);
  if (!product) return <p>Loading</p>;
  return (
    <main>
      <h1>{product.name}</h1>
      <p>{product.description}</p>
      <p>{money(product.priceCents)}</p>
      <button onClick={() => addToCart(product.id)}>Add to cart</button>
      {related && related.length > 0 && (
        <ul>
          {related.map((p) => (
            <li key={p.id}>{p.name}</li>
          ))}
        </ul>
      )}
    </main>
  );
}
