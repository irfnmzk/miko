import { create } from "zustand";

import type {
  Bot,
  Computer,
  HarnessCatalog,
  Item,
  Routine,
  Section,
  Session,
  Task,
  Watcher,
} from "~/api/types";

export interface LiveWorkspace {
  myId: string;
  bots: Bot[];
  sections: Section[];
  harnesses: HarnessCatalog[];
  computers: Computer[];
  sessions: Record<string, Session>;
  itemsBySession: Record<string, Item[]>;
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
  bots: [],
  sections: [],
  harnesses: [],
  computers: [],
  sessions: {},
  itemsBySession: {},
  tasksByBot: {},
  routinesByBot: {},
  watchersByBot: {},
  connected: false,
  error: "",
};

export const useLiveStore = create<LiveState>(() => ({ byServer: {} }));

export function liveOf(server: string): LiveWorkspace {
  return useLiveStore.getState().byServer[server] ?? emptyWorkspace;
}

function update(server: string, change: (workspace: LiveWorkspace) => Partial<LiveWorkspace>) {
  useLiveStore.setState((state) => {
    const workspace = state.byServer[server] ?? emptyWorkspace;
    return { byServer: { ...state.byServer, [server]: { ...workspace, ...change(workspace) } } };
  });
}

export function resetLive(server: string): void {
  update(server, () => emptyWorkspace);
}

export function dropLive(server: string): void {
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

export function replaceBots(server: string, bots: Bot[]): void {
  update(server, () => ({ bots }));
}

export function setMyId(server: string, myId: string): void {
  update(server, () => ({ myId }));
}

export function replaceSections(server: string, sections: Section[]): void {
  update(server, () => ({ sections }));
}

export function replaceHarnesses(server: string, harnesses: HarnessCatalog[]): void {
  update(server, () => ({ harnesses }));
}

export function replaceComputers(server: string, computers: Computer[]): void {
  update(server, () => ({ computers }));
}

export function upsertBot(server: string, bot: Bot): void {
  update(server, (workspace) => {
    const exists = workspace.bots.some((known) => known.id === bot.id);
    if (!exists) return { bots: [...workspace.bots, bot] };
    return { bots: workspace.bots.map((known) => (known.id === bot.id ? bot : known)) };
  });
}

export function removeBot(server: string, botId: string): void {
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

export function replaceItems(server: string, sessionId: string, items: Item[]): void {
  update(server, (workspace) => ({
    itemsBySession: { ...workspace.itemsBySession, [sessionId]: items },
  }));
}

export function prependItems(server: string, sessionId: string, items: Item[]): void {
  update(server, (workspace) => {
    const loaded = workspace.itemsBySession[sessionId] ?? [];
    const loadedByID = new Map(loaded.map((item) => [item.id, item]));
    const known = new Set(items.map((item) => item.id));
    return {
      itemsBySession: {
        ...workspace.itemsBySession,
        [sessionId]: [
          ...items.map((item) => loadedByID.get(item.id) ?? item),
          ...loaded.filter((item) => !known.has(item.id)),
        ],
      },
    };
  });
}

export function withItem(items: Item[], item: Item): Item[] {
  const index = items.findIndex((known) => known.id === item.id);
  if (index === -1) return [...items, item];
  return items.map((known) => (known.id === item.id ? item : known));
}

export function upsertItem(server: string, item: Item): void {
  update(server, (workspace) => ({
    itemsBySession: {
      ...workspace.itemsBySession,
      [item.sessionId]: withItem(workspace.itemsBySession[item.sessionId] ?? [], item),
    },
  }));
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
    if (items === undefined || target === undefined) return {};
    const updated = { ...target, text: target.text + text };
    return {
      itemsBySession: { ...workspace.itemsBySession, [sessionId]: withItem(items, updated) },
    };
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
