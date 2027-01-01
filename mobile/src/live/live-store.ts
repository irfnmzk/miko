import { create } from "zustand";

import type {
  Bot,
  Computer,
  HarnessCatalog,
  Item,
  ItemPage,
  Me,
  Routine,
  Section,
  Session,
  Task,
  Watcher,
} from "~/api/types";

export interface LiveWorkspace {
  me?: Me;
  myId: string;
  workspaceName: string;
  workspaceSettingsVersion: number;
  vaultVersion: number;
  workspaceLifecycleVersion: number;
  meRefreshVersion: number;
  bots: Bot[];
  sections: Section[];
  harnesses: HarnessCatalog[];
  harnessesLoaded: boolean;
  harnessesError: string;
  computers: Computer[];
  sessions: Record<string, Session>;
  itemsBySession: Record<string, Item[]>;
  pendingNewerItemsBySession: Record<string, Item[]>;
  itemPagesBySession: Record<string, Pick<ItemPage, "hasOlder" | "hasNewer">>;
  itemPageRevisionsBySession: Record<string, number>;
  tasksByBot: Record<string, Task[]>;
  routinesByBot: Record<string, Routine[]>;
  watchersByBot: Record<string, Watcher[]>;
  connected: boolean;
  error: string;
}

interface LiveState {
  byServer: Record<string, LiveWorkspace>;
}

export const emptyWorkspace: LiveWorkspace = {
  myId: "",
  workspaceName: "",
  workspaceSettingsVersion: 0,
  vaultVersion: 0,
  workspaceLifecycleVersion: 0,
  meRefreshVersion: 0,
  bots: [],
  sections: [],
  harnesses: [],
  harnessesLoaded: false,
  harnessesError: "",
  computers: [],
  sessions: {},
  itemsBySession: {},
  pendingNewerItemsBySession: {},
  itemPagesBySession: {},
  itemPageRevisionsBySession: {},
  tasksByBot: {},
  routinesByBot: {},
  watchersByBot: {},
  connected: false,
  error: "",
};

export const useLiveStore = create<LiveState>(() => ({ byServer: {} }));

interface ItemTextDelta {
  baseText: string | null;
  text: string;
}

export interface ItemPageRequestState {
  mutationVersion: number;
  pageRevision: number;
  refreshVersion?: number;
  firstItemId?: string;
  lastItemId?: string;
}

export interface BotRefreshRequestState {
  mutationVersion: number;
  refreshVersion: number;
  workspaceLifecycleVersion: number;
}

export interface HarnessRefreshRequestState {
  refreshVersion: number;
  workspaceLifecycleVersion: number;
}

export interface MeRefreshRequest {
  workspaceSettingsVersion: number;
  workspaceLifecycleVersion: number;
  version: number;
}

let itemMutationSequence = 0;
let itemRefreshSequence = 0;
let botMutationSequence = 0;
let botRefreshSequence = 0;
let harnessRefreshSequence = 0;
let workspaceLifecycleSequence = 0;
let meRefreshSequence = 0;
const itemMutationVersions = new Map<string, number>();
const itemRefreshVersions = new Map<string, number>();
const botMutationVersions = new Map<string, number>();
const botRemovalVersions = new Map<string, Map<string, number>>();
const botRefreshVersions = new Map<string, number>();
const harnessRefreshVersions = new Map<string, number>();
const itemTextDeltas = new Map<string, ItemTextDelta>();
const pendingItemUpdates = new Map<string, Item>();

function serverItemPrefix(server: string): string {
  return `${server.length}:${server}:`;
}

function itemKey(server: string, sessionId: string, itemId: string): string {
  return serverItemPrefix(server) + JSON.stringify([sessionId, itemId]);
}

function botKey(server: string, botId: string): string {
  return serverItemPrefix(server) + JSON.stringify([botId]);
}

function sessionKey(server: string, sessionId: string): string {
  return serverItemPrefix(server) + JSON.stringify([sessionId]);
}

function markItemMutation(server: string, item: Item): Item {
  itemMutationSequence += 1;
  itemMutationVersions.set(itemKey(server, item.sessionId, item.id), itemMutationSequence);
  return item;
}

