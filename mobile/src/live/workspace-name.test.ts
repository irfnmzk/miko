import { beforeEach, describe, expect, it } from "vite-plus/test";

import {
  liveOf,
  refreshWorkspaceSettings,
  resetLive,
  setWorkspaceName,
  useLiveStore,
} from "@/live/live-store";

beforeEach(() => {
  useLiveStore.setState({ byServer: {} });
  resetLive("server");
});

describe("workspace names", () => {
  it("keeps the workspace name from the live workspace response", () => {
    setWorkspaceName("server", "Main Workspace");

    expect(liveOf("server").workspaceName).toBe("Main Workspace");
  });

  it("updates the workspace name and refreshes its settings context after a rename", () => {
    refreshWorkspaceSettings("server", "Renamed Workspace");

    expect(liveOf("server").workspaceName).toBe("Renamed Workspace");
    expect(liveOf("server").workspaceSettingsVersion).toBe(1);
  });
});
