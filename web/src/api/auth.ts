import { http, setSession } from "./http";
import type { Session } from "./types";

export async function login(email: string): Promise<Session> {
  const { data } = await http.post<Session>("/auth/login", { email });
  setSession(data.token);
  return data;
}

export function logout() {
  setSession(null);
}
