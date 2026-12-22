import { http } from "./http";
import type { Order, Product } from "./types";

export async function listAllOrders(): Promise<Order[]> {
  const { data } = await http.get<Order[]>("/admin/orders");
  return data;
}

export async function createProduct(product: Product): Promise<Product> {
  const { data } = await http.post<Product>("/admin/products", product);
  return data;
}