function markBotMutation(server: string, botId: string, removed: boolean): void {
  botMutationSequence += 1;
  const version = botMutationSequence;
  botMutationVersions.set(botKey(server, botId), version);
  if (!removed) {
    botRemovalVersions.get(server)?.delete(botId);
    return;
  }
  const removals = botRemovalVersions.get(server) ?? new Map<string, number>();
  removals.set(botId, version);
  botRemovalVersions.set(server, removals);
}

function bufferItemText(
  server: string,
  sessionId: string,
  itemId: string,
  text: string,
  baseText: string | null,
) {
  const key = itemKey(server, sessionId, itemId);
  const current = itemTextDeltas.get(key);
  itemTextDeltas.set(key, {
    baseText: current === undefined ? baseText : current.baseText,
    text: (current?.text ?? "") + text,
  });
  itemMutationSequence += 1;
  itemMutationVersions.set(key, itemMutationSequence);
}

function clearItemTextDelta(server: string, sessionId: string, itemId: string) {
  itemTextDeltas.delete(itemKey(server, sessionId, itemId));
}

function withLiveItem(server: string, item: Item): Item {
  const key = itemKey(server, item.sessionId, item.id);
  const updated = pendingItemUpdates.get(key) ?? item;
  pendingItemUpdates.delete(key);
  const delta = itemTextDeltas.get(key);
  if (delta === undefined) return updated;
  const expected = delta.baseText === null ? null : delta.baseText + delta.text;
  const includesDelta =
    expected === null ? updated.text.endsWith(delta.text) : updated.text.startsWith(expected);
  if (includesDelta) {
    itemTextDeltas.delete(key);
    return updated;
  }
  return { ...updated, text: updated.text + delta.text };
}

function pageWithLiveItems(server: string, page: ItemPage): ItemPage {
  return { ...page, items: page.items.map((item) => withLiveItem(server, item)) };
}

function clearServerItemTracking(server: string) {
  const prefix = serverItemPrefix(server);
  for (const versions of [
    itemMutationVersions,
    itemRefreshVersions,
    itemTextDeltas,
    pendingItemUpdates,
  ]) {
    for (const key of versions.keys()) {
      if (key.startsWith(prefix)) versions.delete(key);
    }
  }
}

function clearServerBotTracking(server: string) {
  const prefix = serverItemPrefix(server);
  for (const key of botMutationVersions.keys()) {
    if (key.startsWith(prefix)) botMutationVersions.delete(key);
  }
  botRemovalVersions.delete(server);
  botRefreshVersions.delete(server);
  harnessRefreshVersions.delete(server);
}

export function captureItemPageRequest(server: string, sessionId: string): ItemPageRequestState {
  const workspace = liveOf(server);
  const items = workspace.itemsBySession[sessionId] ?? [];
  return {
    mutationVersion: itemMutationSequence,
    pageRevision: workspace.itemPageRevisionsBySession[sessionId] ?? 0,
    firstItemId: items[0]?.id,
    lastItemId: items.at(-1)?.id,
  };
}

export function captureItemRefreshRequest(server: string, sessionId: string): ItemPageRequestState {
  itemRefreshSequence += 1;
  itemRefreshVersions.set(sessionKey(server, sessionId), itemRefreshSequence);
  return {
    ...captureItemPageRequest(server, sessionId),
    refreshVersion: itemRefreshSequence,
  };
}

export function liveOf(server: string): LiveWorkspace {
  return useLiveStore.getState().byServer[server] ?? emptyWorkspace;
}

function update(server: string, change: (workspace: LiveWorkspace) => Partial<LiveWorkspace>) {
  useLiveStore.setState((state) => {
    const workspace = state.byServer[server] ?? emptyWorkspace;
    return { byServer: { ...state.byServer, [server]: { ...workspace, ...change(workspace) } } };
  });
}

function withoutKey<Value>(record: Record<string, Value>, key: string): Record<string, Value> {
  if (!(key in record)) return record;
  const copy = { ...record };
  delete copy[key];
  return copy;
}

