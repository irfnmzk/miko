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
  beginHarnessRefresh,
  beginMeRefresh,
  captureBotRefreshRequest,
  captureItemRefreshRequest,
  dropLive,
  liveOf,
  replaceBotsFromRefresh,
  replaceComputers,
  replaceHarnessesFromRefresh,
  refreshItemPage,
  replaceSections,
  replaceSessions,
  resetLive,
  setHarnessesErrorFromRefresh,
  setLiveError,
  setMeFromRefresh,
} from "@/live/live-store";
import { startLive } from "@/live/workspace-socket";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

function workspaceLifecycleIsCurrent(server: string, workspaceLifecycleVersion: number): boolean {
  return liveOf(server).workspaceLifecycleVersion === workspaceLifecycleVersion;
}

async function reloadOpenChats(
  connection: Connection,
  workspaceLifecycleVersion: number,
): Promise<void> {
  if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
  const open = Object.keys(liveOf(connection.server).itemsBySession);
  const requests = open.map((sessionId) => ({
    sessionId,
    request: captureItemRefreshRequest(connection.server, sessionId),
    response: listItems(connection, sessionId),
  }));
  const loaded = await Promise.all(requests.map((request) => request.response));
  if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
  requests.forEach((request, index) => {
    const page = loaded[index];
    if (page !== undefined) {
      refreshItemPage(connection.server, request.sessionId, page, request.request);
    }
  });
}

async function refreshHarnesses(
  connection: Connection,
  workspaceLifecycleVersion: number,
): Promise<void> {
  if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
  const request = beginHarnessRefresh(connection.server);
  try {
    const harnesses = await listHarnesses(connection);
    if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
    replaceHarnessesFromRefresh(connection.server, harnesses, request);
  } catch (failure) {
    if (workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) {
      setHarnessesErrorFromRefresh(
        connection.server,
        describeError(failure, "Couldn't load coding agents."),
        request,
      );
    }
    throw failure;
  }
}

async function refreshComputers(
  connection: Connection,
  workspaceLifecycleVersion: number,
): Promise<void> {
  const computers = await listComputers(connection);
  if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
  replaceComputers(connection.server, computers);
}

async function refreshMe(connection: Connection, workspaceLifecycleVersion: number): Promise<void> {
  if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
  const request = beginMeRefresh(connection.server);
  const me = await getMe(connection);
  if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
  setMeFromRefresh(connection.server, me, request);
}

function reportFailure(failure: unknown): void {
  console.warn("Couldn't refresh the workspace's models or computers.", failure);
}

function refreshOnEvent(
  connection: Connection,
  event: Event,
  workspaceLifecycleVersion: number,
): void {
  if (event.type === EventHarnessesChanged) {
    refreshHarnesses(connection, workspaceLifecycleVersion).catch(reportFailure);
  }
  if (event.type === EventComputersChanged) {
    refreshComputers(connection, workspaceLifecycleVersion).catch(reportFailure);
  }
  if (event.type === EventMembersChanged) {
    refreshMe(connection, workspaceLifecycleVersion).catch(reportFailure);
  }
}

async function refresh(connection: Connection, workspaceLifecycleVersion: number): Promise<void> {
  if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
  const request = beginMeRefresh(connection.server);
  const botsRequest = captureBotRefreshRequest(connection.server);
  try {
    const [me, bots, sections, sessions] = await Promise.all([
      getMe(connection),
      listBots(connection),
      listSections(connection),
      listSessions(connection),
    ]);
    if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
    setMeFromRefresh(connection.server, me, request);
    replaceBotsFromRefresh(connection.server, bots, botsRequest);
    replaceSections(connection.server, sections);
    replaceSessions(connection.server, sessions);
    refreshHarnesses(connection, workspaceLifecycleVersion).catch(reportFailure);
    refreshComputers(connection, workspaceLifecycleVersion).catch(reportFailure);
    await reloadOpenChats(connection, workspaceLifecycleVersion);
    if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
    setLiveError(connection.server, "");
  } catch (failure) {
    if (!workspaceLifecycleIsCurrent(connection.server, workspaceLifecycleVersion)) return;
    setLiveError(connection.server, describeError(failure, "Couldn't reach the workspace."));
  }
}

function LiveWorkspace(props: { connection: Connection }) {
  const { connection } = props;

  useEffect(() => {
    resetLive(connection.server);
    const workspaceLifecycleVersion = liveOf(connection.server).workspaceLifecycleVersion;
    void refresh(connection, workspaceLifecycleVersion);
    const stop = startLive(
      connection,
      () => void refresh(connection, workspaceLifecycleVersion),
      (event) => refreshOnEvent(connection, event, workspaceLifecycleVersion),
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
