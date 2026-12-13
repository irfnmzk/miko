import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { FileSaveCoordinator } from "~/features/files/file-save-coordinator";

function createCoordinator(outcomes: boolean[] = []) {
  const written: string[] = [];
  const pending: boolean[] = [];
  const coordinator = new FileSaveCoordinator({
    debounceMs: 500,
    persist: async (contents) => {
      written.push(contents);
      return outcomes.shift() ?? true;
    },
    onPendingChange: (value) => pending.push(value),
    onConfirmed: () => true,
  });
  return { coordinator, written, pending };
}

describe("FileSaveCoordinator", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("writes only the newest draft once typing pauses", async () => {
    const { coordinator, written, pending } = createCoordinator();
    coordinator.change("a");
    coordinator.change("ab");
    await vi.advanceTimersByTimeAsync(499);
    expect(written).toEqual([]);
    await vi.advanceTimersByTimeAsync(1);
    expect(written).toEqual(["ab"]);
    expect(pending.at(-1)).toBe(false);
    expect(coordinator.unconfirmedContents).toBeNull();
  });

  it("flush writes at once instead of waiting for the pause", async () => {
    const { coordinator, written } = createCoordinator();
    coordinator.change("a");
    coordinator.flush();
    await vi.advanceTimersByTimeAsync(0);
    expect(written).toEqual(["a"]);
  });

  it("keeps a failed draft pending until it is written again", async () => {
    const { coordinator, written, pending } = createCoordinator([false, true]);
    coordinator.change("a");
    await vi.advanceTimersByTimeAsync(500);
    expect(written).toEqual(["a"]);
    expect(pending.at(-1)).toBe(true);
    expect(coordinator.unconfirmedContents).toBe("a");
    coordinator.flush();
    await vi.advanceTimersByTimeAsync(0);
    expect(written).toEqual(["a", "a"]);
    expect(pending.at(-1)).toBe(false);
  });

  it("discarding drops the draft so nothing is written", async () => {
    const { coordinator, written, pending } = createCoordinator();
    coordinator.change("a");
    coordinator.discard();
    await vi.advanceTimersByTimeAsync(1000);
    coordinator.flush();
    await vi.advanceTimersByTimeAsync(0);
    expect(written).toEqual([]);
    expect(pending.at(-1)).toBe(false);
  });
});