export function resetLive(server: string): void {
  clearServerItemTracking(server);
  clearServerBotTracking(server);
  workspaceLifecycleSequence += 1;
  update(server, () => ({
    ...emptyWorkspace,
    workspaceLifecycleVersion: workspaceLifecycleSequence,
  }));
}

export function dropLive(server: string): void {
  clearServerItemTracking(server);
  clearServerBotTracking(server);
  useLiveStore.setState((state) => ({
    byServer: Object.fromEntries(Object.entries(state.byServer).filter(([key]) => key !== server)),
  }));
}

export function setConnected(server: string, connected: boolean): void {
  update(server, () => ({ connected }));
}

export function setLiveError(server: string, error: string): void {
  update(server, () => ({ error }));
}

export function beginMeRefresh(server: string): MeRefreshRequest {
  const workspace = liveOf(server);
  meRefreshSequence += 1;
  const request = {
    workspaceSettingsVersion: workspace.workspaceSettingsVersion,
    workspaceLifecycleVersion: workspace.workspaceLifecycleVersion,
    version: meRefreshSequence,
  };
  update(server, () => ({ meRefreshVersion: request.version }));
  return request;
}

export function captureBotRefreshRequest(server: string): BotRefreshRequestState {
  const workspace = liveOf(server);
  botRefreshSequence += 1;
  const request = {
    mutationVersion: botMutationSequence,
    refreshVersion: botRefreshSequence,
    workspaceLifecycleVersion: workspace.workspaceLifecycleVersion,
  };
  botRefreshVersions.set(server, request.refreshVersion);
  return request;
}

export function replaceBotsFromRefresh(
  server: string,
  bots: Bot[],
  request: BotRefreshRequestState,
): void {
  update(server, (workspace) => {
    if (
      workspace.workspaceLifecycleVersion !== request.workspaceLifecycleVersion ||
      botRefreshVersions.get(server) !== request.refreshVersion
    )
      return {};
    const merged = new Map(bots.map((bot) => [bot.id, bot]));
    for (const bot of workspace.bots) {
      if ((botMutationVersions.get(botKey(server, bot.id)) ?? 0) > request.mutationVersion) {
        merged.set(bot.id, bot);
      }
    }
    const removals = botRemovalVersions.get(server);
    if (removals) {
      for (const [botId, version] of removals) {
        if (version > request.mutationVersion) merged.delete(botId);
      }
    }
    return { bots: [...merged.values()] };
  });
}

export function replaceBots(server: string, bots: Bot[]): void {
  const known = liveOf(server).bots;
  const wanted = new Set(bots.map((bot) => bot.id));
  for (const bot of known) {
    if (!wanted.has(bot.id)) markBotMutation(server, bot.id, true);
  }
  for (const bot of bots) markBotMutation(server, bot.id, false);
  update(server, () => ({ bots }));
}

export function setMeFromRefresh(server: string, me: Me, request: MeRefreshRequest): void {
  const workspace = liveOf(server);
  if (
    workspace.workspaceLifecycleVersion !== request.workspaceLifecycleVersion ||
    workspace.meRefreshVersion !== request.version
  )
    return;
  const workspaceName =
    workspace.workspaceSettingsVersion === request.workspaceSettingsVersion
      ? me.workspaceName
      : workspace.workspaceName;
  update(server, () => ({
    me: { ...me, workspaceName },
    myId: me.id,
    workspaceName,
  }));
}

export function setWorkspaceName(server: string, workspaceName: string): void {
  update(server, () => ({ workspaceName }));
}

export function refreshWorkspaceSettings(server: string, workspaceName: string): void {
  update(server, (workspace) => ({
    workspaceName,
    workspaceSettingsVersion: workspace.workspaceSettingsVersion + 1,
  }));
}

export function refreshVault(server: string): void {
  update(server, (workspace) => ({ vaultVersion: workspace.vaultVersion + 1 }));
}

export function replaceSections(server: string, sections: Section[]): void {
  update(server, () => ({ sections }));
}

