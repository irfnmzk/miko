import { useEffect, useEffectEvent, useState } from "react";

import { describeError } from "@/api/connection";

export function useSettingsRequest<Value>(load: () => Promise<Value>, fallback: Value) {
  const loadCurrent = useEffectEvent(load);
  const [value, setValue] = useState<Value>(fallback);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  async function refresh(): Promise<void> {
    setLoading(true);
    setError("");
    try {
      setValue(await loadCurrent());
    } catch (failure) {
      setError(describeError(failure, "Couldn't read this setting."));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    let current = true;
    void loadCurrent()
      .then((loaded) => {
        if (current) setValue(loaded);
      })
      .catch((failure: unknown) => {
        if (current) setError(describeError(failure, "Couldn't read this setting."));
      })
      .finally(() => {
        if (current) setLoading(false);
      });
    return () => {
      current = false;
    };
  }, []);

  return { value, setValue, loading, error, refresh };
}
