import { describe, expect, it } from "vite-plus/test";

import type { Thread } from "~/api/types";
import {
  activeThreads,
  finishedThreadCount,
  threadStatusLabel,
} from "~/features/threads/thread-status";

function thread(change: Partial<Thread>): Thread {
  return {
    id: "t1",
    botId: "dev",
    sessionId: "s1",
    title: "Review PR #42",
    state: "open",
    running: false,
    summary: "",
    startedBy: "bot",
    createdAt: "2026-12-17T09:00:00Z",
    readyAt: "",
    finishedAt: "",
    ...change,
  };
}

describe("threadStatusLabel", () => {
  it("says working while a turn runs", () => {
    expect(threadStatusLabel(thread({ running: true }))).toBe("Working");
  });

  it("says ready for you once the thread is ready", () => {
    expect(threadStatusLabel(thread({ state: "ready" }))).toBe("Ready for you");
  });

  it("says waiting for you when an open thread stopped without being ready", () => {
    expect(threadStatusLabel(thread({ state: "open" }))).toBe("Waiting for you");
  });

  it("says finished for finished and cleaned threads", () => {
    expect(threadStatusLabel(thread({ state: "finished" }))).toBe("Finished");
    expect(threadStatusLabel(thread({ state: "cleaned" }))).toBe("Finished");
  });
});

describe("activeThreads", () => {
  it("keeps open and ready threads and counts the rest as finished", () => {
    const threads = [
      thread({ id: "a", state: "open" }),
      thread({ id: "b", state: "ready" }),
      thread({ id: "c", state: "finished" }),
      thread({ id: "d", state: "cleaned" }),
    ];

    expect(activeThreads(threads).map((each) => each.id)).toEqual(["a", "b"]);
    expect(finishedThreadCount(threads)).toBe(2);
  });
});
