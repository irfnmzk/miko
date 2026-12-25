import { create } from "zustand";

import type { Item, ItemPage, Session } from "~/api/types";

export interface SessionsState {
  sessions: Session[];
  botSessions: Record<string, Session>;
  sessionsLoaded: boolean;
  itemsBySession: Record<string, Item[]>;
  pendingNewerItemsBySession: Record<string, Item[]>;
  itemPagesLoaded: Record<string, true>;
  itemPageRevisions: Record<string, number>;
  hasOlderItems: Record<string, true>;
  hasNewerItems: Record<string, true>;
  loadingOlderItems: Record<string, true>;
  loadingNewerItems: Record<string, true>;
  errorBySession: Record<string, string>;
}

export const useSessionsStore = create<SessionsState>(() => ({
  sessions: [],
  botSessions: {},
  sessionsLoaded: false,
  itemsBySession: {},
  pendingNewerItemsBySession: {},
  itemPagesLoaded: {},
  itemPageRevisions: {},
  hasOlderItems: {},
  hasNewerItems: {},
  loadingOlderItems: {},
  loadingNewerItems: {},
  errorBySession: {},
}));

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

let itemMutationSequence = 0;
let itemRefreshSequence = 0;
const itemMutationVersions = new Map<string, number>();
const itemRefreshVersions = new Map<string, number>();
const itemTextDeltas = new Map<string, ItemTextDelta>();
const pendingItemUpdates = new Map<string, Item>();

function itemKey(sessionId: string, itemId: string): string {
  return JSON.stringify([sessionId, itemId]);
}

function markItemMutation(item: Item): Item {
  itemMutationSequence += 1;
  itemMutationVersions.set(itemKey(item.sessionId, item.id), itemMutationSequence);
  return item;
}

function bufferItemText(sessionId: string, itemId: string, text: string, baseText: string | null) {
  const key = itemKey(sessionId, itemId);
  const current = itemTextDeltas.get(key);
  itemTextDeltas.set(key, {
    baseText: current === undefined ? baseText : current.baseText,
    text: (current?.text ?? "") + text,
  });
  itemMutationSequence += 1;
  itemMutationVersions.set(key, itemMutationSequence);
}

function clearItemTextDelta(sessionId: string, itemId: string) {
  itemTextDeltas.delete(itemKey(sessionId, itemId));
}

