import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { loadWithin } from "~/features/computer/load-screen-viewer";

describe("loadWithin", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("gives what loaded in time", async () => {
    await expect(loadWithin(() => Promise.resolve("viewer"), 1_000)).resolves.toBe("viewer");
  });

  it("gives up on a load that never finishes", async () => {
    const loading = loadWithin(() => new Promise<never>(() => undefined), 1_000);
    const outcome = expect(loading).rejects.toThrow("Still loading after 1000 ms.");
    await vi.advanceTimersByTimeAsync(1_000);
    await outcome;
  });

  it("passes on a load that fails", async () => {
    const failing = loadWithin(() => Promise.reject(new Error("chunk failed")), 1_000);
    await expect(failing).rejects.toThrow("chunk failed");
  });
});
