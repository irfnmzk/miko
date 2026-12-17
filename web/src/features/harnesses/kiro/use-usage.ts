import { useEffect, useState } from "react";

import { describeError, getUsage } from "~/api/client";
import type { Usage } from "~/api/types";

const readFailed = "Could not read usage.";

export function useUsage() {
  const [usage, setUsage] = useState<Usage | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    getUsage(false)
      .then((read) => {
        if (current) setUsage(read);
      })
      .catch((caught: unknown) => {
        if (current) setError(describeError(caught, readFailed));
      })
      .finally(() => {
        if (current) setLoading(false);
      });
    return () => {
      current = false;
    };
  }, []);

  async function refresh() {
    setLoading(true);
    setError(null);
    try {
      setUsage(await getUsage(true));
    } catch (caught) {
      setError(describeError(caught, readFailed));
    } finally {
      setLoading(false);
    }
  }

  async function reload() {
    try {
      setUsage(await getUsage(false));
    } catch (caught) {
      setError(describeError(caught, readFailed));
    }
  }

  return {
    usage,
    loading,
    error,
    refresh: () => void refresh(),
    reload: () => void reload(),
  };
}
