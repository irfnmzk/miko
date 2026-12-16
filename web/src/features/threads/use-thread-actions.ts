import { useState } from "react";

import { describeError, finishThread } from "~/api/client";
import type { Thread } from "~/api/types";

export function useThreadActions(thread: Thread) {
  const [finishing, setFinishing] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function finish() {
    setFinishing(true);
    setError(null);
    try {
      await finishThread(thread.id);
    } catch (cause) {
      setError(describeError(cause, "Could not finish the thread."));
    } finally {
      setFinishing(false);
    }
  }

  return { finish, finishing, error };
}
