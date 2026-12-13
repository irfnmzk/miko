import { useEffect } from "react";

import { loadHarnesses, useHarnessesStore } from "~/state/harnesses-store";

export function useHarnessCatalogs() {
  const catalogs = useHarnessesStore((state) => state.catalogs);
  const status = useHarnessesStore((state) => state.status);

  useEffect(() => {
    if (status === "idle") void loadHarnesses();
  }, [status]);

  return catalogs;
}
