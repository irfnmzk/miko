import { useEffect, useState } from "react";

import { loadAppearance } from "@/settings/appearance-store";
import { loadBotActivity } from "@/settings/bot-activity-store";
import { loadWorkspaces } from "@/workspaces/workspaces-store";

export function useAppReady(): boolean {
  const [ready, setReady] = useState(false);

  useEffect(() => {
    void Promise.all([loadWorkspaces(), loadAppearance(), loadBotActivity()]).finally(() =>
      setReady(true),
    );
  }, []);

  return ready;
}
