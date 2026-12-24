import { useState } from "react";

import { describeError, imageUpdate, newJoinToken, removeComputer } from "~/api/client";
import {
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

  function remove() {
    void attempt(() => removeComputer(computerId), "Could not delete the computer.");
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
    remove,
    joinAgain,
    updateImage,
    rename: () => showRenamePC(computerId),
    resize: () => showResize(computerId),
  };
}