export function beginHarnessRefresh(server: string): HarnessRefreshRequestState {
  const workspace = liveOf(server);
  harnessRefreshSequence += 1;
  const request = {
    refreshVersion: harnessRefreshSequence,
    workspaceLifecycleVersion: workspace.workspaceLifecycleVersion,
  };
  harnessRefreshVersions.set(server, request.refreshVersion);
  update(server, () => ({ harnessesLoaded: false, harnessesError: "" }));
  return request;
}

function harnessRefreshMatches(server: string, request: HarnessRefreshRequestState): boolean {
  return (
    liveOf(server).workspaceLifecycleVersion === request.workspaceLifecycleVersion &&
    harnessRefreshVersions.get(server) === request.refreshVersion
  );
}

export function replaceHarnessesFromRefresh(
  server: string,
  harnesses: HarnessCatalog[],
  request: HarnessRefreshRequestState,
): void {
  if (!harnessRefreshMatches(server, request)) return;
  update(server, () => ({ harnesses, harnessesLoaded: true, harnessesError: "" }));
}

export function setHarnessesErrorFromRefresh(
  server: string,
  harnessesError: string,
  request: HarnessRefreshRequestState,
): void {
  if (!harnessRefreshMatches(server, request)) return;
  update(server, () => ({ harnessesLoaded: false, harnessesError }));
}

export function replaceComputers(server: string, computers: Computer[]): void {
  update(server, () => ({ computers }));
}

export function upsertBot(server: string, bot: Bot): void {
  markBotMutation(server, bot.id, false);
  update(server, (workspace) => {
    const exists = workspace.bots.some((known) => known.id === bot.id);
    if (!exists) return { bots: [...workspace.bots, bot] };
    return { bots: workspace.bots.map((known) => (known.id === bot.id ? bot : known)) };
  });
}

export function removeBot(server: string, botId: string): void {
  markBotMutation(server, botId, true);
  update(server, (workspace) => ({
    bots: workspace.bots.filter((known) => known.id !== botId),
  }));
}

export function replaceSessions(server: string, sessions: Session[]): void {
  update(server, () => ({
    sessions: Object.fromEntries(sessions.map((item) => [item.id, item])),
  }));
}

export function upsertSession(server: string, session: Session): void {
  update(server, (workspace) => ({
    sessions: { ...workspace.sessions, [session.id]: session },
  }));
}

function itemWindow(items: Item[], added: Item[]): Item[] {
  const addedByID = new Map(added.map((item) => [item.id, item]));
  const merged = items.map((item) => addedByID.get(item.id) ?? item);
  const known = new Set(items.map((item) => item.id));
  return [...merged, ...added.filter((item) => !known.has(item.id))];
}

function mergeItemWindows(loaded: Item[], page: Item[]): Item[] | undefined {
  if (loaded.length === 0) return page;
  if (page.length === 0) return loaded;
  const loadedIndexes = new Map(loaded.map((item, index) => [item.id, index]));
  const merged: Item[] = [];
  let loadedStart = 0;
  let pageStart = 0;
  let previousLoadedIndex = -1;
  let foundSharedItem = false;

  for (const [pageIndex, item] of page.entries()) {
    const loadedIndex = loadedIndexes.get(item.id);
    if (loadedIndex === undefined) continue;
    if (loadedIndex <= previousLoadedIndex) return undefined;
    const loadedSegment = loaded.slice(loadedStart, loadedIndex);
    const pageSegment = page.slice(pageStart, pageIndex);
    if (loadedSegment.length > 0 && pageSegment.length > 0) return undefined;
    merged.push(...(pageSegment.length > 0 ? pageSegment : loadedSegment), item);
    loadedStart = loadedIndex + 1;
    pageStart = pageIndex + 1;
    previousLoadedIndex = loadedIndex;
    foundSharedItem = true;
  }

  if (!foundSharedItem) return undefined;
  const loadedSuffix = loaded.slice(loadedStart);
  const pageSuffix = page.slice(pageStart);
  if (loadedSuffix.length > 0 && pageSuffix.length > 0) return undefined;
  merged.push(...(pageSuffix.length > 0 ? pageSuffix : loadedSuffix));
  return merged;
}

