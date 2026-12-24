import { useEffect } from "react";

import { EventComputersChanged, EventHarnessesChanged, type Event } from "~/api/types";

import type { Connection } from "@/api/connection";
import { describeError } from "@/api/connection";
import {
  getMe,
  listBots,
  listComputers,
  listHarnesses,
  listItems,
  listSections,
  listSessions,
} from "@/api/endpoints";
import {
  dropLive,
  liveOf,
  replaceBots,
  replaceComputers,
  replaceHarnesses,
  replaceItems,
  replaceSections,
  replaceSessions,
  resetLive,
  setLiveError,
  setMyId,
} from "@/live/live-store";
import { startLive } from "@/live/workspace-socket";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

async function reloadOpenChats(connection: Connection): Promise<void> {
  const open = Object.keys(liveOf(connection.server).itemsBySession);
  const loaded = await Promise.all(open.map((sessionId) => listItems(connection, sessionId)));
  open.forEach((sessionId, index) =>
    replaceItems(connection.server, sessionId, loaded[index]?.items ?? []),
  );
}

async function refreshHarnesses(connection: Connection): Promise<void> {
  replaceHarnesses(connection.server, await listHarnesses(connection));
}

async function refreshComputers(connection: Connection): Promise<void> {
  replaceComputers(connection.server, await listComputers(connection));
}

function reportFailure(failure: unknown): void {
  console.warn("Couldn't refresh the workspace's models or computers.", failure);
}

function refreshOnEvent(connection: Connection, event: Event): void {
  if (event.type === EventHarnessesChanged) refreshHarnesses(connection).catch(reportFailure);
  if (event.type === EventComputersChanged) refreshComputers(connection).catch(reportFailure);
}

async function refresh(connection: Connection): Promise<void> {
  try {
    const [me, bots, sections, sessions] = await Promise.all([
      getMe(connection),
      listBots(connection),
      listSections(connection),
      listSessions(connection),
    ]);
    setMyId(connection.server, me.id);
    replaceBots(connection.server, bots);
    replaceSections(connection.server, sections);
    replaceSessions(connection.server, sessions);
    refreshHarnesses(connection).catch(reportFailure);
    refreshComputers(connection).catch(reportFailure);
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
    const stop = startLive(
      connection,
      () => void refresh(connection),
      (event) => refreshOnEvent(connection, event),
    );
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