function withLiveItem(item: Item): Item {
  const key = itemKey(item.sessionId, item.id);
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

function pageWithLiveItems(page: ItemPage): ItemPage {
  return { ...page, items: page.items.map(withLiveItem) };
}

export function captureItemPageRequest(sessionId: string): ItemPageRequestState {
  const state = useSessionsStore.getState();
  const items = state.itemsBySession[sessionId] ?? [];
  return {
    mutationVersion: itemMutationSequence,
    pageRevision: state.itemPageRevisions[sessionId] ?? 0,
    firstItemId: items[0]?.id,
    lastItemId: items.at(-1)?.id,
  };
}

export function captureItemRefreshRequest(sessionId: string): ItemPageRequestState {
  itemRefreshSequence += 1;
  itemRefreshVersions.set(sessionId, itemRefreshSequence);
  return { ...captureItemPageRequest(sessionId), refreshVersion: itemRefreshSequence };
}

function withoutKey<Value>(record: Record<string, Value>, key: string): Record<string, Value> {
  if (!(key in record)) return record;
  const copy = { ...record };
  delete copy[key];
  return copy;
}

function withFlag(
  record: Record<string, true>,
  key: string,
  enabled: boolean,
): Record<string, true> {
  return enabled ? { ...record, [key]: true } : withoutKey(record, key);
}

export function isBotSession(session: Session): boolean {
  return session.location === "bot";
}

export function replaceSessions(sessions: Session[]) {
  const listed = sessions.filter((session) => !isBotSession(session));
  const botSessions = Object.fromEntries(
    sessions.filter(isBotSession).map((session) => [session.id, session]),
  );
  useSessionsStore.setState({ sessions: listed, botSessions, sessionsLoaded: true });
}

function upsertBotSession(session: Session) {
  useSessionsStore.setState((state) => ({
    botSessions: { ...state.botSessions, [session.id]: session },
  }));
}

export function upsertSession(session: Session) {
  if (isBotSession(session)) {
    upsertBotSession(session);
    return;
  }
  useSessionsStore.setState((state) => {
    const exists = state.sessions.some((existing) => existing.id === session.id);
    if (!exists) return { sessions: [session, ...state.sessions] };
    return {
      sessions: state.sessions.map((existing) => (existing.id === session.id ? session : existing)),
    };
  });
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
  sessionId: string,
  items: Item[],
  pending: Item[],
  version: number,
): Item[] {
  const mutations = new Map<string, Item>();
  for (const item of [...items, ...pending]) {
    if ((itemMutationVersions.get(itemKey(sessionId, item.id)) ?? 0) > version) {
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
  state: SessionsState,
  sessionId: string,
  request: ItemPageRequestState,
) {
  return (state.itemPageRevisions[sessionId] ?? 0) === request.pageRevision;
}

function refreshRequestMatches(sessionId: string, request: ItemPageRequestState): boolean {
  return (
    request.refreshVersion === undefined ||
    itemRefreshVersions.get(sessionId) === request.refreshVersion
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

export function replaceItems(
  sessionId: string,
  page: ItemPage,
  request = captureItemPageRequest(sessionId),
) {
  useSessionsStore.setState((state) => {
    const livePage = pageWithLiveItems(page);
    const loaded = state.itemsBySession[sessionId] ?? [];
    const pending = state.pendingNewerItemsBySession[sessionId] ?? [];
    const merged = mergeItemWindows(loaded, livePage.items);
    const nextItems = merged ?? livePage.items;
    const hasOlder =
      merged === undefined
        ? livePage.hasOlder
        : mergedHasOlder(merged, loaded, state.hasOlderItems[sessionId] === true, livePage);
    const keepCurrentGap =
      !requestRevisionMatches(state, sessionId, request) &&
      (state.hasNewerItems[sessionId] === true || pending.length > 0);
    const hasNewer =
      keepCurrentGap ||
      (merged === undefined
        ? livePage.hasNewer
        : mergedHasNewer(merged, loaded, state.hasNewerItems[sessionId] === true, livePage));
    const result = applyPageResult(
      nextItems,
      hasNewer ? pendingAfterPage(nextItems, pending) : [],
      mutationsSince(sessionId, loaded, pending, request.mutationVersion),
      hasNewer,
    );
    return {
      itemsBySession: {
        ...state.itemsBySession,
        [sessionId]: result.items,
      },
      pendingNewerItemsBySession: withPendingItems(
        state.pendingNewerItemsBySession,
        sessionId,
        result.pending,
      ),
      itemPagesLoaded: { ...state.itemPagesLoaded, [sessionId]: true },
      itemPageRevisions: nextPageRevisions(state.itemPageRevisions, sessionId),
      hasOlderItems: withFlag(state.hasOlderItems, sessionId, hasOlder),
      hasNewerItems: withFlag(state.hasNewerItems, sessionId, hasNewer),
    };
  });
}

export function prependItems(
  sessionId: string,
  beforeID: string,
  page: ItemPage,
  request = captureItemPageRequest(sessionId),
): boolean {
  let applied = false;
  useSessionsStore.setState((state) => {
    if (!requestRevisionMatches(state, sessionId, request)) return state;
    const loaded = state.itemsBySession[sessionId];
    if (loaded?.[0]?.id !== beforeID) return state;
    const livePage = pageWithLiveItems(page);
    applied = true;
    return {
      itemsBySession: {
        ...state.itemsBySession,
        [sessionId]: itemWindow(livePage.items, loaded),
      },
      itemPageRevisions: nextPageRevisions(state.itemPageRevisions, sessionId),
      hasOlderItems: withFlag(state.hasOlderItems, sessionId, livePage.hasOlder),
    };
  });
  return applied;
}

export function appendItems(
  sessionId: string,
  afterID: string,
  page: ItemPage,
  request = captureItemPageRequest(sessionId),
) {
  useSessionsStore.setState((state) => {
    if (!requestRevisionMatches(state, sessionId, request)) return state;
    const loaded = state.itemsBySession[sessionId];
    if (loaded?.at(-1)?.id !== afterID) return state;
    const livePage = pageWithLiveItems(page);
    const pending = state.pendingNewerItemsBySession[sessionId] ?? [];
    const merged = itemWindow(loaded, livePage.items);
    const result = applyPageResult(
      merged,
      livePage.hasNewer ? pendingAfterPage(merged, pending) : [],
      mutationsSince(sessionId, loaded, pending, request.mutationVersion),
      livePage.hasNewer,
    );
    return {
      itemsBySession: {
        ...state.itemsBySession,
        [sessionId]: result.items,
      },
      pendingNewerItemsBySession: withPendingItems(
        state.pendingNewerItemsBySession,
        sessionId,
        result.pending,
      ),
      itemPageRevisions: nextPageRevisions(state.itemPageRevisions, sessionId),
      hasNewerItems: withFlag(state.hasNewerItems, sessionId, livePage.hasNewer),
    };
  });
}

export function refreshItemPage(
  sessionId: string,
  page: ItemPage,
  request = captureItemPageRequest(sessionId),
) {
  useSessionsStore.setState((state) => {
    if (!refreshRequestMatches(sessionId, request)) return state;
    if (!requestRevisionMatches(state, sessionId, request)) return state;
    const livePage = pageWithLiveItems(page);
    const loaded = state.itemsBySession[sessionId];
    const pending = state.pendingNewerItemsBySession[sessionId] ?? [];
    const mutations = mutationsSince(sessionId, loaded ?? [], pending, request.mutationVersion);
    const hasPage = state.itemPagesLoaded[sessionId] === true;
    if (loaded === undefined || !hasPage) {
      const result = applyPageResult(livePage.items, [], mutations, livePage.hasNewer);
      return {
        itemsBySession: { ...state.itemsBySession, [sessionId]: result.items },
        pendingNewerItemsBySession: withPendingItems(
          state.pendingNewerItemsBySession,
          sessionId,
          result.pending,
        ),
        itemPagesLoaded: { ...state.itemPagesLoaded, [sessionId]: true },
        itemPageRevisions: nextPageRevisions(state.itemPageRevisions, sessionId),
        hasOlderItems: withFlag(state.hasOlderItems, sessionId, livePage.hasOlder),
        hasNewerItems: withFlag(state.hasNewerItems, sessionId, livePage.hasNewer),
      };
    }
    const requestLoaded = loadedAtRequestBoundary(loaded, request);
    if (requestLoaded === undefined) return state;
    const merged = mergeItemWindows(requestLoaded, livePage.items);
    if (merged === undefined) {
      const result = applyPageResult(requestLoaded, livePage.items, mutations, true);
      return {
        itemsBySession: {
          ...state.itemsBySession,
          [sessionId]: result.items,
        },
        pendingNewerItemsBySession: withPendingItems(
          state.pendingNewerItemsBySession,
          sessionId,
          result.pending,
        ),
        itemPageRevisions: nextPageRevisions(state.itemPageRevisions, sessionId),
        hasNewerItems: { ...state.hasNewerItems, [sessionId]: true },
      };
    }
    const hasNewer = mergedHasNewer(
      merged,
      requestLoaded,
      state.hasNewerItems[sessionId] === true,
      livePage,
    );
    const result = applyPageResult(
      merged,
      hasNewer ? pendingAfterPage(merged, pending) : [],
      mutations,
      hasNewer,
    );
    return {
      itemsBySession: {
        ...state.itemsBySession,
        [sessionId]: result.items,
      },
      pendingNewerItemsBySession: withPendingItems(
        state.pendingNewerItemsBySession,
        sessionId,
        result.pending,
      ),
      itemPageRevisions: nextPageRevisions(state.itemPageRevisions, sessionId),
      hasOlderItems: withFlag(
        state.hasOlderItems,
        sessionId,
        mergedHasOlder(merged, requestLoaded, state.hasOlderItems[sessionId] === true, livePage),
      ),
      hasNewerItems: withFlag(state.hasNewerItems, sessionId, hasNewer),
    };
  });
}

export function isItemPageLoaded(sessionId: string): boolean {
  return useSessionsStore.getState().itemPagesLoaded[sessionId] === true;
}

export function hasOlderItems(sessionId: string): boolean {
  return useSessionsStore.getState().hasOlderItems[sessionId] === true;
}

export function hasNewerItems(sessionId: string): boolean {
  return useSessionsStore.getState().hasNewerItems[sessionId] === true;
}

export function isLoadingOlderItems(sessionId: string): boolean {
  return useSessionsStore.getState().loadingOlderItems[sessionId] === true;
}

export function isLoadingNewerItems(sessionId: string): boolean {
  return useSessionsStore.getState().loadingNewerItems[sessionId] === true;
}

export function setLoadingOlderItems(sessionId: string, loading: boolean) {
  useSessionsStore.setState((state) => ({
    loadingOlderItems: withFlag(state.loadingOlderItems, sessionId, loading),
  }));
}

export function setLoadingNewerItems(sessionId: string, loading: boolean) {
  useSessionsStore.setState((state) => ({
    loadingNewerItems: withFlag(state.loadingNewerItems, sessionId, loading),
  }));
}

function withItem(items: Item[], item: Item): Item[] {
  const index = items.findIndex((known) => known.id === item.id);
  if (index === -1) return [...items, item];
  return items.map((known) => (known.id === item.id ? item : known));
}

export function upsertItem(item: Item) {
  const mutation = markItemMutation(withLiveItem(item));
  useSessionsStore.setState((state) => {
    const items = state.itemsBySession[mutation.sessionId] ?? [];
    if (items.some((known) => known.id === mutation.id)) {
      return {
        itemsBySession: {
          ...state.itemsBySession,
          [mutation.sessionId]: withItem(items, mutation),
        },
      };
    }
    if (state.hasNewerItems[mutation.sessionId] === true) {
      return {
        pendingNewerItemsBySession: {
          ...state.pendingNewerItemsBySession,
          [mutation.sessionId]: withItem(
            state.pendingNewerItemsBySession[mutation.sessionId] ?? [],
            mutation,
          ),
        },
      };
    }
    return {
      itemsBySession: {
        ...state.itemsBySession,
        [mutation.sessionId]: [...items, mutation],
      },
    };
  });
}

export function updateItem(item: Item) {
  clearItemTextDelta(item.sessionId, item.id);
  const mutation = markItemMutation(item);
  useSessionsStore.setState((state) => {
    const items = state.itemsBySession[mutation.sessionId];
    if (items?.some((known) => known.id === mutation.id)) {
      return {
        itemsBySession: {
          ...state.itemsBySession,
          [mutation.sessionId]: withItem(items, mutation),
        },
      };
    }
    const pending = state.pendingNewerItemsBySession[mutation.sessionId];
    if (pending?.some((known) => known.id === mutation.id)) {
      return {
        pendingNewerItemsBySession: {
          ...state.pendingNewerItemsBySession,
          [mutation.sessionId]: withItem(pending, mutation),
        },
      };
    }
    pendingItemUpdates.set(itemKey(mutation.sessionId, mutation.id), mutation);
    return {};
  });
}

export function appendItemText(sessionId: string, itemId: string, text: string) {
  useSessionsStore.setState((state) => {
    const items = state.itemsBySession[sessionId];
    const target = items?.find((item) => item.id === itemId);
    if (items !== undefined && target !== undefined) {
      bufferItemText(sessionId, itemId, text, target.text);
      const updated = { ...target, text: target.text + text };
      return {
        itemsBySession: { ...state.itemsBySession, [sessionId]: withItem(items, updated) },
      };
    }
    const pending = state.pendingNewerItemsBySession[sessionId];
    const pendingTarget = pending?.find((item) => item.id === itemId);
    if (pending !== undefined && pendingTarget !== undefined) {
      bufferItemText(sessionId, itemId, text, pendingTarget.text);
      const updated = { ...pendingTarget, text: pendingTarget.text + text };
      return {
        pendingNewerItemsBySession: {
          ...state.pendingNewerItemsBySession,
          [sessionId]: withItem(pending, updated),
        },
      };
    }
    bufferItemText(sessionId, itemId, text, null);
    return {};
  });
}

export function setSessionError(sessionId: string, error: string) {
  useSessionsStore.setState((state) => ({
    errorBySession: { ...state.errorBySession, [sessionId]: error },
  }));
}

export function clearSessionError(sessionId: string) {
  useSessionsStore.setState((state) => ({
    errorBySession: withoutKey(state.errorBySession, sessionId),
  }));
}

export function loadedItemSessionIds(): string[] {
  return Object.keys(useSessionsStore.getState().itemsBySession);
}
