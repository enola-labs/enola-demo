import { useState } from "react";
import { getAccount, updateAccount } from "../api/account";
import { useAsync } from "../useAsync";

export function AccountPage() {
  const { data: account, setData } = useAsync(getAccount);
  const [name, setName] = useState("");
  if (!account) return <p>Loading</p>;
  return (
    <main>
      <p>{account.email}</p>
      <input placeholder={account.name} value={name} onChange={(e) => setName(e.target.value)} />
      <button onClick={async () => setData(await updateAccount({ name }))}>Save</button>
    </main>
  );
}
