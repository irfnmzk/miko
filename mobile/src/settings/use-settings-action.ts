import { useState } from "react";

import { describeError } from "@/api/connection";

export function useSettingsAction() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function run(action: () => Promise<void>, fallback: string): Promise<boolean> {
    setBusy(true);
    setError("");
    try {
      await action();
      return true;
    } catch (failure) {
      setError(describeError(failure, fallback));
      return false;
    } finally {
      setBusy(false);
    }
  }

  return { busy, error, run, setError };
}
