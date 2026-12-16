import { describe, expect, it } from "vite-plus/test";

import type { Watcher } from "~/api/types";
import { watcherNote, watcherNoteIsWarning } from "~/features/watchers/watcher-status";

function watcher(patch: Partial<Watcher> = {}): Watcher {
  return {
    id: "w1",
    botId: "b1",
    name: "Reviews",
    tool: "github__notifications",
    instruction: "Tell me about review requests.",
    schedule: "every 10 min",
    paused: false,
    pausedReason: "",
    lastError: "",
    lastCheckedAt: "",
    nextCheckAt: "2026-12-15T06:00:00Z",
    sleeping: false,
    ...patch,
  };
}

describe("watcherNote", () => {
  it("says nothing for a healthy watcher inside its hours", () => {
    expect(watcherNote(watcher())).toBeNull();
  });

  it("says why miko paused a watcher, as a warning", () => {
    const paused = watcher({ paused: true, pausedReason: "it failed 10 times in a row" });
    expect(watcherNote(paused)).toBe("Paused because it failed 10 times in a row");
    expect(watcherNoteIsWarning(paused)).toBe(true);
  });

  it("says nothing extra for a watcher the user paused", () => {
    expect(watcherNote(watcher({ paused: true }))).toBeNull();
  });

  it("shows the last failed check as a warning", () => {
    const failing = watcher({ lastError: "GitHub did not answer" });
    expect(watcherNote(failing)).toBe("Last check failed: GitHub did not answer");
    expect(watcherNoteIsWarning(failing)).toBe(true);
  });

  it("says when a watcher outside its hours checks again", () => {
    const note = watcherNote(watcher({ sleeping: true }), "en-GB");
    expect(note).toMatch(/^Sleeping until \d\d:\d\d$/);
  });
});
