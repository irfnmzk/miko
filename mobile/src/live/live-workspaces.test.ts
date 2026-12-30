import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const api = vi.hoisted(() => ({
  getMe: vi.fn(),
  listBots: vi.fn(),
  listComputers: vi.fn(),
  listHarnesses: vi.fn(),
  listItems: vi.fn(),
  listSections: vi.fn(),
  listSessions: vi.fn(),
}));
const socket = vi.hoisted(() => {
  const state: { onEvent?: (event: { type: string }) => void; onOpen?: () => void } = {};
  return {
    state,
    startLive: vi.fn(
      (_connection: unknown, onOpen: () => void, onEvent: (event: { type: string }) => void) => {
        state.onOpen = onOpen;
        state.onEvent = onEvent;
        return () => undefined;
      },
    ),
  };
});
const workspaces = vi.hoisted(() => ({
  connections: {
    "https://desk.example.test": { server: "https://desk.example.test", token: "token" },
  } as Record<string, { server: string; token: string }>,
}));

vi.mock("@/api/endpoints", () => api);
vi.mock("@/live/workspace-socket", () => socket);
vi.mock("@/workspaces/workspaces-store", () => ({
  useWorkspacesStore: (selector: (state: typeof workspaces) => unknown) => selector(workspaces),
}));

import { EventHarnessesChanged, EventMembersChanged } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

import { createBotTargets } from "@/bots/create-bot-targets";
import {
  liveOf,
  refreshWorkspaceSettings,
  setConnected,
  upsertBot,
  useLiveStore,
} from "@/live/live-store";
import { LiveWorkspaces } from "@/live/live-workspaces";

async function settle(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}

function deferred<Value>() {
  let resolve!: (value: Value) => void;
  let reject!: (reason?: unknown) => void;
  return {
    promise: new Promise<Value>((complete, fail) => {
      resolve = complete;
      reject = fail;
    }),
    resolve: (value: Value) => resolve(value),
    reject: (reason?: unknown) => reject(reason),
  };
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
  socket.state.onEvent = undefined;
  socket.state.onOpen = undefined;
  useLiveStore.setState({ byServer: {} });
  workspaces.connections = {
    "https://desk.example.test": { server: "https://desk.example.test", token: "token" },
  };
  api.getMe.mockResolvedValue({ id: "member", workspaceName: "Main Workspace" });
  api.listBots.mockResolvedValue([]);
  api.listSections.mockResolvedValue([]);
  api.listSessions.mockResolvedValue([]);
  api.listHarnesses.mockResolvedValue([]);
  api.listComputers.mockResolvedValue([]);
});

afterEach(() => vi.unstubAllGlobals());

