import axios from "axios";
import { LOGIN_PATH } from "../pages/LoginPage";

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

// An expired session sends the user back to sign in.
http.interceptors.response.use(undefined, (error) => {
  if (error.response?.status === 401) {
    setSession(null);
    window.location.assign(LOGIN_PATH);
  }
  return Promise.reject(error);
});
