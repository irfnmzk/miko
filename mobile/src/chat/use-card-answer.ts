import { useState } from "react";

import { describeError } from "@/api/connection";
import { upsertItem } from "@/live/live-store";
import { answerCard } from "@/api/endpoints";
import { useConnection } from "@/workspaces/server-context";

export function useCardAnswer(sessionId: string, itemId: string) {
  const connection = useConnection();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function run(action: () => Promise<void>): Promise<void> {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (failure) {
      setError(describeError(failure, "Couldn't answer the card."));
    } finally {
      setBusy(false);
    }
  }

  function answer(value: string): void {
    void run(async () =>
      upsertItem(connection.server, await answerCard(connection, sessionId, itemId, value)),
    );
  }

  return { busy, error, answer, run, connection };
}
