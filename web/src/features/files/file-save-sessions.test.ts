import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { createFileSaveSessions } from "~/features/files/file-save-sessions";

const target = { sessionId: "s1", path: "src/app.ts" };

function createSessions(unsaved: string | null = null) {
  const written: string[] = [];
  const sessions = createFileSaveSessions({
    debounceMs: 500,
    persist: async (_target, contents) => {
      written.push(contents);
      return true;
    },
    confirm: () => true,
    readUnsaved: () => unsaved,
  });
  return { sessions, written };
}

describe("createFileSaveSessions", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("drops edits for a file nobody holds open", async () => {
    const { sessions, written } = createSessions();
    sessions.change(target, "a");
    await vi.advanceTimersByTimeAsync(1000);
    expect(written).toEqual([]);
  });

  it("writes the draft at once when the last holder releases the file", async () => {
    const { sessions, written } = createSessions();
    const release = sessions.acquire(target, () => {});
    sessions.change(target, "a");
    release();
    await vi.advanceTimersByTimeAsync(0);
    expect(written).toEqual(["a"]);
  });

  it("saves an unsaved draft again when the file is opened", async () => {
    const { sessions, written } = createSessions("left over");
    sessions.acquire(target, () => {});
    await vi.advanceTimersByTimeAsync(500);
    expect(written).toEqual(["left over"]);
  });
});
