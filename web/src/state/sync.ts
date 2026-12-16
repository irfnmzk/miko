import {
  getMe,
  listBots,
  listMembers,
  listComputers,
  listMachines,
  listConnections,
  listGroups,
  listItems,
  listSections,
  listSessions,
  getVault,
} from "~/api/client";
import { replaceBots } from "~/state/bots-store";
import { replaceComputers } from "~/state/computers-store";
import { replaceConnections } from "~/state/connections-store";
import { replaceGroups } from "~/state/groups-store";
import { replaceMe } from "~/state/me-store";
import { replaceMembers } from "~/state/members-store";
import { replaceSections } from "~/state/sections-store";
import { replaceVault } from "~/state/vault-store";
import { loadedItemSessionIds, replaceItems, replaceSessions } from "~/state/sessions-store";

export async function refreshSessions() {
  replaceSessions(await listSessions());
}

export async function refreshBots() {
  replaceBots(await listBots());
}

export async function refreshGroups() {
  replaceGroups(await listGroups());
}

export async function refreshSidebarSections() {
  replaceSections(await listSections());
}

export async function refreshConnections() {
  replaceConnections(await listConnections());
}

export async function refreshComputers() {
  const [machines, computers] = await Promise.all([listMachines(), listComputers()]);
  replaceComputers(machines, computers);
}

export async function refreshMe() {
  replaceMe(await getMe());
}

export async function refreshMembers() {
  replaceMembers(await listMembers());
}

export async function refreshVault() {
  replaceVault(await getVault());
}

export async function refreshItems(sessionId: string) {
  replaceItems(sessionId, await listItems(sessionId));
}

export async function refreshEverything() {
  await Promise.all([
    refreshSessions(),
    refreshBots(),
    refreshGroups(),
    refreshSidebarSections(),
    refreshConnections(),
    refreshComputers(),
    refreshMe(),
    refreshMembers(),
    refreshVault(),
    ...loadedItemSessionIds().map(refreshItems),
  ]);
}
