import { describe, expect, it } from "vite-plus/test";

import { reconcileMountedTerminalSessions } from "~/features/terminal/mounted-terminal-sessions";

describe("mounted terminal sessions", () => {
  it("mounts the active session once its drawer opens", () => {
    const mounted = reconcileMountedTerminalSessions({
      current: [],
      knownSessionIds: ["a"],
      activeSessionId: "a",
      activeOpen: true,
    });
    expect(mounted).toEqual(["a"]);
  });

  it("keeps a hidden drawer mounted after its session loses focus", () => {
    const mounted = reconcileMountedTerminalSessions({
      current: ["a"],
      knownSessionIds: ["a", "b"],
      activeSessionId: "b",
      activeOpen: true,
    });
    expect(mounted).toEqual(["a", "b"]);
  });

  it("keeps the active drawer mounted while it is closed", () => {
    const mounted = reconcileMountedTerminalSessions({
      current: ["a"],
      knownSessionIds: ["a"],
      activeSessionId: "a",
      activeOpen: false,
    });
    expect(mounted).toEqual(["a"]);
  });

  it("drops the oldest hidden drawers past the limit", () => {
    const mounted = reconcileMountedTerminalSessions({
      current: ["a", "b", "c"],
      knownSessionIds: ["a", "b", "c", "d"],
      activeSessionId: "d",
      activeOpen: true,
      maximumHidden: 2,
    });
    expect(mounted).toEqual(["b", "c", "d"]);
  });

  it("does not mount a session whose drawer was never opened", () => {
    const mounted = reconcileMountedTerminalSessions({
      current: [],
      knownSessionIds: [],
      activeSessionId: "a",
      activeOpen: false,
    });
    expect(mounted).toEqual([]);
  });
});
