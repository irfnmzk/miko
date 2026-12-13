import { useEffect, useState } from "react";

import { getFileIndex } from "~/api/client";

const noPaths: string[] = [];

interface IndexResult {
  requestKey: string;
  paths: string[];
  error: string | null;
}

export function useFileIndex(sessionId: string, refreshKey: string) {
  const [result, setResult] = useState<IndexResult | null>(null);
  const requestKey = `${sessionId}:${refreshKey}`;

  useEffect(() => {
    let current = true;
    getFileIndex(sessionId)
      .then((index) => {
        if (current) setResult({ requestKey, paths: index.paths, error: null });
      })
      .catch((error: unknown) => {
        if (!current) return;
        const message = error instanceof Error ? error.message : "Could not list the files.";
        setResult((previous) => ({
          requestKey,
          paths: previous?.paths ?? noPaths,
          error: message,
        }));
      });
    return () => {
      current = false;
    };
  }, [sessionId, requestKey]);

  return {
    paths: result?.paths ?? noPaths,
    error: result?.error ?? null,
    pending: result?.requestKey !== requestKey,
  };
}
