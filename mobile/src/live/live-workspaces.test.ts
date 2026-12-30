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
  const state: { onEvent?: (event: { type: string }) => void } = {};
  return {
    state,
    startLive: vi.fn(
      (_connection: unknown, _onOpen: () => void, onEvent: (event: { type: string }) => void) => {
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

import { EventMembersChanged } from "~/api/types";

import { liveOf, refreshWorkspaceSettings, useLiveStore } from "@/live/live-store";
import { LiveWorkspaces } from "@/live/live-workspaces";

async function settle(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}

function deferred<Value>() {
  let resolve!: (value: Value) => void;
  const promise = new Promise<Value>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
  socket.state.onEvent = undefined;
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
