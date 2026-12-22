import { http } from "./http";
import type { Order } from "./types";

export async function placeOrder(): Promise<Order> {
  const { data } = await http.post<Order>("/orders");
  return data;
}

export async function listOrders(): Promise<Order[]> {
  const { data } = await http.get<Order[]>("/orders");
  return data;
}

export async function getOrder(id: string): Promise<Order> {
  const { data } = await http.get<Order>(`/orders/${id}`);
  return data;
}
