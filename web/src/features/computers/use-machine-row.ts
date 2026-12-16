import { useEffect, useState } from "react";

import { checkMachine, describeError, removeMachine, removeUnusedImages } from "~/api/client";
import type { MachineCheck } from "~/api/types";

export function useMachineRow(machineId: string) {
  const [check, setCheck] = useState<MachineCheck | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [note, setNote] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let current = true;
    checkMachine(machineId)
      .then((checked) => {
        if (current) setCheck(checked);
      })
      .catch((caught: unknown) => {
        if (current) setCheck({ online: false, message: describeError(caught, "Not reachable.") });
      });
    return () => {
      current = false;
    };
  }, [machineId]);

  async function attempt(action: () => Promise<void>, fallback: string) {
    setError(null);
    setNote(null);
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
    void attempt(() => removeMachine(machineId), "Could not remove the machine.");
  }

  function cleanImages() {
    void attempt(async () => {
      const removed = await removeUnusedImages(machineId);
      setNote(removed === 0 ? "No old images to remove." : `Removed ${removed} old images.`);
    }, "Could not remove old images.");
  }

  return { check, error, note, busy, remove, cleanImages };
}
