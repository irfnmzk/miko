import { useState } from "react";

import { describeError, removeAgentAccount, reserveAgentAccount } from "~/api/client";

export function useAccountRow(accountId: string, onChanged: () => void) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function attempt(action: () => Promise<unknown>, fallback: string) {
    setBusy(true);
    setError(null);
    try {
      await action();
      onChanged();
    } catch (caught) {
      setError(describeError(caught, fallback));
    } finally {
      setBusy(false);
    }
  }

  function setInUse(inUse: boolean) {
    void attempt(() => reserveAgentAccount(accountId, !inUse), "Could not change the account.");
  }

  function remove() {
    void attempt(() => removeAgentAccount(accountId), "Could not remove the account.");
  }

  return { busy, error, setInUse, remove };
}
