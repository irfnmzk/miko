import { useEffect, useState } from "react";

import { getFileIndex } from "~/api/client";

const noPaths: string[] = [];

interface LoadedPaths {
  sessionId: string;
  paths: string[];
}

export function useMentionPaths(sessionId: string | null, active: boolean) {
  const [loaded, setLoaded] = useState<LoadedPaths | null>(null);

  useEffect(() => {
    let current = true;
    if (active && sessionId !== null) {
      getFileIndex(sessionId)
        .then((index) => {
          if (current) setLoaded({ sessionId, paths: index.paths });
        })
        .catch((error: unknown) => {
          console.error("Could not list the files for mentions.", error);
        });
    }
    return () => {
      current = false;
    };
  }, [active, sessionId]);

  const matches = loaded !== null && loaded.sessionId === sessionId;
  return { paths: matches ? loaded.paths : noPaths, pending: active && !matches };
}
