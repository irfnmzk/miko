import { useEffect } from "react";

import {
  EventComputersChanged,
  EventHarnessesChanged,
  EventMembersChanged,
  type Event,
} from "~/api/types";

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
  beginMeRefresh,
  captureItemRefreshRequest,
  dropLive,
  liveOf,
  replaceBots,
  replaceComputers,
  replaceHarnesses,
  refreshItemPage,
  replaceSections,
  replaceSessions,
  resetLive,
  setLiveError,
  setMeFromRefresh,
} from "@/live/live-store";
import { startLive } from "@/live/workspace-socket";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

async function reloadOpenChats(connection: Connection): Promise<void> {
  const open = Object.keys(liveOf(connection.server).itemsBySession);
  const requests = open.map((sessionId) => ({
    sessionId,
    request: captureItemRefreshRequest(connection.server, sessionId),
    response: listItems(connection, sessionId),
  }));
  const loaded = await Promise.all(requests.map((request) => request.response));
  requests.forEach((request, index) => {
    const page = loaded[index];
    if (page !== undefined) {
      refreshItemPage(connection.server, request.sessionId, page, request.request);
    }
  });
}

async function refreshHarnesses(connection: Connection): Promise<void> {
  replaceHarnesses(connection.server, await listHarnesses(connection));
}

async function refreshComputers(connection: Connection): Promise<void> {
  replaceComputers(connection.server, await listComputers(connection));
}

async function refreshMe(connection: Connection): Promise<void> {
  const request = beginMeRefresh(connection.server);
  const me = await getMe(connection);
  setMeFromRefresh(connection.server, me, request);
}

function reportFailure(failure: unknown): void {
  console.warn("Couldn't refresh the workspace's models or computers.", failure);
}

function refreshOnEvent(connection: Connection, event: Event): void {
  if (event.type === EventHarnessesChanged) refreshHarnesses(connection).catch(reportFailure);
  if (event.type === EventComputersChanged) refreshComputers(connection).catch(reportFailure);
  if (event.type === EventMembersChanged) refreshMe(connection).catch(reportFailure);
}

async function refresh(connection: Connection): Promise<void> {
  const request = beginMeRefresh(connection.server);
  try {
    const [me, bots, sections, sessions] = await Promise.all([
      getMe(connection),
      listBots(connection),
      listSections(connection),
      listSessions(connection),
    ]);
    setMeFromRefresh(connection.server, me, request);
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