function pendingAfterPage(items: Item[], pending: Item[]): Item[] {
  const itemIDs = new Set(items.map((item) => item.id));
  return pending.filter((item) => !itemIDs.has(item.id));
}

function mutationsSince(
  server: string,
  sessionId: string,
  items: Item[],
  pending: Item[],
  version: number,
): Item[] {
  const mutations = new Map<string, Item>();
  for (const item of [...items, ...pending]) {
    if ((itemMutationVersions.get(itemKey(server, sessionId, item.id)) ?? 0) > version) {
      mutations.set(item.id, item);
    }
  }
  return [...mutations.values()];
}

function nextPageRevisions(
  revisions: Record<string, number>,
  sessionId: string,
): Record<string, number> {
  return { ...revisions, [sessionId]: (revisions[sessionId] ?? 0) + 1 };
}

function requestRevisionMatches(
  workspace: LiveWorkspace,
  sessionId: string,
  request: ItemPageRequestState,
) {
  return (workspace.itemPageRevisionsBySession[sessionId] ?? 0) === request.pageRevision;
}

function refreshRequestMatches(
  server: string,
  sessionId: string,
  request: ItemPageRequestState,
): boolean {
  return (
    request.refreshVersion === undefined ||
    itemRefreshVersions.get(sessionKey(server, sessionId)) === request.refreshVersion
  );
}

function loadedAtRequestBoundary(
  loaded: Item[],
  request: ItemPageRequestState,
): Item[] | undefined {
  if (request.lastItemId === undefined) return [];
  const index = loaded.findIndex((item) => item.id === request.lastItemId);
  return index === -1 ? undefined : loaded.slice(0, index + 1);
}

function applyPageResult(
  items: Item[],
  pending: Item[],
  mutations: Item[],
  hasNewer: boolean,
): { items: Item[]; pending: Item[] } {
  const pendingByID = new Map(pending.map((item) => [item.id, item]));
  const itemIDs = new Set(items.map((item) => item.id));
  let nextItems = items.map((item) => pendingByID.get(item.id) ?? item);
  let nextPending = pending.filter((item) => !itemIDs.has(item.id));
  const mutationsByID = new Map(mutations.map((item) => [item.id, item]));
  nextItems = nextItems.map((item) => mutationsByID.get(item.id) ?? item);
  nextPending = nextPending.map((item) => mutationsByID.get(item.id) ?? item);
  const pendingIDs = new Set(nextPending.map((item) => item.id));
  for (const mutation of mutations) {
    if (itemIDs.has(mutation.id) || pendingIDs.has(mutation.id)) continue;
    if (hasNewer) {
      nextPending.push(mutation);
      pendingIDs.add(mutation.id);
    } else {
      nextItems.push(mutation);
      itemIDs.add(mutation.id);
    }
  }
  if (hasNewer) return { items: nextItems, pending: nextPending };
  return { items: itemWindow(nextItems, nextPending), pending: [] };
}

function withPendingItems(
  pendingBySession: Record<string, Item[]>,
  sessionId: string,
  pending: Item[],
): Record<string, Item[]> {
  return pending.length > 0
    ? { ...pendingBySession, [sessionId]: pending }
    : withoutKey(pendingBySession, sessionId);
}

function mergedHasOlder(
  merged: Item[],
  loaded: Item[],
  loadedHasOlder: boolean,
  page: ItemPage,
): boolean {
  const firstID = merged[0]?.id;
  const loadedFirstID = loaded[0]?.id;
  const pageFirstID = page.items[0]?.id;
  if (firstID === loadedFirstID && firstID !== pageFirstID) return loadedHasOlder;
  if (firstID === pageFirstID && firstID !== loadedFirstID) return page.hasOlder;
  return loadedHasOlder && page.hasOlder;
}