describe("LiveWorkspaces", () => {
  it("keeps the workspace name returned by the live workspace request", async () => {
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    expect(liveOf("https://desk.example.test").workspaceName).toBe("Main Workspace");
    act(() => renderer.unmount());
  });

  it("keeps a created bot when initial and reconnect list refreshes finish late", async () => {
    const initialBots = deferred<never[]>();
    const reconnectBots = deferred<never[]>();
    api.listBots
      .mockReturnValueOnce(initialBots.promise)
      .mockReturnValueOnce(reconnectBots.promise);
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    const onOpen = socket.state.onOpen;
    if (onOpen === undefined) throw new Error("Expected workspace ready handler.");
    await act(async () => {
      onOpen();
      await settle();
    });
    expect(api.listBots).toHaveBeenCalledTimes(2);

    const created = botFixture({ id: "new-bot", ownerId: "member" });
    act(() => upsertBot("https://desk.example.test", created));

    await act(async () => {
      initialBots.resolve([]);
      reconnectBots.resolve([]);
      await settle();
    });

    expect(liveOf("https://desk.example.test").bots).toContainEqual(created);
    act(() => renderer.unmount());
  });

  it("ignores an old pairing failure after a replacement pairing is ready", async () => {
    const oldMe = deferred<{
      id: string;
      workspaceName: string;
      limits: { bots: number; unlimited: boolean };
    }>();
    api.getMe.mockReturnValueOnce(oldMe.promise).mockResolvedValueOnce({
      id: "replacement-member",
      workspaceName: "Replacement Workspace",
      limits: { bots: 1, unlimited: false },
    });
    api.listHarnesses.mockResolvedValue([
      {
        id: "kiro",
        available: true,
        models: [{ id: "auto", isDefault: true, options: [] }],
      },
    ]);
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    workspaces.connections = {
      "https://desk.example.test": {
        server: "https://desk.example.test",
        token: "replacement-token",
      },
    };
    await act(async () => {
      renderer.update(createElement(LiveWorkspaces));
      await settle();
    });
    act(() => setConnected("https://desk.example.test", true));

    expect(liveOf("https://desk.example.test").error).toBe("");
    expect(
      createBotTargets(
        [{ server: "https://desk.example.test", name: "Saved Desk" }],
        workspaces.connections,
        { "https://desk.example.test": liveOf("https://desk.example.test") },
      )[0]?.availability,
    ).toBe("ready");

    await act(async () => {
      oldMe.reject(new Error("Old pairing is unreachable."));
      await settle();
    });

    expect(liveOf("https://desk.example.test").error).toBe("");
    expect(
      createBotTargets(
        [{ server: "https://desk.example.test", name: "Saved Desk" }],
        workspaces.connections,
        { "https://desk.example.test": liveOf("https://desk.example.test") },
      )[0]?.availability,
    ).toBe("ready");
    act(() => renderer.unmount());
  });

  it("waits through startup and reconnect before showing an empty catalog setup path", async () => {
    const catalogs = deferred<never[]>();
    api.getMe.mockResolvedValue({
      id: "member",
      workspaceName: "Main Workspace",
      limits: { bots: 1, unlimited: false },
    });
    api.listHarnesses.mockReturnValue(catalogs.promise);
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    const onOpen = socket.state.onOpen;
    if (onOpen === undefined) throw new Error("Expected workspace ready handler.");
    await act(async () => {
      onOpen();
      await settle();
    });
    act(() => setConnected("https://desk.example.test", true));

    const loadingTargets = createBotTargets(
      [{ server: "https://desk.example.test", name: "Saved Desk" }],
      workspaces.connections,
      { "https://desk.example.test": liveOf("https://desk.example.test") },
    );
    expect(loadingTargets[0]).toMatchObject({
      availability: "loading-catalog",
      detail: "Checking available coding agents.",
    });

    await act(async () => {
      catalogs.resolve([]);
      await settle();
    });

    const emptyCatalogTargets = createBotTargets(
      [{ server: "https://desk.example.test", name: "Saved Desk" }],
      workspaces.connections,
      { "https://desk.example.test": liveOf("https://desk.example.test") },
    );
    expect(emptyCatalogTargets[0]).toMatchObject({
      availability: "no-models",
      detail: "On desktop, open Settings > Harnesses to set up a coding agent.",
    });
    act(() => renderer.unmount());
  });

  it("keeps the latest catalog when an older harness refresh finishes late", async () => {
    const initialCatalog = deferred<
      {
        id: string;
        available: boolean;
        models: { id: string; isDefault: boolean; options: never[] }[];
      }[]
    >();
    const latestCatalog = deferred<never[]>();
    api.getMe.mockResolvedValue({
      id: "member",
      workspaceName: "Main Workspace",
      limits: { bots: 1, unlimited: false },
    });
    api.listHarnesses
      .mockReturnValueOnce(initialCatalog.promise)
      .mockReturnValueOnce(latestCatalog.promise);
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    const onEvent = socket.state.onEvent;
    if (onEvent === undefined) throw new Error("Expected workspace event handler.");
    await act(async () => {
      onEvent({ type: EventHarnessesChanged });
      await settle();
    });
    act(() => setConnected("https://desk.example.test", true));

    await act(async () => {
      latestCatalog.resolve([]);
      await settle();
    });

    await act(async () => {
      initialCatalog.resolve([
        { id: "kiro", available: true, models: [{ id: "auto", isDefault: true, options: [] }] },
      ]);
      await settle();
    });

    expect(liveOf("https://desk.example.test").harnesses).toEqual([]);
    expect(
      createBotTargets(
        [{ server: "https://desk.example.test", name: "Saved Desk" }],
        workspaces.connections,
        { "https://desk.example.test": liveOf("https://desk.example.test") },
      )[0]?.availability,
    ).toBe("no-models");
    act(() => renderer.unmount());
  });

  it("reports a failed catalog fetch without advertising desktop setup", async () => {
    api.getMe.mockResolvedValue({
      id: "member",
      workspaceName: "Main Workspace",
      limits: { bots: 1, unlimited: false },
    });
    api.listHarnesses.mockRejectedValueOnce(new Error("Catalog unavailable."));
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });
    act(() => setConnected("https://desk.example.test", true));

    const targets = createBotTargets(
      [{ server: "https://desk.example.test", name: "Saved Desk" }],
      workspaces.connections,
      { "https://desk.example.test": liveOf("https://desk.example.test") },
    );
    expect(liveOf("https://desk.example.test").harnessesError).not.toBe("");
    expect(targets[0]).toMatchObject({
      availability: "catalog-error",
      detail: "Couldn't load coding agents. Reconnect to try again.",
    });
    act(() => renderer.unmount());
  });

  it("refreshes the current member limits after a member change", async () => {
    api.getMe
      .mockResolvedValueOnce({ id: "member", workspaceName: "Main Workspace", limits: { bots: 1 } })
      .mockResolvedValueOnce({
        id: "member",
        workspaceName: "Main Workspace",
        limits: { bots: 3 },
      });
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    const onEvent = socket.state.onEvent;
    if (onEvent === undefined) throw new Error("Expected workspace event handler.");
    await act(async () => {
      onEvent({ type: EventMembersChanged });
      await settle();
    });

    expect(api.getMe).toHaveBeenCalledTimes(2);
    expect(liveOf("https://desk.example.test").me?.limits.bots).toBe(3);
    act(() => renderer.unmount());
  });

  it("keeps newer member limits when an initial refresh completes late", async () => {
    const initial = deferred<{ id: string; workspaceName: string; limits: { bots: number } }>();
    api.getMe.mockReturnValueOnce(initial.promise).mockResolvedValueOnce({
      id: "member",
      workspaceName: "Main Workspace",
      limits: { bots: 3 },
    });
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    const onEvent = socket.state.onEvent;
    if (onEvent === undefined) throw new Error("Expected workspace event handler.");
    await act(async () => {
      onEvent({ type: EventMembersChanged });
      await settle();
    });
    expect(liveOf("https://desk.example.test").me?.limits.bots).toBe(3);

    await act(async () => {
      initial.resolve({ id: "member", workspaceName: "Old Workspace", limits: { bots: 1 } });
      await settle();
    });

    expect(liveOf("https://desk.example.test").me?.limits.bots).toBe(3);
    act(() => renderer.unmount());
  });

  it("keeps a renamed workspace name and current member limits when startup refresh finishes late", async () => {
    const me = deferred<{ id: string; workspaceName: string; limits: { bots: number } }>();
    const bots = deferred<never[]>();
    api.getMe.mockReturnValue(me.promise);
    api.listBots.mockReturnValue(bots.promise);
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    expect(api.getMe).toHaveBeenCalledOnce();
    await act(async () => {
      me.resolve({ id: "member", workspaceName: "Old Workspace", limits: { bots: 3 } });
      await settle();
    });
    act(() => refreshWorkspaceSettings("https://desk.example.test", "Renamed Workspace"));
    await act(async () => {
      bots.resolve([]);
      await settle();
    });

    expect(liveOf("https://desk.example.test").workspaceName).toBe("Renamed Workspace");
    expect(liveOf("https://desk.example.test").me?.workspaceName).toBe("Renamed Workspace");
    expect(liveOf("https://desk.example.test").me?.limits.bots).toBe(3);
    act(() => renderer.unmount());
  });

  it("keeps a repaired workspace name when a previous pairing finishes late", async () => {
    const first = deferred<{ id: string; workspaceName: string }>();
    api.getMe
      .mockReturnValueOnce(first.promise)
      .mockResolvedValueOnce({ id: "repaired-member", workspaceName: "Repaired Workspace" });
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(LiveWorkspaces));
      await settle();
    });

    expect(api.getMe).toHaveBeenCalledOnce();
    workspaces.connections = {
      "https://desk.example.test": { server: "https://desk.example.test", token: "new-token" },
    };
    await act(async () => {
      renderer.update(createElement(LiveWorkspaces));
      await settle();
    });

    expect(liveOf("https://desk.example.test").workspaceName).toBe("Repaired Workspace");
    expect(liveOf("https://desk.example.test").myId).toBe("repaired-member");
    await act(async () => {
      first.resolve({ id: "stale-member", workspaceName: "Stale Workspace" });
      await settle();
    });

    expect(liveOf("https://desk.example.test").workspaceName).toBe("Repaired Workspace");
    expect(liveOf("https://desk.example.test").myId).toBe("repaired-member");
    act(() => renderer.unmount());
  });
});
