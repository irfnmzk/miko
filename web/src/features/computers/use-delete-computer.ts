import { useState } from "react";

import { ApiError, describeError, removeComputer } from "~/api/client";
import type { Computer } from "~/api/types";
import { type DeleteStep, deleteStepFor } from "~/features/computers/delete-computer-text";
import { showDeleteComputer } from "~/state/computer-dialogs-store";

export function useDeleteComputer(computer: Computer) {
  const [step, setStep] = useState<DeleteStep>("confirm");
  const [reason, setReason] = useState("");
  const [stopBots, setStopBots] = useState(false);
  const [force, setForce] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function nextOptions() {
    return {
      stopBots: stopBots || step === "stop-bots",
      force: force || step === "force",
    };
  }

  async function remove() {
    const options = nextOptions();
    setStopBots(options.stopBots);
    setForce(options.force);
    setBusy(true);
    setError(null);
    try {
      await removeComputer(computer.id, options);
      showDeleteComputer(null);
    } catch (caught) {
      const next = caught instanceof ApiError ? deleteStepFor(caught.code) : null;
      if (next === null) {
        setError(describeError(caught, "Could not delete the computer."));
        return;
      }
      setStep(next);
      setReason(describeError(caught, ""));
    } finally {
      setBusy(false);
    }
  }

  return {
    step,
    reason,
    busy,
    error,
    confirm: () => {
      if (!busy) void remove();
    },
  };
}
