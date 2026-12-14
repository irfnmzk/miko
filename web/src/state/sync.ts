import {
  listBots,
  listGroups,
  listItems,
  listProjects,
  listSessions,
  listTerminals,
} from "~/api/client";
import { replaceBots } from "~/state/bots-store";
import { replaceGroups } from "~/state/groups-store";
import { replaceProjects } from "~/state/projects-store";
import { loadedItemSessionIds, replaceItems, replaceSessions } from "~/state/sessions-store";
import { replaceSessionTerminals, useTerminalStore } from "~/state/terminal-store";

export async function refreshSessions() {
  replaceSessions(await listSessions());
}

export async function refreshBots() {
  replaceBots(await listBots());
}

export async function refreshGroups() {
  replaceGroups(await listGroups());
}

export async function refreshProjects() {
  replaceProjects(await listProjects());
}

export async function refreshItems(sessionId: string) {
  replaceItems(sessionId, await listItems(sessionId));
}

export async function refreshTerminals(sessionId: string) {
  replaceSessionTerminals(sessionId, await listTerminals(sessionId));
}

function loadedTerminalSessionIds(): string[] {
  return Object.keys(useTerminalStore.getState().terminalsBySession);
}

export async function refreshEverything() {
  await Promise.all([
    refreshSessions(),
    refreshProjects(),
    refreshBots(),
    refreshGroups(),
    ...loadedItemSessionIds().map(refreshItems),
    ...loadedTerminalSessionIds().map(refreshTerminals),
  ]);
}
