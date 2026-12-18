import { useState } from "react";

import { addGroupTask, describeError } from "~/api/client";

export function useNewGroupTask(groupId: string) {
  const [title, setTitle] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function add() {
    if (title.trim() === "") return;
    setBusy(true);
    setError(null);
    try {
      await addGroupTask(groupId, title.trim(), "");
      setTitle("");
    } catch (cause) {
      setError(describeError(cause, "Could not add the task."));
    } finally {
      setBusy(false);
    }
  }

  return { title, setTitle, add, busy, error };
}
