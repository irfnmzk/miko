import { useCallback, useEffect, useState } from "react";

import type { Sharing } from "~/api/types";
import { describeError, getSharing, setSharing } from "~/api/client";

const checkFailed = "Could not check Tailscale.";

export function usePhoneSharing(enabled: boolean) {
  const [sharing, setCurrent] = useState<Sharing | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const check = useCallback(async () => {
    setBusy(true);
    setError("");
    try {
      setCurrent(await getSharing());
    } catch (failure) {
      setError(describeError(failure, checkFailed));
    }
    setBusy(false);
  }, []);

  useEffect(() => {
    let current = true;
    const found = enabled ? getSharing() : Promise.resolve(null);
    found
      .then((read) => {
        if (current && read !== null) setCurrent(read);
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, checkFailed));
      });
    return () => {
      current = false;
    };
  }, [enabled]);

  async function turn(on: boolean) {
    setBusy(true);
    setError("");
    try {
      setCurrent(await setSharing(on));
    } catch (failure) {
      setError(describeError(failure, "Could not change phone access."));
    }
    setBusy(false);
  }

  return { sharing, busy, error, check, turn };
}