function mergedHasNewer(
  merged: Item[],
  loaded: Item[],
  loadedHasNewer: boolean,
  page: ItemPage,
): boolean {
  const lastID = merged.at(-1)?.id;
  const loadedLastID = loaded.at(-1)?.id;
  const pageLastID = page.items.at(-1)?.id;
  if (lastID === loadedLastID && lastID !== pageLastID) return loadedHasNewer;
  if (lastID === pageLastID && lastID !== loadedLastID) return page.hasNewer;
  return loadedHasNewer && page.hasNewer;
}

export function replaceItemPage(
  server: string,
  sessionId: string,
  page: ItemPage,
  request = captureItemPageRequest(server, sessionId),
): void {
  update(server, (workspace) => {
    const livePage = pageWithLiveItems(server, page);
    const loaded = workspace.itemsBySession[sessionId] ?? [];
    const pending = workspace.pendingNewerItemsBySession[sessionId] ?? [];
    const current = workspace.itemPagesBySession[sessionId];
    const merged = mergeItemWindows(loaded, livePage.items);
    const nextItems = merged ?? livePage.items;
    const hasOlder =
      merged === undefined
        ? livePage.hasOlder
        : mergedHasOlder(merged, loaded, current?.hasOlder === true, livePage);
    const keepCurrentGap =
      !requestRevisionMatches(workspace, sessionId, request) &&
      (current?.hasNewer === true || pending.length > 0);
    const hasNewer =
      keepCurrentGap ||
      (merged === undefined
        ? livePage.hasNewer
        : mergedHasNewer(merged, loaded, current?.hasNewer === true, livePage));
    const result = applyPageResult(
      nextItems,
      hasNewer ? pendingAfterPage(nextItems, pending) : [],
      mutationsSince(server, sessionId, loaded, pending, request.mutationVersion),
      hasNewer,
    );
    return {
      itemsBySession: {
        ...workspace.itemsBySession,
        [sessionId]: result.items,
      },
      pendingNewerItemsBySession: withPendingItems(
        workspace.pendingNewerItemsBySession,
        sessionId,
        result.pending,
      ),
      itemPagesBySession: {
        ...workspace.itemPagesBySession,
        [sessionId]: { hasOlder, hasNewer },
      },
      itemPageRevisionsBySession: nextPageRevisions(
        workspace.itemPageRevisionsBySession,
        sessionId,
      ),
    };
  });
}

export function prependItemPage(
  server: string,
  sessionId: string,
  beforeID: string,
  page: ItemPage,
  request = captureItemPageRequest(server, sessionId),
): boolean {
  let applied = false;
  update(server, (workspace) => {
    if (!requestRevisionMatches(workspace, sessionId, request)) return {};
    const loaded = workspace.itemsBySession[sessionId];
    if (loaded?.[0]?.id !== beforeID) return {};
    const livePage = pageWithLiveItems(server, page);
    const current = workspace.itemPagesBySession[sessionId];
    applied = true;
    return {
      itemsBySession: {
        ...workspace.itemsBySession,
        [sessionId]: itemWindow(livePage.items, loaded),
      },
      itemPagesBySession: {
        ...workspace.itemPagesBySession,
        [sessionId]: { hasOlder: livePage.hasOlder, hasNewer: current?.hasNewer === true },
      },
      itemPageRevisionsBySession: nextPageRevisions(
        workspace.itemPageRevisionsBySession,
        sessionId,
      ),
    };
  });
  return applied;
}

export function appendItemPage(
  server: string,
  sessionId: string,
  afterID: string,
  page: ItemPage,
  request = captureItemPageRequest(server, sessionId),
): void {
  update(server, (workspace) => {
    if (!requestRevisionMatches(workspace, sessionId, request)) return {};
    const loaded = workspace.itemsBySession[sessionId];
    if (loaded?.at(-1)?.id !== afterID) return {};
    const livePage = pageWithLiveItems(server, page);
    const pending = workspace.pendingNewerItemsBySession[sessionId] ?? [];
    const current = workspace.itemPagesBySession[sessionId];
    const merged = itemWindow(loaded, livePage.items);
    const result = applyPageResult(
      merged,
      livePage.hasNewer ? pendingAfterPage(merged, pending) : [],
      mutationsSince(server, sessionId, loaded, pending, request.mutationVersion),
      livePage.hasNewer,
    );
    return {
      itemsBySession: {
        ...workspace.itemsBySession,
        [sessionId]: result.items,
      },
      pendingNewerItemsBySession: withPendingItems(
        workspace.pendingNewerItemsBySession,
        sessionId,
        result.pending,
      ),
      itemPagesBySession: {
        ...workspace.itemPagesBySession,
        [sessionId]: { hasOlder: current?.hasOlder === true, hasNewer: livePage.hasNewer },
      },
      itemPageRevisionsBySession: nextPageRevisions(
        workspace.itemPageRevisionsBySession,
        sessionId,
      ),
    };
  });
}

