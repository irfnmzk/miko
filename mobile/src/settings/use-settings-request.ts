import { useEffect, useEffectEvent, useRef, useState } from "react";

import { describeError } from "@/api/connection";

export function useSettingsRequest<Value>(
  load: () => Promise<Value>,
  fallback: Value,
  reconcile: (current: Value, loaded: Value) => Value = (_current, loaded) => loaded,
) {
  const loadCurrent = useEffectEvent(load);
  const reconcileCurrent = useRef(reconcile);
  useEffect(() => {
    reconcileCurrent.current = reconcile;
  }, [reconcile]);
  const requestVersion = useRef(0);
  const [value, setValue] = useState<Value>(fallback);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  async function refreshResult(): Promise<boolean> {
    const version = requestVersion.current + 1;
    requestVersion.current = version;
    setLoading(true);
    setError("");
    try {
      const loaded = await loadCurrent();
      if (version !== requestVersion.current) return false;
      setValue((current) => reconcileCurrent.current(current, loaded));
      return true;
    } catch (failure) {
      if (version === requestVersion.current)
        setError(describeError(failure, "Couldn't read this setting."));
      return false;
    } finally {
      if (version === requestVersion.current) setLoading(false);
    }
  }

  async function refresh(): Promise<void> {
    await refreshResult();
  }

  useEffect(() => {
    const version = requestVersion.current + 1;
    requestVersion.current = version;
    void loadCurrent()
      .then((loaded) => {
        if (version === requestVersion.current)
          setValue((current) => reconcileCurrent.current(current, loaded));
      })
      .catch((failure: unknown) => {
        if (version === requestVersion.current)
          setError(describeError(failure, "Couldn't read this setting."));
      })
      .finally(() => {
        if (version === requestVersion.current) setLoading(false);
      });
    return () => {
      requestVersion.current += 1;
    };
  }, []);

  return { value, setValue, loading, error, refresh, refreshResult };
}
