import type { AgentAccount } from "~/api/types";
import { AccountFull, AccountOut } from "~/api/types";
import { formatResetDay } from "~/features/harnesses/kiro/usage-text";

export function accountNote(account: AgentAccount): string {
  if (account.status === AccountOut) return `Out until ${formatResetDay(account.outUntil)}`;
  if (account.status === AccountFull) return "Nearly full";
  return "";
}
