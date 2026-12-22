import axios from "axios";

// Every call goes through this instance: it carries the API version prefix and
// the session token.
export const http = axios.create({ baseURL: "/api/v1" });

let token: string | null = localStorage.getItem("session");

export function setSession(next: string | null) {
  token = next;
  if (next) localStorage.setItem("session", next);
  else localStorage.removeItem("session");
}

http.interceptors.request.use((config) => {
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});
