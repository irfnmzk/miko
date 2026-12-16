import { useState } from "react";

import { describeError, setAlwaysAllowSecrets } from "~/api/client";
import { refreshVault } from "~/state/sync";
import { markBotAlwaysAllow } from "~/state/vault-store";

export function useAlwaysAllow() {
  const [error, setError] = useState<string | null>(null);

  async function change(botId: string, alwaysAllow: boolean) {
    setError(null);
    markBotAlwaysAllow(botId, alwaysAllow);
    try {
      await setAlwaysAllowSecrets(botId, alwaysAllow);
    } catch (caught) {
      setError(describeError(caught, "Could not change the setting."));
      void refreshVault();
    }
  }

  return {
    error,
    change: (botId: string, alwaysAllow: boolean) => void change(botId, alwaysAllow),
  };
}