export function refreshItemPage(
  server: string,
  sessionId: string,
  page: ItemPage,
  request = captureItemPageRequest(server, sessionId),
): void {
  update(server, (workspace) => {
    if (!refreshRequestMatches(server, sessionId, request)) return {};
    if (!requestRevisionMatches(workspace, sessionId, request)) return {};
    const livePage = pageWithLiveItems(server, page);
    const loaded = workspace.itemsBySession[sessionId];
    const pending = workspace.pendingNewerItemsBySession[sessionId] ?? [];
    const mutations = mutationsSince(
      server,
      sessionId,
      loaded ?? [],
      pending,
      request.mutationVersion,
    );
    const current = workspace.itemPagesBySession[sessionId];
    if (loaded === undefined || current === undefined) {
      const result = applyPageResult(livePage.items, [], mutations, livePage.hasNewer);
      return {
        itemsBySession: { ...workspace.itemsBySession, [sessionId]: result.items },
        pendingNewerItemsBySession: withPendingItems(
          workspace.pendingNewerItemsBySession,
          sessionId,
          result.pending,
        ),
        itemPagesBySession: {
          ...workspace.itemPagesBySession,
          [sessionId]: { hasOlder: livePage.hasOlder, hasNewer: livePage.hasNewer },
        },
        itemPageRevisionsBySession: nextPageRevisions(
          workspace.itemPageRevisionsBySession,
          sessionId,
        ),
      };
    }
    const requestLoaded = loadedAtRequestBoundary(loaded, request);
    if (requestLoaded === undefined) return {};
    const merged = mergeItemWindows(requestLoaded, livePage.items);
    if (merged === undefined) {
      const result = applyPageResult(requestLoaded, livePage.items, mutations, true);
      return {
        itemsBySession: {
          ...workspace.itemsBySession,
          [sessionId]: result.items,
        },
        pendingNewerItemsBySession: withPendingItems(
          workspace.pendingNewerItemsBySession,
          sessionId,
          result.pending,
        ),
        itemPagesBySession: {
          ...workspace.itemPagesBySession,
          [sessionId]: { ...current, hasNewer: true },
        },
        itemPageRevisionsBySession: nextPageRevisions(
          workspace.itemPageRevisionsBySession,
          sessionId,
        ),
      };
    }
    const hasNewer = mergedHasNewer(merged, requestLoaded, current.hasNewer, livePage);
    const result = applyPageResult(
      merged,
      hasNewer ? pendingAfterPage(merged, pending) : [],
      mutations,
      hasNewer,
    );
    return {
      itemsBySession: {
        ...workspace.itemsBySession,
        [sessionId]: result.items,
      },
      pendingNewerItemsBySession: withPendingItems(
        workspace.pendingNewerItemsBySession,
        sessionId,
        result.pending,
      ),
      itemPagesBySession: {
        ...workspace.itemPagesBySession,
        [sessionId]: {
          hasOlder: mergedHasOlder(merged, requestLoaded, current.hasOlder, livePage),
          hasNewer,
        },
      },
      itemPageRevisionsBySession: nextPageRevisions(
        workspace.itemPageRevisionsBySession,
        sessionId,
      ),
    };
  });
}

export function withItem(items: Item[], item: Item): Item[] {
  const index = items.findIndex((known) => known.id === item.id);
  if (index === -1) return [...items, item];
  return items.map((known) => (known.id === item.id ? item : known));
}

