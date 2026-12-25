import { useState } from "react";

import { latestTaskRunner } from "@/ui/latest-task";

export function useLatestSave<Value>(saved: Value, save: (value: Value) => Promise<void>) {
  const [draft, setDraft] = useState<{ value: Value } | null>(null);
  const [run] = useState(latestTaskRunner);

  async function change(value: Value): Promise<void> {
    setDraft({ value });
    const settled = await run(() => save(value));
    if (settled) setDraft(null);
  }

  return { value: draft === null ? saved : draft.value, change };
}
