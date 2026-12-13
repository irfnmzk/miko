import { useEffect } from "react";

import { refreshEverything, refreshProjects, refreshSessions } from "~/state/sync";
import { connectWorkspaceSocket } from "~/state/workspace-socket";

function reportRefreshFailure(error: unknown) {
  console.error("Could not refresh sessions.", error);
}

export function useWorkspaceConnection() {
  useEffect(() => {
    refreshSessions().catch(reportRefreshFailure);
    refreshProjects().catch(reportRefreshFailure);
    return connectWorkspaceSocket({
      onOpen: () => {
        refreshEverything().catch(reportRefreshFailure);
      },
    });
  }, []);
}
