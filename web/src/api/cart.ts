import { http } from "./http";
import type { Cart } from "./types";

export async function getCart(): Promise<Cart> {
  const { data } = await http.get<Cart>("/cart");
  return data;
}

export async function addToCart(productId: string, quantity = 1): Promise<Cart> {
  const { data } = await http.post<Cart>("/cart/items", { productId, quantity });
  return data;
}

export async function removeFromCart(itemId: string): Promise<Cart> {
  const { data } = await http.delete<Cart>(`/cart/items/${itemId}`);
  return data;
}
