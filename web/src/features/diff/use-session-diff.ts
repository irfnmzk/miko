import { useEffect, useState } from "react";

import { describeError, getSessionDiff } from "~/api/client";
import type { DiffScope, SessionDiff } from "~/api/types";

export interface SessionDiffState {
  diff: SessionDiff | null;
  error: string | null;
  pending: boolean;
  refresh: () => void;
}

interface DiffResult {
  scopeKey: string;
  requestKey: string;
  diff: SessionDiff | null;
  error: string | null;
}

function failedResult(
  previous: DiffResult | null,
  scopeKey: string,
  requestKey: string,
  error: unknown,
): DiffResult {
  const keptDiff = previous?.scopeKey === scopeKey ? previous.diff : null;
  const message = describeError(error, "Could not load the diff.");
  return { scopeKey, requestKey, diff: keptDiff, error: message };
}

export function useSessionDiff(
  sessionId: string,
  scope: DiffScope,
  refreshKey: string,
): SessionDiffState {
  const [manualRefreshes, setManualRefreshes] = useState(0);
  const [result, setResult] = useState<DiffResult | null>(null);
  const scopeKey = `${sessionId}:${scope}`;
  const requestKey = `${scopeKey}:${refreshKey}:${manualRefreshes}`;

  useEffect(() => {
    let current = true;
    getSessionDiff(sessionId, scope)
      .then((diff) => {
        if (current) setResult({ scopeKey, requestKey, diff, error: null });
      })
      .catch((error: unknown) => {
        if (!current) return;
        setResult((previous) => failedResult(previous, scopeKey, requestKey, error));
      });
    return () => {
      current = false;
    };
  }, [sessionId, scope, scopeKey, requestKey]);

  const sameScope = result?.scopeKey === scopeKey;
  return {
    diff: sameScope ? result.diff : null,
    error: sameScope ? result.error : null,
    pending: result?.requestKey !== requestKey,
    refresh: () => setManualRefreshes((count) => count + 1),
  };
}
