import { http } from "./http";
import type { Account } from "./types";

export async function getAccount(): Promise<Account> {
  const { data } = await http.get<Account>("/account");
  return data;
}

export async function updateAccount(patch: Partial<Account>): Promise<Account> {
  const { data } = await http.put<Account>("/account", patch);
  return data;
}
