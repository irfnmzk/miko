import { useState } from "react";

import { describeError } from "~/api/client";
import { checkSetup } from "~/features/setup/use-setup-status";

export function useSetupActions() {
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [addingKey, setAddingKey] = useState(false);

  async function checkAgain() {
    setChecking(true);
    setError(null);
    try {
      await checkSetup();
    } catch (caught) {
      setError(describeError(caught, "Could not check."));
    } finally {
      setChecking(false);
    }
  }

  return {
    checking,
    error,
    checkAgain: () => void checkAgain(),
    addingKey,
    openKeyDialog: () => setAddingKey(true),
    closeKeyDialog: () => setAddingKey(false),
    keyAdded: () => {
      setAddingKey(false);
      void checkAgain();
    },
  };
}
