export interface Product {
  id: string;
  name: string;
  description: string;
  priceCents: number;
  stock: number;
}

export interface CartItem {
  id: string;
  productId: string;
  quantity: number;
}

export interface Cart {
  userId: string;
  items: CartItem[];
}

export interface Order {
  id: string;
  userId: string;
  items: CartItem[];
  totalCents: number;
  status: "placed" | "shipped";
  placedAt: string;
}

export interface Account {
  userId: string;
  email: string;
  name: string;
  phone: string;
}

export interface Promotion {
  id: string;
  title: string;
  discountPercent: number;
}

export interface Session {
  token: string;
  userId: string;
}
