import { useEffect, useRef, useState } from "react";

import { describeError } from "@/api/connection";
import { getVault } from "@/api/endpoints";
import { useLive } from "@/live/use-live";
import { useConnection } from "@/workspaces/server-context";

export function useAlwaysAllow(botId: string, owner: boolean) {
  const connection = useConnection();
  const vaultVersion = useLive((live) => live.vaultVersion);
  const [alwaysAllow, setAlwaysAllow] = useState<boolean | null>(null);
  const [error, setError] = useState("");
  const requestVersion = useRef(0);

  useEffect(() => {
    if (!owner) return undefined;
    const watchedVaultVersion = vaultVersion;
    requestVersion.current += 1;
    const request = requestVersion.current;
    getVault(connection)
      .then((vault) => {
        if (request !== requestVersion.current || watchedVaultVersion !== vaultVersion) return;
        const access = vault.bots.find((each) => each.botId === botId);
        setAlwaysAllow(access?.alwaysAllow ?? false);
        setError("");
      })
      .catch((failure: unknown) => {
        if (request === requestVersion.current && watchedVaultVersion === vaultVersion)
          setError(describeError(failure, "Couldn't load secret access."));
      });
    return () => {
      requestVersion.current += 1;
    };
  }, [botId, connection, owner, vaultVersion]);

  return { alwaysAllow, error };
}
