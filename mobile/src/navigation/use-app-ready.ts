import { useEffect, useState } from "react";

import { loadAppearance } from "@/settings/appearance-store";
import { loadWorkspaces } from "@/workspaces/workspaces-store";

export function useAppReady(): boolean {
  const [ready, setReady] = useState(false);

  useEffect(() => {
    void Promise.all([loadWorkspaces(), loadAppearance()]).finally(() => setReady(true));
  }, []);

  return ready;
}
