import { useEffect } from "react";

import type { Connection } from "@/api/connection";
import { describeError } from "@/api/connection";
import { listBots, listItems, listSessions } from "@/api/endpoints";
import {
  dropLive,
  liveOf,
  replaceBots,
  replaceItems,
  replaceSessions,
  resetLive,
  setLiveError,
} from "@/live/live-store";
import { startLive } from "@/live/workspace-socket";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

async function reloadOpenChats(connection: Connection): Promise<void> {
  const open = Object.keys(liveOf(connection.server).itemsBySession);
  const loaded = await Promise.all(open.map((sessionId) => listItems(connection, sessionId)));
  open.forEach((sessionId, index) =>
    replaceItems(connection.server, sessionId, loaded[index] ?? []),
  );
}

async function refresh(connection: Connection): Promise<void> {
  try {
    const [bots, sessions] = await Promise.all([listBots(connection), listSessions(connection)]);
    replaceBots(connection.server, bots);
    replaceSessions(connection.server, sessions);
    await reloadOpenChats(connection);
    setLiveError(connection.server, "");
  } catch (failure) {
    setLiveError(connection.server, describeError(failure, "Couldn't reach the workspace."));
  }
}

function LiveWorkspace(props: { connection: Connection }) {
  const { connection } = props;

  useEffect(() => {
    resetLive(connection.server);
    void refresh(connection);
    const stop = startLive(connection, () => void refresh(connection));
    return () => {
      stop();
      dropLive(connection.server);
    };
  }, [connection]);

  return null;
}

export function LiveWorkspaces() {
  const connections = useWorkspacesStore((state) => state.connections);
  return Object.values(connections).map((connection) => (
    <LiveWorkspace key={connection.server} connection={connection} />
  ));
}
