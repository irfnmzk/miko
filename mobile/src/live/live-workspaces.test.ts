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
const live = vi.hoisted(() => ({
  captureItemRefreshRequest: vi.fn(),
  dropLive: vi.fn(),
  liveOf: vi.fn(() => ({ itemsBySession: {} })),
  replaceBots: vi.fn(),
  replaceComputers: vi.fn(),
  replaceHarnesses: vi.fn(),
  refreshItemPage: vi.fn(),
  replaceSections: vi.fn(),
  replaceSessions: vi.fn(),
  resetLive: vi.fn(),
  setLiveError: vi.fn(),
  setMyId: vi.fn(),
  setWorkspaceName: vi.fn(),
}));
const socket = vi.hoisted(() => ({ startLive: vi.fn(() => vi.fn()) }));
const workspaces = vi.hoisted(() => ({
  connections: {
    "https://desk.example.test": { server: "https://desk.example.test", token: "token" },
  },
}));

vi.mock("@/api/endpoints", () => api);
vi.mock("@/live/live-store", () => live);
vi.mock("@/live/workspace-socket", () => socket);
vi.mock("@/workspaces/workspaces-store", () => ({
  useWorkspacesStore: (selector: (state: typeof workspaces) => unknown) => selector(workspaces),
}));

import { LiveWorkspaces } from "@/live/live-workspaces";

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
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
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(live.setWorkspaceName).toHaveBeenCalledWith(
      "https://desk.example.test",
      "Main Workspace",
    );
    act(() => renderer.unmount());
  });
});
