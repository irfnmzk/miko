import { useEffect, useState } from "react";

import { describeError, getCLIStatus } from "~/api/client";
import type { CLIStatus } from "~/api/types";
import { loadHarnesses } from "~/state/harnesses-store";

export function useCLIStatus(harnessId: string, name: string) {
  const [status, setStatus] = useState<CLIStatus | null>(null);
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const checkFailed = `Could not check ${name}.`;

  useEffect(() => {
    let current = true;
    getCLIStatus(harnessId)
      .then((read) => {
        if (current) setStatus(read);
      })
      .catch((caught: unknown) => {
        if (current) setError(describeError(caught, checkFailed));
      });
    return () => {
      current = false;
    };
  }, [harnessId, checkFailed]);

  async function checkAgain() {
    setChecking(true);
    setError(null);
    try {
      setStatus(await getCLIStatus(harnessId));
      await loadHarnesses();
    } catch (caught) {
      setError(describeError(caught, checkFailed));
    } finally {
      setChecking(false);
    }
  }

  return { status, checking, error, checkAgain: () => void checkAgain() };
}
