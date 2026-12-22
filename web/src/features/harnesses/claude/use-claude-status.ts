import { useEffect, useState } from "react";

import { describeError, getClaudeStatus } from "~/api/client";
import type { ClaudeStatus } from "~/api/types";
import { loadHarnesses } from "~/state/harnesses-store";

const checkFailed = "Could not check Claude Code.";

export function useClaudeStatus() {
  const [status, setStatus] = useState<ClaudeStatus | null>(null);
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    getClaudeStatus()
      .then((read) => {
        if (current) setStatus(read);
      })
      .catch((caught: unknown) => {
        if (current) setError(describeError(caught, checkFailed));
      });
    return () => {
      current = false;
    };
  }, []);

  async function checkAgain() {
    setChecking(true);
    setError(null);
    try {
      setStatus(await getClaudeStatus());
      await loadHarnesses();
    } catch (caught) {
      setError(describeError(caught, checkFailed));
    } finally {
      setChecking(false);
    }
  }

  return { status, checking, error, checkAgain: () => void checkAgain() };
}
