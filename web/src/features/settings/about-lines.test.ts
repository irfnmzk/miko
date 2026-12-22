import { describe, expect, it } from "vite-plus/test";

import { aboutLines } from "~/features/settings/about-lines";
import type { DeviceState } from "~/state/device-store";

const about = { version: "v0.1.18", revision: "abcdef1234567890", builtAt: "" };

const update = {
  version: "v0.1.21",
  page: "https://github.com/irfnmzk/miko/releases/tag/v0.1.21",
  download: null,
  updatedBy: "app" as const,
  updating: false,
  problem: null,
};

function device(mode: string, appVersion: string | null): DeviceState {
  return { mode, server: "", servers: [], appVersion, update, pcs: [] };
}

describe("about lines", () => {
  it("shows one version and no update in a browser", () => {
    expect(aboutLines(about, null)).toEqual([
      { kind: "detail", label: "Version", value: "v0.1.18" },
      { kind: "detail", label: "Commit", value: "abcdef123456" },
    ]);
  });

  it("shows one version with the update when the app runs the workspace itself", () => {
    expect(aboutLines(about, device("local", "v0.1.18")).map((line) => line.kind)).toEqual([
      "detail",
      "update",
      "detail",
    ]);
  });

  it("shows the app and the workspace apart when the app is on a server", () => {
    expect(aboutLines(about, device("server", "v0.1.20"))).toEqual([
      { kind: "detail", label: "Desktop app", value: "v0.1.20" },
      { kind: "update", update },
      { kind: "detail", label: "Workspace", value: "v0.1.18" },
      { kind: "detail", label: "Commit", value: "abcdef123456" },
    ]);
  });

  it("still offers the update when an older app does not report its version", () => {
    const lines = aboutLines(about, device("server", null));
    expect(lines[0]).toEqual({ kind: "detail", label: "Desktop app", value: "unknown" });
    expect(lines[1]).toEqual({ kind: "update", update });
  });
});
