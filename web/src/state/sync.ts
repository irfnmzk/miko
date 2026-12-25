import {
  getMe,
  listBots,
  listMembers,
  listComputers,
  listMachines,
  listConnections,
  listItems,
  listSections,
  listSessions,
  getVault,
} from "~/api/client";
import { replaceBots } from "~/state/bots-store";
import { replaceComputers } from "~/state/computers-store";
import { replaceConnections } from "~/state/connections-store";
import { replaceMe } from "~/state/me-store";
import { replaceMembers } from "~/state/members-store";
import { replaceSections } from "~/state/sections-store";
import { replaceVault } from "~/state/vault-store";
import {
  hasMoreItems,
  isLoadingOlderItems,
  loadedItemSessionIds,
  mergeItemsAround,
  prependItems,
  replaceItems,
  replaceSessions,
  setLoadingOlderItems,
  useSessionsStore,
} from "~/state/sessions-store";

export async function refreshSessions() {
  replaceSessions(await listSessions());
}

export async function refreshBots() {
  replaceBots(await listBots());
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

export async function loadOlderItems(sessionId: string) {
  const state = useSessionsStore.getState();
  const items = state.itemsBySession[sessionId] ?? [];
  if (!hasMoreItems(sessionId) || isLoadingOlderItems(sessionId) || items.length === 0) return;
  setLoadingOlderItems(sessionId, true);
  try {
    prependItems(sessionId, await listItems(sessionId, { before: items[0]?.id }));
  } finally {
    setLoadingOlderItems(sessionId, false);
  }
}

export async function loadItemsAround(sessionId: string, itemId: string) {
  mergeItemsAround(sessionId, await listItems(sessionId, { around: itemId }));
}

export async function refreshEverything() {
  await Promise.all([
    refreshSessions(),
    refreshBots(),
    refreshSidebarSections(),
    refreshConnections(),
    refreshComputers(),
    refreshMe(),
    refreshMembers(),
    refreshVault(),
    ...loadedItemSessionIds().map(refreshItems),
  ]);
}
