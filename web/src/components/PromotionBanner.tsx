import { listPromotions } from "../api/catalog";
import { useAsync } from "../useAsync";

export function PromotionBanner() {
  const { data } = useAsync(listPromotions);
  if (!data?.length) return null;
  return (
    <aside className="promo">
      {data.map((p) => (
        <span key={p.id}>
          {p.title}: {p.discountPercent}% off
        </span>
      ))}
    </aside>
  );
}
