import { http } from "./http";
import type { Product, Promotion } from "./types";

export async function listProducts(): Promise<Product[]> {
  const { data } = await http.get<Product[]>("/products");
  return data;
}

export async function getProduct(id: string): Promise<Product> {
  const { data } = await http.get<Product>(`/products/${id}`);
  return data;
}

export async function listPromotions(): Promise<Promotion[]> {
  const { data } = await http.get<Promotion[]>("/promotions");
  return data;
}

export async function listRecommendations(id: string): Promise<Product[]> {
  const { data } = await http.get<Product[]>(`/products/${id}/recommendations`);
  return data;
}
