import { useCallback, useEffect, useState } from "react";

import {
  SharingHomeNetwork,
  type Sharing,
  type SharingNetwork,
  type SharingRequest,
} from "~/api/types";
import { describeError, getSharing, setSharing } from "~/api/client";

const checkFailed = "Could not check phone access.";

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

  async function change(request: SharingRequest) {
    setBusy(true);
    setError("");
    try {
      setCurrent(await setSharing(request));
    } catch (failure) {
      setError(describeError(failure, "Could not change phone access."));
    }
    setBusy(false);
  }

  function turn(on: boolean) {
    return change({ on, network: sharing?.network ?? SharingHomeNetwork });
  }

  function choose(network: SharingNetwork) {
    return change({ on: sharing?.on ?? false, network });
  }

  return { sharing, busy, error, check, turn, choose };
}
