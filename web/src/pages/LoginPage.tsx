import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { login } from "../api/auth";

export const LOGIN_PATH = "/login";

export function LoginPage() {
  const [email, setEmail] = useState("ada@example.com");
  const navigate = useNavigate();
  return (
    <main>
      <input value={email} onChange={(e) => setEmail(e.target.value)} />
      <button onClick={async () => (await login(email), navigate("/"))}>Sign in</button>
    </main>
  );
}
