import { useEffect, useState } from "react";

import { describeError } from "@/api/connection";
import { getVault, setAlwaysAllowSecrets } from "@/api/endpoints";
import { useConnection } from "@/workspaces/server-context";

export function useAlwaysAllow(botId: string, owner: boolean) {
  const connection = useConnection();
  const [alwaysAllow, setAlwaysAllow] = useState<boolean | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!owner) return undefined;
    let current = true;
    getVault(connection)
      .then((vault) => {
        if (!current) return;
        const access = vault.bots.find((each) => each.botId === botId);
        setAlwaysAllow(access?.alwaysAllow ?? false);
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, "Couldn't load secrets."));
      });
    return () => {
      current = false;
    };
  }, [connection, botId, owner]);

  async function change(next: boolean): Promise<void> {
    const previous = alwaysAllow;
    setAlwaysAllow(next);
    setError("");
    try {
      await setAlwaysAllowSecrets(connection, botId, next);
    } catch (failure) {
      setAlwaysAllow(previous);
      setError(describeError(failure, "Couldn't change it."));
    }
  }

  return { alwaysAllow, error, change };
}
