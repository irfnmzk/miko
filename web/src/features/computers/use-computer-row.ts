import { useState } from "react";

import { describeError, imageUpdate, newJoinToken } from "~/api/client";
import {
  showDeleteComputer,
  showImageUpdate,
  showJoin,
  showRenamePC,
  showResize,
} from "~/state/computer-dialogs-store";

export function useComputerRow(computerId: string, name: string) {
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function attempt(action: () => Promise<void>, fallback: string) {
    setError(null);
    setBusy(true);
    try {
      await action();
    } catch (caught) {
      setError(describeError(caught, fallback));
    } finally {
      setBusy(false);
    }
  }

  function joinAgain() {
    void attempt(
      async () => showJoin(await newJoinToken(computerId)),
      "Could not make a join command.",
    );
  }

  function updateImage() {
    void attempt(
      async () => showImageUpdate({ name, update: await imageUpdate(computerId) }),
      "Could not make the update steps.",
    );
  }

  return {
    error,
    busy,
    remove: () => showDeleteComputer(computerId),
    joinAgain,
    updateImage,
    rename: () => showRenamePC(computerId),
    resize: () => showResize(computerId),
  };
}
