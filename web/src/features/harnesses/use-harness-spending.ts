import { useEffect, useState } from "react";

import { describeError, getDollarSpending } from "~/api/client";
import type { DollarSpending } from "~/api/types";

export function useHarnessSpending(harnessId: string) {
  const [spending, setSpending] = useState<DollarSpending | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let current = true;
    getDollarSpending(harnessId)
      .then((read) => {
        if (current) setSpending(read);
      })
      .catch((caught: unknown) => {
        if (current) setError(describeError(caught, "Could not read spending."));
      });
    return () => {
      current = false;
    };
  }, [harnessId]);

  return { spending, error };
}
