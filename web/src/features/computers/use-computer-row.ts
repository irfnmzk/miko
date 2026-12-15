import { useEffect, useState } from "react";

import { checkComputer, describeError, removeComputer } from "~/api/client";
import type { ComputerCheck } from "~/api/types";

export function useComputerRow(computerId: string) {
  const [check, setCheck] = useState<ComputerCheck | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [removing, setRemoving] = useState(false);

  useEffect(() => {
    let current = true;
    checkComputer(computerId)
      .then((checked) => {
        if (current) setCheck(checked);
      })
      .catch((caught: unknown) => {
        if (current) setCheck({ online: false, message: describeError(caught, "Not reachable.") });
      });
    return () => {
      current = false;
    };
  }, [computerId]);

  async function remove() {
    setError(null);
    setRemoving(true);
    try {
      await removeComputer(computerId);
    } catch (caught) {
      setError(describeError(caught, "Could not remove the computer."));
    } finally {
      setRemoving(false);
    }
  }

  return { check, error, removing, remove: () => void remove() };
}
