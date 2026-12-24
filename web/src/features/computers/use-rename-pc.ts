import { type FormEvent, useState } from "react";

import { describeError, renameComputer } from "~/api/client";
import type { Computer } from "~/api/types";
import { showRenamePC } from "~/state/computer-dialogs-store";

export function useRenamePC(computer: Computer) {
  const [name, setName] = useState(computer.name);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const trimmed = name.trim();

  async function rename() {
    setBusy(true);
    setError(null);
    try {
      await renameComputer(computer.id, trimmed);
      showRenamePC(null);
    } catch (caught) {
      setError(describeError(caught, "Could not rename this PC."));
    } finally {
      setBusy(false);
    }
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    if (trimmed.length > 0 && !busy) void rename();
  }

  return { name, setName, busy, error, complete: trimmed.length > 0, submit };
}