export function upsertItem(server: string, item: Item): void {
  const mutation = markItemMutation(server, withLiveItem(server, item));
  update(server, (workspace) => {
    const items = workspace.itemsBySession[mutation.sessionId] ?? [];
    if (items.some((known) => known.id === mutation.id)) {
      return {
        itemsBySession: {
          ...workspace.itemsBySession,
          [mutation.sessionId]: withItem(items, mutation),
        },
      };
    }
    if (workspace.itemPagesBySession[mutation.sessionId]?.hasNewer === true) {
      return {
        pendingNewerItemsBySession: {
          ...workspace.pendingNewerItemsBySession,
          [mutation.sessionId]: withItem(
            workspace.pendingNewerItemsBySession[mutation.sessionId] ?? [],
            mutation,
          ),
        },
      };
    }
    return {
      itemsBySession: {
        ...workspace.itemsBySession,
        [mutation.sessionId]: [...items, mutation],
      },
    };
  });
}

export function updateItem(server: string, item: Item): void {
  clearItemTextDelta(server, item.sessionId, item.id);
  const mutation = markItemMutation(server, item);
  update(server, (workspace) => {
    const items = workspace.itemsBySession[mutation.sessionId];
    if (items?.some((known) => known.id === mutation.id)) {
      return {
        itemsBySession: {
          ...workspace.itemsBySession,
          [mutation.sessionId]: withItem(items, mutation),
        },
      };
    }
    const pending = workspace.pendingNewerItemsBySession[mutation.sessionId];
    if (pending?.some((known) => known.id === mutation.id)) {
      return {
        pendingNewerItemsBySession: {
          ...workspace.pendingNewerItemsBySession,
          [mutation.sessionId]: withItem(pending, mutation),
        },
      };
    }
    pendingItemUpdates.set(itemKey(server, mutation.sessionId, mutation.id), mutation);
    return {};
  });
}

export function appendItemText(
  server: string,
  sessionId: string,
  itemId: string,
  text: string,
): void {
  update(server, (workspace) => {
    const items = workspace.itemsBySession[sessionId];
    const target = items?.find((item) => item.id === itemId);
    if (items !== undefined && target !== undefined) {
      bufferItemText(server, sessionId, itemId, text, target.text);
      const updated = { ...target, text: target.text + text };
      return {
        itemsBySession: { ...workspace.itemsBySession, [sessionId]: withItem(items, updated) },
      };
    }
    const pending = workspace.pendingNewerItemsBySession[sessionId];
    const pendingTarget = pending?.find((item) => item.id === itemId);
    if (pending !== undefined && pendingTarget !== undefined) {
      bufferItemText(server, sessionId, itemId, text, pendingTarget.text);
      const updated = { ...pendingTarget, text: pendingTarget.text + text };
      return {
        pendingNewerItemsBySession: {
          ...workspace.pendingNewerItemsBySession,
          [sessionId]: withItem(pending, updated),
        },
      };
    }
    bufferItemText(server, sessionId, itemId, text, null);
    return {};
  });
}

export function replaceTasks(server: string, botId: string, tasks: Task[]): void {
  update(server, (workspace) => ({ tasksByBot: { ...workspace.tasksByBot, [botId]: tasks } }));
}

export function upsertTask(server: string, task: Task): void {
  update(server, (workspace) => {
    const tasks = workspace.tasksByBot[task.botId] ?? [];
    const others = tasks.filter((known) => known.id !== task.id);
    return { tasksByBot: { ...workspace.tasksByBot, [task.botId]: [...others, task] } };
  });
}

export function replaceRoutines(server: string, botId: string, routines: Routine[]): void {
  update(server, (workspace) => ({
    routinesByBot: { ...workspace.routinesByBot, [botId]: routines },
  }));
}

export function replaceWatchers(server: string, botId: string, watchers: Watcher[]): void {
  update(server, (workspace) => ({
    watchersByBot: { ...workspace.watchersByBot, [botId]: watchers },
  }));
}
