import { useEffect } from "react";

import { refreshBots, refreshEverything, refreshSessions } from "~/state/sync";
import { connectWorkspaceSocket } from "~/state/workspace-socket";

function reportRefreshFailure(error: unknown) {
  console.error("Could not refresh the workspace.", error);
}

export function useWorkspaceConnection() {
  useEffect(() => {
    refreshSessions().catch(reportRefreshFailure);
    refreshBots().catch(reportRefreshFailure);
    return connectWorkspaceSocket({
      onOpen: () => {
        refreshEverything().catch(reportRefreshFailure);
      },
    });
  }, []);
}
