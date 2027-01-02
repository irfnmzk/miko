import { useEffect, useState } from "react";

import { loadBotSeen } from "@/bots/bot-seen-store";
import { loadAppearance } from "@/settings/appearance-store";
import { loadBotActivity } from "@/settings/bot-activity-store";
import { loadVaultActivity } from "@/settings/vault-activity-store";
import { loadWorkspaces } from "@/workspaces/workspaces-store";

export function useAppReady(): boolean {
  const [ready, setReady] = useState(false);

  useEffect(() => {
    void Promise.all([
      loadWorkspaces(),
      loadAppearance(),
      loadBotActivity(),
      loadBotSeen(),
      loadVaultActivity(),
    ]).finally(() => setReady(true));
  }, []);

  return ready;
}
