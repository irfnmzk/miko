import { useEffect, useState } from "react";

import { checkMachine, describeError, removeMachine, removeUnusedImages } from "~/api/client";
import type { MachineCheck } from "~/api/types";

function watchMachineCheck(machineId: string, onCheck: (check: MachineCheck) => void): () => void {
  let current = true;
  checkMachine(machineId)
    .then((checked) => {
      if (current) onCheck(checked);
    })
    .catch((caught: unknown) => {
      if (current) onCheck({ online: false, message: describeError(caught, "Not reachable.") });
    });
  return () => {
    current = false;
  };
}

export function useMachineRow(machineId: string, manage: boolean) {
  const [check, setCheck] = useState<MachineCheck | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [note, setNote] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(
    () => (manage ? watchMachineCheck(machineId, setCheck) : undefined),
    [machineId, manage],
  );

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
