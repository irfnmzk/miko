import { describe, expect, it } from "vite-plus/test";

import type { Session } from "~/api/types";
import { composerBlocked } from "~/features/chat/composer-blocked";

function session(change: Partial<Session>): Session {
  return {
    id: "s1",
    title: "Scout",
    location: "bot",
    cwd: "",
    harness: "kiro",
    model: "",
    modelOptions: {},
    running: false,
    canSteer: false,
    background: [],
    createdAt: "2026-12-17T09:00:00Z",
    updatedAt: "2026-12-17T09:00:00Z",
    ...change,
  };
}

describe("composerBlocked", () => {
  it("lets you write while nothing runs", () => {
    expect(composerBlocked(session({}), false)).toBe(false);
  });

  it("blocks sending while a turn runs on a harness that cannot be steered", () => {
    expect(composerBlocked(session({ running: true }), false)).toBe(true);
  });

  it("lets you steer a running turn when the harness takes messages mid-turn", () => {
    expect(composerBlocked(session({ running: true, canSteer: true }), false)).toBe(false);
  });

  it("blocks sending while the bot is moving", () => {
    expect(composerBlocked(session({ canSteer: true }), true)).toBe(true);
  });
});
