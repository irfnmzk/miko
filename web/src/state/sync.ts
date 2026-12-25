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
  appendItems,
  captureItemPageRequest,
  captureItemRefreshRequest,
  hasNewerItems,
  hasOlderItems,
  isLoadingNewerItems,
  isLoadingOlderItems,
  loadedItemSessionIds,
  prependItems,
  refreshItemPage,
  replaceItems,
  replaceSessions,
  setLoadingNewerItems,
  setLoadingOlderItems,
  useSessionsStore,
} from "~/state/sessions-store";

const aroundRequestVersions = new Map<string, number>();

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
  const request = captureItemRefreshRequest(sessionId);
  refreshItemPage(sessionId, await listItems(sessionId), request);
}

export async function loadOlderItems(sessionId: string): Promise<boolean> {
  const state = useSessionsStore.getState();
  const items = state.itemsBySession[sessionId] ?? [];
  const before = items[0]?.id;
  if (!hasOlderItems(sessionId) || isLoadingOlderItems(sessionId) || before === undefined) {
    return false;
  }
  const request = captureItemPageRequest(sessionId);
  setLoadingOlderItems(sessionId, true);
  try {
    return prependItems(sessionId, before, await listItems(sessionId, { before }), request);
  } finally {
    setLoadingOlderItems(sessionId, false);
  }
}

export async function loadNewerItems(sessionId: string) {
  const state = useSessionsStore.getState();
  const items = state.itemsBySession[sessionId] ?? [];
  const after = items.at(-1)?.id;
  if (!hasNewerItems(sessionId) || isLoadingNewerItems(sessionId) || after === undefined) return;
  const request = captureItemPageRequest(sessionId);
  setLoadingNewerItems(sessionId, true);
  try {
    appendItems(sessionId, after, await listItems(sessionId, { after }), request);
  } finally {
    setLoadingNewerItems(sessionId, false);
  }
}

export function captureItemsAroundRequest(sessionId: string): number {
  const version = (aroundRequestVersions.get(sessionId) ?? 0) + 1;
  aroundRequestVersions.set(sessionId, version);
  return version;
}

export function itemsAroundRequestIsCurrent(sessionId: string, version: number): boolean {
  return aroundRequestVersions.get(sessionId) === version;
}

export function cancelItemsAround(sessionId: string) {
  captureItemsAroundRequest(sessionId);
}

export async function loadItemsAround(
  sessionId: string,
  itemId: string,
  requestIsCurrent: () => boolean = () => true,
): Promise<boolean> {
  const version = captureItemsAroundRequest(sessionId);
  const request = captureItemPageRequest(sessionId);
  const page = await listItems(sessionId, { around: itemId });
  if (!itemsAroundRequestIsCurrent(sessionId, version) || !requestIsCurrent()) return false;
  replaceItems(sessionId, page, request);
  return true;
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
